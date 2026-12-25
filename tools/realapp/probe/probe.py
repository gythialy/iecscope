#!/usr/bin/env python3
"""S0 base gate: row, button, input and chip respond on the real app.

    python3 tools/realapp/probe/probe.py
    make gate-real

Starts the packaged build/darwin-*/iecscope.app with a throwaway HOME over the
loopback sample (RTU-2 a station on 2404, RTU-1 a master dialled at
127.0.0.1), drives it with real Quartz clicks, and for each of the four control
classes requires pixels inside a target region to change between the frame
where the pointer already rests on the control and the frame after the press.
Hover therefore never counts: the frame before the press already has it.

Writes build/gate/<sha>/smoke.json and the frames under
build/gate/<sha>/probe/. Exit 0 only when all four controls pass.
"""

from __future__ import annotations

import argparse
import json
import shutil
import subprocess
import sys
import time
from datetime import datetime, timezone
from pathlib import Path

import Quartz

sys.dont_write_bytecode = True  # no __pycache__ inside the checkout

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "tools" / "realapp"))
sys.path.insert(0, str(ROOT / "tools" / "realapp" / "sample"))
sys.path.insert(0, str(Path(__file__).resolve().parent))

import capture  # noqa: E402  the launch/click helpers capture.py already uses
import fixture  # noqa: E402  the sample data root
import pngdiff  # noqa: E402

# --------------------------------------------------------------------------- #
# Where the controls are, in points from the window's top-left corner.
#
# The window opens at 1440x900 with the title bar hidden (shell.go windowMode),
# so a window capture is 1440x900 at 1x and 2880x1800 at 2x; the boxes below are
# points and pngdiff applies the capture's scale. Re-measure these after a
# layout change to the sidebar, toolbar or the pane cards:
#   screencapture -x -o -l <window id> frame.png && sips -g pixelWidth frame.png
# --------------------------------------------------------------------------- #
CARD_RTU2 = (301, 113)        # Instances screen: RTU-2's card name opens its workspace
SIDEBAR_RTU1 = (61, 142)      # workspace sidebar: RTU-1's row opens the master workspace
MASTER_CONNECT = (1397, 64)   # toolbar 连接 / 断开 (master strip, right edge)
MASTER_INTERROGATE = (1160, 64)  # toolbar 总召
TAB_OBJECTS = (416, 67)       # segmented view switch
TAB_FILES = (549, 67)
OBJECTS_SEARCH = (950, 156)   # 对象 · 搜 IOA input in the table card's title band
OBJECTS_ROW = (600, 241)      # 对象 · first point row (点位 1001)
# 355 stays inside the chip after it shrinks: 全部方向→下载 narrows the pill
# from ~70pt to ~38pt at the same left edge, so the press point must be in the
# left half of the wide state, not its centre.
FILES_CHIP = (355, 114)       # 文件 · 全部方向 chip in the card head

# Target regions that must change, per control. A region never includes the
# control itself unless the control's own label is the state under test (chip,
# button): a focus ring on the control is not evidence that its action ran.
INPUT_BOX = [256, 178, 1016, 690]           # point table body below the title band
ROW_BOXES = [
    [1040, 96, 1432, 700],                  # right inspector column (selected branch)
    [256, 84, 1016, 178],                   # command drawer strip above the table
]
CHIP_BOX = [330, 94, 420, 134]              # the chip's own label / ground
BUTTON_BOX = [1352, 44, 1432, 84]           # the toolbar button's own word

THRESHOLD_POINTS = 120  # changed pixels, in points, a control must move
# A cycle between two two-glyph chip labels swaps ~140 points of glyph at 1x;
# 60 keeps margin for a 2x anti-aliased edge. A hover/focus state alone cannot
# change twice in a row, so the cycle is the part that proves the press acted.
CHIP_CYCLE_MIN = 60


class ProbeApp(capture.App):
    """capture.App, but bound to the window of the process it launched.

    capture.App.wait_window takes the first on-screen window owned by
    "iecscope"; with a second copy of the app open (another probe, the canvas
    audit) that can be somebody else's window, so the gate filters by pid.
    """

    def wait_window(self, timeout: float = 25.0, accept=None) -> dict:
        deadline = time.time() + timeout
        while time.time() < deadline:
            for w in Quartz.CGWindowListCopyWindowInfo(
                Quartz.kCGWindowListOptionOnScreenOnly, Quartz.kCGNullWindowID
            ):
                if w.get("kCGWindowOwnerPID") != self.proc.pid:
                    continue
                if accept is not None and not accept(w):
                    continue
                return w
            if self.proc.poll() is not None:
                raise SystemExit(
                    f"gate-real: app exited before a window appeared "
                    f"(exit {self.proc.returncode}); see the log in the out dir"
                )
            time.sleep(0.25)
        raise SystemExit(f"gate-real: no window of the launched app appeared within {timeout:.0f}s")

    def focus(self, settle: float = 0.35) -> None:
        """Bring this launch's app to the front without a click fallback.

        capture.App.activate falls back to clicking a corner when AppKit
        refuses; that click would re-enter this method (activate -> click ->
        activate) and recurse, so the probe does its own AppKit-only call and
        adds the Accessibility raise for a window that is behind another app.
        """
        try:
            import AppKit

            ra = AppKit.NSRunningApplication.runningApplicationWithProcessIdentifier_(
                self.proc.pid
            )
            if ra is not None:
                ra.activateWithOptions_(
                    AppKit.NSApplicationActivateIgnoringOtherApps
                    | AppKit.NSApplicationActivateAllWindows
                )
        except Exception as exc:  # pragma: no cover - only without pyobjc-cocoa
            print(f"gate-real: focus through AppKit failed ({exc})", file=sys.stderr)
        try:
            import ApplicationServices as AX

            app_el = AX.AXUIElementCreateApplication(self.proc.pid)
            err, windows = AX.AXUIElementCopyAttributeValue(app_el, "AXWindows", None)
            if err == 0 and windows:
                AX.AXUIElementPerformAction(windows[0], "AXRaise")
        except Exception as exc:  # pragma: no cover - only without Accessibility
            print(f"gate-real: raise through AX failed ({exc})", file=sys.stderr)
        time.sleep(settle)

    def is_active(self) -> bool:
        try:
            import AppKit

            ra = AppKit.NSRunningApplication.runningApplicationWithProcessIdentifier_(
                self.proc.pid
            )
            return bool(ra is not None and ra.isActive())
        except Exception:  # pragma: no cover - only without pyobjc-cocoa
            return False

    def topmost_pid_at(self, abs_x: float, abs_y: float):
        """Owner of the frontmost layer-0 window under a screen point."""
        for w in Quartz.CGWindowListCopyWindowInfo(
            Quartz.kCGWindowListOptionOnScreenOnly, Quartz.kCGNullWindowID
        ):
            if w.get("kCGWindowLayer", 0) != 0:
                continue
            b = w.get("kCGWindowBounds", {})
            if (b.get("X", 0) <= abs_x <= b.get("X", 0) + b.get("Width", 0)
                    and b.get("Y", 0) <= abs_y <= b.get("Y", 0) + b.get("Height", 0)):
                return w.get("kCGWindowOwnerPID")
        return None

    def click(self, x: float, y: float) -> tuple[float, float]:
        """Bring the app front, verify it owns the point, then press.

        A Quartz mouse event goes to whatever window is under the point. On a
        shared desktop (another build, a browser rendering the canvas) our app
        can lose the front while a probe waits, and the press would land on the
        occluder instead — seen as an unchanged frame and a false fail.
        """
        b = self.window["kCGWindowBounds"]
        abs_x, abs_y = b["X"] + x, b["Y"] + y
        for _ in range(12):
            self.focus(0.25)
            # Both: our app is the active application (an inactive window eats
            # the first press as its activation click) and its window is the
            # one at the point (no other app sitting in front of it).
            if self.is_active() and self.topmost_pid_at(abs_x, abs_y) == self.proc.pid:
                return super().click(x, y)
            time.sleep(0.2)
        raise SystemExit(
            f"gate-real: the app window did not come to the front at ({x:.0f},{y:.0f})"
        )

    def move(self, x: float, y: float) -> None:
        """Place the pointer on a point without pressing."""
        b = self.window["kCGWindowBounds"]
        ev = Quartz.CGEventCreateMouseEvent(
            None, Quartz.kCGEventMouseMoved,
            Quartz.CGPointMake(b["X"] + x, b["Y"] + y), Quartz.kCGMouseButtonLeft,
        )
        Quartz.CGEventPost(Quartz.kCGHIDEventTap, ev)
        time.sleep(0.1)


def type_digits(app: ProbeApp, text: str) -> None:
    """Send decimal digits through the keyboard (ANSI key codes)."""
    codes = {"0": 29, "1": 18, "2": 19, "3": 20, "4": 21, "5": 23,
             "6": 22, "7": 26, "8": 28, "9": 25}
    for ch in text:
        app.key(codes[ch])


class Frames:
    """Screenshots + their bitmaps, kept under the run's out dir."""

    def __init__(self, app: ProbeApp, out: Path):
        self.app = app
        self.dir = out / "probe"
        self.dir.mkdir(parents=True, exist_ok=True)
        self.work = out / ".bmp"
        self.scale = 1

    def snap(self, name: str) -> pngdiff.Bitmap:
        png = self.dir / f"{name}.png"
        self.app.shoot(png)
        bmp = pngdiff.to_bmp(png, self.work)
        self.scale = pngdiff.scale_of(bmp)
        return bmp


def diff(a: pngdiff.Bitmap, b: pngdiff.Bitmap, boxes, scale: int, threshold: int) -> dict:
    d = pngdiff.diff_boxes(a, b, boxes, scale)
    d["threshold_points"] = threshold
    d["passed"] = bool(d["comparable"] and d["changed_points"] >= threshold)
    return d


def setup_loopback(home: Path, keep: bool) -> None:
    """Sample root where RTU-1 dials 127.0.0.1, so the same window is both ends."""
    fixture.build(home, clean=not keep)
    root = fixture.app_root(home)
    doc = json.loads((root / "instances.json").read_text(encoding="utf-8"))
    for row in doc["rows"]:
        if row["spec"]["name"] == "RTU-1":
            row["spec"]["host"] = "127.0.0.1"
    (root / "instances.json").write_text(
        json.dumps(doc, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )


def git_sha() -> str:
    run = subprocess.run(
        ["git", "rev-parse", "--short", "HEAD"], cwd=str(ROOT),
        capture_output=True, text=True,
    )
    return run.stdout.strip() or "unknown"


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--out", default="", help="output dir (default build/gate/<sha>)")
    ap.add_argument("--home", default="", help="throwaway HOME (default build/real-app/sample-home-probe)")
    ap.add_argument("--keep-fixture", action="store_true", help="reuse the sample root as it is")
    ap.add_argument("--threshold", type=float, default=THRESHOLD_POINTS,
                    help="changed points a control must produce")
    args = ap.parse_args()

    sha = git_sha()
    out = Path(args.out).expanduser().resolve() if args.out else (ROOT / "build" / "gate" / sha).resolve()
    out.mkdir(parents=True, exist_ok=True)
    home = Path(args.home).expanduser().resolve() if args.home else (ROOT / "build" / "real-app" / "sample-home-probe").resolve()
    threshold = args.threshold

    report: dict = {
        "gate": "gate-real",
        "generated_at": datetime.now(timezone.utc).isoformat(timespec="seconds"),
        "commit": sha,
        "coordinate_space": "points from the window's top-left corner (title bar hidden)",
        "threshold_points": threshold,
        "controls": [],
        "summary": {},
    }

    try:
        import ApplicationServices as AX

        if not AX.AXIsProcessTrusted():
            raise SystemExit(
                "gate-real: this process is not trusted for Accessibility, so Quartz "
                "clicks are dropped; run from a signed-in desktop session that has "
                "granted Accessibility"
            )
        app_path = sorted(
            str(p) for p in (ROOT / "build").glob("darwin-*/iecscope.app/Contents/MacOS/iecscope")
        )
        if not app_path:
            raise SystemExit("gate-real: no built app under build/darwin-*/iecscope.app; run 'make app' first")
        setup_loopback(home, keep=args.keep_fixture)
        app = ProbeApp(home, out / "app.log")
        app.start()
        try:
            app.window = app.wait_window()
            app.focus()
            app.wait(0.6)
            # A first press on a newly launched window can be spent activating
            # it (shell.go ConsumeActivationClick); land it on blank topbar.
            app.click(700, 22)
            app.wait(0.4)

            b = app.window["kCGWindowBounds"]
            report["app"] = app.binary
            report["home"] = str(home)
            report["window"] = {
                "title": app.window.get("kCGWindowName"),
                "bounds": {k: b[k] for k in ("X", "Y", "Width", "Height")},
                "content_points": {"width": 1440, "height": 900},
            }

            frames = Frames(app, out)

            # -- setup: station up, master connected and interrogated -------- #
            app.click(*CARD_RTU2)            # RTU-2 opens its workspace, station starts listening
            app.wait(1.5)
            app.click(*SIDEBAR_RTU1)         # RTU-1's workspace starts the master
            app.wait(1.8)
            app.click(*MASTER_CONNECT)       # 连接 holds the link
            app.wait(2.6)
            app.click(*MASTER_INTERROGATE)   # 总召 fills the master's object table
            app.wait(3.2)
            app.click(*TAB_OBJECTS)
            app.wait(1.0)

            # -- 1. input: 对象 · 搜 IOA filters the table --------------------- #
            app.move(*OBJECTS_SEARCH)
            app.wait(0.5)
            hover = frames.snap("input-hover")
            scale = frames.scale
            app.click(*OBJECTS_SEARCH)
            app.wait(0.3)
            app.focus(0.2)
            type_digits(app, "1001")
            app.wait(0.8)
            after = frames.snap("input-after")
            input_diff = diff(hover, after, [INPUT_BOX], scale, threshold)
            # Empty the field again so the next probe sees the whole table.
            app.focus(0.2)
            for _ in range(4):
                app.key(51)  # Backspace
            app.wait(0.8)
            cleared = frames.snap("input-cleared")
            restore_diff = pngdiff.diff_boxes(hover, cleared, [INPUT_BOX], scale)
            restored = bool(restore_diff["comparable"]
                            and restore_diff["changed_points"] < threshold)
            report["controls"].append({
                "id": "input",
                "class": "input",
                "label": "输入框",
                "name": "对象屏 · 搜 IOA",
                "point": list(OBJECTS_SEARCH),
                "action": "click, type 1001",
                "boxes": [INPUT_BOX],
                "verdict": "pass" if input_diff["passed"] else "fail",
                "diff": input_diff,
                "restored": restored,
                "restore_diff": restore_diff,
                "shots": {"hover": "probe/input-hover.png", "after": "probe/input-after.png",
                          "cleared": "probe/input-cleared.png"},
            })
            print(f"gate-real: input  {'pass' if input_diff['passed'] else 'FAIL'} "
                  f"({input_diff['changed_points']} points changed)")

            # -- 2. row: 对象点表 row selects the point ------------------------ #
            app.move(*OBJECTS_ROW)
            app.wait(0.5)
            hover = frames.snap("row-hover")
            scale = frames.scale
            app.click(*OBJECTS_ROW)
            app.wait(1.0)
            after = frames.snap("row-after")
            row_diff = diff(hover, after, ROW_BOXES, scale, threshold)
            report["controls"].append({
                "id": "row",
                "class": "row",
                "label": "行",
                "name": "对象屏 · 点位行 1001",
                "point": list(OBJECTS_ROW),
                "action": "click",
                "boxes": ROW_BOXES,
                "verdict": "pass" if row_diff["passed"] else "fail",
                "diff": row_diff,
                "shots": {"hover": "probe/row-hover.png", "after": "probe/row-after.png"},
            })
            print(f"gate-real: row    {'pass' if row_diff['passed'] else 'FAIL'} "
                  f"({row_diff['changed_points']} points changed)")

            # -- 3. chip: 文件卡头 全部方向 cycles its label ------------------- #
            app.click(*TAB_FILES)
            app.wait(1.0)
            app.move(*FILES_CHIP)
            app.wait(0.5)
            hover = frames.snap("chip-hover")
            scale = frames.scale
            app.click(*FILES_CHIP)
            app.wait(1.2)
            first = frames.snap("chip-1")
            app.click(*FILES_CHIP)
            app.wait(1.2)
            second = frames.snap("chip-2")
            chip_press = diff(hover, first, [CHIP_BOX], scale, threshold)
            chip_cycle = diff(first, second, [CHIP_BOX], scale, CHIP_CYCLE_MIN)
            chip_pass = chip_press["passed"] and chip_cycle["passed"]
            report["controls"].append({
                "id": "chip",
                "class": "chip",
                "label": "chip",
                "name": "文件屏卡头 · 全部方向",
                "point": list(FILES_CHIP),
                "action": "click twice (全部方向 → 下载 → 上传)",
                "boxes": [CHIP_BOX],
                "verdict": "pass" if chip_pass else "fail",
                "diff": chip_press,
                "cycle": chip_cycle,
                "shots": {"hover": "probe/chip-hover.png", "after": "probe/chip-1.png",
                          "after2": "probe/chip-2.png"},
            })
            print(f"gate-real: chip   {'pass' if chip_pass else 'FAIL'} "
                  f"(press {chip_press['changed_points']}, cycle {chip_cycle['changed_points']} points)")

            # -- 4. button: toolbar 连接 / 断开 -------------------------------- #
            app.move(*MASTER_CONNECT)
            app.wait(0.5)
            hover = frames.snap("button-hover")
            scale = frames.scale
            app.click(*MASTER_CONNECT)
            app.wait(1.4)
            off = frames.snap("button-off")
            app.click(*MASTER_CONNECT)
            app.wait(2.6)
            on = frames.snap("button-on")
            press = diff(hover, off, [BUTTON_BOX], scale, threshold)
            toggled = diff(off, on, [BUTTON_BOX], scale, threshold)
            button_pass = press["passed"] and toggled["passed"]
            report["controls"].append({
                "id": "button",
                "class": "button",
                "label": "按钮",
                "name": "连接屏工具栏 · 连接 / 断开",
                "point": list(MASTER_CONNECT),
                "action": "click twice (连接 → 断开 → 连接)",
                "boxes": [BUTTON_BOX],
                "verdict": "pass" if button_pass else "fail",
                "diff": press,
                "cycle": toggled,
                "shots": {"hover": "probe/button-hover.png", "after": "probe/button-off.png",
                          "after2": "probe/button-on.png"},
            })
            print(f"gate-real: button {'pass' if button_pass else 'FAIL'} "
                  f"(press {press['changed_points']}, toggle {toggled['changed_points']} points)")

            report["scale"] = frames.scale
        finally:
            app.stop()
    except SystemExit as exc:
        report["error"] = str(exc)
    except Exception as exc:  # a crash is a failed gate, not a missing report
        report["error"] = f"{type(exc).__name__}: {exc}"
    finally:
        shutil.rmtree(out / ".bmp", ignore_errors=True)

    rows = report["controls"]
    passed = sum(1 for c in rows if c["verdict"] == "pass")
    failed = len(rows) - passed
    ok = "error" not in report and failed == 0 and len(rows) == 4
    report["summary"] = {
        "controls": 4 if not report.get("error") else len(rows),
        "pass": passed,
        "fail": failed,
        "verdict": "pass" if ok else "fail",
    }
    if report.get("error"):
        report["summary"]["error"] = report["error"]
    path = out / "smoke.json"
    path.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    if report.get("error"):
        print(f"gate-real: FAIL — {report['error']}", file=sys.stderr)
    print(f"gate-real: {report['summary']['verdict'].upper()} {passed}/{len(rows)} "
          f"-> {path.relative_to(ROOT)}")
    return 0 if ok else 1


if __name__ == "__main__":
    sys.exit(main())

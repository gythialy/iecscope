#!/usr/bin/env python3
"""Drive the shipped .app with a sample data root and capture its key screens.

The app is started with HOME pointed at a temporary directory (see
tools/realapp/sample/fixture.py), so the sample instances are the only data it
sees and the operator's own ~/Library/Application Support/iecscope is never
touched. Every screen is reached the way an operator reaches it — a Quartz mouse
click at a window-relative point — and each one is photographed with
`screencapture -l <window id>`, so the picture is the real window rather than a
renderer's frame.

    python3 tools/realapp/capture.py              # fixture + launch + every shot
    python3 tools/realapp/capture.py --no-live    # skip the loopback pass
    python3 tools/realapp/capture.py --only overview,objects

Output: build/real-app/*.png and build/real-app/capture.json.

WINDOW-RELATIVE POINTS. The app opens a 1440x900 content window with the title
bar hidden (shell.go windowMode), so the window's bounds origin is the content's
origin. `screencapture -l <window id>` writes that window at **1x**: the PNG is
1440x900, not 2880x1800 — this machine is Retina, so the *screen* is 2x, but the
window capture is not. One PNG pixel is therefore one point, and the coordinates
below are read straight off the PNG in build/real-app/ (no halving) and stated as
points from the window's top-left corner. They are computed against the live
bounds on each run, so a window that the display clamped to a different size
still lands on the same control as long as the width is at least the contract's
1080 minimum.

`kCGWindowBounds` is only used for its origin: the width/height it reports is a
few pixels smaller than the window the capture writes (1414x884 against a
1440x900 PNG on the machine this was measured on), so the size is never used to
scale a click.
"""

from __future__ import annotations

import argparse
import json
import os
import subprocess
import sys
import time
from datetime import datetime, timezone
from pathlib import Path

import Quartz

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "build" / "real-app"
SAMPLE_HOME = OUT / "sample-home"
LIVE_HOME = OUT / "sample-home-loopback"

sys.dont_write_bytecode = True  # no __pycache__ inside the checkout
sys.path.insert(0, str(ROOT / "tools" / "realapp" / "sample"))
import fixture  # noqa: E402  (the sample data root this script launches against)

OWNER = "iecscope"

# --------------------------------------------------------------------------- #
# Where things are, in points from the window's top-left corner.
#
# Measured on the 1x window capture (see the module docstring) and the canvas's
# own layout: 240px sidebar, 40px topbar, 34px toolbar.
# --------------------------------------------------------------------------- #
CARD_NAME = {
    # The Instances screen's card list: the name button of each row opens its
    # workspace (ui/instances.go instanceCard).
    "RTU-2": (301, 113),
    "RTU-3": (301, 190),
    "RTU-1": (301, 267),
    "SITE-A": (301, 344),
}

VIEWS = {
    # The toolbar's segmented switch: 概览 / 报文 / 对象 / 命令 / 文件
    # (ui/panels.go viewTabs, drawn by viewSwitch).
    "overview": (292, 67),
    "telegrams": (344, 67),
    "objects": (410, 67),
    "commands": (476, 67),
    "files": (543, 67),
}

TOPBAR_SETTINGS = (1412, 22)  # the third icon button, ui/view.go topbar

SIDEBAR_ROWS = {
    # The workspace sidebar's instance rows (ui/sidebar.go sidebarRow): a press
    # on the row body opens that instance's workspace.
    "RTU-2": (61, 81),
    "RTU-3": (61, 112),
    "RTU-1": (61, 142),
    "SITE-A": (61, 172),
}

STRIP = {
    # The workspace toolbar's right half, on a *station*: the strip carries the
    # note 从站实例不发起连接, which pushes the four buttons left. On a station
    # 连接 is disabled, so these are only of use to a screenshot.
    "interrogate": (979, 64),  # 总召
    "connect": (1213, 64),     # 连接
}

MASTER_STRIP = {
    # The same strip on a *master*: no note, so the buttons sit at the right
    # edge. Pressed in the loopback pass, where RTU-1 dials RTU-2.
    "interrogate": (1168, 64),  # 总召
    "connect": (1397, 64),      # 连接
}

OBJECTS_ROW = (600, 241)
# One point row of 装置 A's table on the 对象 pane (ui/panels.go objectRow): the
# first DI row, 断路器合位 IOA 1001 + 合. A press selects the point (pointSel)
# and opens the command drawer, which is what the right column then reads: the
# inspector's five readings and the 强制… / 取消强制 pair (4-6). Any row in the
# AI or DI block does; this one is the table's first data row, so it does not
# move when a block header or the drawer strip shifts the rest.

FILE_STRIP = {
    # The 文件 pane's own controls (ui/files.go fileSection, the 6-1/6-2 layout):
    # one transfer form row carrying IOA / 目录 / 文件 and then 列目录 下载 上传.
    # The three verbs sit at the row's right end, above the results table.
    "list": (857, 149),      # 列目录
    "download": (924, 149),  # 下载
    "upload": (986, 149),    # 上传
}

# How long to wait after a click before photographing: long enough for the frame
# that follows the press and, for the connect/interrogate pair, for the answer
# to come back over a loopback link.
SETTLE = 0.6
SETTLE_CONNECT = 2.5
SETTLE_INTERROGATE = 3.0
# A file operation is a round trip and a redraw; the station refuses the call,
# so it is one answer rather than a transfer, but the pane repaints from the
# goroutine that ran it.
SETTLE_FILE = 1.5


class App:
    """One launched .app, its main window and the clicks that drive it."""

    def __init__(self, home: Path, log: Path):
        self.home = home
        self.log = log
        self.proc = None
        self.binary = self._binary()
        self.window = None

    @staticmethod
    def _binary() -> str:
        hits = sorted(
            str(p)
            for p in (ROOT / "build").glob("darwin-*/iecscope.app/Contents/MacOS/iecscope")
        )
        if not hits:
            raise SystemExit(
                "capture: no built app under build/darwin-*/iecscope.app; run `make app` first"
            )
        return hits[0]

    def start(self) -> None:
        home = self.home
        home.mkdir(parents=True, exist_ok=True)
        env = dict(os.environ)
        env["HOME"] = str(home)
        self.proc = subprocess.Popen(
            [self.binary], cwd=str(ROOT), env=env,
            stdout=subprocess.DEVNULL, stderr=open(self.log, "w"),
        )

    def wait_window(self, timeout: float = 25.0, accept=None) -> dict:
        deadline = time.time() + timeout
        while time.time() < deadline:
            for w in Quartz.CGWindowListCopyWindowInfo(
                Quartz.kCGWindowListOptionOnScreenOnly, Quartz.kCGNullWindowID
            ):
                if w.get("kCGWindowOwnerName") != OWNER:
                    continue
                if accept is not None and not accept(w):
                    continue
                return w
            if self.proc.poll() is not None:
                raise SystemExit(
                    f"capture: app exited before a window appeared (exit {self.proc.returncode}); "
                    f"see {self.log}"
                )
            time.sleep(0.25)
        raise SystemExit(f"capture: no {OWNER} window appeared within {timeout:.0f}s")

    def activate(self) -> None:
        """Bring the app to the front, so a click is not eaten by activation.

        The window is built with ConsumeActivationClick (shell.go), which means a
        first press on an inactive window only makes it key. Activating through
        AppKit is the way to avoid spending a click on that.
        """
        try:
            import AppKit

            app = AppKit.NSRunningApplication.runningApplicationWithProcessIdentifier_(
                self.proc.pid
            )
            if app is not None:
                app.activateWithOptions_(AppKit.NSApplicationActivateIgnoringOtherApps)
                time.sleep(0.4)
                return
        except Exception as exc:  # pragma: no cover - only on a machine without pyobjc-cocoa
            print(f"capture: activate through AppKit failed ({exc}); clicking instead",
                  file=sys.stderr)
        self.click(700, 12)

    # -- input ------------------------------------------------------------- #

    def click(self, x: float, y: float) -> tuple[float, float]:
        """Click a window-relative point. Returns the absolute point clicked."""
        b = self.window["kCGWindowBounds"]
        abs_x, abs_y = b["X"] + x, b["Y"] + y
        pt = Quartz.CGPointMake(abs_x, abs_y)
        for kind, delay in (
            (Quartz.kCGEventMouseMoved, 0.15),
            (Quartz.kCGEventLeftMouseDown, 0.08),
            (Quartz.kCGEventLeftMouseUp, 0.0),
        ):
            ev = Quartz.CGEventCreateMouseEvent(None, kind, pt, Quartz.kCGMouseButtonLeft)
            Quartz.CGEventPost(Quartz.kCGHIDEventTap, ev)
            if delay:
                time.sleep(delay)
        return abs_x, abs_y

    def key(self, code: int, flags: int = 0) -> None:
        for down in (True, False):
            ev = Quartz.CGEventCreateKeyboardEvent(None, code, down)
            if flags:
                Quartz.CGEventSetFlags(ev, flags)
            Quartz.CGEventPost(Quartz.kCGHIDEventTap, ev)
            time.sleep(0.05)

    def wait(self, seconds: float) -> None:
        time.sleep(seconds)

    # -- output ------------------------------------------------------------ #

    def shoot(self, path: Path, window: dict | None = None) -> dict:
        """Photograph a window (the main one by default) into path."""
        w = window or self.window
        path.parent.mkdir(parents=True, exist_ok=True)
        if path.exists():
            path.unlink()
        run = subprocess.run(
            ["screencapture", "-x", "-o", "-l", str(w["kCGWindowNumber"]), str(path)],
            capture_output=True, text=True,
        )
        if run.returncode != 0 or not path.exists() or path.stat().st_size < 5000:
            b = w["kCGWindowBounds"]
            region = f"{int(b['X'])},{int(b['Y'])},{int(b['Width'])},{int(b['Height'])}"
            run = subprocess.run(
                ["screencapture", "-x", "-R", region, str(path)], capture_output=True, text=True
            )
        if not path.exists() or path.stat().st_size < 5000:
            raise SystemExit(f"capture: screencapture failed for {path}: {run.stderr.strip()}")
        head = path.read_bytes()[:8]
        if head != b"\x89PNG\r\n\x1a\n":
            raise SystemExit(f"capture: {path} is not a PNG")
        png = path.read_bytes()
        width = int.from_bytes(png[16:20], "big")
        height = int.from_bytes(png[20:24], "big")
        return {"file": str(path.relative_to(ROOT)), "px": [width, height],
                "bytes": path.stat().st_size}

    def stop(self) -> None:
        if not self.proc:
            return
        self.proc.terminate()
        try:
            self.proc.wait(timeout=5)
        except subprocess.TimeoutExpired:
            self.proc.kill()


# --------------------------------------------------------------------------- #
# the capture script
# --------------------------------------------------------------------------- #
def build_samples(live: bool, keep: bool) -> None:
    fixture.build(SAMPLE_HOME, clean=not keep)
    if not live:
        return
    # The loopback pass: RTU-1 dials the station this same window runs, so the
    # ledger has frames to draw. Only its host changes — the row keeps its name,
    # its role and its port, so every other screen stays the canvas's sample.
    fixture.build(LIVE_HOME, clean=not keep)
    root = fixture.app_root(LIVE_HOME)
    doc = json.loads((root / "instances.json").read_text(encoding="utf-8"))
    for row in doc["rows"]:
        if row["spec"]["name"] == "RTU-1":
            row["spec"]["host"] = "127.0.0.1"
    (root / "instances.json").write_text(
        json.dumps(doc, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
    )


def screen_of(name: str) -> dict:
    """What each shot is, and which canvas board it answers."""
    table = {
        "instances": {
            "screen": "Instances", "surface": "instances",
            "board": "Instances-A.dc.html",
            "note": "四条样例实例；右侧 选中 RTU-2 详情卡",
        },
        "overview": {
            "screen": "概览", "surface": "workspace", "pane": "overview",
            "board": "Overview-A.dc.html",
            "note": "RTU-2 104 从站，已 listening",
        },
        "telegrams": {
            "screen": "报文", "surface": "workspace", "pane": "ledger",
            "board": "Telegrams-A.dc.html (also Workspace-A.dc.html)",
            "note": "空账本：此时没有链路，没有帧",
        },
        "objects": {
            "screen": "对象", "surface": "workspace", "pane": "objects",
            "board": "Objects-A.dc.html",
            "state": "objectsa/no-selection",
            "note": "装置 A 的 4 块 15 点；未选中行，右栏只有导出卡（保存为点表 / 导出 CSV）",
        },
        "objects-selected": {
            "screen": "对象（选中一行）", "surface": "workspace", "pane": "objects",
            "board": "Objects-A.dc.html",
            "state": "objectsa/selected",
            "note": "按下 DI 行 1001 之后：右栏检查器 值 / 来源 / 品质 / COT / 更新 + 强制… / 取消强制"
                    "（4-6；stateMatrix 只登记了 no-selection 那一支）",
        },
        "commands": {
            "screen": "命令", "surface": "workspace", "pane": "commands",
            "board": "SendStates.dc.html / Workspace-A.dc.html",
            "note": "从站视角的命令面板",
        },
        "files": {
            "screen": "文件", "surface": "workspace", "pane": "files",
            "board": "Files-A.dc.html",
            "note": "文件传输视图，未连接时是空态（一个主站都没有，列目录不可用）",
        },
        "files-failed": {
            "screen": "文件（一条失败传输）", "surface": "workspace", "pane": "files",
            "board": "Files-A.dc.html",
            "state": "filesa/transfer-failed",
            "note": "回环轮：主站对无文件服务的从站按 列目录 / 下载，从站回否定确认 → 结果表 2 行、"
                    "当前失败 卡有内容、重试该段 可点（6-6）",
        },
        "settings": {
            "screen": "设置", "surface": "settings",
            "board": "Settings-A.dc.html",
            "note": "独立窗口；失败则跳过",
        },
        "telegrams-live": {
            "screen": "报文（活链路）", "surface": "workspace", "pane": "ledger",
            "board": "Telegrams-A.dc.html / Workspace-A.dc.html",
            "note": "RTU-1 拨 127.0.0.1:2404 → RTU-2 从站；总召之后账本有帧",
        },
        "overview-live": {
            "screen": "概览（活链路）", "surface": "workspace", "pane": "overview",
            "board": "Overview-A.dc.html",
            "note": "RTU-1 已连接 127.0.0.1:2404；该轮夹具把 RTU-1 的 host 设为回环",
        },
        "overview-live-station": {
            "screen": "概览（从站，有主站接入）", "surface": "workspace", "pane": "overview",
            "board": "Overview-A.dc.html",
            "note": "RTU-2 从站的 主站连接 计数：画板写 2 / 16",
        },
    }
    return table.get(name, {})


class Run:
    """Collects the shots and the metadata that goes into capture.json."""

    def __init__(self, out: Path):
        self.out = out
        self.shots: list[dict] = []
        self.windows: list[dict] = []

    def add(self, app: App, name: str, window: dict | None = None, extra: dict | None = None):
        meta = screen_of(name)
        info = app.shoot(self.out / f"{name}.png", window=window)
        entry = {
            "name": name,
            "shot": name,
            **meta,
            "png": info["file"],
            "pixel_size": info["px"],
            "bytes": info["bytes"],
        }
        if extra:
            entry.update(extra)
        self.shots.append(entry)
        print(f"capture: {name} -> {info['file']} ({info['px'][0]}x{info['px'][1]})")
        return entry

    def note(self, kind: str, **fields) -> dict:
        entry = {"kind": kind, **fields}
        self.windows.append(entry)
        return entry


# --------------------------------------------------------------------------- #
# the two passes
# --------------------------------------------------------------------------- #
def drive_main(app: App, run: Run, want) -> None:
    """The canvas-aligned pass: Instances, RTU-2's workspace, its five views."""
    app.activate()
    app.wait(1.0)

    if want("instances"):
        run.add(app, "instances")

    # Enter RTU-2's workspace: the card's name button on the Instances screen.
    # The sidebar's RTU-2 row does the same thing from inside a workspace; the
    # Instances screen draws the card list instead.
    app.click(*CARD_NAME["RTU-2"])
    app.wait(1.4)  # the workspace draws and the station starts listening

    if want("overview"):
        run.add(app, "overview")

    for name in ("telegrams", "objects", "commands", "files"):
        if name == "objects":
            # 对象 is two frames, not one: see capture_objects.
            capture_objects(app, run, want)
            continue
        if not want(name):
            continue
        app.click(*VIEWS[name])
        app.wait(SETTLE)
        run.add(app, name)

    if want("settings"):
        capture_settings(app, run)


def capture_objects(app: App, run: Run, want) -> None:
    """对象: the resting frame and the selected row's frame (4-6).

    Nothing pressed, the right column is the export card — 保存为点表 and 导出
    CSV over a hint line. A press on a point row selects that point, and the same
    column becomes the inspector: 值 / 来源 / 品质 / COT / 更新 and the 强制… /
    取消强制 pair. Both branches are in ui/panels.go objectInspector; the canvas
    (Objects-A) draws the selected one, so a single frame could not show both.

    The row press also opens the command drawer, which is what the real row does
    — one press is both the drawer's subject and the selected point (the row's
    OnClick sets pointSel and calls openDrawer). The drawer strip above the table
    is therefore in the frame, and that is the app, not the fixture.
    """
    if not (want("objects") or want("objects-selected")):
        return
    app.click(*VIEWS["objects"])
    app.wait(SETTLE)
    if want("objects"):
        run.add(app, "objects")
    if want("objects-selected"):
        app.click(*OBJECTS_ROW)
        app.wait(SETTLE)
        run.add(app, "objects-selected")


def capture_settings(app: App, run: Run) -> None:
    """设置: the topbar's third icon opens a separate 760x700 window.

    It is a child window of its own (shell.go settingsWindowOptions: a real
    framed window, not a sheet), so it has its own window id and its own
    screenshot. A machine where it does not come up records the skip instead of
    failing the whole run: the screen is an extra, not the point of the capture.
    """
    try:
        app.click(*TOPBAR_SETTINGS)
        app.wait(1.0)
        settings = app.wait_window(
            timeout=5.0,
            accept=lambda w: 400 <= w.get("kCGWindowBounds", {}).get("Width", 0) <= 1000,
        )
        app.wait(0.6)
        run.add(app, "settings", window=settings)
        b = settings["kCGWindowBounds"]
        run.note(
            "settings-window",
            result="captured",
            bounds={k: b[k] for k in ("X", "Y", "Width", "Height")},
        )
        app.key(53)  # Esc closes the child window again
        app.wait(0.4)
    except SystemExit as exc:
        run.note("settings-window", result="skipped", reason=str(exc))
        print(f"capture: settings skipped ({exc})", file=sys.stderr)


def drive_live(app: App, run: Run, want) -> None:
    """The loopback pass: a master dials the station the same window runs.

    The first pass photographs a station nobody is talking to, so the ledger is
    empty and the station has no masters. The fixture this pass launches against
    changes one field of RTU-1 — its host, 127.0.0.1 instead of 192.168.5.10 —
    so the same app can be both ends of a link and the telegrams view has real
    frames to draw. Nothing else about the sample moves: the name, the role, the
    port and every other row stay the canvas's.
    """
    app.activate()
    app.wait(1.0)

    # RTU-2 first: entering its workspace starts the outstation (openInstance
    # starts an idle instance), so the port 2404 is listening.
    app.click(*CARD_NAME["RTU-2"])
    app.wait(1.4)
    run.note("live", step="station-started", detail="RTU-2 (104 从站) listening on 2404")

    # RTU-1 through the sidebar: pressing a row opens that workspace, which
    # starts the master — its Start dials 127.0.0.1:2404 and drops the link
    # again (internal/instance openEndpoint: slice 1 only proves the far end).
    app.click(*SIDEBAR_ROWS["RTU-1"])
    app.wait(1.6)

    # 连接 holds the link; 总召 asks the station for its table, and the answer
    # is what fills the ledger.
    app.click(*MASTER_STRIP["connect"])
    app.wait(SETTLE_CONNECT)
    run.note("live", step="connected", detail="RTU-1 → 127.0.0.1:2404", strip="master")
    if want("overview-live"):
        run.add(app, "overview-live")

    app.click(*MASTER_STRIP["interrogate"])
    app.wait(SETTLE_INTERROGATE)

    if want("telegrams-live"):
        app.click(*VIEWS["telegrams"])
        app.wait(SETTLE)
        run.add(app, "telegrams-live")

    # 6-6: a failed transfer. The station this same window runs has no file
    # provider, so its answer to F_SC_NA_1 is a negative confirm
    # (g60870 station/outstation.go: "Files nil answers NO_DATA"→P/N). The
    # master's collectFile ends on that frame and records the refusal, so the
    # pane gets a result line, a 当前失败 card and a pressable 重试该段 — with
    # nothing mocked: the refusal is the station's own reply over the loopback.
    if want("files-failed"):
        app.click(*VIEWS["files"])
        app.wait(SETTLE)
        app.click(*FILE_STRIP["list"])
        app.wait(SETTLE_FILE)
        app.click(*FILE_STRIP["download"])
        app.wait(SETTLE_FILE)
        run.add(app, "files-failed")
        run.note(
            "file-transfer",
            step="refused",
            detail="列目录 + 下载 on a station with no FileProvider; each records a refused result",
            records=2,
        )

    # The station's own overview now says how many masters are connected: the
    # number the canvas shows as 主站连接.
    if want("overview-live-station"):
        app.click(*SIDEBAR_ROWS["RTU-2"])
        app.wait(SETTLE)
        run.add(app, "overview-live-station")


# --------------------------------------------------------------------------- #
# main
# --------------------------------------------------------------------------- #
SHOT_ORDER = [
    "instances", "overview", "telegrams", "objects", "objects-selected",
    "commands", "files", "settings",
    "overview-live", "telegrams-live", "files-failed", "overview-live-station",
]


def write_report(run: Run, main_app: App, home: Path) -> Path:
    b = main_app.window["kCGWindowBounds"]
    report = {
        "generated_at": datetime.now(timezone.utc).isoformat(timespec="seconds"),
        "app": main_app.binary,
        "home": str(home),
        "window": {
            "owner": OWNER,
            "title": main_app.window.get("kCGWindowName"),
            "bounds": {"x": b["X"], "y": b["Y"], "width": b["Width"], "height": b["Height"]},
            "content_points": {"width": b["Width"], "height": b["Height"]},
            "note": "标题栏隐藏（shell.go windowMode TitleBarHidden），窗口 bounds 原点即内容原点",
        },
        "coordinate_space": "points from the window's top-left corner (title bar hidden)",
        "scale": "1x: one PNG pixel is one point (the window capture is 1440x900, not 2880x1800)",
        "shots": run.shots,
        "notes": run.windows,
    }
    # Beside the PNGs, so --out keeps a run self-contained instead of writing
    # into the checkout's build/real-app/ while the images went elsewhere.
    path = run.out / "capture.json"
    path.write_text(json.dumps(report, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return path


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument("--only", default="", help="comma-separated shot names to take")
    ap.add_argument("--keep-fixture", action="store_true", help="reuse the sample root as it is")
    ap.add_argument("--no-live", action="store_true", help="skip the loopback pass")
    ap.add_argument("--no-settings", action="store_true", help="skip the settings window")
    ap.add_argument("--out", default=str(OUT), help="where the PNGs and capture.json go")
    args = ap.parse_args()

    out = Path(args.out).expanduser().resolve()
    out.mkdir(parents=True, exist_ok=True)
    only = {s.strip() for s in args.only.split(",") if s.strip()}
    if args.no_settings:
        only.add("__no_settings__")

    def want(name: str) -> bool:
        if name == "settings" and "__no_settings__" in only:
            return False
        return not only or name in only

    build_samples(live=not args.no_live, keep=args.keep_fixture)

    run = Run(out)
    main_app = App(SAMPLE_HOME, out / "app.log")
    main_app.start()
    try:
        main_app.window = main_app.wait_window()
        drive_main(main_app, run, want)
    finally:
        main_app.stop()

    live = {"wanted": (not args.no_live) and any(
        want(n)
        for n in ("overview-live", "telegrams-live", "files-failed", "overview-live-station")
    )}
    if live["wanted"]:
        live_app = App(LIVE_HOME, out / "app-live.log")
        live_app.start()
        try:
            live_app.window = live_app.wait_window()
            drive_live(live_app, run, want)
            live["result"] = "ran"
        finally:
            live_app.stop()
    else:
        live["result"] = "skipped"
    run.note("live-pass", **live)

    run.shots.sort(key=lambda s: SHOT_ORDER.index(s["name"]) if s["name"] in SHOT_ORDER else 99)
    path = write_report(run, main_app, SAMPLE_HOME)
    print(f"capture: {len(run.shots)} shots -> {path}")
    return 0


if __name__ == "__main__":
    sys.exit(main())

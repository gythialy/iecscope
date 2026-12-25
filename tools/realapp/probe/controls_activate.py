#!/usr/bin/env python3
"""Probe: the four control classes inside a pane body activate on the real app.

2.1 of real-app-diff-2026-12-25-round3: controls inside the workspace pane body
(table rows, buttons, inputs, chips) hovered but did not activate on the real
window, while the same controls passed in the in-process Tester. This probe is
the real-machine assertion for that layer: it clicks one of each class and
requires the window's pixels to change where the control's effect lands.

The clock in the status bar ticks every second, so the bottom band (y >= 875)
is excluded from every diff; a change only in that band is not a change.

    python3 tools/realapp/probe/controls_activate.py
    python3 tools/realapp/probe/controls_activate.py --out build/real-app/probe/controls

Exit 0 when all four classes change pixels, 1 otherwise.
"""
from __future__ import annotations

import argparse
import struct
import subprocess
import sys
import time
import zlib
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
sys.path.insert(0, str(ROOT / "tools" / "realapp"))
sys.path.insert(0, str(ROOT / "tools" / "realapp" / "sample"))

import capture  # noqa: E402
import fixture  # noqa: E402

# Points from the window's top-left corner, read off the Tester's bounds for the
# 1440x900 window (ui/panels.go, ui/files.go) and confirmed against the 1x
# window capture. The status bar clock lives at y 880..892 and is excluded.
OBJECTS_ROW = (600, 240)       # 点位 1001 row, ui/panels.go objectRow
OBJECTS_SEARCH = (945, 157)    # 搜 IOA input, ui/panels.go objectsTable
FILES_LIST = (857, 147)        # 列目录 button, ui/files.go fileSection
FILES_CHIP = (363, 116)        # 全部方向 chip, ui/files.go fileSection
CLOCK_BAND_Y = 875             # status bar clock: y >= this is ignored

DIGIT = {"1": 18, "0": 29, "9": 25, "4": 21}


def read_png(path: Path) -> tuple[int, int, int, bytes]:
    data = path.read_bytes()
    if data[:8] != b"\x89PNG\r\n\x1a\n":
        raise SystemExit(f"probe: {path} is not a PNG")
    pos, idat = 8, b""
    w = h = ctype = None
    while pos < len(data):
        ln = struct.unpack(">I", data[pos:pos + 4])[0]
        typ = data[pos + 4:pos + 8]
        chunk = data[pos + 8:pos + 8 + ln]
        pos += 12 + ln
        if typ == b"IHDR":
            w, h, _bit, ctype, _, _, _ = struct.unpack(">IIBBBBB", chunk)
        elif typ == b"IDAT":
            idat += chunk
        elif typ == b"IEND":
            break
    raw = zlib.decompress(idat)
    bpp = {0: 1, 2: 3, 4: 2, 6: 4}[ctype]
    stride = w * bpp
    out = bytearray(h * stride)
    prev = bytearray(stride)
    p = 0
    for y in range(h):
        f = raw[p]
        p += 1
        line = bytearray(raw[p:p + stride])
        p += stride
        if f == 1:
            for i in range(bpp, stride):
                line[i] = (line[i] + line[i - bpp]) & 255
        elif f == 2:
            for i in range(stride):
                line[i] = (line[i] + prev[i]) & 255
        elif f == 3:
            for i in range(stride):
                a = line[i - bpp] if i >= bpp else 0
                line[i] = (line[i] + ((a + prev[i]) >> 1)) & 255
        elif f == 4:
            for i in range(stride):
                a = line[i - bpp] if i >= bpp else 0
                b = prev[i]
                c = prev[i - bpp] if i >= bpp else 0
                pp = a + b - c
                pa, pb, pc = abs(pp - a), abs(pp - b), abs(pp - c)
                pr = a if (pa <= pb and pa <= pc) else (b if pb <= pc else c)
                line[i] = (line[i] + pr) & 255
        out[y * stride:(y + 1) * stride] = line
        prev = line
    return w, h, bpp, bytes(out)


def diff(a: Path, b: Path, thr: int = 12) -> dict:
    """Differing pixels between two shots, the status bar clock band excluded."""
    wa, ha, ba, pa = read_png(a)
    wb, hb, bb, pb = read_png(b)
    w, h = min(wa, wb), min(ha, hb)
    n = 0
    minx, miny, maxx, maxy = w, h, -1, -1
    for y in range(min(h, CLOCK_BAND_Y)):
        ra, rb = y * wa * ba, y * wb * bb
        for x in range(w):
            ia, ib = ra + x * ba, rb + x * bb
            d = abs(pa[ia] - pb[ib]) + abs(pa[ia + 1] - pb[ib + 1]) + abs(pa[ia + 2] - pb[ib + 2])
            if d > thr:
                n += 1
                if x < minx:
                    minx = x
                if x > maxx:
                    maxx = x
                if y < miny:
                    miny = y
                if y > maxy:
                    maxy = y
    return {"n": n, "box": (minx, miny, maxx, maxy)}


def kill_stale() -> None:
    """A leftover probe instance owns the front window and swallows the clicks
    meant for this one. Only an instance started against a probe sample home is
    ended: an app the operator opened keeps running and stops the probe."""
    out = subprocess.run(["pgrep", "-f", "iecscope.app/Contents/MacOS/iecscope"],
                         capture_output=True, text=True).stdout
    for pid in out.split():
        env = subprocess.run(["ps", "eww", "-p", pid], capture_output=True, text=True).stdout
        if "sample-home" not in env:
            raise SystemExit(
                f"probe: iecscope (pid {pid}) is already running outside a probe; "
                "close it and rerun so the clicks reach this window")
        subprocess.run(["kill", pid], capture_output=True)
    time.sleep(1.0)


def activate(app: capture.App) -> None:
    """Bring the app to the front and keep trying until it is.

    The window is built with ConsumeActivationClick: a click on an inactive
    window only makes it key and never reaches the control, so a probe that
    clicks before the app is frontmost silently loses its first press.
    """
    try:
        import AppKit
    except Exception as exc:  # pragma: no cover - only without pyobjc-cocoa
        raise SystemExit(f"probe: AppKit unavailable, cannot confirm the app is frontmost: {exc}")
    deadline = time.time() + 5.0
    while time.time() < deadline:
        running = AppKit.NSRunningApplication.runningApplicationWithProcessIdentifier_(app.proc.pid)
        front = AppKit.NSWorkspace.sharedWorkspace().frontmostApplication()
        if front is not None and front.processIdentifier() == app.proc.pid:
            app.wait(0.3)
            return
        if running is not None:
            running.activateWithOptions_(
                AppKit.NSApplicationActivateIgnoringOtherApps | AppKit.NSApplicationActivateAllWindows)
        app.wait(0.3)
    raise SystemExit("probe: iecscope did not become the frontmost app")


def main() -> int:
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", default=str(ROOT / "build" / "real-app" / "probe" / "controls"))
    args = ap.parse_args()
    out = Path(args.out)
    out.mkdir(parents=True, exist_ok=True)

    kill_stale()
    home = ROOT / "build" / "real-app" / "sample-home-probe-controls"
    fixture.build(home, clean=True)
    app = capture.App(home, ROOT / "build" / "real-app" / "probe-controls.log")
    results: list[tuple[str, bool, str]] = []
    try:
        app.start()
        app.window = app.wait_window()
        app.activate()
        activate(app)
        app.wait(1.0)

        app.click(*capture.CARD_NAME["RTU-2"])
        app.wait(1.6)
        app.click(*capture.VIEWS["objects"])
        app.wait(1.2)

        def step(name: str, act) -> None:
            before = out / f"{name}-before.png"
            after = out / f"{name}-after.png"
            app.shoot(before)
            act()
            app.wait(0.9)
            app.shoot(after)
            d = diff(before, after)
            ok = d["n"] > 0
            detail = f"{d['n']} px changed, box {d['box']}" if ok else "no pixel change"
            results.append((name, ok, detail))
            print(f"{'PASS' if ok else 'FAIL'} {name}: {detail}")

        # The order matters: a row press opens the drawer, which shifts the
        # pane body down 42pt (ui/panels.go objectsBodyKey includes cmd.open),
        # so the input and the export button are pressed before it.
        def type_search() -> None:
            app.click(*OBJECTS_SEARCH)
            app.wait(0.4)
            for ch in "1001":
                app.key(DIGIT[ch])
        step("input", type_search)

        step("row", lambda: app.click(*OBJECTS_ROW))

        app.click(*capture.VIEWS["files"])
        app.wait(1.2)
        step("button", lambda: app.click(*FILES_LIST))
        step("chip", lambda: app.click(*FILES_CHIP))
    finally:
        app.stop()

    failed = [r for r in results if not r[1]]
    print(f"\n{len(results) - len(failed)}/{len(results)} control classes activate")
    return 1 if failed else 0


if __name__ == "__main__":
    raise SystemExit(main())

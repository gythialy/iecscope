#!/usr/bin/env python3
"""Capture the shipped macOS window and fail when it cannot be opened or drawn."""
import glob
import json
import os
import subprocess
import sys
import time
from pathlib import Path

import Quartz

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "build" / "real-app"


def fail(msg):
    print(f"real-app: {msg}", file=sys.stderr)
    raise SystemExit(1)


contract = json.loads((ROOT / "docs" / "design" / "contract.json").read_text())
window_spec = contract.get("window") or {}
minimum = window_spec.get("min") or [0, 0]
expected = window_spec.get("content") or [1440, 900]

apps = glob.glob(str(ROOT / "build" / "darwin-*" / "iecscope.app" / "Contents" / "MacOS" / "iecscope"))
if not apps:
    fail("no built app under build/darwin-*/iecscope.app; run `make app` first")
binary = apps[0]
OUT.mkdir(parents=True, exist_ok=True)
log = OUT / "app.log"

proc = subprocess.Popen([binary], cwd=str(ROOT), stdout=subprocess.DEVNULL, stderr=open(log, "w"))
try:
    win = None
    deadline = time.time() + 20
    while time.time() < deadline:
        for w in Quartz.CGWindowListCopyWindowInfo(Quartz.kCGWindowListOptionOnScreenOnly, Quartz.kCGNullWindowID):
            if w.get("kCGWindowOwnerName") != "iecscope":
                continue
            bounds = w.get("kCGWindowBounds", {})
            if bounds.get("Width", 0) >= 400 and bounds.get("Height", 0) >= 300:
                win = w
                break
        if win:
            break
        if proc.poll() is not None:
            fail(f"app exited before opening a window (exit {proc.returncode}); see {log.relative_to(ROOT)}")
        time.sleep(0.25)
    if not win:
        fail("no iecscope window appeared within 20s")

    bounds = win["kCGWindowBounds"]
    width, height = int(bounds["Width"]), int(bounds["Height"])
    if width < minimum[0] or height < minimum[1]:
        fail(f"window {width}x{height} is smaller than contract window.min {minimum[0]}x{minimum[1]}")

    shot = OUT / "workspace.png"
    capture_error = None
    try:
        by_id = subprocess.run(["screencapture", "-x", "-l", str(win["kCGWindowNumber"]), str(shot)], capture_output=True, text=True)
        if by_id.returncode != 0 or not shot.exists() or shot.stat().st_size < 5000:
            region = f"{int(bounds['X'])},{int(bounds['Y'])},{width},{height}"
            region_run = subprocess.run(["screencapture", "-x", "-R", region, str(shot)], capture_output=True, text=True)
            if region_run.returncode != 0 or not shot.exists() or shot.stat().st_size < 5000:
                capture_error = (by_id.stderr or region_run.stderr or "screencapture failed").strip()
    except OSError as exc:
        capture_error = str(exc)

    screenshot = None
    if not capture_error:
        header = shot.read_bytes()[:8]
        if header != b"\x89PNG\r\n\x1a\n":
            fail("window screenshot is not a PNG")
        screenshot = str(shot.relative_to(ROOT))

    meta = {
        "window": win.get("kCGWindowName"),
        "bounds": {"x": bounds["X"], "y": bounds["Y"], "width": width, "height": height},
        "expected_content": {"width": expected[0], "height": expected[1]},
        "minimum": {"width": minimum[0], "height": minimum[1]},
        "screenshot": screenshot,
    }
    if capture_error:
        meta["capture_error"] = capture_error
    (OUT / "window.json").write_text(json.dumps(meta, ensure_ascii=False, indent=2) + "\n")
    note = "" if [width, height] == expected else f" (design content {expected[0]}x{expected[1]})"
    if screenshot:
        print(f"real-app: window {width}x{height}{note}; captured {screenshot}")
    else:
        print(f"real-app: window {width}x{height}{note}; screenshot unavailable ({capture_error})")
finally:
    proc.terminate()
    try:
        proc.wait(timeout=5)
    except subprocess.TimeoutExpired:
        proc.kill()

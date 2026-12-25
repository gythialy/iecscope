#!/usr/bin/env python3
"""Pixel difference between two window captures, inside a point-relative box.

screencapture writes a PNG; sips converts it to an uncompressed 32-bit BMP, so
the compare is a row-slice walk in plain Python with no imaging module to
install. Boxes are points from the window's top-left corner (the same space the
clicks are placed in); a capture at 2x is scaled before the box is applied.
"""

from __future__ import annotations

import struct
import subprocess
from pathlib import Path

# The content width shell.go opens the window at; window captures are either
# this many pixels (1x) or twice it (2x).
BASE_WIDTH = 1440

# A channel delta this large counts as a changed pixel; smaller ones are the
# anti-aliased edge of an otherwise identical glyph.
CHANNEL_THRESHOLD = 16


class BitmapError(SyntaxError):
    pass


class Bitmap:
    """The raw rows of an uncompressed BMP written by sips."""

    def __init__(self, path: Path):
        data = path.read_bytes()
        if data[:2] != b"BM":
            raise BitmapError(f"{path}: not a BMP")
        offset = struct.unpack_from("<I", data, 10)[0]
        width, raw_height = struct.unpack_from("<ii", data, 18)
        bits = struct.unpack_from("<H", data, 28)[0]
        if bits not in (24, 32):
            raise BitmapError(f"{path}: {bits}-bit BMP is not supported")
        self.data = data
        self.offset = offset
        self.width = width
        self.height = abs(raw_height)
        self.top_down = raw_height < 0
        self.bpp = bits // 8
        self.stride = (width * bits + 31) // 32 * 4

    def row(self, y: int) -> bytes:
        idx = y if self.top_down else self.height - 1 - y
        start = self.offset + idx * self.stride
        return self.data[start : start + self.width * self.bpp]


def to_bmp(png: Path, work: Path) -> Bitmap:
    """Convert one screenshot to a BMP in work and load it."""
    work.mkdir(parents=True, exist_ok=True)
    bmp = work / (png.stem + ".bmp")
    run = subprocess.run(
        ["sips", "-s", "format", "bmp", str(png), "--out", str(bmp)],
        capture_output=True, text=True,
    )
    if run.returncode != 0 or not bmp.exists():
        raise BitmapError(f"sips failed for {png}: {run.stderr.strip()}")
    return Bitmap(bmp)


def scale_of(img: Bitmap) -> int:
    """1x or 2x: the capture is the content width times the backing scale."""
    return max(1, round(img.width / BASE_WIDTH))


def diff_boxes(
    a: Bitmap, b: Bitmap, boxes: list[list[float]], scale: int,
    threshold: int = CHANNEL_THRESHOLD,
) -> dict:
    """Changed pixels across boxes, reported in points.

    Two captures of different sizes cannot be compared: the window moved size
    between the two frames, so the diff is reported as not comparable rather
    than as a change.
    """
    if (a.width, a.height) != (b.width, b.height):
        return {
            "comparable": False,
            "changed_px": 0,
            "changed_points": 0.0,
            "boxes": [],
        }
    total_px = 0
    per_box = []
    minx = miny = None
    maxx = maxy = -1
    bpp = a.bpp
    for box in boxes:
        x0, y0, x1, y1 = box
        px0 = max(0, min(a.width, int(round(x0 * scale))))
        px1 = max(0, min(a.width, int(round(x1 * scale))))
        py0 = max(0, min(a.height, int(round(y0 * scale))))
        py1 = max(0, min(a.height, int(round(y1 * scale))))
        count = 0
        for py in range(py0, py1):
            ra = a.row(py)[px0 * bpp : px1 * bpp]
            rb = b.row(py)[px0 * bpp : px1 * bpp]
            if ra == rb:
                continue
            for i in range(0, len(ra), bpp):
                if (abs(ra[i] - rb[i]) > threshold
                        or abs(ra[i + 1] - rb[i + 1]) > threshold
                        or abs(ra[i + 2] - rb[i + 2]) > threshold):
                    count += 1
                    if count == 1:
                        pass
                    px = (px0 * bpp + i) // bpp
                    minx = px if minx is None else min(minx, px)
                    maxx = max(maxx, px)
                    miny = py if miny is None else min(miny, py)
                    maxy = max(maxy, py)
        total_px += count
        per_box.append({"box": box, "changed_px": count,
                        "changed_points": round(count / (scale * scale), 1)})
    bbox = None
    if minx is not None:
        bbox = [minx / scale, miny / scale, maxx / scale, maxy / scale]
    return {
        "comparable": True,
        "changed_px": total_px,
        "changed_points": round(total_px / (scale * scale), 1),
        "boxes": per_box,
        "bbox_points": bbox,
    }

#!/usr/bin/env python3
"""Write a sample data root for the real app, so a screen capture needs nobody's
real instances.

The app's root on macOS is $HOME/Library/Application Support/iecscope
(internal/config/settings.go: AppDir -> os.UserConfigDir + "iecscope"). Pointing
HOME at a temporary directory therefore gives a launch of the shipped .app a tree
of its own: settings.json, instances.json, datasets.json and one inst-N
directory per row, none of it touching the operator's real data.

The rows are the canvas's own sidebar sample (artifacts/iecscope-mvp-桌面界面/
project/Workspace-A.dc.html and Instances-A.dc.html):

    RTU-2   104 从站 · 2404       (station, carries 装置 A)
    RTU-3   104 从站 · 2405       (station, no point table)
    RTU-1   104 主站 · 192.168.5.10
    SITE-A  101 主站 · /dev/ttyUSB0

and RTU-2's point table is demoDataset() from tools/screenshots/main.go, the same
four blocks the boards draw, so a captured frame can be compared with a board
about layout rather than about fixtures.

What this sample does and does not reach:

  4-6  The point table is the reason the sample carries a table at all: the 对象
       pane lists those rows, and capture.py presses one of them (a DI row) so
       the right column draws the inspector instead of the export card. No extra
       data is needed — the selection is app state, not a file.
  6-6  A failed transfer cannot be written here. The file-transfer history is
       in memory only (internal/filetransfer.Client.Results): the app keeps no
       result file, so no fixture can seed one. capture.py reaches the state the
       only way an operator does — it presses 列目录 on a station that has no
       FileProvider, which answers the call negatively.
  6-8  Likewise: N successful records would need a station that serves files
       (ui/files.go drives g60870's master, and the outstation this window runs
       is built with no FileProvider — internal/session/builder.go). That is a
       code change, not a fixture, so the sample shows refusals only.

Usage:
    python3 tools/realapp/sample/fixture.py                 # default sample home
    python3 tools/realapp/sample/fixture.py --home /tmp/x   # another temp home
    python3 tools/realapp/sample/fixture.py --print-only    # report what it would write
"""

from __future__ import annotations

import argparse
import json
import shutil
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[3]
DEFAULT_HOME = ROOT / "build" / "real-app" / "sample-home"

# app_root is where an application data root sits inside a macOS home.
APP_ROOT_PARTS = ("Library", "Application Support", "iecscope")

SETTINGS_VERSION = 2
INSTANCES_VERSION = 1
LIBRARY_VERSION = 1
CEILING = 10


def app_root(home: Path) -> Path:
    return home.joinpath(*APP_ROOT_PARTS)


# --------------------------------------------------------------------------- #
# the point table: demoDataset() of tools/screenshots/main.go
# --------------------------------------------------------------------------- #
def demo_blocks() -> list[dict]:
    """The four blocks of 装置 A, shaped as instance.Block (internal/instance).

    instance.Import copies dataset.Blocks into Spec.Blocks; a block's type is
    stored by its dataset name ("M_ME_NA_1"), so the file holds the same words.
    """

    def block(typ: str, frm: int, points: list[dict]) -> dict:
        return {
            "type": typ,
            "from": frm,
            "to": frm + len(points) - 1,
            "points": [
                {"ioa": ioa, "name": name, "value": value} for ioa, name, value in points
            ],
        }

    return [
        block(
            "M_ME_NA_1",
            2001,
            [
                (2001, "母线与电压", "10.5"),
                (2002, "母线电流", "12.48"),
                (2003, "有功功率", "0"),
                (2004, "无功功率", "-1"),
                (2005, "功率因数", "0.98"),
            ],
        ),
        block(
            "C_SE_NA_1",
            2501,
            [
                (2501, "目标值", "0"),
                (2502, "调节输出", "0"),
            ],
        ),
        block(
            "M_SP_NA_1",
            1001,
            [
                (1001, "断路器合位", "合"),
                (1002, "隔离开关", "分"),
                (1003, "接地刀闸", "分"),
                (1004, "保护动作", "分"),
                (1005, "弹簧储能", "合"),
                (1006, "就地位置", "分"),
            ],
        ),
        block(
            "C_SC_NA_1",
            5001,
            [
                (5001, "断路器遥控", "分"),
                (5002, "隔离开关遥控", "分"),
            ],
        ),
    ]


DATASET_NAME = "装置 A"


def dataset_doc() -> dict:
    """The library entry 装置 A, as datasets.json stores one (dataset.Library).

    The library is what the Assets screen and the dataset editor list. An
    instance keeps its own copy — the file below is provenance, not a reference —
    so the same table appears in both places.
    """
    return {
        "name": DATASET_NAME,
        "blocks": {
            "AI": [demo_blocks()[0]],
            "AO": [demo_blocks()[1]],
            "DI": [demo_blocks()[2]],
            "DO": [demo_blocks()[3]],
        },
    }


# --------------------------------------------------------------------------- #
# the instances: the canvas's sidebar sample
# --------------------------------------------------------------------------- #
def rows(root: Path) -> list[dict]:
    blocks = demo_blocks()
    return [
        {
            "id": "inst-1",
            "dataDir": str(root / "inst-1"),
            "spec": {
                "name": "RTU-2",
                "role": "slave",
                "proto": "104",
                "host": "0.0.0.0",
                "port": 2404,
                "ca": 1,
                "dataset": DATASET_NAME,
                "blocks": blocks,
            },
        },
        {
            "id": "inst-2",
            "dataDir": str(root / "inst-2"),
            "spec": {
                "name": "RTU-3",
                "role": "slave",
                "proto": "104",
                "host": "0.0.0.0",
                "port": 2405,
                "ca": 1,
            },
        },
        {
            "id": "inst-3",
            "dataDir": str(root / "inst-3"),
            "spec": {
                "name": "RTU-1",
                "role": "master",
                "proto": "104",
                "host": "192.168.5.10",
                "port": 2404,
                "ca": 1,
            },
        },
        {
            "id": "inst-4",
            "dataDir": str(root / "inst-4"),
            "spec": {
                "name": "SITE-A",
                "role": "master",
                "proto": "101",
                "device": "/dev/ttyUSB0",
                "baud": 19200,
                "dataBits": 8,
                "parity": 0,
                "stop": 1,
                "linkAddr": 1,
                "ca": 1,
            },
        },
    ]


def instances_doc(root: Path) -> dict:
    rs = rows(root)
    return {
        "version": INSTANCES_VERSION,
        "ceiling": CEILING,
        "nextID": len(rs) + 1,
        "rows": rs,
        "lastOpen": rs[0]["id"],
    }


def settings_doc() -> dict:
    """zh + light, so a capture reads the way the canvas is written."""
    return {
        "version": SETTINGS_VERSION,
        "mcp_enabled": False,
        "mcp_addr": "127.0.0.1:7700",
        "mcp_control": False,
        "theme": "light",
        "language": "zh",
    }


def library_doc() -> dict:
    return {"version": LIBRARY_VERSION, "rows": [{"name": DATASET_NAME, "body": dataset_doc()}]}


def write(path: Path, doc: dict) -> None:
    path.write_text(json.dumps(doc, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")


def build(home: Path, clean: bool) -> Path:
    root = app_root(home)
    if clean and root.exists():
        shutil.rmtree(root)
    root.mkdir(parents=True, exist_ok=True)

    doc = instances_doc(root)
    for row in doc["rows"]:
        Path(row["dataDir"]).mkdir(parents=True, exist_ok=True)
    # The parameter-set store and the audit trail live beside them; the app
    # creates both itself, but an existing empty sets/ makes the intent clear.
    (root / "sets").mkdir(exist_ok=True)

    write(root / "settings.json", settings_doc())
    write(root / "instances.json", doc)
    write(root / "datasets.json", library_doc())
    return root


def summarize(root: Path) -> dict:
    doc = json.loads((root / "instances.json").read_text(encoding="utf-8"))
    return {
        "root": str(root),
        "settings": json.loads((root / "settings.json").read_text(encoding="utf-8")),
        "instances": [
            {
                "id": r["id"],
                "name": r["spec"]["name"],
                "role": r["spec"]["role"],
                "proto": r["spec"]["proto"],
                "endpoint": r["spec"].get("device")
                or f"{r['spec'].get('host', '0.0.0.0')}:{r['spec'].get('port', 0)}",
                "points": sum(len(b["points"]) for b in r["spec"].get("blocks", [])),
                "dataset": r["spec"].get("dataset", ""),
            }
            for r in doc["rows"]
        ],
        "lastOpen": doc.get("lastOpen", ""),
        "library": [r["name"] for r in json.loads((root / "datasets.json").read_text())["rows"]],
    }


def main() -> int:
    ap = argparse.ArgumentParser(description=__doc__.splitlines()[0])
    ap.add_argument(
        "--home",
        default=str(DEFAULT_HOME),
        help="the temporary HOME the app is launched with (default: build/real-app/sample-home)",
    )
    ap.add_argument(
        "--keep",
        action="store_true",
        help="do not wipe an existing app root under that home before writing",
    )
    ap.add_argument("--print-only", action="store_true", help="report the documents without writing")
    args = ap.parse_args()

    home = Path(args.home).expanduser().resolve()
    root = app_root(home)

    if args.print_only:
        print(json.dumps({"root": str(root), "settings": settings_doc(),
                          "instances": instances_doc(root)}, ensure_ascii=False, indent=2))
        return 0

    build(home, clean=not args.keep)
    print(json.dumps(summarize(root), ensure_ascii=False, indent=2))
    return 0


if __name__ == "__main__":
    sys.exit(main())

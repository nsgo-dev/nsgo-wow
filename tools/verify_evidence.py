#!/usr/bin/env python3
"""Verify the local gallery, screenshot archive, comparison and installed NSGo files.

Does not execute the HTML or game scripts. Evidence consistency is distinct from
the acceptance of a feature or the version currently running inside the game.
"""
import argparse
import base64
import csv
import hashlib
import io
import json
from collections import Counter
from pathlib import Path
from zipfile import ZipFile

ROOT = Path(__file__).resolve().parents[1]


def require(ok, detail):
    if not ok:
        raise ValueError(detail)


def verify(install=None):
    version = json.loads((ROOT / "suite.json").read_text())["version"]
    release = version.rsplit(".", 1)[0]
    dist = ROOT / "dist"
    doc = (ROOT / "docs" / f"acceptance-{release}.md").read_text()
    comparison = (ROOT / "docs" / f"bigfoot-{release}.md").read_text()
    package = dist / "NSGoWoW.zip"
    digest = hashlib.sha256(package.read_bytes()).hexdigest()
    require(digest in doc, f"Release hash differs from the report: {digest}")
    with ZipFile(package) as full:
        require(full.testzip() is None, "Broken release archive")
        names = full.namelist()
        require(len(set(names)) == len(names), "Duplicate files in release")
        if install:
            for name in names:
                p = Path(name)
                require(len(p.parts) == 2 and p.parts[0].startswith("NSGo") and ".." not in p.parts,
                        f"Invalid add-on path: {name}")
                require((install / p).read_bytes() == full.read(name), f"Installed file differs: {name}")
    html = (dist / f"NSGo-{release}.html").read_text()
    _, marker, content = html.partition("const all=")
    require(marker, "No gallery data")
    cards, _ = json.JSONDecoder().raw_decode(content)
    manifests = {p.parent.name: json.loads(p.read_text()) for p in (ROOT / "addons").glob("*/addon.json")}
    require(len(cards) == len(manifests) and {c["id"] for c in cards} == set(manifests),
            "Gallery and add-on directories differ")
    images = set()
    counts = Counter()
    with ZipFile(dist / f"NSGo-{release}-screens.zip") as archive:
        index = "按插件索引.csv"
        reader = csv.DictReader(io.StringIO(archive.read(index).decode("utf-8-sig")))
        paths = {index}
        for card in cards:
            key = card["id"]
            require("/" + manifests[key]["command"] == card["cmd"], f"Wrong command: {key}")
            require(any(f["version"] == version for f in card["frames"]), f"No current image: {key}")
            title = card["title"] + " `" + card["cmd"] + "`"
            fields = [card[k] for k in ("reference", "criteria", "evidence", "gap")]
            require(all(fields) and "| " + " | ".join([title, *fields]) + " |" in comparison,
                    f"Inconsistent feature comparison: {key}")
            require("| " + " | ".join([title, *fields[2:]]) + " |" in doc, f"Report differs: {key}")
            for frame in card["frames"]:
                row = next(reader, None)
                require(row and row["目录"] == key, f"Incorrect index order: {key}")
                path = row["截图文件"]
                require(path not in paths and path.split("/")[0] == card["no"] + "-" + key,
                        f"Unexpected image path: {path}")
                paths.add(path)
                labels = ["功能参照", "对照动作", "实测范围", "仍需验证", "画面", "截图版本", "命令或入口", "状态"]
                values = fields + [frame["name"], frame["version"], frame["command"], card["status"]]
                require([row[k] for k in labels] == values, f"Index metadata differs: {path}")
                src = frame["src"]
                prefix = "data:image/png;base64,"
                image = archive.read(path)
                require(image.startswith(b"\x89PNG\r\n\x1a\n") and src.startswith(prefix)
                        and base64.b64decode(src[len(prefix):], validate=True) == image, f"Image differs: {path}")
                digest = hashlib.sha256(image).digest()
                require(digest not in images, f"Duplicate screenshot: {path}")
                images.add(digest)
                counts[frame["version"]] += 1
        require(next(reader, None) is None and len(paths) == len(archive.namelist())
                and paths == set(archive.namelist()), "Extra rows or images")
    print(f"{len(cards)} add-ons, {counts[version]} current screenshots, {len(images)} total")
    if install:
        print(f"{len(names)} installed files match the release")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--addons", type=Path, help="Optional installed Interface/AddOns directory")
    options = parser.parse_args()
    verify(options.addons)

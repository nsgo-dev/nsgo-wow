#!/usr/bin/env python3
"""Print the most recent in-game NSGo audit as Markdown, without executing SavedVariables."""
import argparse
import json
from pathlib import Path
import re

ROOT = Path(__file__).resolve().parents[1]


def parse(source):
    audit = re.search(r'\["lastAudit"\]\s*=\s*\{((?:[^{}]|\{[^{}]*\})*)\}', source)
    if not audit:
        raise ValueError("lastAudit missing. Run /nswow audit and reload the UI first.")
    fields = dict(re.findall(r'\["(\w+)"\]\s*=\s*"?([0-9. :\-]+)"?', audit[1]))
    rows = re.findall(r'\["(NSGo\w+\.\w+)"\]\s*=\s*(-?\d+)', audit[1])
    data = {name: int(value) for name, value in rows}
    counts = {
        "rendered": sum(n >= 0 for n in data.values()),
        "empty": sum(n == 0 for n in data.values()),
        "skipped": sum(n == -2 for n in data.values()),
        "errors": sum(n == -1 for n in data.values()),
    }
    if len(rows) != len(data) or len(data) != counts["rendered"] + counts["skipped"] + counts["errors"]:
        raise ValueError("Unknown or duplicate mode result")
    for key, count in counts.items():
        if int(fields.get(key, -1)) != count:
            raise ValueError(f"Totals disagree for {key}")
    return fields, data


def report(source):
    fields, data = parse(source)
    version = json.loads((ROOT / "suite.json").read_text())["version"]
    if fields.get("version") != version:
        raise ValueError(f"Expected version {version}")
    lines = ["| 工具 | 模式与输出行数 |", "| --- | --- |"]
    good = mixed = empty = untested = 0
    expected = set()
    for manifest in sorted((ROOT / "addons").glob("*/addon.json")):
        modes = json.loads(manifest.read_text()).get("modes", [])
        locale = json.loads((manifest.parent / "locales/zhCN.json").read_text())
        results = []
        counts = []
        for mode in modes:
            key = f"{manifest.parent.name}.{mode}"
            expected.add(key)
            if key not in data:
                raise ValueError(f"Missing mode {key}")
            count = data[key]
            if count >= 0:
                counts.append(count)
            results.append(f"{locale[mode]} " + {-1: "失败", -2: "跳过"}.get(count, str(count)))
        if modes:
            if not counts:
                untested += 1
            elif all(counts):
                good += 1
            elif any(counts):
                mixed += 1
            else:
                empty += 1
        lines.append(f"| {locale['listTitle']} | {' · '.join(results) or '独立入口'} |")
    if set(data) != expected:
        raise ValueError("Audit contains modes absent from this checkout")
    summary = (
        f"正式服扫描时间为 {fields['time']}，版本 {version}。"
        f"共 {len(expected)} 个模式，渲染 {fields['rendered']} 个，其中 {fields['empty']} 个没有数据行。"
        f"跳过 {fields['skipped']} 个，失败 {fields['errors']} 个。"
        f"按面板统计，已渲染模式均有行的有 {good} 个，部分有行的有 {mixed} 个，均为空的有 {empty} 个，未渲染的有 {untested} 个。"
        "行数含提示和统计。独立入口未参加面板扫描。扫描只反映当时打开的游戏窗口和角色状态，不能证明操作成功。"
    )
    return summary + "\n\n" + "\n".join(lines)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("saved", type=Path, help="Path to NSGoRuntime.lua under SavedVariables")
    args = parser.parse_args()
    try:
        print(report(args.saved.read_text(encoding="utf-8-sig")))
    except (ValueError, KeyError, OSError) as exc:
        parser.error(str(exc))

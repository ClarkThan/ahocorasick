#!/usr/bin/env python3
"""把 run.py 的结果整理成 Markdown 表格。用法: summarize.py RESULTS.json"""
from __future__ import annotations

import json
import math
import pathlib
import sys

from run import DATASETS, ENGINES

WORKS = [("build", "构建"), ("findall", "取回全部命中"), ("reuse", "取回全部命中，最省分配的接口"),
         ("ismatch", "是否命中（文本有命中）"), ("findall_miss", "取回全部命中（文本无命中）"),
         ("ismatch_miss", "是否命中（文本无命中）")]


def duration(ns: float) -> str:
    for unit, scale in (("ns", 1), ("µs", 1e3), ("ms", 1e6), ("s", 1e9)):
        if ns < scale * 1000 or unit == "s":
            return f"{ns / scale:.3g} {unit}"
    raise AssertionError


def size(n: float) -> str:
    return next(f"{n / scale:.3g} {unit}" for unit, scale in (("GB", 1e9), ("MB", 1e6), ("KB", 1e3), ("B", 1))
                if n >= scale or unit == "B")


def live(n: float) -> str:
    return size(n) if n >= 10e3 else "< 10 KB"  # 两次 GC 之差有几 KB 的噪声，再小就测不准


def table(title: str, cell) -> None:
    print(f"\n#### {title}\n\n| 库 | {' | '.join(DATASETS)} |\n|---|{'---|' * len(DATASETS)}")
    for engine in ENGINES:
        cells = [cell(d, engine) for d in DATASETS]
        if any(cells):
            print(f"| {engine} | {' | '.join(c or '—' for c in cells)} |")


def ratios(data: dict, stat: str, title: str) -> None:
    heads = ["构建", "取回命中", "取回命中（省分配）", "是否命中", "取回命中（无命中）", "是否命中（无命中）"]
    print(f"\n#### {title}\n\n| 库 | {' | '.join(heads)} |\n|---|{'---|' * len(heads)}")
    for engine in ENGINES:
        row = []
        for work, _ in WORKS:
            if f"small/{engine}/{work}" not in data:
                row.append("—")
                continue
            logs = [math.log(data[f"{d}/{engine}/{work}"]["ns"][stat] / data[f"{d}/ClarkThan/{work}"]["ns"][stat])
                    for d in DATASETS]
            row.append(f"{math.exp(sum(logs) / len(logs)):.2f}")
        print(f"| {engine} | {' | '.join(row)} |")


def main() -> None:
    data = json.loads(pathlib.Path(sys.argv[1]).read_text())

    def median(key: str, metric: str) -> float | None:
        return data[key][metric]["median"] if key in data else None

    ratios(data, "median", "相对耗时，按 7 轮中位数")
    ratios(data, "min", "相对耗时，按 7 轮最小值")
    for work, title in WORKS:
        def cell(d: str, e: str, work: str = work) -> str:
            key = f"{d}/{e}/{work}"
            if key not in data:
                return ""
            return f"{duration(median(key, 'ns'))}，{size(median(key, 'bytes'))}，{median(key, 'allocs'):,.0f} 次"
        table(title, cell)
    table("构建后常驻堆内存", lambda d, e: live(median(f"{d}/{e}/footprint", "live")))
    table("构建时进程峰值内存", lambda d, e: size(median(f"{d}/{e}/footprint", "peak")))
    spread = sorted((v["ns"]["max"] - v["ns"]["min"]) / v["ns"]["median"] for v in data.values() if "ns" in v)
    print(f"\n各项耗时的（最大 − 最小）/ 中位数：中位 {spread[len(spread) // 2]:.0%}，九成在 {spread[len(spread) * 9 // 10]:.0%} 以内")


if __name__ == "__main__":
    main()

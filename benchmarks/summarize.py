#!/usr/bin/env python3
"""把 run.py 的结果整理成 Markdown 表格。用法: summarize.py RESULTS.json [en]，加 en 输出英文"""
from __future__ import annotations

import contextlib
import io
import json
import math
import pathlib
import sys

from run import DATASETS, ENGINES

WORKS = [("build", "构建"), ("findall", "找出所有匹配"), ("reuse", "找出所有匹配，最省分配的接口"),
         ("ismatch", "判断有无匹配（文本有匹配）"), ("findall_miss", "找出所有匹配（文本无匹配）"),
         ("ismatch_miss", "判断有无匹配（文本无匹配）")]


# 按顺序替换：先换以 “ |” 结尾的表头，再换标题
ENGLISH = [
    ("找出所有匹配（省分配） |", "Find all, fewest allocations |"), ("找出所有匹配（文本无匹配） |", "Find all, no matches |"),
    ("找出所有匹配 |", "Find all |"), ("判断有无匹配（文本无匹配） |", "Any match?, no matches |"), ("判断有无匹配 |", "Any match? |"),
    ("找出所有匹配，最省分配的接口", "Find all matches, with the method that allocates least"),
    ("找出所有匹配（文本无匹配）", "Find all matches (text without matches)"), ("找出所有匹配", "Find all matches"),
    ("判断有无匹配（文本有匹配）", "Any match? (text with matches)"), ("判断有无匹配（文本无匹配）", "Any match? (text without matches)"),
    ("相对耗时，按 7 轮中位数", "Relative time, medians of 7 runs"), ("相对耗时，按 7 轮最小值", "Relative time, minimums of 7 runs"),
    ("构建后常驻堆内存", "Heap memory held after building"), ("构建时进程峰值内存", "Peak memory of the process while building"),
    ("构建", "Build"), ("| 库 |", "| Library |"), (" 次", " allocs"),
    ("各项耗时的（最大 − 最小）/ 中位数：中位", "(max − min) / median of each time: median"), ("九成在", "90% are within"),
    (" 以内", ""), ("，", ", "),
]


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
    heads = ["构建", "找出所有匹配", "找出所有匹配（省分配）", "判断有无匹配", "找出所有匹配（文本无匹配）", "判断有无匹配（文本无匹配）"]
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
    if sys.argv[2:] == ["en"]:
        with contextlib.redirect_stdout(io.StringIO()) as captured:
            main()
        text = captured.getvalue()
        for chinese, english in ENGLISH:
            text = text.replace(chinese, english)
        print(text, end="")
    else:
        main()

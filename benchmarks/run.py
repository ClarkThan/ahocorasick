#!/usr/bin/env python3
"""跑全部性能测试。用法: run.py OUT.json [ROUNDS [DATASET...]]

指定 DATASET 时只跑这几组，结果并入已有的 OUT.json。

每个库、每组数据各用一个进程，每轮轮换库的顺序，最后取中位数。
"""
from __future__ import annotations

import json
import os
import pathlib
import re
import statistics
import subprocess
import sys
import tempfile

HERE = pathlib.Path(__file__).resolve().parent
ENGINES = ["ClarkThan", "coregx", "china-tjj", "china-tjj-fast", "RRethy", "cloudflare", "BobuSumisu",
           "petar-nfa", "petar-dfa", "anknown", "gansidui", "iohub"]
DATASETS = ["small", "zh", "mixed", "large", "wide"]
LINE = re.compile(r"^BenchmarkAll/(\S+?)/(\S+?)/(\w+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op", re.M)
FOOTPRINT = re.compile(r"footprint live=(-?\d+) peak=(\d+)")


def run(cmd: list[str], **env: str) -> str:
    done = subprocess.run(cmd, cwd=HERE, env={**os.environ, **env}, capture_output=True, text=True)
    if done.returncode != 0:
        raise SystemExit(f"{' '.join(cmd)} 失败:\n{done.stdout[-2000:]}{done.stderr[-2000:]}")
    return done.stdout


def main() -> None:
    datasets = sys.argv[3:] or DATASETS
    if len(sys.argv) < 2 or not set(datasets) <= set(DATASETS):
        raise SystemExit(__doc__)
    rounds = int(sys.argv[2]) if len(sys.argv) > 2 else 5
    samples: dict[str, dict[str, list[float]]] = {}

    def add(key: str, **values: float) -> None:
        for name, value in values.items():
            samples.setdefault(key, {}).setdefault(name, []).append(value)

    with tempfile.TemporaryDirectory() as tmp:
        exe = f"{tmp}/bench.test"
        run(["go", "test", "-c", "-o", exe, "."])
        run([exe, "-test.run", "^TestWritePatterns$"], PATTERNS_DIR=tmp)
        for i in range(rounds):
            shift = i * 2 % len(ENGINES)
            for engine in ENGINES[shift:] + ENGINES[:shift]:
                for dataset in datasets:
                    out = run([exe, "-test.run", "^$", "-test.benchtime", "50ms",
                               "-test.bench", f"^BenchmarkAll$/^{dataset}$/^{engine}$"])
                    rows = LINE.findall(out)
                    if not rows:
                        raise SystemExit(f"没有解析到结果:\n{out}")
                    for d, e, work, ns, size, allocs in rows:
                        add(f"{d}/{e}/{work}", ns=float(ns), bytes=int(size), allocs=int(allocs))
                    out = run([exe, "-test.run", "^TestFootprint$", "-test.v"],
                              PATTERNS_FILE=f"{tmp}/{dataset}", ENGINE=engine)
                    live, peak = FOOTPRINT.search(out).groups()
                    add(f"{dataset}/{engine}/footprint", live=int(live), peak=int(peak))
            print(f"第 {i + 1}/{rounds} 轮完成", flush=True)
    result = {key: {name: {"median": statistics.median(v), "min": min(v), "max": max(v)} for name, v in values.items()}
              for key, values in samples.items()}
    out_file = pathlib.Path(sys.argv[1])
    if datasets != DATASETS and out_file.exists():
        result = {**json.loads(out_file.read_text()), **result}
    out_file.write_text(json.dumps(result, indent=1) + "\n")


if __name__ == "__main__":
    main()

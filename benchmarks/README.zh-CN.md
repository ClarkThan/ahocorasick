# 与其他 Go 版 Aho-Corasick 的对比

[English](README.md) | 简体中文

本库 v0.3.0 与 9 个开源 Go 实现的接口、正确性和性能对比，测于 2026-12-29。

## 结论

- **正确性**：输入是合法 UTF-8、模式串非空且不重复时，10 个库的结果都正确。差别只在边界情况，见[正确性](#正确性)。
- **找出所有匹配，coregx 总体最快**，耗时约为本库的 0.6–0.7 倍，主要赢在英文和中英混合文本：5 万英文词时约 0.3 倍，混合文本约 0.6 倍。RRethy 在 5 万词上不到本库的一半，总体与本库接近。
- **纯中文文本，本库最快**。zh 上 coregx 找出所有匹配的耗时约为本库的 1.1–1.3 倍，RRethy 约 2 倍，china-tjj 约 5 倍；wide 上 coregx 与本库持平。
- **中英混合文本，本库不是最快，但没有明显短板**。找出所有匹配时，coregx、cloudflare 更快，BobuSumisu、RRethy 与本库接近。判断有无匹配时，本库与 cloudflare、BobuSumisu 接近。
- **内存最省的是 china-tjj，本库大体排第二**（wide 上与 RRethy 接近）。5 万词常驻 3.8 MB，本库 6.3 MB，RRethy 15.2 MB，coregx 40.8 MB；构建时的进程峰值依次是 12.4、20.8、56.4、146 MB。
- **构建最快的是本库**，五组数据都是。其次是 china-tjj，总体耗时约为本库的 1.5 倍，small 上只差约 20%；其他库约 3 倍或更多。china-tjj 搜索也较慢，找出所有匹配的总体耗时约为本库的 2.9 倍。
- **判断有无匹配，本库、cloudflare 和 BobuSumisu 总体领先**，其中本库总体最快或接近最快。coregx 差异很大：5 万英文词时约为本库的 0.3–0.5 倍，中文上约为 10 倍，中英混合文本上约为 30 倍。
- **能做到搜索零分配并找出所有匹配的，只有本库的 `Walk` 和 `Append` 系列、BobuSumisu 的 `Walk`**。

### 怎么选

| 需求 | 选择 |
|---|---|
| 中文、中英混合等多语言文本；要字符位置；词典频繁重建；搜索、构建、内存都要兼顾 | 本库 |
| 英文大词典，很少重建，搜索速度最重要 | coregx；内存紧一些可选 RRethy |
| 内存最紧张，能接受搜索慢一些 | china-tjj |
| 只关心命中了哪些词，词典只有几十个英文词 | cloudflare（并发时用 `MatchThreadSafe`） |
| 要按字节匹配二进制数据，且不想分配内存 | BobuSumisu 的 `Walk` |

## 接口对比

| 库 | 找出所有匹配（含重叠） | 位置单位 | 判断有无匹配 | 复用缓冲区 | 并发搜索 | 许可证 |
|---|---|---|---|---|---|---|
| 本库 | `Walk`、`SearchIndexed`、`Search` | `Walk` 为字节，`SearchIndexed` 为字符 | `Match` | `Walk` 回调、`SearchAppend`、`SearchIndexedAppend` | 安全 | MIT |
| [coregx](https://github.com/coregx/ahocorasick) | `FindAllOverlapping` | 字节 | `IsMatch` | 无 | 安全 | MIT |
| [china-tjj](https://github.com/china-tjj/ahocorasick) | `MatchAll` | 字节 | `MatchFirst` | `MatchIter` 回调，每次搜索有少量分配 | 安全 | MIT |
| [RRethy](https://github.com/RRethy/ahocorasick) | `FindAllString`、`FindAllByteSlice` | 字节 | 无 | 无 | 安全 | MIT |
| [cloudflare](https://github.com/cloudflare/ahocorasick) | **没有**，`Match` 只返回去重后的模式串序号 | 无 | `Contains` | 无 | `Match` 不安全，`MatchThreadSafe` 安全 | BSD-3 |
| [BobuSumisu](https://github.com/BobuSumisu/aho-corasick) | `Match`、`Walk` | 字节 | `MatchFirst` | `Walk` 回调、`ReleaseMatches` | 安全 | MIT |
| [petar-dambovaliev](https://github.com/petar-dambovaliev/aho-corasick) | `IterOverlapping`，须用 `StandardMatch` | 字节 | `Iter().Next()` | 迭代器，每处匹配仍分配 | 安全 | MIT |
| [anknown](https://github.com/anknown/ahocorasick) | `MultiPatternSearch`，只收 `[]rune` | 字符 | 同一函数，第二个参数传 `true` | 无 | 安全 | MIT |
| [gansidui](https://github.com/gansidui/ahocorasick) | `Match` | 字节，只有结束位置 | 无 | 无 | 安全 | MIT |
| [iohub](https://github.com/iohub/ahocorasick) | `Match` 加 `NextMatchItem` | 字节，只有末字节位置和长度 | 无 | `Release` 归还对象池 | 安全 | **GPL-2.0** |

- “安全”指 8 个 goroutine 共用一个构建好的匹配器，在竞态检测下没有报错。
- petar-dambovaliev 和 coregx 还支持最左优先等不重叠匹配；petar-dambovaliev 另有替换、忽略大小写和整词匹配。本库没有这些功能。
- china-tjj 还支持前缀匹配、每个词只报一次、保存到文件和加载。本库没有这些功能。
- iohub 的 `go.mod` 写的是别的模块名，直接 `go get` 会失败，要用 `replace`，见 [go.mod](go.mod)。

## 正确性

参照答案由不使用自动机的朴素算法给出。每类输入随机 5000 组，另外核对下面性能测试用的五组数据（共约 2.6 万处匹配），那五组 10 个库全部正确。

| 输入 | 结果 |
|---|---|
| 合法 UTF-8、纯 ASCII | 全部正确 |
| 只由空白组成的模式串 | iohub 直接忽略，搜不到；其他正确 |
| 含 NUL 字节 | iohub 少数情况出错（10/5000），例如模式串 `b`、`a`、`baa`，文本里有 NUL 时 panic；其他正确 |
| 重复的模式串 | 都能找到。petar-dambovaliev、gansidui、coregx、RRethy 每处报告两次，其他报告一次 |
| 空模式串 | 本库、cloudflare、BobuSumisu、gansidui、iohub、china-tjj 忽略；petar-dambovaliev 在每个位置报告空匹配；coregx 构建时返回错误；anknown、RRethy 构建时 panic |
| 非法 UTF-8 | 本库和 anknown 按字符比较，所有非法字节都当作 U+FFFD，互相能匹配；gansidui 的位置算错；其他库按字节精确匹配 |

最后一行要留意：**模式串或文本是任意二进制数据时，不要用本库**，不同的非法字节会被当成同一个字符。

## 性能

### 测试方法

Apple M3、24 GB 内存、macOS、Go 1.26.8。每个库、每组数据各用独立进程，跑 7 轮，每轮轮换顺序。每次迭代处理整份文本。

| 数据 | 模式串 | 文本 |
|---|---|---|
| small | 10 个英文词 | 1 行，约 190 字符 |
| zh | 一百多个中文词 | 200 行，每行约 200 字 |
| mixed | 220 个中文词、英文词和“卡拉OK”这类混合词 | 200 行，每行约 200 字符，汉字约占一半 |
| large | 5 万个随机英文词 | 2000 行，每行约 200 字符 |
| wide | 1 万个词共用同一首字 | 200 行，每行 200 字 |

下面的比值以本库为 1，越小越快，是五组数据的几何平均。

### 相对耗时，按 7 轮中位数

| 库 | 构建 | 找出所有匹配 | 找出所有匹配（省分配） | 判断有无匹配 | 找出所有匹配（文本无匹配） | 判断有无匹配（文本无匹配） |
|---|---|---|---|---|---|---|
| ClarkThan | 1.00 | 1.00 | 1.00 | 1.00 | 1.00 | 1.00 |
| coregx | 10.65 | 0.67 | — | 3.38 | 0.61 | 2.75 |
| china-tjj | 1.49 | 2.85 | 2.83 | 3.13 | 2.89 | 3.18 |
| china-tjj-fast | 1.41 | 2.64 | 2.59 | 2.83 | 2.66 | 2.93 |
| RRethy | 3.01 | 1.13 | — | — | 0.93 | — |
| cloudflare | 33.87 | 1.12 | — | 0.97 | 1.09 | 1.36 |
| BobuSumisu | 161.86 | 1.55 | 1.03 | 1.53 | 1.06 | 1.12 |
| petar-nfa | 6.33 | 3.69 | 3.82 | 5.21 | 3.76 | 4.09 |
| petar-dfa | 125.84 | 1.95 | 1.99 | 2.87 | 1.24 | 1.36 |
| anknown | 8.04 | 2.42 | — | 9.18 | 2.35 | 2.56 |
| gansidui | 3.59 | 3.08 | — | — | 3.15 | — |
| iohub | 3.84 | 1.55 | — | — | 1.16 | — |

### 相对耗时，按 7 轮最小值

| 库 | 构建 | 找出所有匹配 | 找出所有匹配（省分配） | 判断有无匹配 | 找出所有匹配（文本无匹配） | 判断有无匹配（文本无匹配） |
|---|---|---|---|---|---|---|
| ClarkThan | 1.00 | 1.00 | 1.00 | 1.00 | 1.00 | 1.00 |
| coregx | 10.48 | 0.66 | — | 3.32 | 0.59 | 2.73 |
| china-tjj | 1.50 | 2.87 | 2.84 | 3.12 | 2.92 | 3.19 |
| china-tjj-fast | 1.42 | 2.65 | 2.59 | 2.83 | 2.68 | 2.93 |
| RRethy | 2.96 | 1.13 | — | — | 0.93 | — |
| cloudflare | 33.32 | 1.09 | — | 0.93 | 1.07 | 1.29 |
| BobuSumisu | 157.21 | 1.53 | 1.02 | 1.51 | 1.06 | 1.10 |
| petar-nfa | 6.31 | 3.70 | 3.83 | 5.17 | 3.78 | 4.07 |
| petar-dfa | 126.20 | 1.94 | 1.94 | 2.84 | 1.23 | 1.32 |
| anknown | 7.95 | 2.39 | — | 9.15 | 2.34 | 2.51 |
| gansidui | 3.58 | 3.04 | — | — | 3.13 | — |
| iohub | 3.83 | 1.55 | — | — | 1.17 | — |

### 读数时要注意

- **“找出所有匹配”指返回文本里的每一处匹配**，互相重叠的也算；“判断有无匹配”只回答有没有，找到第一处就停。
- **各项耗时的（最大 − 最小）/ 中位数：中位 5%，九成在 22% 以内**。测量时机器有其他负载，5 万词波动最大，表格大、随机访问多的库更容易受影响。所以同时给出最小值，两种算法下的主要结论一致；20% 以内的差距不应当真。
- **cloudflare 的“找出所有匹配”不对等**：它每个词只报一次，也没有位置，工作量更少。
- **anknown 的耗时包含 `string` 转 `[]rune`**，因为它只收 `[]rune`。其他库要的 `[]byte` 事先转好，不计时。
- petar-dambovaliev 测了默认的 NFA 和 `DFA: true` 两种；china-tjj 测了默认配置，以及同时开启 `WithOutputLink` 和 `WithFastBuild` 的 china-tjj-fast。
- coregx 在中文和中英混合文本上判断有无匹配较慢，应是预过滤造成的：每次回到初始状态，它都要逐个查找所有可能的首字节，首字节越多、命中越频繁就越慢。v0.3.1 的 `SetPrefilter(false)` 没有效果，代码里没有读取这个选项。
- “省分配”指本库的 `SearchIndexedAppend`（没有另测本库的 `Walk`）、BobuSumisu 的 `Walk`、petar-dambovaliev 和 china-tjj 只迭代不收集；其他库没有这类接口。

## 详细数据

每格依次是中位耗时、每次分配的字节数、分配次数。

### 构建

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 1.08 µs，2.62 KB，17 次 | 21.3 µs，76.2 KB，27 次 | 31.5 µs，94.8 KB，28 次 | 19.6 ms，14.1 MB，37 次 | 531 µs，1.4 MB，31 次 |
| coregx | 4.66 µs，19.2 KB，83 次 | 472 µs，1.34 MB，1,586 次 | 1.02 ms，2.28 MB，2,277 次 | 148 ms，189 MB，389,075 次 | 3.13 ms，12.5 MB，30,375 次 |
| china-tjj | 1.31 µs，584 B，12 次 | 29.7 µs，6.07 KB，12 次 | 49.6 µs，11.3 KB，12 次 | 33.7 ms，4.19 MB，12 次 | 855 µs，220 KB，36 次 |
| china-tjj-fast | 1.28 µs，792 B，14 次 | 26.6 µs，16.8 KB，28 次 | 46.8 µs，28.9 KB，28 次 | 25.1 ms，12.6 MB，4,279 次 | 1.04 ms，752 KB，120 次 |
| RRethy | 11.1 µs，99.6 KB，61 次 | 64.1 µs，119 KB，1,438 次 | 90.3 µs，132 KB，2,047 次 | 35.1 ms，123 MB，340,619 次 | 830 µs，4.24 MB，21,015 次 |
| cloudflare | 34.1 µs，183 KB，100 次 | 967 µs，7.47 MB，2,966 次 | 1.34 ms，9.92 MB，4,204 次 | 844 ms，1.79 GB，702,803 次 | 9.08 ms，252 MB，40,667 次 |
| BobuSumisu | 139 µs，92 KB，126 次 | 6.01 ms，2.96 MB，3,731 次 | 10.5 ms，4.2 MB，5,244 次 | 3.58 s，681 MB，820,499 次 | 26.9 ms，23.7 MB，23,250 次 |
| petar-nfa | 9.57 µs，33 KB，147 次 | 154 µs，406 KB，4,100 次 | 248 µs，704 KB，5,745 次 | 107 ms，130 MB，949,739 次 | 1.97 ms，4.84 MB，42,697 次 |
| petar-dfa | 118 µs，167 KB，10,925 次 | 5.47 ms，6.65 MB，442,855 次 | 9.15 ms，10.3 MB，724,305 次 | 1.04 s，1.4 GB，83,059,862 次 | 39 ms，54.4 MB，3,449,922 次 |
| anknown | 8.07 µs，30 KB，278 次 | 400 µs，4.3 MB，3,154 次 | 337 µs，2.9 MB，5,676 次 | 85 ms，135 MB，1,739,675 次 | 2.75 ms，8.8 MB，90,197 次 |
| gansidui | 4.43 µs，8.77 KB，140 次 | 64.8 µs，112 KB，1,738 次 | 132 µs，215 KB，3,351 次 | 106 ms，72.1 MB，1,109,354 次 | 1.12 ms，1.87 MB，30,091 次 |
| iohub | 5.66 µs，34.6 KB，117 次 | 108 µs，247 KB，3,708 次 | 145 µs，291 KB，5,217 次 | 32.9 ms，62.2 MB，871,251 次 | 2.15 ms，3.38 MB，31,780 次 |

### 找出所有匹配

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 722 ns，960 B，4 次 | 167 µs，24.8 KB，294 次 | 222 µs，15.5 KB，236 次 | 10.9 ms，510 KB，4,421 次 | 402 µs，399 KB，1,001 次 |
| coregx | 409 ns，1.49 KB，5 次 | 223 µs，45 KB，456 次 | 144 µs，29 KB，356 次 | 3.22 ms，860 KB，6,416 次 | 382 µs，608 KB，1,201 次 |
| china-tjj | 2.12 µs，2.72 KB，6 次 | 914 µs，84.3 KB，638 次 | 852 µs，56.4 KB，517 次 | 15.5 ms，1.57 MB，8,415 次 | 870 µs，1.16 MB，1,399 次 |
| china-tjj-fast | 1.92 µs，2.72 KB，6 次 | 899 µs，84.3 KB，638 次 | 801 µs，56.4 KB，517 次 | 13.7 ms，1.57 MB，8,415 次 | 794 µs，1.16 MB，1,399 次 |
| RRethy | 855 ns，1.22 KB，27 次 | 362 µs，37.4 KB，1,084 次 | 261 µs，26.4 KB，830 次 | 4.97 ms，669 KB，17,370 次 | 546 µs，509 KB，10,673 次 |
| cloudflare | 328 ns，192 B，2 次 | 262 µs，9.26 KB，215 次 | 187 µs，6.17 KB，204 次 | 26 ms，195 KB，2,569 次 | 492 µs，193 KB，801 次 |
| BobuSumisu | 1.27 µs，1.49 KB，32 次 | 314 µs，56.9 KB，1,914 次 | 211 µs，41.5 KB，1,545 次 | 15.4 ms，951 KB，27,223 次 | 822 µs，606 KB，11,673 次 |
| petar-nfa | 2.12 µs，2.19 KB，31 次 | 1.12 ms，91.4 KB，1,722 次 | 823 µs，69.2 KB，1,363 次 | 19.2 ms，1.47 MB，25,222 次 | 2.14 ms，870 KB，11,473 次 |
| petar-dfa | 2.14 µs，2.54 KB，75 次 | 446 µs，108 KB，3,834 次 | 307 µs，82.4 KB，3,023 次 | 8.26 ms，1.74 MB，58,822 次 | 1.38 ms，1.03 MB，31,617 次 |
| anknown | 2.41 µs，2.04 KB，31 次 | 511 µs，224 KB，1,718 次 | 684 µs，211 KB，1,354 次 | 13.1 ms，2.57 MB，25,222 次 | 886 µs，699 KB，11,473 次 |
| gansidui | 2.58 µs，832 B，27 次 | 496 µs，23.3 KB，1,084 次 | 977 µs，16.2 KB，830 次 | 29.3 ms，432 KB，17,370 次 | 895 µs，351 KB，10,673 次 |
| iohub | 1.08 µs，1.26 KB，25 次 | 431 µs，46.7 KB，1,080 次 | 341 µs，34.4 KB，837 次 | 8.59 ms，752 KB，16,807 次 | 786 µs，478 KB，10,072 次 |

### 找出所有匹配，最省分配的接口

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 627 ns，0 B，0 次 | 161 µs，0 B，0 次 | 216 µs，0 B，0 次 | 10.5 ms，0 B，0 次 | 363 µs，0 B，0 次 |
| china-tjj | 1.84 µs，72 B，3 次 | 889 µs，14.4 KB，600 次 | 838 µs，14.4 KB，600 次 | 15.1 ms，144 KB，6,000 次 | 728 µs，14.4 KB，600 次 |
| china-tjj-fast | 1.6 µs，72 B，3 次 | 878 µs，14.4 KB，600 次 | 787 µs，14.4 KB，600 次 | 13.3 ms，144 KB，6,000 次 | 655 µs，14.4 KB，600 次 |
| BobuSumisu | 368 ns，0 B，0 次 | 257 µs，0 B，0 次 | 171 µs，0 B，0 次 | 14.6 ms，0 B，0 次 | 413 µs，0 B，0 次 |
| petar-nfa | 1.96 µs，704 B，26 次 | 1.1 ms，46.7 KB，1,280 次 | 810 µs，40.9 KB，1,037 次 | 18.7 ms，611 KB，18,807 次 | 2.04 ms，263 KB，10,272 次 |
| petar-dfa | 1.92 µs，1.06 KB，70 次 | 427 µs，63.6 KB，3,392 次 | 292 µs，54.2 KB，2,697 次 | 8.36 ms，880 KB，52,407 次 | 1.29 ms，424 KB，30,416 次 |

### 判断有无匹配（文本有匹配）

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 11.6 ns，0 B，0 次 | 39 µs，0 B，0 次 | 59.8 µs，0 B，0 次 | 1.21 ms，0 B，0 次 | 5.25 µs，0 B，0 次 |
| coregx | 21.3 ns，0 B，0 次 | 381 µs，0 B，0 次 | 2 ms，0 B，0 次 | 639 µs，0 B，0 次 | 7.31 µs，0 B，0 次 |
| china-tjj | 34 ns，0 B，0 次 | 208 µs，0 B，0 次 | 252 µs，0 B，0 次 | 1.98 ms，0 B，0 次 | 14.7 µs，0 B，0 次 |
| china-tjj-fast | 27.5 ns，0 B，0 次 | 208 µs，0 B，0 次 | 237 µs，0 B，0 次 | 1.68 ms，0 B，0 次 | 13.7 µs，0 B，0 次 |
| cloudflare | 5.3 ns，0 B，0 次 | 59.5 µs，0 B，0 次 | 53 µs，0 B，0 次 | 1.5 ms，0 B，0 次 | 5.82 µs，0 B，0 次 |
| BobuSumisu | 21.5 ns，32 B，1 次 | 72.6 µs，6.27 KB，196 次 | 59.9 µs，6.11 KB，191 次 | 1.38 ms，64 KB，2,000 次 | 11.3 µs，6.4 KB，200 次 |
| petar-nfa | 76.2 ns，144 B，4 次 | 290 µs，28.7 KB，796 次 | 263 µs，28.6 KB，791 次 | 2.35 ms，288 KB，8,000 次 | 48.5 µs，28.8 KB，800 次 |
| petar-dfa | 110 ns，168 B，7 次 | 114 µs，33.5 KB，1,396 次 | 98.6 µs，33.4 KB，1,391 次 | 786 µs，336 KB，14,000 次 | 34.4 µs，33.6 KB，1,400 次 |
| anknown | 278 ns，808 B，3 次 | 277 µs，187 KB，592 次 | 320 µs，187 KB，582 次 | 2.12 ms，1.87 MB，6,000 次 | 216 µs，187 KB，600 次 |

### 找出所有匹配（文本无匹配）

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 552 ns，0 B，0 次 | 180 µs，0 B，0 次 | 221 µs，0 B，0 次 | 11.2 ms，0 B，0 次 | 224 µs，0 B，0 次 |
| coregx | 284 ns，0 B，0 次 | 199 µs，0 B，0 次 | 129 µs，0 B，0 次 | 2.73 ms，0 B，0 次 | 224 µs，0 B，0 次 |
| china-tjj | 1.75 µs，0 B，0 次 | 893 µs，0 B，0 次 | 841 µs，0 B，0 次 | 15.1 ms，0 B，0 次 | 556 µs，0 B，0 次 |
| china-tjj-fast | 1.55 µs，0 B，0 次 | 874 µs，0 B，0 次 | 788 µs，0 B，0 次 | 13.4 ms，0 B，0 次 | 508 µs，0 B，0 次 |
| RRethy | 419 ns，0 B，0 次 | 360 µs，0 B，0 次 | 249 µs，0 B，0 次 | 4.45 ms，0 B，0 次 | 223 µs，0 B，0 次 |
| cloudflare | 228 ns，0 B，0 次 | 268 µs，0 B，0 次 | 182 µs，0 B，0 次 | 25.8 ms，0 B，0 次 | 297 µs，0 B，0 次 |
| BobuSumisu | 382 ns，24 B，1 次 | 262 µs，4.8 KB，200 次 | 169 µs，4.8 KB，200 次 | 13.6 ms，48.3 KB，2,000 次 | 314 µs，4.81 KB，200 次 |
| petar-nfa | 1.55 µs，128 B，2 次 | 1.09 ms，25.6 KB，400 次 | 790 µs，25.6 KB，400 次 | 18.8 ms，256 KB，4,000 次 | 1.65 ms，25.6 KB，400 次 |
| petar-dfa | 630 ns，144 B，4 次 | 368 µs，28.8 KB，800 次 | 248 µs，28.8 KB，800 次 | 4.65 ms，288 KB，8,000 次 | 605 µs，28.8 KB，800 次 |
| anknown | 1.87 µs，768 B，1 次 | 505 µs，179 KB，200 次 | 665 µs，179 KB，200 次 | 12.3 ms，1.79 MB，2,000 次 | 509 µs，179 KB，200 次 |
| gansidui | 2.4 µs，0 B，0 次 | 524 µs，0 B，0 次 | 966 µs，0 B，0 次 | 28.8 ms，0 B，0 次 | 487 µs，0 B，0 次 |
| iohub | 416 ns，16 B，1 次 | 420 µs，3.67 KB，200 次 | 326 µs，3.56 KB，200 次 | 7.35 ms，41.5 KB，2,000 次 | 278 µs，3.51 KB，200 次 |

### 判断有无匹配（文本无匹配）

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 483 ns，0 B，0 次 | 170 µs，0 B，0 次 | 197 µs，0 B，0 次 | 10.5 ms，0 B，0 次 | 200 µs，0 B，0 次 |
| coregx | 706 ns，0 B，0 次 | 1.71 ms，0 B，0 次 | 5.83 ms，0 B，0 次 | 3.17 ms，0 B，0 次 | 240 µs，0 B，0 次 |
| china-tjj | 1.76 µs，0 B，0 次 | 891 µs，0 B，0 次 | 837 µs，0 B，0 次 | 15.3 ms，0 B，0 次 | 557 µs，0 B，0 次 |
| china-tjj-fast | 1.55 µs，0 B，0 次 | 874 µs，0 B，0 次 | 785 µs，0 B，0 次 | 13.6 ms，0 B，0 次 | 506 µs，0 B，0 次 |
| cloudflare | 233 ns，0 B，0 次 | 293 µs，0 B，0 次 | 193 µs，0 B，0 次 | 30.7 ms，0 B，0 次 | 385 µs，0 B，0 次 |
| BobuSumisu | 345 ns，0 B，0 次 | 258 µs，0 B，0 次 | 164 µs，0 B，0 次 | 13.5 ms，0 B，0 次 | 302 µs，0 B，0 次 |
| petar-nfa | 1.52 µs，120 B，3 次 | 1.08 ms，24 KB，600 次 | 784 µs，24 KB，600 次 | 18.5 ms，240 KB，6,000 次 | 1.62 ms，24 KB，600 次 |
| petar-dfa | 641 ns，144 B，6 次 | 368 µs，28.8 KB，1,200 次 | 247 µs，28.8 KB，1,200 次 | 4.5 ms，288 KB，12,000 次 | 605 µs，28.8 KB，1,200 次 |
| anknown | 1.84 µs，768 B，1 次 | 504 µs，179 KB，200 次 | 658 µs，179 KB，200 次 | 12.1 ms，1.79 MB，2,000 次 | 504 µs，179 KB，200 次 |

### 构建后常驻堆内存

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | < 10 KB | 30 KB | 39 KB | 6.26 MB | 606 KB |
| coregx | < 10 KB | 667 KB | 946 KB | 40.8 MB | 5.81 MB |
| china-tjj | < 10 KB | < 10 KB | < 10 KB | 3.77 MB | 176 KB |
| china-tjj-fast | < 10 KB | < 10 KB | < 10 KB | 4.94 MB | 197 KB |
| RRethy | 95.9 KB | 98 KB | 99.3 KB | 15.2 MB | 642 KB |
| cloudflare | 178 KB | 7.41 MB | 9.82 MB | 1.77 GB | 250 MB |
| BobuSumisu | 39 KB | 1.32 MB | 1.87 MB | 299 MB | 10.7 MB |
| petar-nfa | 23 KB | 160 KB | 302 KB | 29.1 MB | 1.25 MB |
| petar-dfa | < 10 KB | 948 KB | 2.07 MB | 72.5 MB | 6.46 MB |
| anknown | < 10 KB | 1.94 MB | 1.9 MB | 15.5 MB | 2.25 MB |
| gansidui | < 10 KB | 89.6 KB | 168 KB | 57.9 MB | 1.1 MB |
| iohub | 23.8 KB | 97.8 KB | 97.8 KB | 25.7 MB | 1.45 MB |

### 构建时进程峰值内存

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 6.01 MB | 6.26 MB | 6.29 MB | 20.8 MB | 8.03 MB |
| coregx | 6.06 MB | 7.52 MB | 8.52 MB | 146 MB | 18.2 MB |
| china-tjj | 6.14 MB | 6.16 MB | 6.21 MB | 12.4 MB | 6.77 MB |
| china-tjj-fast | 6.11 MB | 6.14 MB | 6.28 MB | 19.6 MB | 7.29 MB |
| RRethy | 6.39 MB | 6.42 MB | 6.37 MB | 56.4 MB | 10.6 MB |
| cloudflare | 6.23 MB | 14.3 MB | 16.8 MB | 1.8 GB | 259 MB |
| BobuSumisu | 6.16 MB | 9.24 MB | 11.2 MB | 682 MB | 25.5 MB |
| petar-nfa | 6.39 MB | 6.8 MB | 7.01 MB | 89.2 MB | 11.2 MB |
| petar-dfa | 6.42 MB | 11.2 MB | 12.8 MB | 225 MB | 24.3 MB |
| anknown | 6.13 MB | 11 MB | 8.81 MB | 105 MB | 14.4 MB |
| gansidui | 6.08 MB | 6.19 MB | 6.32 MB | 84.8 MB | 8.32 MB |
| iohub | 6.08 MB | 6.46 MB | 6.49 MB | 54.4 MB | 10.4 MB |

常驻内存有几 KB 的测量噪声，小于 10 KB 的不列具体数值。峰值内存含约 6 MB 的进程固定开销。

不收录 [go-ego/cedar](https://github.com/go-ego/cedar)（只有双数组 trie，没有 Aho-Corasick 搜索）和 [TheFutureIsOurs](https://github.com/TheFutureIsOurs/ahocorasick)（同一结束位置只报告最长的词，结果不对等）。

## 复现

```bash
go test -v -run 'TestRandom|TestDuplicates|TestDatasets' .
```

```bash
go test -race -run 'TestConcurrent|TestCloudflareThreadSafe' .
```

```bash
python3 run.py results.json 7
```

```bash
python3 summarize.py results.json
```

这是独立的 Go 模块，依赖不会进入本库。各库版本锁定在 [go.mod](go.mod)，原始数据在 [results.json](results.json)。

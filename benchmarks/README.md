# 与其他 Go 版 Aho-Corasick 的对比

本库（v0.2.0 之后、尚未发布的代码，构建方式已改为先排序）与 9 个开源 Go 实现的接口、正确性和性能对比，测于 2026-12-28。

## 结论

- **正确性**：输入是合法 UTF-8、模式串非空且不重复时，10 个库的结果都正确。差别只在边界情况，见[正确性](#正确性)。
- **取回全部命中，coregx 总体最快**，耗时约为本库的 0.6–0.7 倍，主要赢在英文和中英混合文本：5 万英文词时约 0.3–0.4 倍，混合文本约 0.6 倍。RRethy 在 5 万词上约为本库的 0.5 倍，总体与本库接近。
- **纯中文文本，本库最快或接近最快**。coregx 取回命中与本库接近；RRethy 的耗时约为本库的 2 倍，china-tjj 约 5 倍。
- **中英混合文本，本库不是最快，但没有明显短板**。取回命中 coregx、cloudflare、BobuSumisu 更快，RRethy 与本库接近。判断是否命中时 cloudflare、BobuSumisu 略快。
- **内存最省的是 china-tjj，本库大体排第二**（wide 上与 RRethy 接近）。5 万词常驻 3.8 MB，本库 7.4 MB，RRethy 15.2 MB，coregx 40.8 MB；构建时的进程峰值依次是 12.5、21.3、55.5、150 MB。
- **构建最快的是本库**，五组数据都是。其次是 china-tjj，总体耗时约为本库的 1.5 倍，small 上只差约 20%；其他库是 3 倍以上。china-tjj 搜索也较慢，取回命中的总体耗时约为本库的 2.7 倍。
- **判断是否命中，本库、cloudflare 和 BobuSumisu 总体领先**，彼此差距不大。coregx 差异很大：5 万英文词时约为本库的 0.3–0.5 倍，中文上约为 9 倍，中英混合文本上约为 30 倍。
- **能做到搜索零分配并取回全部命中的，只有本库的 `Walk` 和 `Append` 系列、BobuSumisu 的 `Walk`**。

### 怎么选

| 需求 | 选择 |
|---|---|
| 中文、中英混合等多语言文本；要字符位置；词典频繁重建；搜索、构建、内存都要兼顾 | 本库 |
| 英文大词典，很少重建，搜索速度最重要 | coregx；内存紧一些可选 RRethy |
| 内存最紧张，能接受搜索慢一些 | china-tjj |
| 只关心命中了哪些词，词典只有几十个英文词 | cloudflare（并发时用 `MatchThreadSafe`） |
| 要按字节匹配二进制数据，且不想分配内存 | BobuSumisu 的 `Walk` |

## 接口对比

| 库 | 取回全部重叠命中 | 位置单位 | 是否命中 | 复用缓冲区 | 并发搜索 | 许可证 |
|---|---|---|---|---|---|---|
| 本库 | `Walk`、`SearchIndexed`、`Search` | `Walk` 为字节，`SearchIndexed` 为字符 | `Match` | `Walk` 回调、`SearchAppend`、`SearchIndexedAppend` | 安全 | MIT |
| [coregx](https://github.com/coregx/ahocorasick) | `FindAllOverlapping` | 字节 | `IsMatch` | 无 | 安全 | MIT |
| [china-tjj](https://github.com/china-tjj/ahocorasick) | `MatchAll` | 字节 | `MatchFirst` | `MatchIter` 回调，每次搜索有少量分配 | 安全 | MIT |
| [RRethy](https://github.com/RRethy/ahocorasick) | `FindAllString`、`FindAllByteSlice` | 字节 | 无 | 无 | 安全 | MIT |
| [cloudflare](https://github.com/cloudflare/ahocorasick) | **没有**，`Match` 只返回去重后的模式串序号 | 无 | `Contains` | 无 | `Match` 不安全，`MatchThreadSafe` 安全 | BSD-3 |
| [BobuSumisu](https://github.com/BobuSumisu/aho-corasick) | `Match`、`Walk` | 字节 | `MatchFirst` | `Walk` 回调、`ReleaseMatches` | 安全 | MIT |
| [petar-dambovaliev](https://github.com/petar-dambovaliev/aho-corasick) | `IterOverlapping`，须用 `StandardMatch` | 字节 | `Iter().Next()` | 迭代器，每次命中仍分配 | 安全 | MIT |
| [anknown](https://github.com/anknown/ahocorasick) | `MultiPatternSearch`，只收 `[]rune` | 字符 | 同一函数，第二个参数传 `true` | 无 | 安全 | MIT |
| [gansidui](https://github.com/gansidui/ahocorasick) | `Match` | 字节，只有结束位置 | 无 | 无 | 安全 | MIT |
| [iohub](https://github.com/iohub/ahocorasick) | `Match` 加 `NextMatchItem` | 字节，只有末字节位置和长度 | 无 | `Release` 归还对象池 | 安全 | **GPL-2.0** |

- “安全”指 8 个 goroutine 共用一个构建好的匹配器，在竞态检测下没有报错。
- petar-dambovaliev 和 coregx 还支持最左优先等不重叠匹配；petar-dambovaliev 另有替换、忽略大小写和整词匹配。本库没有这些功能。
- china-tjj 还支持前缀匹配、每个词只报一次、保存到文件和加载。本库没有这些功能。
- iohub 的 `go.mod` 写的是别的模块名，直接 `go get` 会失败，要用 `replace`，见 [go.mod](go.mod)。

## 正确性

参照答案由不使用自动机的朴素算法给出。每类输入随机 5000 组，另外核对下面性能测试用的五组数据（共约 2.6 万处命中），那五组 10 个库全部正确。

| 输入 | 结果 |
|---|---|
| 合法 UTF-8、纯 ASCII | 全部正确 |
| 只由空白组成的模式串 | iohub 直接忽略，搜不到；其他正确 |
| 含 NUL 字节 | iohub 少数情况出错（10/5000），例如模式串 `b`、`a`、`baa`，文本里有 NUL 时 panic；其他正确 |
| 重复的模式串 | 都能找到。petar-dambovaliev、gansidui、coregx、RRethy 每处报告两次，其他报告一次 |
| 空模式串 | 本库、cloudflare、BobuSumisu、gansidui、iohub、china-tjj 忽略；petar-dambovaliev 在每个位置报告空命中；coregx 构建时返回错误；anknown、RRethy 构建时 panic |
| 非法 UTF-8 | 本库和 anknown 按字符比较，所有非法字节都当作 U+FFFD，互相能匹配；gansidui 的位置算错；其他库按字节精确匹配 |

最后一行要留意：**模式串或文本是任意二进制数据时，不要用本库**，不同的非法字节会被当成同一个字符。

## 性能

### 测试方法

Apple M3、24 GB 内存、macOS、Go 1.26.8。每个库、每组数据各用独立进程，跑 7 轮，每轮轮换顺序。每次迭代处理整份文本。mixed 是在其他四组之后单独补测的，方法相同。

| 数据 | 模式串 | 文本 |
|---|---|---|
| small | 10 个英文词 | 1 行，约 190 字符 |
| zh | 一百多个中文词 | 200 行，每行约 200 字 |
| mixed | 220 个中文词、英文词和“卡拉OK”这类混合词 | 200 行，每行约 200 字符，汉字约占一半 |
| large | 5 万个随机英文词 | 2000 行，每行约 200 字符 |
| wide | 1 万个词共用同一首字 | 200 行，每行 200 字 |

下面的比值以本库为 1，越小越快，是五组数据的几何平均。

### 相对耗时，按 7 轮中位数

| 库 | 构建 | 取回命中 | 取回命中（省分配） | 是否命中 | 取回命中（无命中） | 是否命中（无命中） |
|---|---|---|---|---|---|---|
| ClarkThan | 1.00 | 1.00 | 1.00 | 1.00 | 1.00 | 1.00 |
| coregx | 10.87 | 0.67 | — | 3.11 | 0.57 | 2.55 |
| china-tjj | 1.52 | 2.69 | 2.63 | 2.87 | 2.68 | 2.92 |
| china-tjj-fast | 1.42 | 2.47 | 2.38 | 2.59 | 2.47 | 2.69 |
| RRethy | 3.05 | 1.05 | — | — | 0.85 | — |
| cloudflare | 34.99 | 1.08 | — | 0.87 | 1.04 | 1.22 |
| BobuSumisu | 165.35 | 1.51 | 0.94 | 1.41 | 1.00 | 1.05 |
| petar-nfa | 6.57 | 3.45 | 3.52 | 4.79 | 3.48 | 3.78 |
| petar-dfa | 128.80 | 2.03 | 1.87 | 2.65 | 1.16 | 1.28 |
| anknown | 8.17 | 2.29 | — | 8.41 | 2.17 | 2.36 |
| gansidui | 3.67 | 2.90 | — | — | 2.99 | — |
| iohub | 3.91 | 1.44 | — | — | 1.07 | — |

### 相对耗时，按 7 轮最小值

| 库 | 构建 | 取回命中 | 取回命中（省分配） | 是否命中 | 取回命中（无命中） | 是否命中（无命中） |
|---|---|---|---|---|---|---|
| ClarkThan | 1.00 | 1.00 | 1.00 | 1.00 | 1.00 | 1.00 |
| coregx | 10.56 | 0.63 | — | 3.12 | 0.56 | 2.49 |
| china-tjj | 1.51 | 2.64 | 2.63 | 2.90 | 2.69 | 2.93 |
| china-tjj-fast | 1.40 | 2.46 | 2.41 | 2.65 | 2.50 | 2.71 |
| RRethy | 3.00 | 1.05 | — | — | 0.85 | — |
| cloudflare | 33.72 | 1.04 | — | 0.87 | 1.01 | 1.16 |
| BobuSumisu | 161.73 | 1.41 | 0.93 | 1.38 | 0.97 | 1.00 |
| petar-nfa | 6.33 | 3.46 | 3.52 | 4.78 | 3.45 | 3.75 |
| petar-dfa | 126.39 | 1.79 | 1.85 | 2.68 | 1.15 | 1.25 |
| anknown | 8.01 | 2.22 | — | 8.48 | 2.14 | 2.35 |
| gansidui | 3.56 | 2.77 | — | — | 2.90 | — |
| iohub | 3.84 | 1.40 | — | — | 1.04 | — |

### 读数时要注意

- **各项耗时的（最大 − 最小）/ 中位数：中位 15%，九成在 89% 以内**。测量时机器有其他负载，5 万词波动最大，表格大、随机访问多的库更容易受影响。所以同时给出最小值，两种算法下的主要结论一致；20% 以内的差距不应当真。
- **cloudflare 的“取回命中”不对等**：它每个词只报一次，也没有位置，工作量更少。
- **anknown 的耗时包含 `string` 转 `[]rune`**，因为它只收 `[]rune`。其他库要的 `[]byte` 事先转好，不计时。
- petar-dambovaliev 测了默认的 NFA 和 `DFA: true` 两种；china-tjj 测了默认配置，以及同时开启 `WithOutputLink` 和 `WithFastBuild` 的 china-tjj-fast。
- coregx 在中文和中英混合文本上判断是否命中较慢，应是预过滤造成的：每次回到初始状态，它都要逐个查找所有可能的首字节，首字节越多、命中越频繁就越慢。v0.3.1 的 `SetPrefilter(false)` 没有效果，代码里没有读取这个选项。
- “省分配”指本库的 `SearchIndexedAppend`（没有另测本库的 `Walk`）、BobuSumisu 的 `Walk`、petar-dambovaliev 和 china-tjj 只迭代不收集；其他库没有这类接口。

## 详细数据

每格依次是中位耗时、每次分配的字节数、分配次数。

### 构建

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 1.09 µs，2.78 KB，18 次 | 21.9 µs，78.3 KB，28 次 | 31.2 µs，98.9 KB，29 次 | 18.6 ms，15.2 MB，38 次 | 518 µs，1.44 MB，32 次 |
| coregx | 4.72 µs，19.2 KB，83 次 | 479 µs，1.34 MB，1,586 次 | 975 µs，2.28 MB，2,277 次 | 147 ms，189 MB，389,075 次 | 3.37 ms，12.5 MB，30,375 次 |
| china-tjj | 1.32 µs，584 B，12 次 | 30 µs，6.07 KB，12 次 | 49.6 µs，11.3 KB，12 次 | 34.7 ms，4.19 MB，12 次 | 867 µs，220 KB，36 次 |
| china-tjj-fast | 1.29 µs，792 B，14 次 | 26.5 µs，16.8 KB，28 次 | 46.2 µs，28.9 KB，28 次 | 25.5 ms，12.6 MB，4,279 次 | 1.05 ms，752 KB，120 次 |
| RRethy | 11.1 µs，99.6 KB，61 次 | 64.3 µs，119 KB，1,438 次 | 87.2 µs，132 KB，2,047 次 | 35.9 ms，123 MB，340,619 次 | 849 µs，4.24 MB，21,015 次 |
| cloudflare | 34.9 µs，183 KB，100 次 | 1.03 ms，7.47 MB，2,966 次 | 1.32 ms，9.92 MB，4,204 次 | 861 ms，1.79 GB，702,803 次 | 9.24 ms，252 MB，40,667 次 |
| BobuSumisu | 142 µs，92 KB，126 次 | 6.01 ms，2.96 MB，3,731 次 | 10.4 ms，4.2 MB，5,244 次 | 3.72 s，681 MB，820,500 次 | 27 ms，23.7 MB，23,250 次 |
| petar-nfa | 9.7 µs，33 KB，147 次 | 156 µs，406 KB，4,100 次 | 264 µs，704 KB，5,745 次 | 109 ms，130 MB，949,739 次 | 2.01 ms，4.84 MB，42,697 次 |
| petar-dfa | 119 µs，167 KB，10,925 次 | 5.53 ms，6.65 MB，442,855 次 | 9.16 ms，10.3 MB，724,305 次 | 1.05 s，1.4 GB，83,059,861 次 | 40.4 ms，54.4 MB，3,449,922 次 |
| anknown | 8.52 µs，30 KB，278 次 | 400 µs，4.3 MB，3,154 次 | 327 µs，2.9 MB，5,676 次 | 82.8 ms，135 MB，1,739,675 次 | 2.83 ms，8.8 MB，90,197 次 |
| gansidui | 4.46 µs，8.77 KB，140 次 | 64.5 µs，112 KB，1,738 次 | 133 µs，215 KB，3,351 次 | 111 ms，72.1 MB，1,109,354 次 | 1.14 ms，1.87 MB，30,091 次 |
| iohub | 5.72 µs，34.6 KB，117 次 | 112 µs，247 KB，3,708 次 | 144 µs，291 KB，5,217 次 | 33.4 ms，62.2 MB，871,250 次 | 2.12 ms，3.38 MB，31,780 次 |

### 取回全部命中

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 820 ns，960 B，4 次 | 190 µs，24.8 KB，294 次 | 241 µs，15.5 KB，236 次 | 11 ms，510 KB，4,421 次 | 420 µs，399 KB，1,001 次 |
| coregx | 413 ns，1.49 KB，5 次 | 213 µs，45 KB，456 次 | 143 µs，29 KB，356 次 | 4.76 ms，860 KB，6,416 次 | 384 µs，608 KB，1,201 次 |
| china-tjj | 2.14 µs，2.72 KB，6 次 | 922 µs，84.3 KB，638 次 | 852 µs，56.4 KB，517 次 | 16.2 ms，1.57 MB，8,415 次 | 886 µs，1.16 MB，1,399 次 |
| china-tjj-fast | 1.91 µs，2.72 KB，6 次 | 906 µs，84.3 KB，638 次 | 805 µs，56.4 KB，517 次 | 14 ms，1.57 MB，8,415 次 | 813 µs，1.16 MB，1,399 次 |
| RRethy | 860 ns，1.22 KB，27 次 | 360 µs，37.4 KB，1,084 次 | 255 µs，26.4 KB，830 次 | 5.15 ms，669 KB，17,370 次 | 552 µs，509 KB，10,673 次 |
| cloudflare | 327 ns，192 B，2 次 | 263 µs，9.26 KB，215 次 | 183 µs，6.17 KB，204 次 | 31.8 ms，195 KB，2,569 次 | 513 µs，193 KB，801 次 |
| BobuSumisu | 1.28 µs，1.49 KB，32 次 | 315 µs，56.9 KB，1,914 次 | 207 µs，41.5 KB，1,545 次 | 19.8 ms，951 KB，27,223 次 | 819 µs，606 KB，11,673 次 |
| petar-nfa | 2.14 µs，2.19 KB，31 次 | 1.12 ms，91.4 KB，1,722 次 | 819 µs，69.2 KB，1,363 次 | 19.6 ms，1.47 MB，25,222 次 | 2.19 ms，870 KB，11,473 次 |
| petar-dfa | 2.14 µs，2.54 KB，75 次 | 445 µs，108 KB，3,834 次 | 306 µs，82.4 KB，3,023 次 | 14.7 ms，1.74 MB，58,822 次 | 1.39 ms，1.03 MB，31,617 次 |
| anknown | 2.44 µs，2.04 KB，31 次 | 517 µs，224 KB，1,718 次 | 651 µs，211 KB，1,354 次 | 14.2 ms，2.57 MB，25,222 次 | 931 µs，699 KB，11,473 次 |
| gansidui | 2.59 µs，832 B，27 次 | 497 µs，23.3 KB，1,084 次 | 984 µs，16.2 KB，830 次 | 31.2 ms，432 KB，17,370 次 | 898 µs，351 KB，10,673 次 |
| iohub | 1.09 µs，1.26 KB，25 次 | 433 µs，46.7 KB，1,080 次 | 335 µs，34.4 KB，837 次 | 8.5 ms，752 KB，16,807 次 | 782 µs，478 KB，10,072 次 |

### 取回全部命中，最省分配的接口

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 729 ns，0 B，0 次 | 181 µs，0 B，0 次 | 238 µs，0 B，0 次 | 11 ms，0 B，0 次 | 386 µs，0 B，0 次 |
| china-tjj | 1.87 µs，72 B，3 次 | 901 µs，14.4 KB，600 次 | 838 µs，14.4 KB，600 次 | 15.9 ms，144 KB，6,000 次 | 749 µs，14.4 KB，600 次 |
| china-tjj-fast | 1.61 µs，72 B，3 次 | 888 µs，14.4 KB，600 次 | 787 µs，14.4 KB，600 次 | 13.6 ms，144 KB，6,000 次 | 671 µs，14.4 KB，600 次 |
| BobuSumisu | 377 ns，0 B，0 次 | 248 µs，0 B，0 次 | 159 µs，0 B，0 次 | 16.1 ms，0 B，0 次 | 408 µs，0 B，0 次 |
| petar-nfa | 1.98 µs，704 B，26 次 | 1.1 ms，46.7 KB，1,280 次 | 809 µs，40.9 KB，1,037 次 | 19.8 ms，611 KB，18,807 次 | 2.07 ms，263 KB，10,272 次 |
| petar-dfa | 1.91 µs，1.06 KB，70 次 | 430 µs，63.6 KB，3,392 次 | 293 µs，54.2 KB，2,697 次 | 9.84 ms，880 KB，52,407 次 | 1.3 ms，424 KB，30,416 次 |

### 是否命中（文本有命中）

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 11.9 ns，0 B，0 次 | 42.7 µs，0 B，0 次 | 66.3 µs，0 B，0 次 | 1.29 ms，0 B，0 次 | 6.28 µs，0 B，0 次 |
| coregx | 21.5 ns，0 B，0 次 | 390 µs，0 B，0 次 | 2.07 ms，0 B，0 次 | 630 µs，0 B，0 次 | 7.26 µs，0 B，0 次 |
| china-tjj | 34.2 ns，0 B，0 次 | 210 µs，0 B，0 次 | 245 µs，0 B，0 次 | 2.03 ms，0 B，0 次 | 14.9 µs，0 B，0 次 |
| china-tjj-fast | 27.5 ns，0 B，0 次 | 208 µs，0 B，0 次 | 235 µs，0 B，0 次 | 1.71 ms，0 B，0 次 | 13.9 µs，0 B，0 次 |
| cloudflare | 5.07 ns，0 B，0 次 | 57.4 µs，0 B，0 次 | 51.4 µs，0 B，0 次 | 1.56 ms，0 B，0 次 | 5.92 µs，0 B，0 次 |
| BobuSumisu | 21.7 ns，32 B，1 次 | 71.3 µs，6.27 KB，196 次 | 57 µs，6.11 KB，191 次 | 1.53 ms，64 KB，2,000 次 | 11.3 µs，6.4 KB，200 次 |
| petar-nfa | 76.5 ns，144 B，4 次 | 292 µs，28.7 KB，796 次 | 265 µs，28.6 KB，791 次 | 2.34 ms，288 KB，8,000 次 | 49.8 µs，28.8 KB，800 次 |
| petar-dfa | 115 ns，168 B，7 次 | 115 µs，33.5 KB，1,396 次 | 98.6 µs，33.4 KB，1,391 次 | 786 µs，336 KB，14,000 次 | 34.9 µs，33.6 KB，1,400 次 |
| anknown | 278 ns，808 B，3 次 | 278 µs，187 KB，592 次 | 315 µs，187 KB，582 次 | 2.17 ms，1.87 MB，6,000 次 | 217 µs，187 KB，600 次 |

### 取回全部命中（文本无命中）

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 671 ns，0 B，0 次 | 197 µs，0 B，0 次 | 237 µs，0 B，0 次 | 10.9 ms，0 B，0 次 | 242 µs，0 B，0 次 |
| coregx | 270 ns，0 B，0 次 | 192 µs，0 B，0 次 | 122 µs，0 B，0 次 | 3.59 ms，0 B，0 次 | 217 µs，0 B，0 次 |
| china-tjj | 1.78 µs，0 B，0 次 | 906 µs，0 B，0 次 | 829 µs，0 B，0 次 | 15.2 ms，0 B，0 次 | 567 µs，0 B，0 次 |
| china-tjj-fast | 1.56 µs，0 B，0 次 | 888 µs，0 B，0 次 | 789 µs，0 B，0 次 | 13.5 ms，0 B，0 次 | 524 µs，0 B，0 次 |
| RRethy | 418 ns，0 B，0 次 | 357 µs，0 B，0 次 | 235 µs，0 B，0 次 | 4.64 ms，0 B，0 次 | 223 µs，0 B，0 次 |
| cloudflare | 227 ns，0 B，0 次 | 266 µs，0 B，0 次 | 185 µs，0 B，0 次 | 29.6 ms，0 B，0 次 | 302 µs，0 B，0 次 |
| BobuSumisu | 377 ns，24 B，1 次 | 261 µs，4.8 KB，200 次 | 164 µs，4.8 KB，200 次 | 15.9 ms，48.3 KB，2,000 次 | 318 µs，4.81 KB，200 次 |
| petar-nfa | 1.56 µs，128 B，2 次 | 1.09 ms，25.6 KB，400 次 | 792 µs，25.6 KB，400 次 | 19.1 ms，256 KB，4,000 次 | 1.65 ms，25.6 KB，400 次 |
| petar-dfa | 633 ns，144 B，4 次 | 370 µs，28.8 KB，800 次 | 248 µs，28.8 KB，800 次 | 4.86 ms，288 KB，8,000 次 | 610 µs，28.8 KB，800 次 |
| anknown | 1.86 µs，768 B，1 次 | 505 µs，179 KB，200 次 | 646 µs，179 KB，200 次 | 12.7 ms，1.79 MB，2,000 次 | 527 µs，179 KB，200 次 |
| gansidui | 2.39 µs，0 B，0 次 | 524 µs，0 B，0 次 | 975 µs，0 B，0 次 | 33.3 ms，0 B，0 次 | 493 µs，0 B，0 次 |
| iohub | 419 ns，16 B，1 次 | 418 µs，3.67 KB，200 次 | 323 µs，3.55 KB，200 次 | 7.51 ms，41.5 KB，2,000 次 | 277 µs，3.51 KB，200 次 |

### 是否命中（文本无命中）

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 568 ns，0 B，0 次 | 185 µs，0 B，0 次 | 212 µs，0 B，0 次 | 10.9 ms，0 B，0 次 | 224 µs，0 B，0 次 |
| coregx | 705 ns，0 B，0 次 | 1.74 ms，0 B，0 次 | 5.7 ms，0 B，0 次 | 3.57 ms，0 B，0 次 | 235 µs，0 B，0 次 |
| china-tjj | 1.77 µs，0 B，0 次 | 906 µs，0 B，0 次 | 819 µs，0 B，0 次 | 15.5 ms，0 B，0 次 | 567 µs，0 B，0 次 |
| china-tjj-fast | 1.57 µs，0 B，0 次 | 880 µs，0 B，0 次 | 786 µs，0 B，0 次 | 13.5 ms，0 B，0 次 | 525 µs，0 B，0 次 |
| cloudflare | 206 ns，0 B，0 次 | 272 µs，0 B，0 次 | 182 µs，0 B，0 次 | 37.3 ms，0 B，0 次 | 378 µs，0 B，0 次 |
| BobuSumisu | 339 ns，0 B，0 次 | 243 µs，0 B，0 次 | 158 µs，0 B，0 次 | 17.5 ms，0 B，0 次 | 300 µs，0 B，0 次 |
| petar-nfa | 1.55 µs，120 B，3 次 | 1.08 ms，24 KB，600 次 | 785 µs，24 KB，600 次 | 19.5 ms，240 KB，6,000 次 | 1.64 ms，24 KB，600 次 |
| petar-dfa | 635 ns，144 B，6 次 | 369 µs，28.8 KB，1,200 次 | 246 µs，28.8 KB，1,200 次 | 5.21 ms，288 KB，12,000 次 | 610 µs，28.8 KB，1,200 次 |
| anknown | 1.85 µs，768 B，1 次 | 511 µs，179 KB，200 次 | 632 µs，179 KB，200 次 | 12.8 ms，1.79 MB，2,000 次 | 519 µs，179 KB，200 次 |

### 构建后常驻堆内存

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | < 10 KB | 32.1 KB | 43.1 KB | 7.43 MB | 647 KB |
| coregx | < 10 KB | 667 KB | 946 KB | 40.8 MB | 5.81 MB |
| china-tjj | < 10 KB | < 10 KB | 12.9 KB | 3.77 MB | 176 KB |
| china-tjj-fast | < 10 KB | < 10 KB | < 10 KB | 4.94 MB | 202 KB |
| RRethy | 95.9 KB | 98 KB | 99.3 KB | 15.2 MB | 642 KB |
| cloudflare | 178 KB | 7.41 MB | 9.82 MB | 1.77 GB | 250 MB |
| BobuSumisu | 39 KB | 1.32 MB | 1.87 MB | 299 MB | 10.7 MB |
| petar-nfa | 23 KB | 160 KB | 302 KB | 29.1 MB | 1.25 MB |
| petar-dfa | < 10 KB | 948 KB | 2.07 MB | 72.5 MB | 6.46 MB |
| anknown | < 10 KB | 1.94 MB | 1.9 MB | 15.5 MB | 2.25 MB |
| gansidui | < 10 KB | 84.3 KB | 168 KB | 57.9 MB | 1.1 MB |
| iohub | 29.1 KB | 97.8 KB | 103 KB | 25.7 MB | 1.45 MB |

### 构建时进程峰值内存

| 库 | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 6.06 MB | 6.26 MB | 6.39 MB | 21.3 MB | 8 MB |
| coregx | 6.13 MB | 7.55 MB | 8.63 MB | 150 MB | 18.4 MB |
| china-tjj | 6.09 MB | 6.18 MB | 6.28 MB | 12.5 MB | 7.03 MB |
| china-tjj-fast | 6.26 MB | 6.26 MB | 6.28 MB | 18.8 MB | 7.31 MB |
| RRethy | 6.32 MB | 6.28 MB | 6.47 MB | 55.5 MB | 10.6 MB |
| cloudflare | 6.34 MB | 14.3 MB | 16.8 MB | 1.8 GB | 259 MB |
| BobuSumisu | 6.23 MB | 9.24 MB | 11.2 MB | 681 MB | 25.6 MB |
| petar-nfa | 6.46 MB | 6.8 MB | 7.06 MB | 89 MB | 11.2 MB |
| petar-dfa | 6.5 MB | 11.3 MB | 12.8 MB | 226 MB | 24.3 MB |
| anknown | 6.21 MB | 10.7 MB | 8.86 MB | 105 MB | 14.4 MB |
| gansidui | 6.11 MB | 6.26 MB | 6.34 MB | 84.8 MB | 8.4 MB |
| iohub | 6.13 MB | 6.36 MB | 6.52 MB | 54.3 MB | 10.5 MB |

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

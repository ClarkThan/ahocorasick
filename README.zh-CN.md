# Go 版 AC 自动机（Aho-Corasick）

[English](README.md) | 简体中文

**高性能多模式字符串匹配，适合中文、英文和中英混合文本。内存紧凑，零依赖，搜索零分配。**

[![Go Reference](https://pkg.go.dev/badge/github.com/ClarkThan/ahocorasick.svg)](https://pkg.go.dev/github.com/ClarkThan/ahocorasick)
[![Go](https://github.com/ClarkThan/ahocorasick/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/ClarkThan/ahocorasick/actions/workflows/go.yml)
[![codecov](https://codecov.io/gh/ClarkThan/ahocorasick/branch/main/graph/badge.svg)](https://codecov.io/gh/ClarkThan/ahocorasick)

基于 [Aho-Corasick](https://en.wikipedia.org/wiki/Aho%E2%80%93Corasick_algorithm) 算法，只扫描一遍文本，就能找出成千上万个关键词的所有出现位置。构建一次，可以反复搜索，也可以由任意多个 goroutine 同时搜索。

## 为什么选它

- **适合中文、英文和中英混合文本**：不需要分词，也不依赖分隔符，`卡拉OK` 这样的词直接可用；位置可以按字节或按字符返回
- **构建最快**：在我们实测的 10 个 Go 实现里，五组数据都是第一，5 万个词只要 20 ms
- **内存紧凑**：5 万个词占 6.3 MB，编译成对缓存友好的扁平数组
- **搜索零分配**：`Match` 和 `Walk` 从不分配内存，`SearchAppend` / `SearchIndexedAppend` 可以复用你的缓冲区
- **测试充分**：语句覆盖率 100%，并用随机输入与暴力搜索的结果逐一核对
- **算法经过证明**：简化版算法的正确性用 Lean 4 证明过，见[正确性](#正确性)
- **纯 Go 实现**：只依赖标准库，MIT 许可证

**适用场景**：敏感词过滤与内容审核、关键词提取与打标签、日志扫描、词典查找。

## 与其他库对比

这里列出最有参考价值的三个：找出所有匹配时 coregx 总体最快，china-tjj 内存最省，RRethy 的总体搜索速度与本库最接近。其余六个见[下一张表](#从其他库迁移)。

| | 本库 | [coregx](https://github.com/coregx/ahocorasick) | [china-tjj](https://github.com/china-tjj/ahocorasick) | [RRethy](https://github.com/RRethy/ahocorasick) |
|---|---|---|---|---|
| 构建，5 万个词 | **19.6 ms** | 148 ms | 33.7 ms | 35.1 ms |
| 常驻内存，5 万个词 | 6.3 MB | 40.8 MB | **3.8 MB** | 15.2 MB |
| 找出所有匹配，中文文本 | **167 µs** | 223 µs | 914 µs | 362 µs |
| 找出所有匹配，中英混合文本 | 222 µs | **144 µs** | 852 µs | 261 µs |
| 找出所有匹配，5 万个英文词 | 10.9 ms | **3.2 ms** | 15.5 ms | 5.0 ms |
| 判断有无匹配，中文文本（无匹配） | **170 µs** | 1.72 ms | 891 µs | 没有这个方法 |
| 判断有无匹配，中英混合文本（无匹配） | **197 µs** | 5.8 ms | 837 µs | 没有这个方法 |
| 零分配找出所有匹配 | **支持** | 不支持 | 不支持 | 不支持 |
| 匹配位置 | 字节或字符 | 字节 | 字节 | 字节 |
| 最低 Go 版本 | 1.19 | 1.25 | 1.21 | 1.19 |

测试环境为 Apple M3、Go 1.26，取 7 轮的中位数；中文和中英混合文本各 200 行，每行约 200 个字符。20% 以内的差距属于测量误差。

“找出所有匹配”指返回文本里的每一处匹配，互相重叠的也算，例如 `卡拉OK` 里的 `OK` 会单独算一处；“判断有无匹配”只回答有没有，找到第一处就停。

**什么时候选别的库**：主要在英文或中英混合文本里找出所有匹配、又很少重建词典，选 coregx；内存最重要，选 china-tjj。

### 从其他库迁移

| 原来用的库 | 换过来的好处 | 会失去什么 |
|---|---|---|
| [cloudflare](https://github.com/cloudflare/ahocorasick) | 能找出每一处匹配及其位置，而不只是出现了哪些词；5 万个词占 6.3 MB，而不是 1.77 GB | 模式串序号；英文小词典和中英混合文本上的部分速度 |
| [anknown](https://github.com/anknown/ahocorasick) | 直接接收 `string`，不用转成 `[]rune`；搜索总体快约 2 倍，5 万个词的构建快 4 倍 | 精确匹配查找 |
| [petar-dambovaliev](https://github.com/petar-dambovaliev/aho-corasick) | 搜索总体快 2–4 倍，5 万个词的构建至少快 5 倍 | 替换、忽略大小写、整词匹配和不重叠匹配 |
| [BobuSumisu](https://github.com/BobuSumisu/aho-corasick) | 5 万个词的构建从 3.6 s 降到 20 ms，内存从 299 MB 降到 6.3 MB | 模式串序号、保存到文件；小词典和中英混合文本上的部分速度 |
| [gansidui](https://github.com/gansidui/ahocorasick) | 有起始位置，能只判断有无匹配，能复用缓冲区，搜索快 2–4 倍 | 模式串序号 |
| [iohub](https://github.com/iohub/ahocorasick) | 许可证是 MIT 而不是 GPL-2.0，直接 `go get` 就能安装 | 给模式串附带的值；英文大词典上的部分速度 |

搜索速度是五组数据的总体结果。全部 10 个库的对比、测试方法、正确性测试和原始数据见 [benchmarks](benchmarks/README.zh-CN.md)。

## 安装

```bash
go get github.com/ClarkThan/ahocorasick
```

**Go 版本**：1.19 及以上

## 快速开始

```go
package main

import (
    "fmt"
    "github.com/ClarkThan/ahocorasick"
)

func main() {
    m := ahocorasick.NewMatcher()
    m.BuildWithPatterns([]string{"卡拉OK", "OK", "优惠", "iPhone"})

    text := "周末卡拉OK，iPhone限时优惠"

    // Walk 报告命中了哪个模式串、在什么位置，位置按字节算：text[Start:End]
    m.Walk(text, func(match ahocorasick.Match) bool {
        fmt.Println(match.Pattern, match.Start, match.End)
        return true // 返回 false 就提前停止
    })
    // 输出：
    // 卡拉OK 6 14
    // OK 12 14
    // iPhone 17 23
    // 优惠 29 35

    // Match 只判断有没有匹配
    fmt.Println(m.Match(text)) // true

    // Search 返回命中的模式串
    fmt.Println(m.Search(text)) // [卡拉OK OK iPhone 优惠]

    // SearchIndexed 返回起始位置和长度，按字符算
    fmt.Println(m.SearchIndexed(text)) // [{2 4} {4 2} {7 6} {15 2}]
}
```

### 敏感词打码

`SearchIndexed` 返回的位置按字符算，所以可以把每个字换成一个 `*`，敏感词互相重叠时也不会出错：

```go
// 模式串要用小写；文本不区分大小写
func mask(m *ahocorasick.Matcher, text string) string {
    hits := m.SearchIndexed(strings.ToLower(text))
    if len(hits) == 0 {
        return text
    }
    masked := []rune(text)
    for _, hit := range hits {
        for i := hit.Start; i < hit.Start+hit.Len; i++ {
            masked[i] = '*'
        }
    }
    return string(masked)
}

m := ahocorasick.NewMatcher()
m.BuildWithPatterns([]string{"加微信", "微信号", "免费vip", "spam"})

fmt.Println(mask(m, "加微信号领免费VIP，不是Spam"))
// ****领*****，不是****
```

### 去重和给词分类

`Walk` 和 `Search` 会报告每一处匹配。如果每个词只想列一次，或者想给词附带分类等数据，用 `match.Pattern` 作 map 的键即可：

```go
categories := map[string]string{"加微信": "ad", "贷款": "ad", "idiot": "insult"}

m := ahocorasick.NewMatcher()
for word := range categories {
    m.AddPattern(word)
}
m.Build()

seen := map[string]bool{}
found := map[string][]string{}
m.Walk("加微信办贷款，快加微信，idiot", func(match ahocorasick.Match) bool {
    word := match.Pattern
    if !seen[word] {
        seen[word] = true
        found[categories[word]] = append(found[categories[word]], word)
    }
    return true
})
fmt.Println(found) // map[ad:[加微信 贷款] insult:[idiot]]
```

## 接口

### 使用流程

```go
m := ahocorasick.NewMatcher()        // 创建
m.AddPattern("foo")                   // 逐个添加模式串
m.AddPattern("bar")
m.Build()                             // 编译自动机

m.BuildWithPatterns([]string{...})    // 或者一次完成添加和构建

m.Walk(text, fn)                      // 搜索（必须先 Build）
m.Search(text)
m.SearchIndexed(text)
m.Match(text)
```

### 方法

| 方法 | 返回值 | 说明 |
|---|---|---|
| `NewMatcher()` | `*Matcher` | 创建匹配器 |
| `AddPattern(pattern)` | — | 添加一个模式串，之后需要重新 `Build` |
| `Build()` | — | 添加完模式串后编译自动机 |
| `BuildWithPatterns(patterns)` | — | 便捷方法，相当于 `AddPattern` 加 `Build` |
| `Walk(s, fn)` | — | 每处匹配调用一次 `fn(Match{Pattern, Start, End})`，直到它返回 false |
| `Search(s)` | `[]string` | 返回命中的模式串 |
| `SearchIndexed(s)` | `[]Hit` | 每处匹配返回一个 `Hit{Start, Len}` |
| `Match(s)` | `bool` | 只要有模式串命中就返回 true |
| `SearchAppend(s, buf)` | `[]string` | 把命中的模式串追加到调用方的缓冲区 |
| `SearchIndexedAppend(s, buf)` | `[]Hit` | 把匹配位置追加到调用方的缓冲区 |

### 注意事项

- `Match.Start` 和 `Match.End` 是**字节偏移**，`text[match.Start:match.End]` 就是命中的文本。
- `Hit.Start` 和 `Hit.Len` 按**字符（rune）计数，不是字节**。文本含中文等非 ASCII 字符时，要对 `[]rune(text)` 切片，不能直接对字符串切片。
- 命中的模式串与匹配器的全部模式串共用内存。如果匹配器不再使用后还要保留其中几个，请用 `strings.Clone` 复制。
- 没有 `Build()` 就搜索，或 `AddPattern` 之后没有重新 `Build()` 就搜索，会 panic。
- 构建完成后，多个 goroutine 可以同时搜索同一个 `Matcher`。`AddPattern`、`Build` 和 `BuildWithPatterns` 不能与搜索并发执行。
- 复制出来的 `Matcher` 共用同一组模式串。
- 模式串和文本里的每个非法 UTF-8 字节都当作 U+FFFD 处理。

### 复用缓冲区（优化热点循环）

在密集循环里复用预先分配的缓冲区，可以避免内存分配：

```go
m.BuildWithPatterns([]string{"foo", "bar", "baz"})

// 只分配一次
buf := make([]string, 0, 64)

texts := []string{"foo bar", "bar baz", "baz foo"}
for _, t := range texts {
    buf = m.SearchAppend(t, buf[:0])  // 复用容量，零分配
    fmt.Println(buf)
}
```

`SearchIndexedAppend` 用法相同，缓冲区类型换成 `[]Hit`。

## 正确性

我们用 [Lean 4 证明](https://github.com/ClarkThan/blood-ahocorasick/blob/main/lean/AhoCorasick.lean)了一个简化版的算法，对任意词典和任意文本都正确：报告某个模式串在某处出现，当且仅当它确实在那里出现，而且每处只报告一次。

证明的是算法，不是 Go 代码。紧凑数组、UTF-8 解码和整数溢出不在证明范围内，Go 代码由测试保证。另外，由证明编译出的程序与 v0.3.0 在 44 组输入（约 16 万处匹配）上的输出完全一致，`Search` 和 `Walk` 都对照过。

## 相对 v0.1.2 的性能提升

测试环境为 Apple M3、Go 1.26，使用 10 个模式串（单次调用的文本约 190 个字符）。取 5 轮的中位数，格式为 v0.1.2 → v0.2.0。可以用 `go test -bench . -benchmem` 运行。v0.3.0 在这些测试上的耗时又减少了 11%–16%。

| 场景 | 耗时（ns/op） | 提速 | 内存（B/op） | 分配次数/op |
|---|---|---|---|---|
| `Search` 单次调用 | 2312 → 897 | 2.6× | 1920 → 960 | 29 → 4 |
| `SearchAppend`，预先分配缓冲区 | 2174 → 785 | 2.8× | 960 → 0 | 25 → 0 |
| `Search` 调用 10 次，每次重新分配 | 5532 → 2224 | 2.5× | 3760 → 1536 | 77 → 16 |
| `SearchAppend` 调用 10 次，复用缓冲区 | 5118 → 1847 | 2.8× | 2224 → 0 | 61 → 0 |
| `SearchIndexed` 单次调用 | 1858 → 861 | 2.2× | 1728 → 960 | 5 → 4 |
| `SearchIndexedAppend`，预先分配缓冲区 | 1649 → 789 | 2.1× | 768 → 0 | 1 → 0 |
| `SearchIndexed` 调用 10 次，每次重新分配 | 4351 → 2064 | 2.1× | 3344 → 1536 | 26 → 16 |
| `SearchIndexedAppend` 调用 10 次，复用缓冲区 | 4097 → 1841 | 2.2× | 1808 → 0 | 10 → 0 |

> 循环搜索时，用 `SearchAppend` / `SearchIndexedAppend` 并复用缓冲区，性能最好。

## 为什么用 Aho-Corasick

多模式搜索的常见做法各有取舍：

- **逐个查找**：O(k·n)，每个模式串都要扫描一遍文本，模式串多了就慢
- **正则表达式**：取决于具体引擎，常有回溯，耗时难以预测
- **Aho-Corasick**：O(n + m + z)，文本只扫描**一遍**，总耗时随输入长度线性增长，与模式串数量无关

如果你有一组固定的模式串，要在大量文本里反复搜索，就适合用这个库。

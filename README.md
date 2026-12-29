# Aho-Corasick for Go

English | [简体中文](README.zh-CN.md)

**High-performance multi-pattern string matching for Chinese, English and mixed text. Compact, zero dependencies, zero-allocation search.**

[![Go Reference](https://pkg.go.dev/badge/github.com/ClarkThan/ahocorasick.svg)](https://pkg.go.dev/github.com/ClarkThan/ahocorasick)
[![Go](https://github.com/ClarkThan/ahocorasick/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/ClarkThan/ahocorasick/actions/workflows/go.yml)
[![codecov](https://codecov.io/gh/ClarkThan/ahocorasick/branch/main/graph/badge.svg)](https://codecov.io/gh/ClarkThan/ahocorasick)

Find every occurrence of thousands of keywords in a single pass over the text, using the [Aho-Corasick](https://en.wikipedia.org/wiki/Aho%E2%80%93Corasick_algorithm) algorithm. Build once, search many times, from as many goroutines as you like.

## Why this library

- **Built for Chinese, English and mixed text**: no tokenizer or separators needed, patterns such as `卡拉OK` just work, with positions in bytes or characters
- **Fastest to build** of the 10 Go implementations we measured, on all five datasets: 50,000 words in 20 ms
- **Compact**: 6.3 MB for 50,000 words, compiled into flat, cache-friendly arrays
- **Zero-allocation search**: `Match` and `Walk` never allocate, and `SearchAppend` / `SearchIndexedAppend` reuse your buffer
- **Well tested**: 100% statement coverage, checked against a brute-force search on random input
- **Proven algorithm**: a simplified version of it is proved correct in Lean 4, see [Correctness](#correctness)
- **Pure Go**, standard library only, MIT licensed

**Good for**: sensitive-word filtering and content moderation, keyword extraction and tagging, log scanning, dictionary lookup.

## How it compares

The three libraries that come closest: coregx finds all matches fastest overall, china-tjj needs the least memory, and RRethy is closest to this library in overall search speed. The other six are in [the next table](#coming-from-another-library).

| | This library | [coregx](https://github.com/coregx/ahocorasick) | [china-tjj](https://github.com/china-tjj/ahocorasick) | [RRethy](https://github.com/RRethy/ahocorasick) |
|---|---|---|---|---|
| Build, 50,000 words | **19.6 ms** | 148 ms | 33.7 ms | 35.1 ms |
| Memory held, 50,000 words | 6.3 MB | 40.8 MB | **3.8 MB** | 15.2 MB |
| Find all, Chinese text | **167 µs** | 223 µs | 914 µs | 362 µs |
| Find all, mixed Chinese and English | 222 µs | **144 µs** | 852 µs | 261 µs |
| Find all, 50,000 English words | 10.9 ms | **3.2 ms** | 15.5 ms | 5.0 ms |
| Any match? Chinese text, none found | **170 µs** | 1.72 ms | 891 µs | no such method |
| Any match? Mixed text, none found | **197 µs** | 5.8 ms | 837 µs | no such method |
| Find all without allocating | **yes** | no | no | no |
| Match positions | bytes or characters | bytes | bytes | bytes |
| Minimum Go version | 1.19 | 1.25 | 1.21 | 1.19 |

Apple M3, Go 1.26, medians of 7 runs; Chinese and mixed texts are 200 lines of about 200 characters. Differences under 20% are within noise.

**When to pick something else**: coregx if you mostly list all matches in English or mixed text and rarely rebuild; china-tjj if memory matters most.

### Coming from another library?

| From | What you gain | What you give up |
|---|---|---|
| [cloudflare](https://github.com/cloudflare/ahocorasick) | Every occurrence and its position, not just which words occur; 50,000 words take 6.3 MB instead of 1.77 GB | Pattern numbers, some speed on small English dictionaries and mixed text |
| [anknown](https://github.com/anknown/ahocorasick) | Takes `string` directly instead of `[]rune`; about 2× faster search overall, 4× faster build at 50,000 words | Exact-match lookup |
| [petar-dambovaliev](https://github.com/petar-dambovaliev/aho-corasick) | 2–4× faster search overall and at least 5× faster build at 50,000 words | Replacement, case-insensitive, whole-word and non-overlapping matching |
| [BobuSumisu](https://github.com/BobuSumisu/aho-corasick) | 50,000 words build in 20 ms instead of 3.6 s, and take 6.3 MB instead of 299 MB | Pattern numbers, saving to a file, some speed on small dictionaries and mixed text |
| [gansidui](https://github.com/gansidui/ahocorasick) | Start positions, a yes/no check, buffer reuse, 2–4× faster search | Pattern numbers |
| [iohub](https://github.com/iohub/ahocorasick) | MIT instead of GPL-2.0, installs with a plain `go get` | Values attached to patterns, some speed on large English dictionaries |

Search speeds are overall figures across five datasets. All 10 libraries, the method, the correctness tests and the raw data are in [benchmarks](benchmarks/README.md).

## Install

```bash
go get github.com/ClarkThan/ahocorasick
```

**Go version**: 1.19+

## Quick Start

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

    // Walk reports which pattern matched and where, in bytes: text[Start:End]
    m.Walk(text, func(match ahocorasick.Match) bool {
        fmt.Println(match.Pattern, match.Start, match.End)
        return true // return false to stop early
    })
    // Output:
    // 卡拉OK 6 14
    // OK 12 14
    // iPhone 17 23
    // 优惠 29 35

    // Match checks whether any pattern occurs
    fmt.Println(m.Match(text)) // true

    // Search returns the matched patterns
    fmt.Println(m.Search(text)) // [卡拉OK OK iPhone 优惠]

    // SearchIndexed returns start and length, in characters
    fmt.Println(m.SearchIndexed(text)) // [{2 4} {4 2} {7 6} {15 2}]
}
```

### Masking Sensitive Words

`SearchIndexed` returns positions in characters, so each character can be replaced with one `*`, even where matches overlap:

```go
// Patterns must be in lower case; upper and lower case in text are treated alike.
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

### Unique Words and Categories

`Walk` and `Search` report every occurrence. To list each word once, or to attach data such as a category, use `match.Pattern` as a map key:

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

## API

### Lifecycle

```go
m := ahocorasick.NewMatcher()        // create
m.AddPattern("foo")                   // add patterns one by one
m.AddPattern("bar")
m.Build()                             // compile the automaton

m.BuildWithPatterns([]string{...})    // or add + build in one call

m.Walk(text, fn)                      // search (must Build first)
m.Search(text)
m.SearchIndexed(text)
m.Match(text)
```

### Methods

| Method | Returns | Description |
|---|---|---|
| `NewMatcher()` | `*Matcher` | Create a new matcher |
| `AddPattern(pattern)` | — | Add a pattern; call `Build` again before searching |
| `Build()` | — | Compile the automaton after adding patterns |
| `BuildWithPatterns(patterns)` | — | Convenience: `AddPattern` + `Build` |
| `Walk(s, fn)` | — | Call `fn(Match{Pattern, Start, End})` for each match until it returns false |
| `Search(s)` | `[]string` | Return matched pattern strings |
| `SearchIndexed(s)` | `[]Hit` | Return `Hit{Start, Len}` for each match |
| `Match(s)` | `bool` | Return true if any pattern matches |
| `SearchAppend(s, buf)` | `[]string` | Append matches to caller-owned buffer |
| `SearchIndexedAppend(s, buf)` | `[]Hit` | Append hits to caller-owned buffer |

### Notes

- `Match.Start` and `Match.End` are **byte offsets**, so `text[match.Start:match.End]` is the matched text.
- `Hit.Start` and `Hit.Len` count **characters (runes), not bytes**. For non-ASCII text, slice `[]rune(text)` rather than the string itself.
- Matched patterns share memory with all patterns of the matcher. Use `strings.Clone` to keep a few of them after the matcher is gone.
- Searching before `Build()`, or after `AddPattern` without a new `Build()`, panics.
- Once built, a `Matcher` can be searched from many goroutines at once. `AddPattern`, `Build` and `BuildWithPatterns` must not run concurrently with a search.
- Copies of a `Matcher` share one set of patterns.
- Every invalid UTF-8 byte is treated as U+FFFD, in patterns and in text.

### Buffer Reuse (Hot Loop Optimization)

In tight loops, reuse a pre-allocated buffer to eliminate allocations:

```go
m.BuildWithPatterns([]string{"foo", "bar", "baz"})

// pre-allocate once
buf := make([]string, 0, 64)

texts := []string{"foo bar", "bar baz", "baz foo"}
for _, t := range texts {
    buf = m.SearchAppend(t, buf[:0])  // reuse capacity, zero allocs
    fmt.Println(buf)
}
```

Same pattern applies to `SearchIndexedAppend` with `[]Hit`.

## Correctness

A [Lean 4 proof](https://github.com/ClarkThan/blood-ahocorasick/blob/main/lean/AhoCorasick.lean) shows that a simplified version of the algorithm is correct for every dictionary and every text: it reports a pattern at a position if and only if the pattern occurs there, and reports each occurrence once.

The proof covers the algorithm, not the Go code. Compact arrays, UTF-8 decoding and integer overflow are outside its scope; tests cover the Go code instead. In addition, the program compiled from the proof and v0.3.0 produced identical output for 44 inputs with about 160,000 matches, for both `Search` and `Walk`.

## Performance since v0.1.2

All benchmarks on Apple M3, Go 1.26, with 10 patterns (single call: ~190 char text). Medians of 5 runs, shown as v0.1.2 → v0.2.0; run them with `go test -bench . -benchmem`. In v0.3.0 these benchmarks take another 11–16% less time.

| Scenario | Time (ns/op) | Speedup | Memory (B/op) | Allocs/op |
|---|---|---|---|---|
| `Search` single call | 2312 → 897 | 2.6× | 1920 → 960 | 29 → 4 |
| `SearchAppend` with pre-allocated buffer | 2174 → 785 | 2.8× | 960 → 0 | 25 → 0 |
| `Search` 10 calls, fresh alloc each | 5532 → 2224 | 2.5× | 3760 → 1536 | 77 → 16 |
| `SearchAppend`, buffer reused across 10 calls | 5118 → 1847 | 2.8× | 2224 → 0 | 61 → 0 |
| `SearchIndexed` single call | 1858 → 861 | 2.2× | 1728 → 960 | 5 → 4 |
| `SearchIndexedAppend` with pre-allocated buffer | 1649 → 789 | 2.1× | 768 → 0 | 1 → 0 |
| `SearchIndexed` 10 calls, fresh alloc each | 4351 → 2064 | 2.1× | 3344 → 1536 | 26 → 16 |
| `SearchIndexedAppend`, buffer reused across 10 calls | 4097 → 1841 | 2.2× | 1808 → 0 | 10 → 0 |

> Use `SearchAppend` / `SearchIndexedAppend` with a reused buffer for the best performance in loop scenarios.

## Why Aho-Corasick?

Traditional approaches to multi-pattern search have trade-offs:

- **Naïve loop**: O(k·n) — scan text once per pattern, slow with many patterns
- **Regex**: depends on engine, often backtracking, unpredictable
- **Aho-Corasick**: O(n + m + z) — scans text **once**, total time grows linearly with input size regardless of pattern count

Choose this library when you have a fixed set of patterns and need to search them against many texts.

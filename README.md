# Aho-Corasick

[![Go Reference](https://pkg.go.dev/badge/github.com/ClarkThan/ahocorasick.svg)](https://pkg.go.dev/github.com/ClarkThan/ahocorasick)
[![Go Report Card](https://goreportcard.com/badge/github.com/ClarkThan/ahocorasick)](https://goreportcard.com/report/github.com/ClarkThan/ahocorasick)

Package `ahocorasick` provides a pure Go implementation of the [Aho-Corasick](https://en.wikipedia.org/wiki/Aho%E2%80%93Corasick_algorithm) multiple pattern string matching algorithm.

**Efficiently find all occurrences of many patterns in a text in O(n + m + z) time** — where n is the text length, m is the total pattern length, and z is the number of matches. Build once, search many times.

## Features

- **Multiple pattern search** — find all dictionary words in a text in a single pass
- **Unicode support** — works with any UTF-8 text, including CJK characters
- **No external dependencies** — pure Go standard library only
- **Buffer-reuse API** — `SearchAppend` / `SearchIndexedAppend` for zero-allocation hot loops
- **Compact automaton** — patterns are compiled into flat arrays, so large dictionaries stay small and cache-friendly

## Install

```bash
go get github.com/ClarkThan/ahocorasick
```

**Go version**: 1.18+

## Quick Start

```go
package main

import (
    "fmt"
    "github.com/ClarkThan/ahocorasick"
)

func main() {
    m := ahocorasick.NewMatcher()
    m.BuildWithPatterns([]string{"she", "he", "hers"})

    // Search returns matched pattern strings
    fmt.Println(m.Search("shers"))
    // Output: [she he hers]

    // SearchIndexed returns start positions and lengths
    fmt.Println(m.SearchIndexed("shers"))
    // Output: [{0 3} {1 2} {1 4}]

    // Match checks whether any pattern exists
    fmt.Println(m.Match("shers"))  // true
    fmt.Println(m.Match("foo"))    // false
}
```

## API

### Lifecycle

```go
m := ahocorasick.NewMatcher()        // create
m.AddPattern("foo")                   // add patterns one by one
m.AddPattern("bar")
m.Build()                             // compile the automaton

m.BuildWithPatterns([]string{...})    // or add + build in one call

m.Search(text)                        // search (must Build first)
m.SearchIndexed(text)
m.Match(text)
```

### Methods

| Method | Returns | Description |
|---|---|---|
| `NewMatcher()` | `*Matcher` | Create a new matcher |
| `AddPattern(pattern)` | — | Add a pattern; sets `ready = false` |
| `Build()` | — | Compile the automaton after adding patterns |
| `BuildWithPatterns(patterns)` | — | Convenience: `AddPattern` + `Build` |
| `Search(s)` | `[]string` | Return matched pattern strings |
| `SearchIndexed(s)` | `[]Hit` | Return `Hit{Start, Len}` for each match |
| `Match(s)` | `bool` | Return true if any pattern matches |
| `SearchAppend(s, buf)` | `[]string` | Append matches to caller-owned buffer |
| `SearchIndexedAppend(s, buf)` | `[]Hit` | Append hits to caller-owned buffer |

### Notes

- `Hit.Start` and `Hit.Len` count **characters (runes), not bytes**. For non-ASCII text, slice `[]rune(text)` rather than the string itself.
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

## Performance

All benchmarks on Apple M3, Go 1.26, with 10 patterns (single call: ~190 char text). Medians of 5 runs, shown as v0.1.2 → v0.2.0; run them with `go test -bench . -benchmem`.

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

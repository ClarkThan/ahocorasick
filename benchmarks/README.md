# Comparison with other Aho-Corasick implementations in Go

English | [简体中文](README.zh-CN.md)

API, correctness and performance of this library (v0.3.0) and 9 open-source Go implementations, measured on 2026-12-29.

## Summary

- **Correctness**: all 10 libraries return correct results for valid UTF-8 with non-empty, distinct patterns. They differ only in edge cases, see [Correctness](#correctness).
- **Finding all matches: coregx is the fastest overall**. It takes about 0.6–0.7× the time of this library, mainly thanks to English and mixed Chinese and English text: about 0.3× with 50,000 English words and about 0.6× on mixed text. RRethy takes less than half the time of this library with 50,000 words and is close to it overall.
- **Chinese text: this library is the fastest**. On zh, finding all matches takes coregx about 1.1–1.3× as long, RRethy about 2× and china-tjj about 5×. On wide, coregx is on par.
- **Mixed Chinese and English text: this library is not the fastest, but has no clear weak spot**. coregx and cloudflare find all matches faster; BobuSumisu and RRethy are close to this library. For checking whether there is any match, this library, cloudflare and BobuSumisu are close.
- **Memory: china-tjj needs the least, this library is second in most cases** (close to RRethy on wide). With 50,000 words china-tjj holds 3.8 MB, this library 6.3 MB, RRethy 15.2 MB and coregx 40.8 MB. The peak of the process while building is 12.4, 20.8, 56.4 and 146 MB.
- **Building: this library is the fastest** on all five datasets. china-tjj comes next at about 1.5× the time overall, and only about 20% more on small; the others take about 3× or more. china-tjj is also slower at searching: finding all matches takes about 2.9× as long overall.
- **Checking for any match: this library, cloudflare and BobuSumisu lead overall**, with this library the fastest or close to it. coregx varies widely: about 0.3–0.5× the time of this library with 50,000 English words, about 10× on Chinese text and about 30× on mixed text.
- **Only `Walk` and the `Append` methods of this library and `Walk` of BobuSumisu find all matches without allocating**.

### Which one to choose

| You need | Choose |
|---|---|
| Chinese, mixed or other multilingual text; character positions; frequent rebuilds; a balance of search speed, build speed and memory | This library |
| The fastest search with a large English dictionary that is rarely rebuilt | coregx, or RRethy if memory is tighter |
| The least memory, and slower searches are acceptable | china-tjj |
| Only which words occur, with a few dozen English words | cloudflare (`MatchThreadSafe` for concurrent use) |
| Byte-wise matching of binary data without allocating | `Walk` of BobuSumisu |

## API

| Library | All overlapping matches | Positions | Any match? | Buffer reuse | Concurrent searches | License |
|---|---|---|---|---|---|---|
| This library | `Walk`, `SearchIndexed`, `Search` | bytes with `Walk`, characters with `SearchIndexed` | `Match` | `Walk` callback, `SearchAppend`, `SearchIndexedAppend` | safe | MIT |
| [coregx](https://github.com/coregx/ahocorasick) | `FindAllOverlapping` | bytes | `IsMatch` | none | safe | MIT |
| [china-tjj](https://github.com/china-tjj/ahocorasick) | `MatchAll` | bytes | `MatchFirst` | `MatchIter` callback, a few allocations per search | safe | MIT |
| [RRethy](https://github.com/RRethy/ahocorasick) | `FindAllString`, `FindAllByteSlice` | bytes | none | none | safe | MIT |
| [cloudflare](https://github.com/cloudflare/ahocorasick) | **none**, `Match` only returns the distinct pattern numbers | none | `Contains` | none | `Match` is not safe, `MatchThreadSafe` is | BSD-3 |
| [BobuSumisu](https://github.com/BobuSumisu/aho-corasick) | `Match`, `Walk` | bytes | `MatchFirst` | `Walk` callback, `ReleaseMatches` | safe | MIT |
| [petar-dambovaliev](https://github.com/petar-dambovaliev/aho-corasick) | `IterOverlapping`, requires `StandardMatch` | bytes | `Iter().Next()` | iterator, still allocates for every match | safe | MIT |
| [anknown](https://github.com/anknown/ahocorasick) | `MultiPatternSearch`, takes only `[]rune` | characters | same function with `true` as the second argument | none | safe | MIT |
| [gansidui](https://github.com/gansidui/ahocorasick) | `Match` | bytes, end position only | none | none | safe | MIT |
| [iohub](https://github.com/iohub/ahocorasick) | `Match` with `NextMatchItem` | bytes, only the position of the last byte and the length | none | `Release` returns objects to a pool | safe | **GPL-2.0** |

- "Safe" means that 8 goroutines sharing one built matcher ran without reports from the race detector.
- petar-dambovaliev and coregx also support non-overlapping matching such as leftmost-first; petar-dambovaliev also offers replacement, case-insensitive and whole-word matching. This library has none of these.
- china-tjj also supports prefix matching, reporting each word only once, and saving to and loading from a file. This library has none of these.
- The `go.mod` of iohub declares a different module name, so a plain `go get` fails and a `replace` is needed, see [go.mod](go.mod).

## Correctness

The expected results come from a naive algorithm that does not use an automaton. Each kind of input was tested with 5,000 random cases. The five datasets of the performance tests below (about 26,000 matches in total) were checked as well; all 10 libraries are correct on them.

| Input | Result |
|---|---|
| Valid UTF-8, plain ASCII | All correct |
| Patterns made of whitespace only | iohub ignores them silently; the others are correct |
| NUL bytes | iohub fails in a few cases (10 of 5,000), for example it panics for the patterns `b`, `a`, `baa` when the text contains NUL; the others are correct |
| Duplicate patterns | All find them. petar-dambovaliev, gansidui, coregx and RRethy report each occurrence twice, the others once |
| Empty patterns | Ignored by this library, cloudflare, BobuSumisu, gansidui, iohub and china-tjj; petar-dambovaliev reports an empty match at every position; coregx returns an error when building; anknown and RRethy panic when building |
| Invalid UTF-8 | This library and anknown compare characters and treat every invalid byte as U+FFFD, so invalid bytes match each other; gansidui returns wrong positions; the others match the exact bytes |

Mind the last row: **do not use this library if patterns or texts are arbitrary binary data**, because different invalid bytes are treated as the same character.

## Performance

### Method

Apple M3, 24 GB of memory, macOS, Go 1.26.8. Every library and dataset ran in a process of its own, for 7 rounds with a different order in each round. One iteration processes the whole text.

| Dataset | Patterns | Text |
|---|---|---|
| small | 10 English words | 1 line of about 190 characters |
| zh | more than 100 Chinese words | 200 lines of about 200 characters |
| mixed | 220 Chinese, English and mixed words such as `卡拉OK` | 200 lines of about 200 characters, about half of them Chinese |
| large | 50,000 random English words | 2,000 lines of about 200 characters |
| wide | 10,000 words that share their first character | 200 lines of 200 characters |

The ratios below are relative to this library (ClarkThan) = 1, lower is faster. They are geometric means over the five datasets.

### Relative time, medians of 7 runs

| Library | Build | Find all | Find all, fewest allocations | Any match? | Find all, no matches | Any match?, no matches |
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

### Relative time, minimums of 7 runs

| Library | Build | Find all | Find all, fewest allocations | Any match? | Find all, no matches | Any match?, no matches |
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

### Reading the numbers

- **(max − min) / median of each time: median 5%, 90% are within 22%**. The machine was running other work during the measurements. Times with 50,000 words vary most, and libraries with large tables and many random accesses are affected more. That is why the minimums are given as well; both lead to the same main conclusions. Do not read anything into differences under 20%.
- **"Find all" is not equivalent for cloudflare**: it reports each word only once and without a position, which is less work.
- **The times of anknown include converting `string` to `[]rune`**, because it takes only `[]rune`. The `[]byte` that other libraries need was converted beforehand and is not timed.
- petar-dambovaliev was measured with the default NFA and with `DFA: true`. china-tjj was measured with its defaults and, as china-tjj-fast, with both `WithOutputLink` and `WithFastBuild`.
- coregx is slow at checking for any match in Chinese and mixed text, most likely because of its prefilter: every time it returns to the start state it searches for each possible first byte in turn, so more first bytes and more frequent hits make it slower. `SetPrefilter(false)` has no effect in v0.3.1, the code never reads that option.
- "Fewest allocations" refers to `SearchIndexedAppend` of this library (`Walk` was not measured separately), `Walk` of BobuSumisu, and iterating without collecting for petar-dambovaliev and china-tjj. The other libraries have no such method.

## Detailed results

Each cell shows the median time, the bytes allocated and the number of allocations per operation.

### Build

| Library | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 1.08 µs, 2.62 KB, 17 allocs | 21.3 µs, 76.2 KB, 27 allocs | 31.5 µs, 94.8 KB, 28 allocs | 19.6 ms, 14.1 MB, 37 allocs | 531 µs, 1.4 MB, 31 allocs |
| coregx | 4.66 µs, 19.2 KB, 83 allocs | 472 µs, 1.34 MB, 1,586 allocs | 1.02 ms, 2.28 MB, 2,277 allocs | 148 ms, 189 MB, 389,075 allocs | 3.13 ms, 12.5 MB, 30,375 allocs |
| china-tjj | 1.31 µs, 584 B, 12 allocs | 29.7 µs, 6.07 KB, 12 allocs | 49.6 µs, 11.3 KB, 12 allocs | 33.7 ms, 4.19 MB, 12 allocs | 855 µs, 220 KB, 36 allocs |
| china-tjj-fast | 1.28 µs, 792 B, 14 allocs | 26.6 µs, 16.8 KB, 28 allocs | 46.8 µs, 28.9 KB, 28 allocs | 25.1 ms, 12.6 MB, 4,279 allocs | 1.04 ms, 752 KB, 120 allocs |
| RRethy | 11.1 µs, 99.6 KB, 61 allocs | 64.1 µs, 119 KB, 1,438 allocs | 90.3 µs, 132 KB, 2,047 allocs | 35.1 ms, 123 MB, 340,619 allocs | 830 µs, 4.24 MB, 21,015 allocs |
| cloudflare | 34.1 µs, 183 KB, 100 allocs | 967 µs, 7.47 MB, 2,966 allocs | 1.34 ms, 9.92 MB, 4,204 allocs | 844 ms, 1.79 GB, 702,803 allocs | 9.08 ms, 252 MB, 40,667 allocs |
| BobuSumisu | 139 µs, 92 KB, 126 allocs | 6.01 ms, 2.96 MB, 3,731 allocs | 10.5 ms, 4.2 MB, 5,244 allocs | 3.58 s, 681 MB, 820,499 allocs | 26.9 ms, 23.7 MB, 23,250 allocs |
| petar-nfa | 9.57 µs, 33 KB, 147 allocs | 154 µs, 406 KB, 4,100 allocs | 248 µs, 704 KB, 5,745 allocs | 107 ms, 130 MB, 949,739 allocs | 1.97 ms, 4.84 MB, 42,697 allocs |
| petar-dfa | 118 µs, 167 KB, 10,925 allocs | 5.47 ms, 6.65 MB, 442,855 allocs | 9.15 ms, 10.3 MB, 724,305 allocs | 1.04 s, 1.4 GB, 83,059,862 allocs | 39 ms, 54.4 MB, 3,449,922 allocs |
| anknown | 8.07 µs, 30 KB, 278 allocs | 400 µs, 4.3 MB, 3,154 allocs | 337 µs, 2.9 MB, 5,676 allocs | 85 ms, 135 MB, 1,739,675 allocs | 2.75 ms, 8.8 MB, 90,197 allocs |
| gansidui | 4.43 µs, 8.77 KB, 140 allocs | 64.8 µs, 112 KB, 1,738 allocs | 132 µs, 215 KB, 3,351 allocs | 106 ms, 72.1 MB, 1,109,354 allocs | 1.12 ms, 1.87 MB, 30,091 allocs |
| iohub | 5.66 µs, 34.6 KB, 117 allocs | 108 µs, 247 KB, 3,708 allocs | 145 µs, 291 KB, 5,217 allocs | 32.9 ms, 62.2 MB, 871,251 allocs | 2.15 ms, 3.38 MB, 31,780 allocs |

### Find all matches

| Library | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 722 ns, 960 B, 4 allocs | 167 µs, 24.8 KB, 294 allocs | 222 µs, 15.5 KB, 236 allocs | 10.9 ms, 510 KB, 4,421 allocs | 402 µs, 399 KB, 1,001 allocs |
| coregx | 409 ns, 1.49 KB, 5 allocs | 223 µs, 45 KB, 456 allocs | 144 µs, 29 KB, 356 allocs | 3.22 ms, 860 KB, 6,416 allocs | 382 µs, 608 KB, 1,201 allocs |
| china-tjj | 2.12 µs, 2.72 KB, 6 allocs | 914 µs, 84.3 KB, 638 allocs | 852 µs, 56.4 KB, 517 allocs | 15.5 ms, 1.57 MB, 8,415 allocs | 870 µs, 1.16 MB, 1,399 allocs |
| china-tjj-fast | 1.92 µs, 2.72 KB, 6 allocs | 899 µs, 84.3 KB, 638 allocs | 801 µs, 56.4 KB, 517 allocs | 13.7 ms, 1.57 MB, 8,415 allocs | 794 µs, 1.16 MB, 1,399 allocs |
| RRethy | 855 ns, 1.22 KB, 27 allocs | 362 µs, 37.4 KB, 1,084 allocs | 261 µs, 26.4 KB, 830 allocs | 4.97 ms, 669 KB, 17,370 allocs | 546 µs, 509 KB, 10,673 allocs |
| cloudflare | 328 ns, 192 B, 2 allocs | 262 µs, 9.26 KB, 215 allocs | 187 µs, 6.17 KB, 204 allocs | 26 ms, 195 KB, 2,569 allocs | 492 µs, 193 KB, 801 allocs |
| BobuSumisu | 1.27 µs, 1.49 KB, 32 allocs | 314 µs, 56.9 KB, 1,914 allocs | 211 µs, 41.5 KB, 1,545 allocs | 15.4 ms, 951 KB, 27,223 allocs | 822 µs, 606 KB, 11,673 allocs |
| petar-nfa | 2.12 µs, 2.19 KB, 31 allocs | 1.12 ms, 91.4 KB, 1,722 allocs | 823 µs, 69.2 KB, 1,363 allocs | 19.2 ms, 1.47 MB, 25,222 allocs | 2.14 ms, 870 KB, 11,473 allocs |
| petar-dfa | 2.14 µs, 2.54 KB, 75 allocs | 446 µs, 108 KB, 3,834 allocs | 307 µs, 82.4 KB, 3,023 allocs | 8.26 ms, 1.74 MB, 58,822 allocs | 1.38 ms, 1.03 MB, 31,617 allocs |
| anknown | 2.41 µs, 2.04 KB, 31 allocs | 511 µs, 224 KB, 1,718 allocs | 684 µs, 211 KB, 1,354 allocs | 13.1 ms, 2.57 MB, 25,222 allocs | 886 µs, 699 KB, 11,473 allocs |
| gansidui | 2.58 µs, 832 B, 27 allocs | 496 µs, 23.3 KB, 1,084 allocs | 977 µs, 16.2 KB, 830 allocs | 29.3 ms, 432 KB, 17,370 allocs | 895 µs, 351 KB, 10,673 allocs |
| iohub | 1.08 µs, 1.26 KB, 25 allocs | 431 µs, 46.7 KB, 1,080 allocs | 341 µs, 34.4 KB, 837 allocs | 8.59 ms, 752 KB, 16,807 allocs | 786 µs, 478 KB, 10,072 allocs |

### Find all matches, with the method that allocates least

| Library | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 627 ns, 0 B, 0 allocs | 161 µs, 0 B, 0 allocs | 216 µs, 0 B, 0 allocs | 10.5 ms, 0 B, 0 allocs | 363 µs, 0 B, 0 allocs |
| china-tjj | 1.84 µs, 72 B, 3 allocs | 889 µs, 14.4 KB, 600 allocs | 838 µs, 14.4 KB, 600 allocs | 15.1 ms, 144 KB, 6,000 allocs | 728 µs, 14.4 KB, 600 allocs |
| china-tjj-fast | 1.6 µs, 72 B, 3 allocs | 878 µs, 14.4 KB, 600 allocs | 787 µs, 14.4 KB, 600 allocs | 13.3 ms, 144 KB, 6,000 allocs | 655 µs, 14.4 KB, 600 allocs |
| BobuSumisu | 368 ns, 0 B, 0 allocs | 257 µs, 0 B, 0 allocs | 171 µs, 0 B, 0 allocs | 14.6 ms, 0 B, 0 allocs | 413 µs, 0 B, 0 allocs |
| petar-nfa | 1.96 µs, 704 B, 26 allocs | 1.1 ms, 46.7 KB, 1,280 allocs | 810 µs, 40.9 KB, 1,037 allocs | 18.7 ms, 611 KB, 18,807 allocs | 2.04 ms, 263 KB, 10,272 allocs |
| petar-dfa | 1.92 µs, 1.06 KB, 70 allocs | 427 µs, 63.6 KB, 3,392 allocs | 292 µs, 54.2 KB, 2,697 allocs | 8.36 ms, 880 KB, 52,407 allocs | 1.29 ms, 424 KB, 30,416 allocs |

### Any match? (text with matches)

| Library | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 11.6 ns, 0 B, 0 allocs | 39 µs, 0 B, 0 allocs | 59.8 µs, 0 B, 0 allocs | 1.21 ms, 0 B, 0 allocs | 5.25 µs, 0 B, 0 allocs |
| coregx | 21.3 ns, 0 B, 0 allocs | 381 µs, 0 B, 0 allocs | 2 ms, 0 B, 0 allocs | 639 µs, 0 B, 0 allocs | 7.31 µs, 0 B, 0 allocs |
| china-tjj | 34 ns, 0 B, 0 allocs | 208 µs, 0 B, 0 allocs | 252 µs, 0 B, 0 allocs | 1.98 ms, 0 B, 0 allocs | 14.7 µs, 0 B, 0 allocs |
| china-tjj-fast | 27.5 ns, 0 B, 0 allocs | 208 µs, 0 B, 0 allocs | 237 µs, 0 B, 0 allocs | 1.68 ms, 0 B, 0 allocs | 13.7 µs, 0 B, 0 allocs |
| cloudflare | 5.3 ns, 0 B, 0 allocs | 59.5 µs, 0 B, 0 allocs | 53 µs, 0 B, 0 allocs | 1.5 ms, 0 B, 0 allocs | 5.82 µs, 0 B, 0 allocs |
| BobuSumisu | 21.5 ns, 32 B, 1 allocs | 72.6 µs, 6.27 KB, 196 allocs | 59.9 µs, 6.11 KB, 191 allocs | 1.38 ms, 64 KB, 2,000 allocs | 11.3 µs, 6.4 KB, 200 allocs |
| petar-nfa | 76.2 ns, 144 B, 4 allocs | 290 µs, 28.7 KB, 796 allocs | 263 µs, 28.6 KB, 791 allocs | 2.35 ms, 288 KB, 8,000 allocs | 48.5 µs, 28.8 KB, 800 allocs |
| petar-dfa | 110 ns, 168 B, 7 allocs | 114 µs, 33.5 KB, 1,396 allocs | 98.6 µs, 33.4 KB, 1,391 allocs | 786 µs, 336 KB, 14,000 allocs | 34.4 µs, 33.6 KB, 1,400 allocs |
| anknown | 278 ns, 808 B, 3 allocs | 277 µs, 187 KB, 592 allocs | 320 µs, 187 KB, 582 allocs | 2.12 ms, 1.87 MB, 6,000 allocs | 216 µs, 187 KB, 600 allocs |

### Find all matches (text without matches)

| Library | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 552 ns, 0 B, 0 allocs | 180 µs, 0 B, 0 allocs | 221 µs, 0 B, 0 allocs | 11.2 ms, 0 B, 0 allocs | 224 µs, 0 B, 0 allocs |
| coregx | 284 ns, 0 B, 0 allocs | 199 µs, 0 B, 0 allocs | 129 µs, 0 B, 0 allocs | 2.73 ms, 0 B, 0 allocs | 224 µs, 0 B, 0 allocs |
| china-tjj | 1.75 µs, 0 B, 0 allocs | 893 µs, 0 B, 0 allocs | 841 µs, 0 B, 0 allocs | 15.1 ms, 0 B, 0 allocs | 556 µs, 0 B, 0 allocs |
| china-tjj-fast | 1.55 µs, 0 B, 0 allocs | 874 µs, 0 B, 0 allocs | 788 µs, 0 B, 0 allocs | 13.4 ms, 0 B, 0 allocs | 508 µs, 0 B, 0 allocs |
| RRethy | 419 ns, 0 B, 0 allocs | 360 µs, 0 B, 0 allocs | 249 µs, 0 B, 0 allocs | 4.45 ms, 0 B, 0 allocs | 223 µs, 0 B, 0 allocs |
| cloudflare | 228 ns, 0 B, 0 allocs | 268 µs, 0 B, 0 allocs | 182 µs, 0 B, 0 allocs | 25.8 ms, 0 B, 0 allocs | 297 µs, 0 B, 0 allocs |
| BobuSumisu | 382 ns, 24 B, 1 allocs | 262 µs, 4.8 KB, 200 allocs | 169 µs, 4.8 KB, 200 allocs | 13.6 ms, 48.3 KB, 2,000 allocs | 314 µs, 4.81 KB, 200 allocs |
| petar-nfa | 1.55 µs, 128 B, 2 allocs | 1.09 ms, 25.6 KB, 400 allocs | 790 µs, 25.6 KB, 400 allocs | 18.8 ms, 256 KB, 4,000 allocs | 1.65 ms, 25.6 KB, 400 allocs |
| petar-dfa | 630 ns, 144 B, 4 allocs | 368 µs, 28.8 KB, 800 allocs | 248 µs, 28.8 KB, 800 allocs | 4.65 ms, 288 KB, 8,000 allocs | 605 µs, 28.8 KB, 800 allocs |
| anknown | 1.87 µs, 768 B, 1 allocs | 505 µs, 179 KB, 200 allocs | 665 µs, 179 KB, 200 allocs | 12.3 ms, 1.79 MB, 2,000 allocs | 509 µs, 179 KB, 200 allocs |
| gansidui | 2.4 µs, 0 B, 0 allocs | 524 µs, 0 B, 0 allocs | 966 µs, 0 B, 0 allocs | 28.8 ms, 0 B, 0 allocs | 487 µs, 0 B, 0 allocs |
| iohub | 416 ns, 16 B, 1 allocs | 420 µs, 3.67 KB, 200 allocs | 326 µs, 3.56 KB, 200 allocs | 7.35 ms, 41.5 KB, 2,000 allocs | 278 µs, 3.51 KB, 200 allocs |

### Any match? (text without matches)

| Library | small | zh | mixed | large | wide |
|---|---|---|---|---|---|
| ClarkThan | 483 ns, 0 B, 0 allocs | 170 µs, 0 B, 0 allocs | 197 µs, 0 B, 0 allocs | 10.5 ms, 0 B, 0 allocs | 200 µs, 0 B, 0 allocs |
| coregx | 706 ns, 0 B, 0 allocs | 1.71 ms, 0 B, 0 allocs | 5.83 ms, 0 B, 0 allocs | 3.17 ms, 0 B, 0 allocs | 240 µs, 0 B, 0 allocs |
| china-tjj | 1.76 µs, 0 B, 0 allocs | 891 µs, 0 B, 0 allocs | 837 µs, 0 B, 0 allocs | 15.3 ms, 0 B, 0 allocs | 557 µs, 0 B, 0 allocs |
| china-tjj-fast | 1.55 µs, 0 B, 0 allocs | 874 µs, 0 B, 0 allocs | 785 µs, 0 B, 0 allocs | 13.6 ms, 0 B, 0 allocs | 506 µs, 0 B, 0 allocs |
| cloudflare | 233 ns, 0 B, 0 allocs | 293 µs, 0 B, 0 allocs | 193 µs, 0 B, 0 allocs | 30.7 ms, 0 B, 0 allocs | 385 µs, 0 B, 0 allocs |
| BobuSumisu | 345 ns, 0 B, 0 allocs | 258 µs, 0 B, 0 allocs | 164 µs, 0 B, 0 allocs | 13.5 ms, 0 B, 0 allocs | 302 µs, 0 B, 0 allocs |
| petar-nfa | 1.52 µs, 120 B, 3 allocs | 1.08 ms, 24 KB, 600 allocs | 784 µs, 24 KB, 600 allocs | 18.5 ms, 240 KB, 6,000 allocs | 1.62 ms, 24 KB, 600 allocs |
| petar-dfa | 641 ns, 144 B, 6 allocs | 368 µs, 28.8 KB, 1,200 allocs | 247 µs, 28.8 KB, 1,200 allocs | 4.5 ms, 288 KB, 12,000 allocs | 605 µs, 28.8 KB, 1,200 allocs |
| anknown | 1.84 µs, 768 B, 1 allocs | 504 µs, 179 KB, 200 allocs | 658 µs, 179 KB, 200 allocs | 12.1 ms, 1.79 MB, 2,000 allocs | 504 µs, 179 KB, 200 allocs |

### Heap memory held after building

| Library | small | zh | mixed | large | wide |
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

### Peak memory of the process while building

| Library | small | zh | mixed | large | wide |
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

Memory held is subject to a few KB of noise, so values below 10 KB are not listed. Peak memory includes about 6 MB that every process needs.

Not included: [go-ego/cedar](https://github.com/go-ego/cedar), which is a double-array trie without Aho-Corasick search, and [TheFutureIsOurs](https://github.com/TheFutureIsOurs/ahocorasick), which reports only the longest word at each end position, so its results are not comparable.

## Reproducing the results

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
python3 summarize.py results.json en
```

This is a separate Go module, so its dependencies do not become dependencies of the library. The versions of all libraries are pinned in [go.mod](go.mod), and the raw data is in [results.json](results.json).

// Package benchmarks 对比本库与其他 Go 版 Aho-Corasick 实现的正确性和性能。
package benchmarks

import (
	"unicode/utf8"

	bobu "github.com/BobuSumisu/aho-corasick"
	ours "github.com/ClarkThan/ahocorasick"
	anknown "github.com/anknown/ahocorasick"
	tjj "github.com/china-tjj/ahocorasick"
	cloudflare "github.com/cloudflare/ahocorasick"
	coregx "github.com/coregx/ahocorasick"
	iohub "github.com/eugene-fedorenko/ahocorasick"
	gansidui "github.com/gansidui/ahocorasick"
	petar "github.com/petar-dambovaliev/aho-corasick"
	rrethy "github.com/rrethy/ahocorasick"
)

// Hit 是一次命中，Start、End 是字节偏移，Text 是库报告的模式串。
type Hit struct {
	Start, End int
	Text       string
}

// Workloads 里的函数各处理一遍全部文本，返回命中总数；库没有对应接口时为 nil。
// 文本事先转换成各库接口要求的类型，转换不计时。
type Workloads struct {
	FindAll func() int // 取回全部重叠命中
	Reuse   func() int // 同上，用该库最省分配的接口
	IsMatch func() int // 只判断是否命中，返回命中的行数
}

// Matcher 是构建好的匹配器。
type Matcher struct {
	Hits    func(text string) []Hit // 用于核对正确性，cloudflare 没有位置，为 nil
	Set     func(text string) []string
	IsMatch func(text string) bool
	Load    func(lines []string) Workloads
	Keep    any // 测常驻内存时保持引用
}

// Engine 是一个待比较的实现。
type Engine struct {
	Name  string
	Build func(patterns []string) (Matcher, error)
}

// Engines 列出全部实现，本库在最前。
var Engines = []Engine{
	{"ClarkThan", buildOurs},
	{"cloudflare", buildCloudflare},
	{"petar-nfa", func(p []string) (Matcher, error) { return buildPetar(p, false) }},
	{"petar-dfa", func(p []string) (Matcher, error) { return buildPetar(p, true) }},
	{"anknown", buildAnknown},
	{"BobuSumisu", buildBobu},
	{"gansidui", buildGansidui},
	{"iohub", buildIohub},
	{"coregx", buildCoregx},
	{"china-tjj", func(p []string) (Matcher, error) { return buildTjj(p) }},
	{"china-tjj-fast", func(p []string) (Matcher, error) {
		return buildTjj(p, tjj.WithOutputLink(), tjj.WithFastBuild())
	}},
	{"RRethy", buildRRethy},
}

func toBytes(lines []string) [][]byte {
	out := make([][]byte, len(lines))
	for i, line := range lines {
		out[i] = []byte(line)
	}
	return out
}

// each 把单行函数变成处理全部行的函数。
func each[T any](lines []T, count func(T) int) func() int {
	return func() int {
		n := 0
		for _, line := range lines {
			n += count(line)
		}
		return n
	}
}

func eachBool[T any](lines []T, match func(T) bool) func() int {
	return each(lines, func(line T) int {
		if match(line) {
			return 1
		}
		return 0
	})
}

// runeOffsets 返回每个字符的起始字节偏移，末尾附总长。
func runeOffsets(text string) []int {
	offsets := make([]int, 0, len(text)+1)
	for i := range text {
		offsets = append(offsets, i)
	}
	return append(offsets, len(text))
}

func buildOurs(patterns []string) (Matcher, error) {
	m := ours.NewMatcher()
	m.BuildWithPatterns(patterns)
	return Matcher{
		Keep:    m,
		IsMatch: m.Match,
		Hits: func(text string) []Hit {
			offsets, words := runeOffsets(text), m.Search(text)
			var hits []Hit
			for i, h := range m.SearchIndexed(text) {
				hits = append(hits, Hit{offsets[h.Start], offsets[h.Start+h.Len], words[i]})
			}
			return hits
		},
		Load: func(lines []string) Workloads {
			var buf []ours.Hit
			return Workloads{
				FindAll: each(lines, func(s string) int { return len(m.SearchIndexed(s)) }),
				Reuse: each(lines, func(s string) int {
					buf = m.SearchIndexedAppend(s, buf[:0])
					return len(buf)
				}),
				IsMatch: eachBool(lines, m.Match),
			}
		},
	}, nil
}

func buildCloudflare(patterns []string) (Matcher, error) {
	m := cloudflare.NewStringMatcher(patterns)
	return Matcher{
		Keep:    m,
		IsMatch: func(text string) bool { return m.Contains([]byte(text)) },
		Set: func(text string) []string {
			var words []string
			for _, i := range m.Match([]byte(text)) {
				words = append(words, patterns[i])
			}
			return words
		},
		Load: func(lines []string) Workloads {
			data := toBytes(lines)
			return Workloads{
				FindAll: each(data, func(b []byte) int { return len(m.Match(b)) }), // 每个模式串只报一次
				IsMatch: eachBool(data, m.Contains),
			}
		},
	}, nil
}

func buildPetar(patterns []string, dfa bool) (Matcher, error) {
	builder := petar.NewAhoCorasickBuilder(petar.Opts{MatchKind: petar.StandardMatch, DFA: dfa})
	m := builder.Build(patterns)
	isMatch := func(b []byte) bool { return m.IterByte(b).Next() != nil }
	return Matcher{
		Keep:    m,
		IsMatch: func(text string) bool { return isMatch([]byte(text)) },
		Hits: func(text string) []Hit {
			var hits []Hit
			it := m.IterOverlapping(text)
			for h := it.Next(); h != nil; h = it.Next() {
				hits = append(hits, Hit{h.Start(), h.End(), patterns[h.Pattern()]})
			}
			return hits
		},
		Load: func(lines []string) Workloads {
			data := toBytes(lines)
			return Workloads{
				// 重叠命中只有迭代器接口，这里照常把结果收集成切片
				FindAll: each(data, func(b []byte) int {
					var hits []petar.Match
					it := m.IterOverlappingByte(b)
					for h := it.Next(); h != nil; h = it.Next() {
						hits = append(hits, *h)
					}
					return len(hits)
				}),
				Reuse: each(data, func(b []byte) int {
					n, it := 0, m.IterOverlappingByte(b)
					for it.Next() != nil {
						n++
					}
					return n
				}),
				IsMatch: eachBool(data, isMatch),
			}
		},
	}, nil
}

func buildAnknown(patterns []string) (Matcher, error) {
	words := make([][]rune, len(patterns))
	for i, p := range patterns {
		words[i] = []rune(p)
	}
	m := new(anknown.Machine)
	if err := m.Build(words); err != nil {
		return Matcher{}, err
	}
	return Matcher{
		Keep:    m,
		IsMatch: func(text string) bool { return len(m.MultiPatternSearch([]rune(text), true)) > 0 },
		Hits: func(text string) []Hit {
			offsets := runeOffsets(text)
			var hits []Hit
			for _, t := range m.MultiPatternSearch([]rune(text), false) {
				hits = append(hits, Hit{offsets[t.Pos], offsets[t.Pos+len(t.Word)], string(t.Word)})
			}
			return hits
		},
		Load: func(lines []string) Workloads {
			return Workloads{
				// 接口只收 []rune，而 Go 的文本通常是 string，所以转换计入耗时
				FindAll: each(lines, func(s string) int { return len(m.MultiPatternSearch([]rune(s), false)) }),
				IsMatch: eachBool(lines, func(s string) bool { return len(m.MultiPatternSearch([]rune(s), true)) > 0 }),
			}
		},
	}, nil
}

func buildBobu(patterns []string) (Matcher, error) {
	m := bobu.NewTrieBuilder().AddStrings(patterns).Build()
	return Matcher{
		Keep:    m,
		IsMatch: func(text string) bool { return m.MatchFirstString(text) != nil },
		Hits: func(text string) []Hit {
			var hits []Hit
			for _, h := range m.MatchString(text) {
				start := int(h.Pos())
				hits = append(hits, Hit{start, start + len(h.Match()), patterns[h.Pattern()]})
			}
			return hits
		},
		Load: func(lines []string) Workloads {
			data := toBytes(lines)
			return Workloads{
				FindAll: each(data, func(b []byte) int { return len(m.Match(b)) }),
				Reuse: each(data, func(b []byte) int {
					n := 0
					m.Walk(b, func(_, _, _ uint32) bool { n++; return true })
					return n
				}),
				IsMatch: eachBool(data, func(b []byte) bool { return m.MatchFirst(b) != nil }),
			}
		},
	}, nil
}

func buildGansidui(patterns []string) (Matcher, error) {
	m := gansidui.BuildNewMatcher(patterns)
	return Matcher{
		Keep: m,
		Hits: func(text string) []Hit {
			var hits []Hit
			for _, t := range m.Match(text) {
				p := patterns[t.Index]
				hits = append(hits, Hit{t.EndPosition - len(p), t.EndPosition, p})
			}
			return hits
		},
		Load: func(lines []string) Workloads {
			return Workloads{FindAll: each(lines, func(s string) int { return len(m.Match(s)) })}
		},
	}, nil
}

func buildIohub(patterns []string) (Matcher, error) {
	m := iohub.NewMatcher()
	for i, p := range patterns {
		m.Insert([]byte(p), i)
	}
	m.Compile()
	return Matcher{
		Keep: m,
		Hits: func(text string) []Hit {
			data := []byte(text)
			resp := m.Match(data)
			defer resp.Release()
			var hits []Hit
			for resp.HasNext() {
				for _, t := range resp.NextMatchItem(data) {
					hits = append(hits, Hit{t.At - t.KLen + 1, t.At + 1, patterns[t.Value.(int)]})
				}
			}
			return hits
		},
		Load: func(lines []string) Workloads {
			return Workloads{FindAll: each(toBytes(lines), func(b []byte) int {
				n, resp := 0, m.Match(b)
				for resp.HasNext() {
					n += len(resp.NextMatchItem(b))
				}
				resp.Release()
				return n
			})}
		},
	}, nil
}

func buildCoregx(patterns []string) (Matcher, error) {
	m, err := coregx.NewBuilder().AddStrings(patterns).Build()
	if err != nil {
		return Matcher{}, err
	}
	return Matcher{
		Keep:    m,
		IsMatch: func(text string) bool { return m.IsMatch([]byte(text)) },
		Hits: func(text string) []Hit {
			var hits []Hit
			for _, h := range m.FindAllOverlapping([]byte(text)) {
				hits = append(hits, Hit{h.Start, h.End, patterns[h.PatternID]})
			}
			return hits
		},
		Load: func(lines []string) Workloads {
			data := toBytes(lines)
			return Workloads{
				FindAll: each(data, func(b []byte) int { return len(m.FindAllOverlapping(b)) }),
				IsMatch: eachBool(data, m.IsMatch),
			}
		},
	}, nil
}

func buildTjj(patterns []string, options ...tjj.Option) (Matcher, error) {
	m := tjj.NewAcAutomaton(patterns, options...)
	isMatch := func(text string) bool {
		_, ok := m.MatchFirst(text)
		return ok
	}
	return Matcher{
		Keep:    m,
		IsMatch: isMatch,
		Hits: func(text string) []Hit {
			var hits []Hit
			for _, h := range m.MatchAll(text) {
				hits = append(hits, Hit{h.StartIdx, h.EndIdx, h.Term})
			}
			return hits
		},
		Load: func(lines []string) Workloads {
			return Workloads{
				FindAll: each(lines, func(s string) int { return len(m.MatchAll(s)) }),
				Reuse: each(lines, func(s string) int {
					n := 0
					m.MatchIter(s)(func(tjj.MatchResult) bool { n++; return true })
					return n
				}),
				IsMatch: eachBool(lines, isMatch),
			}
		},
	}, nil
}

func buildRRethy(patterns []string) (Matcher, error) {
	m := rrethy.CompileStrings(patterns)
	return Matcher{
		Keep: m,
		Hits: func(text string) []Hit {
			var hits []Hit
			for _, h := range m.FindAllString(text) {
				hits = append(hits, Hit{h.Index, h.Index + len(h.Word), string(h.Word)})
			}
			return hits
		},
		Load: func(lines []string) Workloads {
			return Workloads{FindAll: each(toBytes(lines), func(b []byte) int { return len(m.FindAllByteSlice(b)) })}
		},
	}, nil
}

// hasRunePrefix 按字符比较，非法 UTF-8 的每个字节都当作 U+FFFD，这是 for range 的语义。
func hasRunePrefix(text, pattern string) (int, bool) {
	at := 0
	for _, want := range pattern {
		got, size := utf8.DecodeRuneInString(text[at:])
		if size == 0 || got != want {
			return 0, false
		}
		at += size
	}
	return at, true
}

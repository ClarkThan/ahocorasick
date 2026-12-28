package ahocorasick

import (
	"math/rand"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// naive 用暴力法列出全部命中：按结束位置从左到右，同一位置从长到短，与 AC 的输出顺序一致。
func naive(patterns []string, text string) (words []string, hits []Hit) {
	set, longest := map[string]bool{}, 0
	for _, p := range patterns {
		runes := []rune(p)
		set[string(runes)] = true
		if len(runes) > longest {
			longest = len(runes)
		}
	}
	chars := []rune(text)
	for end := 1; end <= len(chars); end++ {
		start := end - longest
		if start < 0 {
			start = 0
		}
		for ; start < end; start++ {
			if w := string(chars[start:end]); set[w] {
				words = append(words, w)
				hits = append(hits, Hit{Start: start, Len: end - start})
			}
		}
	}
	return words, hits
}

func assertSame(t *testing.T, m *Matcher, patterns []string, text string) {
	t.Helper()
	words, hits := naive(patterns, text)
	if got := m.Search(text); !reflect.DeepEqual(got, words) {
		t.Fatalf("Search(%q) with %q\n got %q\nwant %q", text, patterns, got, words)
	}
	if got := m.SearchIndexed(text); !reflect.DeepEqual(got, hits) {
		t.Fatalf("SearchIndexed(%q) with %q\n got %v\nwant %v", text, patterns, got, hits)
	}
	if got := m.Match(text); got != (len(hits) > 0) {
		t.Fatalf("Match(%q) with %q = %v", text, patterns, got)
	}
	if got, want := walkAll(m, text), byteMatches(words, hits, text); !reflect.DeepEqual(got, want) {
		t.Fatalf("Walk(%q) with %q\n got %q\nwant %q", text, patterns, got, want)
	}
}

func randomWord(rng *rand.Rand, alphabet []string, maxLen int) string {
	var b strings.Builder
	for n := 1 + rng.Intn(maxLen); n > 0; n-- {
		b.WriteString(alphabet[rng.Intn(len(alphabet))])
	}
	return b.String()
}

// 每加入一批模式串就重新构建一次，覆盖“构建后继续追加”的还原路径。
func TestRandomAgainstNaive(t *testing.T) {
	alphabets := map[string][]string{
		"ascii":   {"a", "b", "c"},
		"mixed":   {"a", "é", "中", "国", "😭"},
		"invalid": {"a", "\xff", "\xe4\xb8", "\uFFFD", "中"},
	}
	for name, alphabet := range alphabets {
		alphabet := alphabet
		t.Run(name, func(t *testing.T) {
			rng := rand.New(rand.NewSource(1))
			for round := 0; round < 200; round++ {
				m := NewMatcher()
				var patterns []string
				for batch := 0; batch < 3; batch++ {
					for i := 0; i < 4; i++ {
						p := randomWord(rng, alphabet, 4)
						patterns = append(patterns, p)
						m.AddPattern(p)
					}
					m.Build()
					assertSame(t, m, patterns, randomWord(rng, alphabet, 60))
				}
			}
		})
	}
}

// 根节点和内部节点都有上千个子节点，覆盖二分查找与各个平面的字符。
func TestWideBranches(t *testing.T) {
	var patterns []string
	for c := rune(0x4E00); c < 0x4E00+1500; c += 3 {
		patterns = append(patterns, string([]rune{c, 'x'}), string([]rune{'根', c}))
	}
	patterns = append(patterns, "\x00", "\u007f", "\U0010FFFF", "根😭")
	m := NewMatcher()
	m.BuildWithPatterns(patterns)
	var text strings.Builder
	for c := rune(0x4E00); c < 0x4E00+1500; c++ {
		text.WriteString("根" + string(c) + "x")
	}
	text.WriteString("\x00\u007f\U0010FFFF根😭\U0010FFFE")
	words, hits := m.Search(text.String()), m.SearchIndexed(text.String())
	if len(words) != 1004 || len(hits) != 1004 {
		t.Fatalf("expected 1004 matches, got %d and %d", len(words), len(hits))
	}
	if m.Match("乁y\U0010FFFE") {
		t.Fatal("should not match")
	}
}

// 子节点数落在每种查找方式的边界两侧；同一前缀还经由 fail 链到达，并在构建后跨过阈值。
func TestChildLookupLimits(t *testing.T) {
	for _, fan := range []int{1, linearLimit, linearLimit + 1, wideLimit, wideLimit + 1, 3 * wideLimit} {
		var patterns []string
		var text strings.Builder
		for i := 0; i < fan; i++ {
			c := string(rune(0x4E00 + 2*i))
			patterns = append(patterns, "根"+c, "树根"+c+"叶")
		}
		for i := -1; i <= 2*fan; i++ {
			c := string(rune(0x4E00 + i))
			text.WriteString("根" + c + "树根" + c + "叶树根" + c + "根")
		}
		m := NewMatcher()
		m.BuildWithPatterns(patterns)
		assertSame(t, m, patterns, text.String())

		extra := []string{"根甲", "根甲乙", "树根丙"}
		m.BuildWithPatterns(extra)
		assertSame(t, m, append(patterns, extra...), text.String()+"树根甲乙树根丙")
	}
}

func TestEmptyPattern(t *testing.T) {
	m := NewMatcher()
	m.BuildWithPatterns([]string{"", "a"})
	assertSame(t, m, []string{"a"}, "bab")
}

func TestAddAfterBuildRequiresRebuild(t *testing.T) {
	m := NewMatcher()
	m.BuildWithPatterns([]string{"foo"})
	m.Build() // 重复构建不改变结果
	if got := m.Search("foo bar"); !reflect.DeepEqual(got, []string{"foo"}) {
		t.Fatalf("got %q", got)
	}
	m.AddPattern("bar")
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic before rebuilding")
		}
	}()
	m.Match("foo bar")
}

func TestAppendKeepsExistingItems(t *testing.T) {
	m := NewMatcher()
	m.BuildWithPatterns([]string{"foo", "bar"})
	if got := m.SearchAppend("foo bar", []string{"seed"}); !reflect.DeepEqual(got, []string{"seed", "foo", "bar"}) {
		t.Fatalf("got %q", got)
	}
	want := []Hit{{9, 9}, {0, 3}, {4, 3}}
	if got := m.SearchIndexedAppend("foo bar", []Hit{{9, 9}}); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestConcurrentSearch(t *testing.T) {
	m := NewMatcher()
	m.BuildWithPatterns(zhSensitiveWords)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if got := m.Search("反社会分子，管制刀具"); len(got) != 2 {
					t.Errorf("got %q", got)
				}
			}
		}()
	}
	wg.Wait()
}

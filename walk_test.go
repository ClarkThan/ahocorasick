package ahocorasick

import (
	"reflect"
	"strings"
	"testing"
)

// byteMatches turns the hits of naive into what Walk should report.
func byteMatches(words []string, hits []Hit, text string) []Match {
	var starts []int // byte offset of each character
	for i := range text {
		starts = append(starts, i)
	}
	starts = append(starts, len(text))
	var matches []Match
	for i, hit := range hits {
		matches = append(matches, Match{Pattern: words[i], Start: starts[hit.Start], End: starts[hit.Start+hit.Len]})
	}
	return matches
}

func walkAll(m *Matcher, text string) (matches []Match) {
	m.Walk(text, func(match Match) bool {
		matches = append(matches, match)
		return true
	})
	return matches
}

func TestWalk(t *testing.T) {
	m := built("卡拉OK", "OK", "优惠", "iPhone")
	text := "周末卡拉OK，iPhone限时优惠"
	want := []Match{{"卡拉OK", 6, 14}, {"OK", 12, 14}, {"iPhone", 17, 23}, {"优惠", 29, 35}}
	got := walkAll(m, text)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for _, match := range got {
		if text[match.Start:match.End] != match.Pattern {
			t.Fatalf("%v does not cover its pattern", match)
		}
	}
}

// An invalid byte is one byte of text, but matches as the three bytes of U+FFFD.
func TestWalkInvalidUTF8(t *testing.T) {
	m := built("a\xffb", "\xe4\xb8", "\uFFFD")
	text := "中a\xfeb\uFFFD\xe4\xb8"
	want := []Match{
		{"\uFFFD", 4, 5}, {"a\uFFFDb", 3, 6}, {"\uFFFD", 6, 9},
		{"\uFFFD\uFFFD", 6, 10}, {"\uFFFD", 9, 10},
		{"\uFFFD\uFFFD", 9, 11}, {"\uFFFD", 10, 11},
	}
	if got := walkAll(m, text); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestWalkStops(t *testing.T) {
	m := built("he", "she", "hers")
	for limit := 1; limit <= 3; limit++ { // the first two end at the same character
		calls := 0
		m.Walk("shers", func(Match) bool {
			calls++
			return calls < limit
		})
		if calls != limit {
			t.Fatalf("fn was called %d times, want %d", calls, limit)
		}
	}
}

func TestWalkBeforeBuild(t *testing.T) {
	m := NewMatcher()
	m.AddPattern("a")
	defer func() {
		if recover() == nil {
			t.Fatal("Walk should panic before Build")
		}
	}()
	m.Walk("a", func(Match) bool { return true })
}

func TestWalkDoesNotAllocate(t *testing.T) {
	m := built("she", "he", "hers", "中文", "\xff")
	text := strings.Repeat("ushers 中文 \xfe", 20)
	total := 0
	allocs := testing.AllocsPerRun(100, func() {
		m.Walk(text, func(match Match) bool {
			total += match.End - match.Start
			return true
		})
	})
	if allocs != 0 {
		t.Fatalf("Walk allocated %v times", allocs)
	}
}

func BenchmarkWalk(b *testing.B) {
	m := built("he", "she", "his", "hers", "her", "jordan", "kobe", "lebron", "james", "bryant")
	text := "she is his girlfriend, she said he loves her. jordan and kobe are legends, but lebron james is the goat."
	buf := make([]Hit, 0, 64)
	b.Run("Walk", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			count := 0
			m.Walk(text, func(Match) bool { count++; return true })
		}
	})
	b.Run("SearchIndexedAppend", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			buf = m.SearchIndexedAppend(text, buf[:0])
		}
	})
}

// A rebuild from inside fn takes effect with the next search.
func TestWalkWhileRebuilding(t *testing.T) {
	m := built("he", "she", "hers")
	var got []string
	m.Walk("shers", func(match Match) bool {
		got = append(got, match.Pattern)
		m.BuildWithPatterns([]string{"a", "b", "c" + match.Pattern})
		return true
	})
	if want := []string{"she", "he", "hers"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	assertSearch(t, m, "chers", "che", "he", "chers", "hers")
}

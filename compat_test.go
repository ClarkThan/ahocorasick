package ahocorasick

import (
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// 这里固定住 Matcher 作为一个值类型的对外行为：内部怎么改，下面这些都不能变。

func built(patterns ...string) *Matcher {
	m := NewMatcher()
	m.BuildWithPatterns(patterns)
	return m
}

func assertSearch(t *testing.T, m *Matcher, text string, want ...string) {
	t.Helper()
	if got := m.Search(text); len(got) != len(want) || (len(want) > 0 && !reflect.DeepEqual(got, want)) {
		t.Fatalf("Search(%q) = %q, want %q", text, got, want)
	}
}

func TestMatcherIsComparable(t *testing.T) {
	if !reflect.TypeOf(Matcher{}).Comparable() {
		t.Fatal("Matcher must stay comparable: callers may use == or map keys")
	}
	a, b := *built("a"), *built("a")
	if interface{}(a) != interface{}(a) || interface{}(a) == interface{}(b) {
		t.Fatal("matchers must compare by identity")
	}
}

// 按值复制的 Matcher 共享同一份模式集合。
func TestCopiesSharePatterns(t *testing.T) {
	t.Run("copied before build", func(t *testing.T) {
		m1 := NewMatcher()
		m2 := *m1
		m2.AddPattern("a")
		m1.Build()
		assertSearch(t, m1, "a", "a")
	})
	t.Run("copied after build", func(t *testing.T) {
		m1 := built("a", "b", "c")
		m2 := *m1
		m1.AddPattern("one")
		m2.AddPattern("two")
		m1.Build()
		m2.Build()
		for _, m := range []*Matcher{m1, &m2} {
			assertSearch(t, m, "one two", "one", "two")
		}
	})
}

func TestDeepEqualIgnoresInsertionOrder(t *testing.T) {
	want := built("a", "bc", "中国", "b")
	grown := built("中国")
	grown.BuildWithPatterns([]string{"b", "a"})
	grown.BuildWithPatterns([]string{"bc"})
	for _, m := range []*Matcher{built("b", "中国", "bc", "a", "a"), grown} {
		if !reflect.DeepEqual(m, want) {
			t.Fatal("matchers built from the same patterns must be deeply equal")
		}
	}
}

func TestPrintingDoesNotDumpPatterns(t *testing.T) {
	m := built("secret", "\U0010FFFF")
	for _, s := range []string{fmt.Sprint(m), fmt.Sprintf("%+v", *m)} {
		if len(s) > 100 || strings.Contains(s, "secret") {
			t.Fatalf("printing a Matcher exposes its internals: %.200s", s)
		}
	}
}

func TestZeroMatcher(t *testing.T) {
	var m Matcher
	m.Build()
	assertSearch(t, &m, "abc")
	if m.Match("abc") {
		t.Fatal("should not match")
	}
	m.AddPattern("b")
	m.Build()
	assertSearch(t, &m, "abc", "b")
}

// 重复加入已有的模式串不应替换正在使用的自动机。
func TestDuplicatesKeepAutomaton(t *testing.T) {
	m := built(append([]string{"", "a"}, zhSensitiveWords...)...)
	before := *m.trie
	m.BuildWithPatterns([]string{"", "a", "港独", "独裁政治"})
	if &before.nodes[0] != &m.trie.nodes[0] || m.trie.builder != nil {
		t.Fatal("adding only duplicates must not rebuild")
	}
	m.BuildWithPatterns([]string{"独裁政"}) // 已有模式串的前缀不算重复
	assertSearch(t, m, "独裁政治", "独裁", "独裁政", "独裁政治")
}

func TestConcurrentCopies(t *testing.T) {
	m := built(zhSensitiveWords...)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(m Matcher) {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				if got := m.SearchIndexed("反社会，管制刀具"); len(got) != 2 {
					t.Errorf("got %v", got)
				}
			}
		}(*m)
	}
	wg.Wait()
}

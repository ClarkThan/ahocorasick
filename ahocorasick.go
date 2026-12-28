// Package ahocorasick provides the golang implementation of the Aho Corasick multiple pattern match algorithm
package ahocorasick

import (
	"strings"
	"unicode/utf8"
)

// A Matcher finds all occurrences of a set of patterns.
// Once built it is read-only while searching, so concurrent searches are safe.
//
// All data sits behind one pointer. That keeps Matcher values comparable, and makes
// copies of a Matcher share one set of patterns.
type Matcher struct {
	trie  *trie
	ready bool // indicating build is completed
}

// A Hit records matched pattern string's start index in the searched string,
// and length of matched pattern string. Both count characters, not bytes.
type Hit struct {
	Start, Len int
}

// A Match is one occurrence of a pattern, as reported by Walk.
// Start and End are byte offsets, unlike those of a Hit: text[Start:End] is the matched text.
type Match struct {
	Pattern    string
	Start, End int
}

func NewMatcher() *Matcher {
	return &Matcher{trie: &trie{}}
}

// patterns returns the trie, creating it for a zero Matcher
func (m *Matcher) patterns() *trie {
	if m.trie == nil {
		m.trie = &trie{}
	}
	return m.trie
}

func (m *Matcher) AddPattern(pat string) {
	m.patterns().add(pat)
	m.ready = false
}

// Build compiles the trie into the compact automaton used for searching
func (m *Matcher) Build() {
	m.patterns().build()
	m.ready = true
}

// BuildWithPatterns adds all patterns and builds
func (m *Matcher) BuildWithPatterns(patterns []string) {
	t := m.patterns()
	for i := range patterns {
		t.add(patterns[i])
	}
	m.Build()
}

func (m *Matcher) check() {
	if !m.ready {
		panic("you should use `Build() or BuildWithPatterns()` before searching")
	}
}

// SearchIndexedAppend appends Hits (start index + length) to buf and returns the extended slice.
// The caller can reuse buf across calls by resetting it to zero length while keeping its capacity:
//
//	buf := make([]Hit, 0, 64)
//	for _, text := range texts {
//	    buf = m.SearchIndexedAppend(text, buf[:0])
//	    // process buf ...
//	}
func (m *Matcher) SearchIndexedAppend(s string, buf []Hit) []Hit {
	m.check()
	t := m.trie
	var state uint32
	end := 0
	for _, c := range s {
		end++
		if state == 0 {
			state = t.rootChild(c)
		} else {
			state = t.step(state, c)
		}
		for n := t.nodes[state].hit; n != 0; n = t.outputs[n-1].next {
			runes := int(t.outputs[n-1].runes)
			buf = append(buf, Hit{Start: end - runes, Len: runes})
		}
	}
	return buf
}

// SearchIndexed return start index in the searched string and length of the matched pattern strings
func (m *Matcher) SearchIndexed(s string) []Hit {
	return m.SearchIndexedAppend(s, nil)
}

// SearchAppend appends matched pattern strings to buf and returns the extended slice.
// The caller can reuse buf across calls by resetting it to zero length while keeping its capacity:
//
//	buf := m.SearchAppend("some text", buf[:0])
//
// The returned strings share memory with all patterns of the matcher. To keep a few of them
// after the matcher is gone, copy them with strings.Clone.
func (m *Matcher) SearchAppend(s string, buf []string) []string {
	m.check()
	t := m.trie
	var state uint32
	for _, c := range s {
		if state == 0 {
			state = t.rootChild(c)
		} else {
			state = t.step(state, c)
		}
		for n := t.nodes[state].hit; n != 0; n = t.outputs[n-1].next {
			buf = append(buf, t.outputs[n-1].text)
		}
	}
	return buf
}

// Search return the matched pattern strings. See SearchAppend about keeping them.
func (m *Matcher) Search(s string) []string {
	return m.SearchAppend(s, nil)
}

// Walk calls fn for every match in s, in the order of Search, until fn returns false.
// It does not allocate. If fn adds patterns and rebuilds m, that affects later searches only.
//
// Match.Pattern shares memory with all patterns of the matcher, see SearchAppend. It equals
// s[Start:End] unless that contains invalid UTF-8, which reads as U+FFFD in a pattern.
func (m *Matcher) Walk(s string, fn func(Match) bool) {
	m.check()
	t := *m.trie // a copy, so that fn can add patterns and rebuild
	var state uint32
	for i, c := range s {
		if state == 0 {
			state = t.rootChild(c)
		} else {
			state = t.step(state, c)
		}
		n := t.nodes[state].hit
		if n == 0 {
			continue
		}
		_, width := utf8.DecodeRuneInString(s[i:])
		end := i + width
		for ; n != 0; n = t.outputs[n-1].next {
			out := t.outputs[n-1]
			if !fn(Match{Pattern: out.text, Start: matchStart(s[:end], out), End: end}) {
				return
			}
		}
	}
}

// matchStart returns the byte offset in s at which out starts, given that s ends with it.
func matchStart(s string, out output) int {
	if strings.HasSuffix(s, out.text) {
		return len(s) - len(out.text)
	}
	// An invalid byte matched U+FFFD, which is longer. Count characters instead.
	start := len(s)
	for i := uint32(0); i < out.runes; i++ {
		_, width := utf8.DecodeLastRuneInString(s[:start])
		start -= width
	}
	return start
}

// Match return true if does matched
func (m *Matcher) Match(s string) bool {
	m.check()
	t := m.trie
	var state uint32
	for _, c := range s {
		if state == 0 {
			state = t.rootChild(c)
		} else {
			state = t.step(state, c)
		}
		if t.nodes[state].hit != 0 {
			return true
		}
	}
	return false
}

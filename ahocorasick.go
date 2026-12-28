// Package ahocorasick provides the golang implementation of the Aho Corasick multiple pattern match algorithm
package ahocorasick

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
		state = t.step(state, c)
		for n := t.nodes[state].hit; n != 0; n = t.nodes[t.nodes[n].fail].hit {
			runes := t.outputs[t.nodes[n].pat-1].runes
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
		state = t.step(state, c)
		for n := t.nodes[state].hit; n != 0; n = t.nodes[t.nodes[n].fail].hit {
			buf = append(buf, t.outputs[t.nodes[n].pat-1].text)
		}
	}
	return buf
}

// Search return the matched pattern strings. See SearchAppend about keeping them.
func (m *Matcher) Search(s string) []string {
	return m.SearchAppend(s, nil)
}

// Match return true if does matched
func (m *Matcher) Match(s string) bool {
	m.check()
	t := m.trie
	var state uint32
	for _, c := range s {
		state = t.step(state, c)
		if t.nodes[state].hit != 0 {
			return true
		}
	}
	return false
}

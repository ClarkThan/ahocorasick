package ahocorasick

import (
	"math/bits"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	pageBits = 6 // the root table is split into pages of 64 characters
	pageSize = 1 << pageBits

	linearLimit = 8  // nodes with at most this many children are scanned linearly
	wideLimit   = 64 // nodes with more children than this are looked up in a hash table

	hashFactor = 0x9E3779B97F4A7C15 // 2^64 / golden ratio, for multiplicative hashing
)

// Node is one state of the compiled automaton. Nodes are numbered in BFS order with
// siblings sorted by character, so the children of node i are exactly the nodes
// [nodes[i].first, nodes[i+1].first) and need no explicit links. The root is node 0,
// which is never a child, so 0 also means "none".
type Node struct {
	first uint32 // first child
	fail  uint32 // longest proper suffix that is also in the trie
	hit   uint32 // nearest node on the fail chain, starting here, that ends a pattern
	pat   uint32 // 1-based index into outputs, 0 if no pattern ends here
}

type output struct {
	text  string
	runes int
}

// builder collects patterns until the next build. It keeps duplicates, and the strings are the
// caller's own: compile sorts out the former and copies the latter.
type builder struct {
	pats []string
}

func edgeKey(parent uint32, c rune) uint64 {
	return uint64(parent)<<32 | uint64(uint32(c))
}

// trie holds the patterns of a Matcher. It is empty, being edited (builder is set) or compiled.
// While it is edited, the tables of the previous build stay in place, unchanged.
type trie struct {
	builder *builder

	nodes     []Node   // one extra node at the end marks the end of the last child range
	labels    []rune   // labels[i] is the character on the edge into node i
	outputs   []output // distinct patterns
	rootIndex []uint32 // character page -> offset in rootPages
	rootPages []uint32 // children of the root, by character
	wide      []uint32 // hash table of the children of nodes with more than wideLimit children
	wideShift uint8
}

// add adds a pattern unless it is empty or already compiled.
func (t *trie) add(pat string) {
	if t.builder == nil {
		if t.contains(pat) {
			return // keep the compiled tables: they are up to date
		}
		t.builder = t.thaw()
	}
	if pat != "" {
		t.builder.pats = append(t.builder.pats, canonical(pat))
	}
}

// contains reports whether pat is empty or one of the compiled patterns.
func (t *trie) contains(pat string) bool {
	if len(t.nodes) == 0 {
		return pat == ""
	}
	var node uint32
	for _, c := range pat {
		lo, hi := t.nodes[node].first, t.nodes[node+1].first
		if node = t.child(lo, hi, c); node == 0 {
			return false
		}
	}
	return node == 0 || t.nodes[node].pat != 0
}

// build compiles pending patterns, if any.
func (t *trie) build() {
	if t.builder == nil && len(t.nodes) == 0 {
		t.builder = &builder{}
	}
	if t.builder != nil {
		t.compile(t.builder.pats)
		t.builder = nil
	}
}

// thaw starts a new builder with the compiled patterns, so that more can be added.
func (t *trie) thaw() *builder {
	pats := make([]string, len(t.outputs))
	for i, out := range t.outputs {
		pats[i] = out.text
	}
	return &builder{pats: pats}
}

// sortPatterns sorts pats in place and drops duplicates. It also returns how many nodes the
// trie of the patterns has, including the root.
//
// UTF-8 sorts by character, so patterns that start with the same characters end up side by
// side, and a pattern adds one node for each character it does not share with the one before.
func sortPatterns(pats []string) (unique []string, nodes int) {
	sort.Strings(pats)
	unique = pats[:0]
	nodes = 1
	prev := ""
	for _, pat := range pats {
		if pat == prev {
			continue
		}
		nodes += utf8.RuneCountInString(pat[commonPrefix(prev, pat):])
		unique = append(unique, pat)
		prev = pat
	}
	return unique, nodes
}

// commonPrefix returns the length in bytes of the longest run of whole characters that both
// a and b start with.
func commonPrefix(a, b string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	for n > 0 && n < len(b) && !utf8.RuneStart(b[n]) {
		n-- // different characters can start with the same bytes
	}
	return n
}

// compile replaces the automaton with one for pats, which it reorders.
// The result depends only on the set of patterns, not on the order they were added in.
//
// The patterns below a node are neighbours once sorted: they are the ones that start with the
// characters on the path to it. So the trie can be written out in BFS order directly, by
// splitting the range of each node by the next character.
func (t *trie) compile(pats []string) {
	pats, count := sortPatterns(pats)
	nodes := make([]Node, count+1)
	labels := make([]rune, count)
	outputs := make([]output, 0, len(pats))

	// The patterns below node i are pats[ranges[i].lo:ranges[i].hi]; they share ranges[i].size bytes.
	ranges := make([]struct{ lo, hi, size uint32 }, count)
	ranges[0].hi = uint32(len(pats))
	next := uint32(1) // id of the next node to create
	for id := range ranges {
		lo, hi, size := ranges[id].lo, ranges[id].hi, ranges[id].size
		nodes[id].first = next
		if lo < hi && len(pats[lo]) == int(size) { // the shortest pattern sorts first
			outputs = append(outputs, output{text: pats[lo], runes: utf8.RuneCountInString(pats[lo])})
			nodes[id].pat = uint32(len(outputs))
			lo++
		}
		for ; lo < hi; lo++ {
			c, width := utf8.DecodeRuneInString(pats[lo][size:])
			if next == nodes[id].first || labels[next-1] != c {
				labels[next] = c
				ranges[next].lo = lo
				ranges[next].size = size + uint32(width)
				next++
			}
			ranges[next-1].hi = lo + 1
		}
	}
	nodes[count].first = uint32(count)
	packTexts(outputs)
	t.nodes, t.labels, t.outputs = nodes, labels, outputs
	t.buildRootTable()
	t.buildWideTable()
	t.linkFails()
}

// packTexts copies the texts of outputs into one new string and makes outputs refer to it.
// One string is much cheaper than one per pattern. Copying at all means that a built matcher
// does not keep larger strings alive that its patterns were cut from.
func packTexts(outputs []output) {
	size := 0
	for _, out := range outputs {
		size += len(out.text)
	}
	var all strings.Builder
	all.Grow(size)
	for _, out := range outputs {
		all.WriteString(out.text)
	}
	rest := all.String()
	for i := range outputs {
		n := len(outputs[i].text)
		outputs[i].text, rest = rest[:n], rest[n:]
	}
}

// buildRootTable makes root lookups O(1): most characters of a typical text end up there.
// Page 0 is all zero and shared by every range without a pattern.
func (t *trie) buildRootTable() {
	t.rootIndex, t.rootPages = nil, nil
	end := t.nodes[1].first
	if end == 1 {
		return // no patterns
	}
	t.rootIndex = make([]uint32, t.labels[end-1]>>pageBits+1)
	t.rootPages = make([]uint32, pageSize, 2*pageSize)
	for kid := uint32(1); kid < end; kid++ {
		c := t.labels[kid]
		page := c >> pageBits
		if t.rootIndex[page] == 0 {
			t.rootIndex[page] = uint32(len(t.rootPages))
			t.rootPages = append(t.rootPages, make([]uint32, pageSize)...)
		}
		t.rootPages[t.rootIndex[page]+uint32(c%pageSize)] = kid
	}
}

// buildWideTable indexes the edges of nodes with so many children that binary search is slow.
// The root is skipped because it has its own table. The table stays empty if there are none.
//
// It is an open-addressing hash table that stores only the child: the edge it stands for is
// checked against labels. Unlike a map it can be probed without a function call.
func (t *trie) buildWideTable() {
	edges := 0
	for p := 1; p < len(t.nodes)-1; p++ {
		if degree := int(t.nodes[p+1].first - t.nodes[p].first); degree > wideLimit {
			edges += degree
		}
	}
	t.wide = nil
	if edges == 0 {
		return
	}
	sizeBits := bits.Len(uint(2*edges - 1)) // at most half full
	t.wide = make([]uint32, 1<<sizeBits)
	t.wideShift = uint8(64 - sizeBits)
	for p := 1; p < len(t.nodes)-1; p++ {
		first, end := t.nodes[p].first, t.nodes[p+1].first
		if end-first <= wideLimit {
			continue
		}
		for kid := first; kid < end; kid++ {
			slot := edgeKey(uint32(p), t.labels[kid]) * hashFactor >> t.wideShift
			for t.wide[slot] != 0 {
				slot = (slot + 1) & uint64(len(t.wide)-1)
			}
			t.wide[slot] = kid
		}
	}
}

// linkFails relies on BFS order: a fail target is shallower, hence already linked.
func (t *trie) linkFails() {
	nodes := t.nodes
	for p := 0; p < len(nodes)-1; p++ {
		for kid := nodes[p].first; kid < nodes[p+1].first; kid++ {
			var fail uint32
			if p != 0 {
				fail = t.step(nodes[p].fail, t.labels[kid])
			}
			nodes[kid].fail = fail
			if nodes[kid].pat != 0 {
				nodes[kid].hit = kid
			} else {
				nodes[kid].hit = nodes[fail].hit
			}
		}
	}
}

// step returns the state reached from state after reading c.
func (t *trie) step(state uint32, c rune) uint32 {
	for state != 0 {
		lo, hi := t.nodes[state].first, t.nodes[state+1].first
		var kid uint32
		if hi-lo > wideLimit {
			kid = t.wideChild(state, lo, hi, c)
		} else {
			kid = t.child(lo, hi, c)
		}
		if kid != 0 {
			return kid
		}
		state = t.nodes[state].fail
	}
	page := uint32(c) >> pageBits
	if page >= uint32(len(t.rootIndex)) {
		return 0
	}
	return t.rootPages[t.rootIndex[page]+uint32(c)%pageSize]
}

// child returns the node in the sibling range [lo, hi) that is entered by c, or 0.
//
// child and wideChild are separate, and small, so that the compiler inlines both into step.
// Merging them makes ordinary searches measurably slower; check with go build -gcflags=-m=2.
func (t *trie) child(lo, hi uint32, c rune) uint32 {
	for hi-lo > linearLimit {
		mid := (lo + hi) / 2
		if t.labels[mid] <= c {
			lo = mid
		} else {
			hi = mid
		}
	}
	for ; lo < hi; lo++ {
		if t.labels[lo] == c {
			return lo
		}
	}
	return 0
}

// wideChild is child for a state with more than wideLimit children.
func (t *trie) wideChild(state, lo, hi uint32, c rune) uint32 {
	slot := edgeKey(state, c) * hashFactor >> t.wideShift
	for {
		kid := t.wide[slot]
		if kid == 0 || (kid-lo < hi-lo && t.labels[kid] == c) {
			return kid
		}
		slot = (slot + 1) & uint64(len(t.wide)-1)
	}
}

// canonical returns pat as it reads after decoding: every invalid byte becomes U+FFFD.
func canonical(pat string) string {
	if utf8.ValidString(pat) {
		return pat
	}
	return string([]rune(pat))
}

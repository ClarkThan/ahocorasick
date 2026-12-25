package ahocorasick

import (
	"math/bits"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	pageBits = 8 // the root table is split into pages of 256 characters
	pageSize = 1 << pageBits

	linearLimit = 8  // nodes with at most this many children are scanned linearly
	wideLimit   = 64 // nodes with more children than this are looked up in a hash table

	hashFactor  = 0x9E3779B97F4A7C15 // 2^64 / golden ratio, for multiplicative hashing
	insertLimit = 16                 // sibling groups up to this size use insertion sort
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

// builder is the mutable trie used while patterns are being added.
// The slices are indexed by node, in insertion order.
type builder struct {
	kids    map[uint64]uint32 // edgeKey(parent, char) -> child
	parents []uint32
	labels  []rune
	pats    []uint32
}

func edgeKey(parent uint32, c rune) uint64 {
	return uint64(parent)<<32 | uint64(uint32(c))
}

func newBuilder() *builder {
	return &builder{
		kids:    make(map[uint64]uint32),
		parents: []uint32{0},
		labels:  []rune{0},
		pats:    []uint32{0},
	}
}

// add walks the pattern into the trie and returns its last node and its length in characters.
func (b *builder) add(pat string) (node uint32, runes int) {
	for _, c := range pat {
		key := edgeKey(node, c)
		next, exists := b.kids[key]
		if !exists {
			next = uint32(len(b.labels))
			b.kids[key] = next
			b.parents = append(b.parents, node)
			b.labels = append(b.labels, c)
			b.pats = append(b.pats, 0)
		}
		node = next
		runes++
	}
	return node, runes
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

// add adds a pattern unless it is empty or already present.
func (t *trie) add(pat string) {
	if t.builder == nil {
		if t.contains(pat) {
			return // keep the compiled tables: they are up to date
		}
		t.builder = t.thaw()
	}
	node, runes := t.builder.add(pat)
	if node == 0 || t.builder.pats[node] != 0 {
		return
	}
	t.outputs = append(t.outputs, output{text: canonical(pat), runes: runes})
	t.builder.pats[node] = uint32(len(t.outputs))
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
		t.builder = newBuilder()
	}
	if t.builder != nil {
		t.compile(t.builder)
		t.builder = nil
	}
}

// thaw turns the compiled automaton back into a builder so that more patterns can be added.
func (t *trie) thaw() *builder {
	if len(t.nodes) == 0 {
		return newBuilder()
	}
	count := len(t.nodes) - 1
	b := &builder{
		kids:    make(map[uint64]uint32, count),
		parents: make([]uint32, count),
		labels:  t.labels,
		pats:    make([]uint32, count),
	}
	for p := 0; p < count; p++ {
		b.pats[p] = t.nodes[p].pat
		for kid := t.nodes[p].first; kid < t.nodes[p+1].first; kid++ {
			b.parents[kid] = uint32(p)
			b.kids[edgeKey(uint32(p), t.labels[kid])] = kid
		}
	}
	return b
}

// siblings groups all edges by parent, each group sorted by character.
// Group p is edges[starts[p]:starts[p+1]]; an edge is char<<32 | child.
func (b *builder) siblings() (starts []uint32, edges []uint64) {
	count := len(b.labels)
	starts = make([]uint32, count+1)
	for _, p := range b.parents[1:] {
		starts[p+1]++
	}
	for p := 0; p < count; p++ {
		starts[p+1] += starts[p]
	}
	edges = make([]uint64, count-1)
	cursor := append([]uint32(nil), starts...)
	for kid := 1; kid < count; kid++ {
		p := b.parents[kid]
		edges[cursor[p]] = uint64(uint32(b.labels[kid]))<<32 | uint64(kid)
		cursor[p]++
	}
	for p := 0; p < count; p++ {
		sortEdges(edges[starts[p]:starts[p+1]])
	}
	return starts, edges
}

func sortEdges(group []uint64) {
	if len(group) > insertLimit {
		sort.Slice(group, func(i, j int) bool { return group[i] < group[j] })
		return
	}
	for i := 1; i < len(group); i++ {
		for j := i; j > 0 && group[j] < group[j-1]; j-- {
			group[j], group[j-1] = group[j-1], group[j]
		}
	}
}

// compile renumbers the trie in BFS order and fills in all search tables.
// The result depends only on the set of patterns, not on the order they were added in.
func (t *trie) compile(b *builder) {
	starts, edges := b.siblings()
	count := len(b.labels)
	nodes := make([]Node, count+1)
	labels := make([]rune, 1, count)
	outputs := make([]output, 0, len(t.outputs))
	order := make([]uint32, 1, count) // new id -> builder id
	for id := 0; id < count; id++ {
		old := order[id]
		nodes[id].first = uint32(len(order))
		if pat := b.pats[old]; pat != 0 {
			outputs = append(outputs, t.outputs[pat-1])
			nodes[id].pat = uint32(len(outputs))
		}
		for _, e := range edges[starts[old]:starts[old+1]] {
			order = append(order, uint32(e))
			labels = append(labels, rune(e>>32))
		}
	}
	nodes[count].first = uint32(count)
	t.nodes, t.labels, t.outputs = nodes, labels, outputs
	t.buildRootTable()
	t.buildWideTable()
	t.linkFails()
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
// It always copies, so a matcher never keeps a larger string alive that pat was cut from.
func canonical(pat string) string {
	if utf8.ValidString(pat) {
		return strings.Clone(pat)
	}
	return string([]rune(pat))
}

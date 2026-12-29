package ahocorasick

import (
	"math/rand"
	"reflect"
	"testing"
)

// Different characters whose UTF-8 encodings start with the same bytes must not share a node.
func TestPatternsSharingPartOfACharacter(t *testing.T) {
	patterns := []string{"中", "丮", "中a", "丯中", "é", "è", "éè", "😭", "😮", "a中", "a丮", "\uFFFD"}
	for _, text := range []string{"中丮中a丯中", "éèé😭😮a中a丮", "丰\xe4\xb8\uFFFD中"} {
		assertSame(t, built(patterns...), patterns, text)
	}
	if got := len(built("中", "丮").trie.nodes) - 1; got != 3 {
		t.Errorf("got %d nodes, want the root and two children", got)
	}
}

func TestBuildLeavesInputAlone(t *testing.T) {
	patterns := []string{"she", "he", "she", "", "a\xff", "hers"}
	want := append([]string(nil), patterns...)
	m := NewMatcher()
	m.BuildWithPatterns(patterns)
	if !reflect.DeepEqual(patterns, want) {
		t.Errorf("patterns changed to %q", patterns)
	}
}

// The trie has one node per distinct prefix, counted in characters.
func TestNodeCount(t *testing.T) {
	rng := rand.New(rand.NewSource(2))
	alphabet := []string{"a", "\x00", "中", "丮", "é", "è", "😭", "\U0010FFFF", "\xff", "\xe4\xb8"}
	for round := 0; round < 2000; round++ {
		prefixes := map[string]bool{"": true}
		var patterns []string
		for i := rng.Intn(10); i >= 0; i-- {
			p := randomWord(rng, alphabet, 5)
			patterns = append(patterns, p)
			for chars := []rune(p); len(chars) > 0; chars = chars[:len(chars)-1] {
				prefixes[string(chars)] = true
			}
		}
		if got := len(built(patterns...).trie.nodes) - 1; got != len(prefixes) {
			t.Fatalf("patterns %q: got %d nodes, want %d", patterns, got, len(prefixes))
		}
	}
}

// "she" is on the path to "shell" and ends with "he", but is not a pattern itself yet.
func TestAddPrefixThatEndsWithPattern(t *testing.T) {
	m := built("shell", "he")
	assertSearch(t, m, "she", "he")
	m.AddPattern("she")
	m.Build()
	assertSearch(t, m, "she", "she", "he")
}

// Building in several steps must give the same automaton as building once.
func TestIncrementalBuildEqualsFullBuild(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	alphabet := []string{"a", "b", "中", "丮", "é", "😭", "\xff", "\xe4\xb8"}
	for round := 0; round < 300; round++ {
		step := NewMatcher()
		var patterns []string
		for i := 0; i < 12; i++ {
			p := randomWord(rng, alphabet, 5)
			patterns = append(patterns, p)
			step.AddPattern(p)
			if rng.Intn(3) == 0 {
				step.Build()
			}
		}
		step.Build()
		if full := built(patterns...); !reflect.DeepEqual(step, full) {
			t.Fatalf("patterns %q: automata differ", patterns)
		}
	}
}

func BenchmarkBuild(b *testing.B) {
	rng := rand.New(rand.NewSource(1))
	letters := []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}
	patterns := make([]string, 10000)
	for i := range patterns {
		patterns[i] = randomWord(rng, letters, 12)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		NewMatcher().BuildWithPatterns(patterns)
	}
}

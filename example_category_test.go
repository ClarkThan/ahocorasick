package ahocorasick_test

import (
	"fmt"

	"github.com/ClarkThan/ahocorasick"
)

// Listing each matched word once, grouped by category. To attach any other
// data to a pattern, look up match.Pattern in a map in the same way.
func Example_category() {
	categories := map[string]string{
		"加微信":   "ad",
		"贷款":    "ad",
		"idiot": "insult",
	}
	m := ahocorasick.NewMatcher()
	for word := range categories {
		m.AddPattern(word)
	}
	m.Build()

	seen := map[string]bool{}
	found := map[string][]string{}
	m.Walk("加微信办贷款，快加微信，idiot", func(match ahocorasick.Match) bool {
		word := match.Pattern
		if !seen[word] {
			seen[word] = true
			found[categories[word]] = append(found[categories[word]], word)
		}
		return true
	})
	fmt.Println(found)
	// Output: map[ad:[加微信 贷款] insult:[idiot]]
}

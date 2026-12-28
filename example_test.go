package ahocorasick_test

import (
	"fmt"

	"github.com/ClarkThan/ahocorasick"
)

func Example() {
	m := ahocorasick.NewMatcher()
	m.BuildWithPatterns([]string{"卡拉OK", "OK", "优惠", "iPhone"})

	text := "周末卡拉OK，iPhone限时优惠"
	m.Walk(text, func(match ahocorasick.Match) bool {
		fmt.Println(match.Pattern, match.Start, match.End)
		return true // false stops the search
	})
	// Output:
	// 卡拉OK 6 14
	// OK 12 14
	// iPhone 17 23
	// 优惠 29 35
}

func ExampleMatcher_Search() {
	m := ahocorasick.NewMatcher()
	m.BuildWithPatterns([]string{"she", "he", "hers"})
	fmt.Println(m.Search("shers"))
	// Output: [she he hers]
}

func ExampleMatcher_SearchIndexed() {
	m := ahocorasick.NewMatcher()
	m.BuildWithPatterns([]string{"中文", "text"})
	fmt.Println(m.SearchIndexed("中文text")) // positions count characters
	// Output: [{0 2} {2 4}]
}

func ExampleMatcher_Match() {
	m := ahocorasick.NewMatcher()
	m.BuildWithPatterns([]string{"error", "错误"})
	fmt.Println(m.Match("发生错误"), m.Match("all good"))
	// Output: true false
}

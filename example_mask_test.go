package ahocorasick_test

import (
	"fmt"
	"strings"

	"github.com/ClarkThan/ahocorasick"
)

// mask replaces every character of every match with an asterisk. The patterns
// of m must be in lower case; upper and lower case in text are treated alike.
func mask(m *ahocorasick.Matcher, text string) string {
	hits := m.SearchIndexed(strings.ToLower(text))
	if len(hits) == 0 {
		return text
	}
	masked := []rune(text)
	for _, hit := range hits {
		for i := hit.Start; i < hit.Start+hit.Len; i++ {
			masked[i] = '*'
		}
	}
	return string(masked)
}

// Masking sensitive words in Chinese, English and mixed text. Matches may
// overlap, as "加微信" and "微信号" do here.
func Example_mask() {
	m := ahocorasick.NewMatcher()
	m.BuildWithPatterns([]string{"加微信", "微信号", "免费vip", "spam"})

	fmt.Println(mask(m, "加微信号领免费VIP，不是Spam"))
	fmt.Println(mask(m, "今天天气不错"))
	// Output:
	// ****领*****，不是****
	// 今天天气不错
}

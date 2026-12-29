package benchmarks

import (
	"embed"
	"math/rand"
	"strings"
)

//go:embed testdata
var corpus embed.FS

// Dataset 是一组模式串和文本。Miss 不含任何模式串，但常常走进自动机深处。
type Dataset struct {
	Name                 string
	Patterns, Text, Miss []string
}

const letters = "abcdefghijklmnopqrstuvwxyz"

func readCorpus(name string) []string {
	data, err := corpus.ReadFile("testdata/" + name)
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// textLines 生成 count 行、每行约 length 个字符的文本，由 pieces 随机拼成，按 hitRate 的概率混入 words。
func textLines(rng *rand.Rand, count, length int, pieces []string, words []string, hitRate float64) []string {
	lines := make([]string, count)
	for i := range lines {
		var b strings.Builder
		for n := 0; n < length; {
			piece := pieces[rng.Intn(len(pieces))]
			if rng.Float64() < hitRate {
				piece = words[rng.Intn(len(words))]
			}
			b.WriteString(piece)
			n += len([]rune(piece))
		}
		lines[i] = b.String()
	}
	return lines
}

// missLines 把随机的 pieces 和去掉末字符的模式串拼起来，凡是会产生命中的片段都丢弃。
func missLines(rng *rand.Rand, count, length int, pieces []string, words []string) []string {
	dict := newDictionary(words)
	var prefixes []string
	for _, w := range words {
		if r := []rune(w); len(r) > 1 && !dict.contains(string(r[:len(r)-1])) {
			prefixes = append(prefixes, string(r[:len(r)-1]))
		}
	}
	lines := make([]string, count)
	for i := range lines {
		line := ""
		for n := 0; n < length; {
			piece := pieces[rng.Intn(len(pieces))]
			if rng.Float64() < 0.05 {
				piece = prefixes[rng.Intn(len(prefixes))]
			}
			if tail := max(0, len(line)-dict.longest); !dict.contains(line[tail:] + piece) {
				line += piece
				n += len([]rune(piece))
			}
		}
		lines[i] = line
	}
	return lines
}

func randomWords(rng *rand.Rand, count int) []string {
	seen, words := map[string]bool{}, make([]string, 0, count)
	for len(words) < count {
		b := make([]byte, 5+rng.Intn(8))
		for i := range b {
			b[i] = letters[rng.Intn(len(letters))]
		}
		if w := string(b); !seen[w] {
			seen[w] = true
			words = append(words, w)
		}
	}
	return words
}

// Datasets 用固定种子生成五组数据。
func Datasets() []Dataset {
	rng := rand.New(rand.NewSource(20261228))
	small, zh, large := readCorpus("small.pat"), readCorpus("zh.pat"), randomWords(rng, 50000)
	alphabet, spaced := strings.Split(letters, ""), strings.Split(letters+" ", "")
	han := make([]string, 3000)
	for i := range han {
		han[i] = string(rune(0x4E00 + i))
	}
	wide := make([]string, 10000) // 一个节点下有 1 万个子节点
	for i := range wide {
		wide[i] = "根" + string(rune(0x4E00+2*i))
	}
	pairs := func(char func() rune) []string {
		lines := make([]string, 200)
		for i := range lines {
			for j := 0; j < 100; j++ {
				lines[i] += "根" + string(char())
			}
		}
		return lines
	}
	mixed := append(readCorpus("mixed.pat"), zh...)
	pieces := append([]string(nil), han...) // 汉字和英文单词交错，两者的字符数大致各半
	for i, words := 0, readCorpus("filler.txt"); i < len(han)/6; i++ {
		pieces = append(pieces, " "+words[i%len(words)]+" ")
	}
	mixedRng := rand.New(rand.NewSource(20261229)) // 单独的种子，不影响其他几组
	return []Dataset{
		{"small", small, readCorpus("small.txt"), missLines(rng, 1, 190, spaced, small)},
		{"zh", zh, textLines(rng, 200, 200, han, zh, 0.02), missLines(rng, 200, 200, han, zh)},
		{"large", large, textLines(rng, 2000, 200, alphabet, large, 0.05),
			missLines(rng, 2000, 200, alphabet, large)},
		{"wide", wide, pairs(func() rune { return rune(0x4E00 + rng.Intn(20000)) }),
			pairs(func() rune { return rune(0x4E01 + 2*rng.Intn(10000)) })},
		{"mixed", mixed, textLines(mixedRng, 200, 200, pieces, mixed, 0.03),
			missLines(mixedRng, 200, 200, pieces, mixed)},
	}
}

// dictionary 按长度分组查哈希表，是不依赖任何自动机的参照实现。
type dictionary struct {
	byLen   map[int]map[string]bool
	longest int
}

func newDictionary(words []string) dictionary {
	d := dictionary{byLen: map[int]map[string]bool{}}
	for _, w := range words {
		if d.byLen[len(w)] == nil {
			d.byLen[len(w)] = map[string]bool{}
		}
		d.byLen[len(w)][w] = true
		d.longest = max(d.longest, len(w))
	}
	return d
}

func (d dictionary) find(text string) []Hit {
	var hits []Hit
	for n, words := range d.byLen {
		for i := 0; n > 0 && i+n <= len(text); i++ {
			if words[text[i:i+n]] {
				hits = append(hits, Hit{i, i + n, text[i : i+n]})
			}
		}
	}
	return hits
}

func (d dictionary) contains(text string) bool { return len(d.find(text)) > 0 }

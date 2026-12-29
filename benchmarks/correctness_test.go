package benchmarks

import (
	"fmt"
	"math/rand"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	cloudflare "github.com/cloudflare/ahocorasick"
)

// category 是一类输入。atoms 是拼出模式串和文本的片段。
type category struct {
	name     string
	atoms    []string
	unique   bool // 模式串去重
	empty    bool // 混入空模式串
	anyCount bool // 只要求每处命中至少报告一次
}

var categories = []category{
	{name: "合法 UTF-8", atoms: []string{"a", "b", "c", "中", "é", "😭"}, unique: true},
	{name: "只有 ASCII", atoms: []string{"a", "b"}, unique: true},
	{name: "含空白字符", atoms: []string{" ", "\t", "a", "b"}, unique: true},
	{name: "含 NUL", atoms: []string{"\x00", "a", "b"}, unique: true},
	{name: "重复模式串", atoms: []string{"a", "b", "中"}, anyCount: true},
	{name: "含空模式串", atoms: []string{"a", "b", "中"}, unique: true, empty: true},
	{name: "非法 UTF-8", atoms: []string{"a", "b", "中", "\xff", "\xe4\xb8", "\xed\xa0\x80", "\uFFFD"}, unique: true},
}

func randomText(rng *rand.Rand, atoms []string, low, high int) string {
	var b strings.Builder
	for n := low + rng.Intn(high-low+1); n > 0; n-- {
		b.WriteString(atoms[rng.Intn(len(atoms))])
	}
	return b.String()
}

func (c category) sample(rng *rand.Rand) (patterns []string, text string) {
	for n := 1 + rng.Intn(12); n > 0; n-- {
		p := randomText(rng, c.atoms, 1, 5)
		if !c.unique || !slices.Contains(patterns, p) {
			patterns = append(patterns, p)
		}
	}
	if c.empty {
		patterns = slices.Insert(patterns, rng.Intn(len(patterns)+1), "")
	}
	return patterns, randomText(rng, c.atoms, 0, 30)
}

// naiveBytes、naiveRunes 在每个位置逐个尝试模式串，分别按字节和按字符比较。
func naiveBytes(patterns []string, text string) []Hit {
	var hits []Hit
	for i := range len(text) {
		for _, p := range patterns {
			if p != "" && strings.HasPrefix(text[i:], p) {
				hits = append(hits, Hit{i, i + len(p), p})
			}
		}
	}
	return normalize(hits)
}

func naiveRunes(patterns []string, text string) []Hit {
	var hits []Hit
	for i := range text {
		for _, p := range patterns {
			if n, ok := hasRunePrefix(text[i:], p); ok && p != "" {
				hits = append(hits, Hit{i, i + n, ""})
			}
		}
	}
	return slices.Compact(normalize(hits)) // 不同的非法字节是同一个字符，对应的模式串也相同
}

func normalize(hits []Hit) []Hit {
	sort.Slice(hits, func(i, j int) bool {
		a, b := hits[i], hits[j]
		if a.Start != b.Start {
			return a.Start < b.Start
		}
		if a.End != b.End {
			return a.End < b.End
		}
		return a.Text < b.Text
	})
	return hits
}

func dropText(hits []Hit) []Hit {
	out := make([]Hit, len(hits))
	for i, h := range hits {
		out[i] = Hit{h.Start, h.End, ""}
	}
	return slices.Compact(normalize(out))
}

func distinctWords(hits []Hit) []string {
	var words []string
	for _, h := range hits {
		words = append(words, h.Text)
	}
	slices.Sort(words)
	return slices.Compact(words)
}

// check 返回空串表示正确，否则说明错在哪里。
func check(e Engine, c category, patterns []string, text string) (problem string) {
	done := make(chan string, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				done <- fmt.Sprintf("panic: %v", r)
			}
		}()
		done <- compare(e, c, patterns, text)
	}()
	select {
	case problem = <-done:
		return problem
	case <-time.After(5 * time.Second):
		return "超时（疑似死循环）"
	}
}

func compare(e Engine, c category, patterns []string, text string) string {
	m, err := e.Build(patterns)
	if err != nil {
		return "返回错误: " + err.Error()
	}
	want := naiveBytes(patterns, text)
	expected := len(want) > 0
	var problem string
	if m.Hits == nil {
		got := m.Set(text)
		slices.Sort(got)
		if words := distinctWords(want); !slices.Equal(got, words) {
			problem = fmt.Sprintf("模式串集合 %q，应为 %q", got, words)
		}
	} else {
		got := normalize(m.Hits(text))
		byRunes := slices.Equal(dropText(got), naiveRunes(patterns, text))
		if c.anyCount {
			got, want = slices.Compact(got), slices.Compact(want)
		}
		if byRunes && !slices.Equal(got, want) {
			return "按字符语义" // 只会出现在非法 UTF-8 上
		}
		if !slices.Equal(got, want) {
			problem = fmt.Sprintf("命中 %v，应为 %v", got, want)
		}
	}
	if problem == "" && m.IsMatch != nil {
		if got := m.IsMatch(text); got != expected {
			problem = fmt.Sprintf("是否命中返回 %v，应为 %v", got, expected)
		}
	}
	return problem
}

// TestRandom 对每类输入跑随机用例，打印每个库的出错数和最短的反例。只有本库出错才算失败。
func TestRandom(t *testing.T) {
	const cases = 5000
	for _, c := range categories {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			for _, e := range Engines {
				runCategory(t, c, e, cases)
			}
		})
	}
}

func runCategory(t *testing.T, c category, e Engine, cases int) {
	rng := rand.New(rand.NewSource(1))
	failed, byRunes, shortest, example := 0, 0, 1<<30, ""
	for range cases {
		patterns, text := c.sample(rng)
		problem := check(e, c, patterns, text)
		if problem == "按字符语义" {
			byRunes++
			continue
		}
		if problem == "" {
			continue
		}
		failed++
		if size := len(strings.Join(patterns, "")) + len(patterns) + len(text); size < shortest {
			shortest, example = size, fmt.Sprintf("模式串 %q 文本 %q：%s", patterns, text, problem)
		}
		if strings.HasPrefix(problem, "超时") {
			break
		}
	}
	t.Logf("%s | %-10s | 错误 %d/%d，按字符语义 %d %s", c.name, e.Name, failed, cases, byRunes, example)
	if e.Name == "ClarkThan" && failed > 0 {
		t.Errorf("本库出错")
	}
}

// TestDuplicates 打印模式串重复时每处命中报告几次。
func TestDuplicates(t *testing.T) {
	for _, e := range Engines {
		m, err := e.Build([]string{"ab", "ab"})
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%-10s | 报告 %d 次", e.Name, m.Load([]string{"xaby"}).FindAll())
	}
}

// TestDatasets 在性能测试所用的数据上核对全部命中。
func TestDatasets(t *testing.T) {
	for _, d := range Datasets() {
		dict := newDictionary(d.Patterns)
		for _, e := range Engines {
			m, err := e.Build(d.Patterns)
			if err != nil {
				t.Logf("%s | %-10s | %v", d.Name, e.Name, err)
				continue
			}
			total, bad, example := 0, 0, ""
			for i, line := range append(slices.Clone(d.Text), d.Miss...) {
				want := normalize(dict.find(line))
				total += len(want)
				if i >= len(d.Text) && len(want) > 0 {
					t.Fatalf("%s 的 Miss 文本含命中", d.Name)
				}
				same := false
				if m.Hits != nil {
					same = slices.Equal(normalize(m.Hits(line)), want)
				} else {
					got := m.Set(line)
					slices.Sort(got)
					same = slices.Equal(got, distinctWords(want))
				}
				if m.IsMatch != nil && m.IsMatch(line) != (len(want) > 0) {
					same = false
				}
				if !same {
					bad++
					example = fmt.Sprintf("例如第 %d 行", i)
				}
			}
			t.Logf("%s | %-10s | 共 %d 处命中，出错 %d 行 %s", d.Name, e.Name, total, bad, example)
			if e.Name == "ClarkThan" && bad > 0 {
				t.Errorf("本库出错")
			}
		}
	}
}

// TestConcurrent 用多个 goroutine 共用一个匹配器，配合 -race 检查并发搜索是否安全。
func TestConcurrent(t *testing.T) {
	d := Datasets()[1]
	for _, e := range Engines {
		t.Run(e.Name, func(t *testing.T) {
			if e.Name == "cloudflare" {
				t.Skip("Match 文档注明不能并发调用，见 TestCloudflareThreadSafe")
			}
			m, err := e.Build(d.Patterns)
			if err != nil {
				t.Skip(err)
			}
			want := m.Load(d.Text).FindAll()
			var wg sync.WaitGroup
			for range 8 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					w := m.Load(d.Text)
					if got := w.FindAll(); got != want {
						t.Errorf("并发结果 %d，单独运行 %d", got, want)
					}
					if w.IsMatch != nil {
						w.IsMatch()
					}
				}()
			}
			wg.Wait()
		})
	}
}

// TestCloudflareThreadSafe 检查 cloudflare 专供并发使用的接口。
func TestCloudflareThreadSafe(t *testing.T) {
	d := Datasets()[1]
	m, dict := cloudflare.NewStringMatcher(d.Patterns), newDictionary(d.Patterns)
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for _, line := range d.Text {
				if got, want := len(m.MatchThreadSafe([]byte(line))), len(distinctWords(dict.find(line))); got != want {
					t.Errorf("得到 %d 个模式串，应为 %d", got, want)
				}
			}
		}()
	}
	wg.Wait()
}

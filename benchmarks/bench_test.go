package benchmarks

import (
	"os"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

var sink int

// BenchmarkAll 的子项名为 数据集/库/操作，每次迭代处理整份数据。
func BenchmarkAll(b *testing.B) {
	for _, d := range Datasets() {
		b.Run(d.Name, func(b *testing.B) {
			for _, e := range Engines {
				b.Run(e.Name, func(b *testing.B) { benchEngine(b, d, e) })
			}
		})
	}
}

func benchEngine(b *testing.B, d Dataset, e Engine) {
	b.Run("build", func(b *testing.B) {
		b.ReportAllocs()
		for range b.N {
			m, err := e.Build(d.Patterns)
			if err != nil {
				b.Fatal(err)
			}
			runtime.KeepAlive(m.Keep)
		}
	})
	runtime.GC()
	m, err := e.Build(d.Patterns)
	if err != nil {
		b.Fatal(err)
	}
	text, miss := m.Load(d.Text), m.Load(d.Miss)
	for _, w := range []struct {
		name string
		run  func() int
	}{
		{"findall", text.FindAll}, {"reuse", text.Reuse}, {"ismatch", text.IsMatch},
		{"findall_miss", miss.FindAll}, {"ismatch_miss", miss.IsMatch},
	} {
		if w.run == nil {
			continue
		}
		w.run() // 预热对象池和可复用的缓冲区
		runtime.GC()
		b.Run(w.name, func(b *testing.B) {
			b.ReportAllocs()
			for range b.N {
				sink += w.run()
			}
		})
	}
	runtime.KeepAlive(m.Keep)
}

// TestWritePatterns 把模式串写到 PATTERNS_DIR，供 TestFootprint 读取。
func TestWritePatterns(t *testing.T) {
	dir := os.Getenv("PATTERNS_DIR")
	if dir == "" {
		t.Skip("未设置 PATTERNS_DIR")
	}
	for _, d := range Datasets() {
		if err := os.WriteFile(dir+"/"+d.Name, []byte(strings.Join(d.Patterns, "\n")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// TestFootprint 在独立进程里构建一次，打印构建后常驻的堆内存和进程的峰值内存。
func TestFootprint(t *testing.T) {
	path, name := os.Getenv("PATTERNS_FILE"), os.Getenv("ENGINE")
	if path == "" {
		t.Skip("未设置 PATTERNS_FILE")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	patterns := strings.Split(string(data), "\n")
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	var m Matcher
	for _, e := range Engines {
		if e.Name == name {
			if m, err = e.Build(patterns); err != nil {
				t.Fatal(err)
			}
		}
	}
	var usage syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &usage); err != nil {
		t.Fatal(err)
	}
	runtime.GC()
	runtime.GC() // 第二次清掉 sync.Pool 里的残留
	runtime.ReadMemStats(&after)
	t.Logf("footprint live=%d peak=%d", int64(after.HeapAlloc)-int64(before.HeapAlloc), usage.Maxrss)
	runtime.KeepAlive(m.Keep)
	runtime.KeepAlive(patterns)
}

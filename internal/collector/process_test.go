package collector

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

func fakeProcDir(t testing.TB, count int) string {
	t.Helper()
	root := t.TempDir()
	for pid := 1; pid <= count; pid++ {
		id := strconv.Itoa(pid)
		dir := filepath.Join(root, id)
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
		stat := id + " (worker " + id + ") S 1 0 0 0 0 0 0 0 0 0 10 5\n"
		if err := os.WriteFile(filepath.Join(dir, "stat"), []byte(stat), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestTopCapacity(t *testing.T) {
	const count = 7
	p := NewProcessCollector(fakeProcDir(t, count))
	p.Top(6)
	for _, n := range []int{6, 10, 0} {
		got := p.Top(n)
		if len(got) != min(count, n) || cap(got) != len(got) {
			t.Errorf("Top(%d): len = %d, cap = %d, want both %d", n, len(got), cap(got), min(count, n))
		}
	}
}

func BenchmarkTop(b *testing.B) {
	p := NewProcessCollector(fakeProcDir(b, 500))
	top := p.Top(6)
	for b.Loop() {
		top = p.Top(6)
	}
	b.ReportMetric(float64(cap(top)), "slots/op")
}

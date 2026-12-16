package collector

import (
	"go-data/internal/domain"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"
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

func TestTopEquivalence(t *testing.T) {
	root := fakeProcDir(t, 32)
	old, p := NewProcessCollector(root), NewProcessCollector(root)
	synctest.Test(t, func(t *testing.T) {
		write := func(id, line string) {
			if err := os.WriteFile(filepath.Join(root, id, "stat"), []byte(id+" "+line+"\n"), 0644); err != nil {
				t.Fatal(err)
			}
		}
		write("1", "(short) Z 1 2")
		write("2", "(broken S 1 2")
		// The test clock holds now constant across both scans.
		check := func(n int) {
			t.Helper()
			want, got := old.referenceTop(n), p.Top(n)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Top(%d) = %#v, want %#v", n, got, want)
			}
			if !reflect.DeepEqual(p.prev, old.prev) {
				t.Fatal("PID samples differ")
			}
		}
		check(6)
		time.Sleep(2 * time.Second)
		const fields = " 1 0 0 0 0 0 0 0 0 0 "
		write("3", "(a ) (worker) name) Z"+fields+"30 7 0")
		write("4", "(reused) S"+fields+"1 0")
		write("5", "(long) R"+strings.Repeat(" ", 1200)+fields+"10 25")
		if err := os.Remove(filepath.Join(root, "6", "stat")); err != nil {
			t.Fatal(err)
		}
		write("7", "(spaces here) S"+fields+"10")
		write("8", "(worker) R"+fields+"bad 20")
		check(6)
		time.Sleep(time.Second)
		check(100)
	})
}

func BenchmarkTop(b *testing.B) {
	b.Run("Fake500", func(b *testing.B) { benchmarkTop(b, fakeProcDir(b, 500)) })
	b.Run("Real", func(b *testing.B) {
		if runtime.GOOS != "linux" {
			b.Skip("requires Linux procfs")
		}
		benchmarkTop(b, "/proc")
	})
}

func benchmarkTop(b *testing.B, root string) {
	for _, tc := range []struct {
		name string
		scan func(*ProcessCollector, int) []domain.ProcessInfo
	}{{"Before", (*ProcessCollector).referenceTop}, {"After", (*ProcessCollector).Top}} {
		b.Run(tc.name, func(b *testing.B) {
			p := NewProcessCollector(root)
			top := tc.scan(p, 6)
			b.ReportAllocs()
			for b.Loop() {
				top = tc.scan(p, 6)
			}
			b.ReportMetric(float64(cap(top)), "slots/op")
		})
	}
}

// Keep the original scan as a reference for output and benchmark comparisons.
func (p *ProcessCollector) referenceTop(n int) []domain.ProcessInfo {
	entries, err := os.ReadDir(p.procPath)
	if err != nil {
		return nil
	}
	now := time.Now()
	cur := map[int]procSample{}
	var out []domain.ProcessInfo

	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		name, ticks, ok := referenceReadProcStat(p.procPath, pid)
		if !ok {
			continue
		}
		cur[pid] = procSample{ticks: ticks, at: now}

		prev, ok := p.prev[pid]
		if !ok || ticks < prev.ticks {
			continue // no history yet, or PID reused (ticks can't decrease) — skip this tick
		}
		dSeconds := now.Sub(prev.at).Seconds()
		if dSeconds <= 0 {
			continue
		}
		cpuPct := 100 * float64(ticks-prev.ticks) / clockTicksPerSec / dSeconds
		out = append(out, domain.ProcessInfo{PID: pid, Name: name, CPUPct: cpuPct})
	}

	p.prev = cur // self-cleaning: exited PIDs simply aren't carried forward

	sort.Slice(out, func(i, j int) bool { return out[i].CPUPct > out[j].CPUPct })
	if out == nil {
		return nil
	}

	// History should retain only the winners, without their full stat lines.
	top := make([]domain.ProcessInfo, min(n, len(out)))
	copy(top, out)
	for i := range top {
		top[i].Name = strings.Clone(top[i].Name)
	}
	return top
}

// referenceReadProcStat parses /proc/<pid>/stat, returning comm and utime+stime ticks.
func referenceReadProcStat(procPath string, pid int) (name string, ticks uint64, ok bool) {
	data, err := os.ReadFile(filepath.Join(procPath, strconv.Itoa(pid), "stat"))
	if err != nil {
		return "", 0, false
	}
	line := string(data)
	open := strings.IndexByte(line, '(')
	close := strings.LastIndexByte(line, ')')
	if open < 0 || close < 0 || close < open {
		return "", 0, false
	}
	name = line[open+1 : close]
	rest := strings.Fields(line[close+1:])
	// rest[0]=state, [1]=ppid, ... [11]=utime, [12]=stime (0-indexed from state)
	if len(rest) < 13 {
		return "", 0, false
	}
	utime, _ := strconv.ParseUint(rest[11], 10, 64)
	stime, _ := strconv.ParseUint(rest[12], 10, 64)
	return name, utime + stime, true
}

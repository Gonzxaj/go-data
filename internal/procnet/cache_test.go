package procnet

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const tcpRow = "   0: 00000000:0050 04030201:D431 01 00000000:00000000 00:00000000 00000000 0 0 12345 1 0000000000000000 100 0 0 10 0\n"

func writeTable(t testing.TB, path, rows string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("sl local_address rem_address st\n"+rows), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTableCacheExpiry(t *testing.T) {
	now := time.Now()
	cache := tableCache{now: func() time.Time { return now }, tables: make(map[string]cachedTable)}
	path := filepath.Join(t.TempDir(), "tcp")
	writeTable(t, path, tcpRow)
	check := func(want int) {
		t.Helper()
		if got := len(cache.read(path)); got != want {
			t.Fatalf("got %d rows, want %d", got, want)
		}
	}
	check(1)
	writeTable(t, path, tcpRow+tcpRow)
	now = now.Add(time.Second - time.Nanosecond)
	check(1)
	now = now.Add(time.Nanosecond)
	check(2)
}

func TestReadEntriesSharedConcurrent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "tcp")
	writeTable(t, path, tcpRow)
	var results [32][]Entry
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = ReadEntriesShared(path) })
	}
	wg.Wait()
	for i, rows := range results {
		if len(rows) != 1 || &rows[0] != &results[0][0] {
			t.Fatalf("caller %d did not receive the same single row", i)
		}
	}
}

func BenchmarkCoincidentPolls(b *testing.B) {
	dir := filepath.Join(b.TempDir(), "proc", "1", "net")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		b.Fatal(err)
	}
	tcp, tcp6 := filepath.Join(dir, "tcp"), filepath.Join(dir, "tcp6")
	udp, udp6 := filepath.Join(dir, "udp"), filepath.Join(dir, "udp6")
	writeTable(b, tcp, strings.Repeat(tcpRow, 300))
	for _, path := range []string{tcp6, udp, udp6} {
		writeTable(b, path, "")
	}

	now := time.Now()
	cache := tableCache{now: func() time.Time { return now }, tables: make(map[string]cachedTable)}
	run := func(b *testing.B, read func(string) []Entry) {
		for b.Loop() {
			now = now.Add(10 * time.Second)
			// Fallback dump, bound ports, then ConnWatcher.
			for _, path := range [...]string{tcp, tcp6, tcp, tcp6, udp, udp6, tcp, tcp6} {
				read(path)
			}
		}
	}
	b.Run("before", func(b *testing.B) { run(b, ReadEntries) })
	b.Run("shared", func(b *testing.B) { run(b, cache.read) })
}

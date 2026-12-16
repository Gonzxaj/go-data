package collector

import (
	"bytes"
	"go-data/internal/domain"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

const clockTicksPerSec = 100 // USER_HZ, effectively always 100 on Linux

type procSample struct {
	ticks uint64
	at    time.Time
}

// ProcessCollector tracks per-PID CPU ticks across calls to compute %CPU,
// mirroring what apps.plugin/top do.
//
// procPath is "/proc" when unmounted, or a mounted host /proc (e.g.
// "/hostproc"). Unlike /proc/net/*, /proc/<pid>/stat isn't scoped per
// network namespace, so reading it straight through the mounted host /proc
// (no PID-1 indirection needed) already gives the host's real process list
// instead of just this container's own PID namespace.
type ProcessCollector struct {
	procPath string
	prev     map[int]procSample
}

func NewProcessCollector(procPath string) *ProcessCollector {
	return &ProcessCollector{procPath: procPath, prev: map[int]procSample{}}
}

// Top returns the n processes with the highest CPU% since the previous call.
func (p *ProcessCollector) Top(n int) []domain.ProcessInfo {
	entries, err := os.ReadDir(p.procPath)
	if err != nil {
		return nil
	}
	now := time.Now()
	cur := map[int]procSample{}
	var out []domain.ProcessInfo
	var buf [1024]byte

	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		name, ticks, ok := readProcStat(p.procPath, pid, buf[:])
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
	return top
}

// readProcStat parses /proc/<pid>/stat, returning comm and utime+stime ticks.
func readProcStat(procPath string, pid int, buf []byte) (name string, ticks uint64, ok bool) {
	f, err := os.Open(filepath.Join(procPath, strconv.Itoa(pid), "stat"))
	if err != nil {
		return "", 0, false
	}
	defer f.Close()
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return "", 0, false
	}
	line := buf[:n]
	if n == len(buf) || (n > 0 && line[n-1] != '\n') {
		// A long stat line may extend past the scan buffer.
		tail, err := io.ReadAll(f)
		if err != nil {
			return "", 0, false
		}
		line = append(line, tail...)
	}
	open := bytes.IndexByte(line, '(')
	close := bytes.LastIndexByte(line, ')')
	if open < 0 || close < open {
		return "", 0, false
	}

	// Count from state (field 0) and stop after utime and stime.
	i := 0
	for field := range bytes.FieldsSeq(line[close+1:]) {
		switch i {
		case 11:
			ticks, _ = strconv.ParseUint(string(field), 10, 64)
		case 12:
			stime, _ := strconv.ParseUint(string(field), 10, 64)
			return string(line[open+1 : close]), ticks + stime, true
		}
		i++
	}
	return "", 0, false
}

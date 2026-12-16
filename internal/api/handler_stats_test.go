package api

import (
	"go-data/internal/domain"
	"go-data/internal/storage"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func statsSnapshot(i int) domain.Metrics {
	v := float64(i) + 0.125
	return domain.Metrics{
		Time:      time.Unix(1700000000+int64(i), 0).UTC(),
		CPU:       domain.CPU{UsagePct: v / 4, UserPct: 12.5, SystemPct: 2.7, IdlePct: 84.8, PerCore: []float64{10, 15, 20, 25, 12, 17, 22, 27}},
		RAM:       domain.RAM{TotalKB: 16000000, UsedKB: 8000000, UsedPct: 50, CachePct: v / 5},
		Swap:      domain.Swap{Present: true, TotalKB: 1000000, UsedKB: 10000, UsedPct: 1},
		Load:      domain.Load{Load1: 1.3, Load5: 1.1, Load15: 0.9, NormalizedPct: 16.25},
		Disks:     []domain.Disk{{Mount: "/", Device: "sda", FSType: "ext4", TotalBytes: 1 << 38, AvailBytes: 1 << 37, UsedPct: 50}, {Mount: "/data", Device: "sdb", FSType: "xfs", TotalBytes: 1 << 40, AvailBytes: 1 << 38, UsedPct: v / 4}},
		DiskIO:    []domain.DiskIO{{Device: "sda", ReadBps: 4096, LatencyMs: 1.2}, {Device: "sdb", WriteBps: 8192, LatencyMs: v / 100}},
		Net:       []domain.NetIface{{Name: "eth0", RxBps: 100000 + v, TxBps: 2048}, {Name: "eth1", RxBps: 2048, TxBps: v}, {Name: "lo", RxBps: 512, TxBps: 512}},
		Temp:      []domain.Temp{{Zone: "cpu", Label: "Package", Celsius: 42 + v/20, IsPrimaryCPU: true}},
		Sockets:   domain.Sockets{TCPInUse: 12, TotalUsed: 55},
		Processes: []domain.ProcessInfo{{PID: 101, Name: "postgres", CPUPct: 12.3}, {PID: 102, Name: "nginx", CPUPct: 8.2}, {PID: 103, Name: "redis", CPUPct: 4.6}, {PID: 104, Name: "go-data", CPUPct: 2.1}, {PID: 105, Name: "dockerd", CPUPct: 1.6}, {PID: 106, Name: "systemd", CPUPct: 0.2}},
	}
}

func benchmarkStatsStore() *Handler {
	h := &Handler{Mem: storage.NewMemoryStore()}
	for i := range 300 {
		h.Mem.Save(statsSnapshot(i))
	}
	return h
}

func BenchmarkStatsHandler(b *testing.B) {
	h := benchmarkStatsStore()
	r := httptest.NewRequest("GET", "/api/stats", nil)
	for b.Loop() {
		h.Stats(httptest.NewRecorder(), r)
	}
}

func BenchmarkHistoryHandler(b *testing.B) {
	h := benchmarkStatsStore()
	r := httptest.NewRequest("GET", "/api/history?metric=net.rx_bps&of=total&points=60", nil)
	for b.Loop() {
		h.History(httptest.NewRecorder(), r)
	}
}

func TestHistoryBuckets(t *testing.T) {
	h := &Handler{Mem: storage.NewMemoryStore()}
	for i := range 307 {
		m := statsSnapshot(i)
		if i%3 == 0 {
			m.Disks = m.Disks[:1]
		}
		h.Mem.Save(m)
	}
	for _, query := range []string{
		"cpu.usage_pct&points=7", "ram.cache_pct&points=0", "swap.used_pct&points=1", "load.normalized_pct&points=3",
		"disk.used_pct&of=/data&points=9", "disk_io.latency_ms&points=61", "net.rx_bps&of=total&points=400", "temp.celsius&points=5", "net.tx_bps&of=missing&points=2",
	} {
		t.Run(query, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/api/history?metric="+query, nil)
			got := httptest.NewRecorder()
			h.History(got, r)
			q := r.URL.Query()
			metric := q.Get("metric")
			points, _ := strconv.Atoi(q.Get("points"))
			if points <= 0 {
				points = 60
			}
			// Reference the original bucketing algorithm on untrimmed snapshots.
			var samples []historyPoint
			for i := 7; i < 307; i++ {
				m := statsSnapshot(i)
				if i%3 == 0 {
					m.Disks = m.Disks[:1]
				}
				if v, ok := metricValue(m, metric, q.Get("of")); ok {
					samples = append(samples, historyPoint{m.Time.Unix(), v})
				}
			}
			var out []historyPoint
			size := max(1, len(samples)/points)
			for i := 0; i < len(samples); i += size {
				chunk := samples[i:min(i+size, len(samples))]
				var sumT, sumV float64
				for _, s := range chunk {
					sumT += float64(s.Time)
					sumV += s.Value
				}
				n := float64(len(chunk))
				out = append(out, historyPoint{int64(sumT / n), sumV / n})
			}
			want := httptest.NewRecorder()
			writeJSON(want, historyResponse{Metric: metric, Points: out})
			if got.Body.String() != want.Body.String() {
				t.Errorf("got %s, want %s", got.Body, want.Body)
			}
		})
	}
}

func TestStatsSnapshot(t *testing.T) {
	h := &Handler{Mem: storage.NewMemoryStore()}
	for _, m := range []domain.Metrics{{}, statsSnapshot(1), statsSnapshot(2)} {
		if !m.Time.IsZero() {
			h.Mem.Save(m)
		}
		got, want := httptest.NewRecorder(), httptest.NewRecorder()
		h.Stats(got, httptest.NewRequest("GET", "/api/stats", nil))
		writeJSON(want, m)
		if got.Body.String() != want.Body.String() {
			t.Fatalf("got %s, want %s", got.Body, want.Body)
		}
	}
}

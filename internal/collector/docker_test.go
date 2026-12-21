package collector

import (
	"context"
	"fmt"
	"go-data/internal/domain"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestContainerMemoryStatsCacheBytes(t *testing.T) {
	cases := []struct {
		name string
		m    containerMemoryStats
		want uint64
	}{
		{
			name: "cgroup v2 (inactive_file) — a torrent client with heavy disk I/O shouldn't look like it's using all its cache as real memory",
			m: containerMemoryStats{
				Usage: 8_900_000_000,
				Stats: struct {
					Cache             uint64 `json:"cache"`
					TotalInactiveFile uint64 `json:"total_inactive_file"`
					InactiveFile      uint64 `json:"inactive_file"`
				}{InactiveFile: 8_600_000_000},
			},
			want: 8_600_000_000,
		},
		{
			name: "cgroup v1 (total_inactive_file) takes priority over a stale cache field",
			m: containerMemoryStats{
				Usage: 1000,
				Stats: struct {
					Cache             uint64 `json:"cache"`
					TotalInactiveFile uint64 `json:"total_inactive_file"`
					InactiveFile      uint64 `json:"inactive_file"`
				}{TotalInactiveFile: 400, Cache: 999},
			},
			want: 400,
		},
		{
			name: "no cache stats available at all",
			m:    containerMemoryStats{Usage: 1000},
			want: 0,
		},
	}

	for _, c := range cases {
		if got := c.m.cacheBytes(); got != c.want {
			t.Errorf("%s: cacheBytes() = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestAttachLiveStatsMemoryMatchesDockerStatsFormula(t *testing.T) {
	// Reproduces the real qbittorrent case: docker stats reported ~287MiB
	// used, but the raw cgroup usage (inflated by disk-write page cache from
	// torrenting) was ~8.9GB — used_bytes must subtract the cache, not report
	// the raw usage.
	m := containerMemoryStats{
		Usage: 8_914_313_216,
		Limit: 16_511_410_176,
	}
	m.Stats.InactiveFile = 8_613_000_000 // page cache from heavy disk I/O

	got := m.Usage - m.cacheBytes()
	want := uint64(301_313_216) // ~287MiB, in the same ballpark as `docker stats`
	if got != want {
		t.Fatalf("used bytes = %d, want %d", got, want)
	}
}

type dockerTransport http.HandlerFunc

func (fn dockerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	w := httptest.NewRecorder()
	fn(w, r)
	return w.Result(), nil
}

func fakeDocker(t *testing.T, api string, handler http.HandlerFunc) *DockerCollector {
	t.Helper()
	transport := dockerTransport(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/_ping":
			w.Header().Set("API-Version", api)
			fmt.Fprint(w, "OK")
		case "/system/df", "/containers/a/json", "/containers/b/json":
			fmt.Fprint(w, "{}")
		default:
			handler(w, r)
		}
	})
	return newDockerCollector(&http.Client{Transport: transport})
}

func TestDockerSizesAndPorts(t *testing.T) {
	var size, body string
	d := fakeDocker(t, "1.40", func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Query().Get("size") != size || r.URL.Query().Get("all") != "true" {
			t.Errorf("list URL %s, want size %q", r.URL, size)
		}
		fmt.Fprint(w, body)
	})
	if d.oneShot {
		t.Fatal("one-shot enabled on API 1.40")
	}
	const ports = `"Ports":[{"PrivatePort":90,"Type":"udp"},{"IP":"0.0.0.0","PublicPort":8080,"PrivatePort":80,"Type":"tcp"},{"IP":"::","PublicPort":8080,"PrivatePort":80,"Type":"tcp"}]`
	for i, tc := range []struct {
		size string
		body string
		want containerSizes
	}{
		{"true", `[{"Id":"a","SizeRw":10,"SizeRootFs":20,` + ports + `}]`, containerSizes{10, 20}},
		{"", `[{"Id":"a",` + ports + `}]`, containerSizes{10, 20}},
		{"true", `[{"Id":"a","SizeRw":0,"SizeRootFs":30,` + ports + `}]`, containerSizes{0, 30}},
		{"", `[]`, containerSizes{}},
	} {
		if i == 2 {
			d.lastSizeFetch = time.Now().Add(-15 * time.Second)
		}
		size, body = tc.size, tc.body
		d.refresh()
		if i == 3 {
			if len(d.sizes) != 0 || len(d.Snapshot()) != 0 {
				t.Fatal("removed container retained")
			}
			continue
		}
		c := d.Snapshot()[0]
		if c.SizeRwBytes != tc.want.SizeRw || d.sizes["a"] != tc.want {
			t.Fatalf("refresh %d: %+v, cache %+v", i, c, d.sizes)
		}
		if !slices.Equal(c.Ports, []domain.Port{{HostIP: "0.0.0.0", HostPort: 8080, ContainerPort: 80, Proto: "tcp", Published: true}, {ContainerPort: 90, Proto: "udp"}}) ||
			!slices.Equal(c.PortChips, []domain.PortChip{{Label: "8080→80/tcp", Published: true}, {Label: "90/udp"}}) {
			t.Fatalf("ports %+v chips %+v", c.Ports, c.PortChips)
		}
	}
}

func TestDockerSampleTimes(t *testing.T) {
	var sent []time.Time
	d := fakeDocker(t, "1.41", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/containers/json" {
			fmt.Fprint(w, `[{"Id":"a","State":"running"},{"Id":"b","State":"running"}]`)
			return
		}
		if r.URL.Query().Get("stream") != "false" || r.URL.Query().Get("one-shot") != "true" {
			t.Errorf("stats URL %s", r.URL)
		}
		sent = append(sent, time.Now())
		fmt.Fprint(w, `{"networks":{"eth0":{"rx_bytes":150}},"blkio_stats":{"io_service_bytes_recursive":[{"op":"Write","value":300}]}}`)
	})
	start := time.Now().Add(-time.Second)
	for _, id := range []string{"a", "b"} {
		d.prevStats[id] = dockerPrevSample{at: start, netRx: 50, blkWrite: 100}
	}
	d.refresh()
	items := d.Snapshot()
	if len(items) != 2 {
		t.Fatal(items)
	}
	if len(sent) != 2 {
		t.Fatal(sent)
	}
	for i, c := range items {
		at := d.prevStats[c.ID].at
		if at.Before(sent[i]) {
			t.Fatalf("%s timestamp precedes response", c.ID)
		}
		elapsed := at.Sub(start).Seconds()
		if c.NetRxBps != 100/elapsed || c.BlockWriteBps != 200/elapsed {
			t.Fatalf("%s rates %+v over %v seconds", c.ID, c, elapsed)
		}
	}
}

func BenchmarkDockerPorts(b *testing.B) {
	var ports []domain.Port
	for i := 1; i <= 64; i++ {
		p := domain.Port{HostPort: 8000 + i, ContainerPort: i, Published: true, Proto: "tcp"}
		ports = append(ports, p, p)
	}
	for _, name := range []string{"before", "after"} {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				uniq := dedupePorts(ports)
				if name == "before" {
					uniq = dedupePorts(ports)
				}
				buildPortChips(uniq)
			}
		})
	}
}

// Boot race: docker-proxy not listening yet. The collector must report the
// outage, then recover on its own (or via Retry) once the API answers.
func TestDockerRecoversAfterUnreachable(t *testing.T) {
	var up atomic.Bool
	transport := dockerTransport(func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		switch r.URL.Path {
		case "/_ping":
			fmt.Fprint(w, "OK")
		case "/containers/json":
			fmt.Fprint(w, `[{"Id":"a","Names":["/web"],"State":"running"}]`)
		default:
			fmt.Fprint(w, "{}")
		}
	})
	d := newDockerCollector(&http.Client{Transport: transport})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go d.Run(ctx, time.Hour) // only Retry drives refreshes after the first one

	d.Retry(ctx)
	if ok, msg := d.Status(); ok || !strings.Contains(msg, "unreachable") {
		t.Fatalf("want unreachable, got ok=%v %q", ok, msg)
	}
	up.Store(true)
	d.Retry(ctx)
	if ok, msg := d.Status(); !ok || len(d.Snapshot()) != 1 {
		t.Fatalf("want recovered with 1 container, got ok=%v %q %d", ok, msg, len(d.Snapshot()))
	}
	up.Store(false)
	d.Retry(ctx)
	if ok, _ := d.Status(); ok || len(d.Snapshot()) != 0 {
		t.Fatal("want outage reported and stale containers dropped")
	}
}

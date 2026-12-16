package storage

import (
	"net/http"
	"net/http/httptest"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

func TestInfluxDown(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-release
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()
	store := NewInfluxStore(server.URL, "", "org", "bucket")
	defer store.Close()
	unblock := sync.OnceFunc(func() { close(release) })
	defer unblock()

	fields := map[string]interface{}{"value": 1}
	write := func() error {
		return store.WritePoint("test", nil, fields, time.Now())
	}
	// Hold the first batch in flight so even a fast localhost backs up.
	for range 4 {
		if err := write(); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("no write request")
	}

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)
	result := make(chan int, 1)
	go func() {
		dropped := 0
		for range 10000 {
			if write() == errInfluxFull {
				dropped++
			}
		}
		result <- dropped
	}()
	select {
	case dropped := <-result:
		if dropped == 0 {
			t.Error("expected overflow while HTTP was stalled")
		}
	case <-time.After(2 * time.Second):
		unblock()
		<-result
		t.Fatal("writes blocked behind HTTP")
	}
	runtime.GC()
	runtime.ReadMemStats(&after)
	if after.HeapAlloc > before.HeapAlloc+2<<20 {
		t.Errorf("retained %d bytes during outage", after.HeapAlloc-before.HeapAlloc)
	}
}

func BenchmarkInfluxWritePoint(b *testing.B) {
	fields := map[string]interface{}{"value": 1}
	now := time.Now()
	for _, name := range []string{"available", "full"} {
		b.Run(name, func(b *testing.B) {
			store := &InfluxStore{points: make(chan *write.Point, 1)}
			if name == "full" {
				store.WritePoint("test", nil, fields, now)
			}
			for b.Loop() {
				if store.WritePoint("test", nil, fields, now) == nil {
					<-store.points
				}
			}
		})
	}
}

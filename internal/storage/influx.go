package storage

import (
	"errors"
	"go-data/internal/domain"
	"log"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api/write"
)

var errInfluxFull = errors.New("influx write queue full")

type InfluxStore struct {
	client influxdb2.Client
	points chan *write.Point
	done   chan struct{}
}

func NewInfluxStore(url, token, org, bucket string) *InfluxStore {
	// v2.12.0 queues max(1, limit/batchSize) retry batches, evicting the
	// oldest on overflow. Small batches keep the 1s flush at ~1 point/s
	// and cap retries at 150 batches (600 points, ~10 minutes of input).
	// New writes drive retries. The default 5 retries or 180s expiry can
	// discard batches sooner.
	opts := influxdb2.DefaultOptions().SetBatchSize(4).SetFlushInterval(1000).SetRetryBufferLimit(600)
	client := influxdb2.NewClientWithOptions(url, token, opts)
	w := client.WriteAPI(org, bucket)
	errs := w.Errors()
	go func() {
		for err := range errs {
			log.Printf("influx write: %v", err)
		}
	}()

	// WriteAPI's unbuffered bufferCh and writeCh can stall behind HTTP.
	// Only this worker waits. Drop incoming points when 32 are pending.
	i := &InfluxStore{client: client, points: make(chan *write.Point, 32), done: make(chan struct{})}
	go func() {
		defer close(i.done)
		for point := range i.points {
			w.WritePoint(point)
		}
	}()
	return i
}

// Close drains pending points after producers stop. Client.Close flushes
// the WriteAPI (including a final attempt for unexpired retries).
func (i *InfluxStore) Close() {
	close(i.points)
	<-i.done
	i.client.Close()
}

// WritePoint writes an arbitrary point through the same already-configured
// client — for callers (like internal/netmon) whose data doesn't fit
// domain.Metrics's fixed shape, so they don't need a second Influx
// connection of their own. Queue overflow returns an error. Client errors are logged.
func (i *InfluxStore) WritePoint(measurement string, tags map[string]string, fields map[string]interface{}, t time.Time) error {
	select {
	case i.points <- influxdb2.NewPoint(measurement, tags, fields, t):
		return nil
	default:
		return errInfluxFull
	}
}

func (i *InfluxStore) Save(p domain.Metrics) error {
	var diskUsedPct float64
	for _, d := range p.Disks {
		if d.Mount == "/" {
			diskUsedPct = d.UsedPct
			break
		}
	}
	return i.WritePoint(
		"system",
		nil,
		map[string]interface{}{
			"cpu_usage_pct": p.CPU.UsagePct,
			"ram_used_pct":  p.RAM.UsedPct,
			"load1":         p.Load.Load1,
			"disk_used_pct": diskUsedPct,
		},
		p.Time,
	)
}

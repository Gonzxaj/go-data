package collector

import (
	"go-data/internal/config"
	"testing"
)

func TestSystemIntervals(t *testing.T) {
	var cfg config.Config
	cfg.LoadIntervalSec = 5
	cfg.RAMIntervalSec = 1
	c := NewSystemCollector(cfg)
	for tick := range 11 {
		if c.tick != tick {
			t.Fatalf("collector tick = %d, want %d", c.tick, tick)
		}
		// Impossible readings distinguish a skipped read from an unchanged sample.
		c.last.RAM.UsedPct = -1
		c.last.Load.Load1 = -1
		m := c.Collect()
		if m.RAM.UsedPct == -1 {
			t.Fatalf("tick %d: RAM was skipped", tick)
		}
		if refreshed := m.Load.Load1 != -1; refreshed != (tick%5 == 0) {
			t.Fatalf("tick %d: load refreshed = %v", tick, refreshed)
		}
	}
}

func BenchmarkSystemIntervals(b *testing.B) {
	for _, tc := range []struct {
		name                         string
		load, temperature, diskUsage int
	}{
		{"EverySecond", 1, 1, 1},
		{"Defaults", 5, 10, 30},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var cfg config.Config
			cfg.HostProcPath = "/proc"
			cfg.LoadIntervalSec = tc.load
			cfg.TemperatureIntervalSec = tc.temperature
			cfg.DiskUsageIntervalSec = tc.diskUsage
			c := NewSystemCollector(cfg)
			for b.Loop() {
				c.Collect()
			}
		})
	}
}

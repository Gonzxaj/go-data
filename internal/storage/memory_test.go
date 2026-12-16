package storage

import (
	"go-data/internal/domain"
	"testing"
)

func TestMemoryStoreWrap(t *testing.T) {
	s := NewMemoryStore()
	if _, ok := s.Latest(); ok || s.GetAll() != nil {
		t.Fatal("expected empty store")
	}
	m := domain.Metrics{
		CPU:       domain.CPU{PerCore: []float64{1}},
		Processes: []domain.ProcessInfo{{PID: 1}},
		Disks:     []domain.Disk{{Mount: "/", Device: "sda"}},
		Temp:      []domain.Temp{{Zone: "cpu", Label: "Package"}},
	}
	for i := range 607 {
		m.CPU.UsagePct = float64(i)
		s.Save(m)
	}
	all := s.GetAll()
	if len(all) != 300 {
		t.Fatalf("got %d snapshots", len(all))
	}
	for i, p := range all {
		if p.CPU.UsagePct != float64(i+307) {
			t.Fatalf("out of order at %d", i)
		}
		if i < 299 && (p.Processes != nil || p.CPU.PerCore != nil || p.Disks[0].Device != "" || p.Temp[0].Label != "") {
			t.Fatalf("untrimmed history at %d", i)
		}
	}
	all[299] = domain.Metrics{}
	latest, ok := s.Latest()
	if !ok || latest.CPU.UsagePct != 606 || len(latest.Processes) != 1 || len(latest.CPU.PerCore) != 1 || latest.Disks[0].Device != "sda" || latest.Temp[0].Label != "Package" {
		t.Fatal("latest snapshot incomplete")
	}
}

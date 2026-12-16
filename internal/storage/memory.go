package storage

import (
	"go-data/internal/domain"
	"slices"
	"sync"
)

const HistoryCapacity = 300

type MemoryStore struct {
	data         [HistoryCapacity]domain.Metrics
	start, count int
	mu           sync.RWMutex
}

func NewMemoryStore() *MemoryStore { return &MemoryStore{} }

func (m *MemoryStore) Save(p domain.Metrics) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	next := (m.start + m.count) % len(m.data)
	if m.count > 0 {
		trimHistory(&m.data[(next+len(m.data)-1)%len(m.data)])
	}
	m.data[next] = p
	if m.count < len(m.data) {
		m.count++
	} else {
		m.start = (m.start + 1) % len(m.data)
	}
	return nil
}

// trimHistory keeps only fields used by api.metricValue once a snapshot
// is no longer current. Clone before editing slices shared with readers.
func trimHistory(p *domain.Metrics) {
	p.Processes = nil
	p.CPU.PerCore = nil
	p.Sockets = domain.Sockets{}
	p.RAM = domain.RAM{UsedPct: p.RAM.UsedPct, AvailablePct: p.RAM.AvailablePct, FreePct: p.RAM.FreePct, CachePct: p.RAM.CachePct}
	p.Swap = domain.Swap{UsedPct: p.Swap.UsedPct}
	p.Disks = slices.Clone(p.Disks)
	for i := range p.Disks {
		d := &p.Disks[i]
		d.Device, d.FSType, d.UsedBytes = "", "", 0
	}
	p.Temp = slices.Clone(p.Temp)
	for i := range p.Temp {
		p.Temp[i].Label = ""
	}
}

func (m *MemoryStore) Latest() (domain.Metrics, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.count == 0 {
		return domain.Metrics{}, false
	}
	return m.data[(m.start+m.count-1)%len(m.data)], true
}

// Range visits snapshots oldest first under the read lock.
// The callback must not modify snapshots or call back into the store.
func (m *MemoryStore) Range(visit func(domain.Metrics)) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for i := range m.count {
		visit(m.data[(m.start+i)%len(m.data)])
	}
}

func (m *MemoryStore) GetAll() []domain.Metrics {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.count == 0 {
		return nil
	}
	out := make([]domain.Metrics, m.count)
	n := copy(out, m.data[m.start:])
	copy(out[n:], m.data[:m.count-n])
	return out
}

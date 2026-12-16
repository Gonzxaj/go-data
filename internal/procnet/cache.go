package procnet

import (
	"sync"
	"time"
)

type cachedTable struct {
	readAt  time.Time
	entries []Entry
}

type tableCache struct {
	mu     sync.Mutex
	now    func() time.Time
	tables map[string]cachedTable
}

var shared = tableCache{now: time.Now, tables: make(map[string]cachedTable)}

// ReadEntriesShared reuses the last read of path for one second so polls
// that coincide only parse the table once. Callers must not modify the
// returned slice, its entries or their IP bytes.
func ReadEntriesShared(path string) []Entry {
	return shared.read(path)
}

func (c *tableCache) read(path string) []Entry {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := c.now()
	if table, ok := c.tables[path]; ok && now.Sub(table.readAt) < time.Second {
		return table.entries
	}
	entries := ReadEntries(path)
	c.tables[path] = cachedTable{readAt: now, entries: entries}
	return entries
}

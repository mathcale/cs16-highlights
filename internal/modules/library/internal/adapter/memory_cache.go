package adapter

import (
	"sync"
	"time"

	"github.com/mathcale/cs16-highlights/internal/modules/library/domain"
)

type cacheKey struct {
	path    string
	size    int64
	modTime int64
}

// MemoryCache keeps metadata for the life of the process. An entry only matches while the size
// and modification time are unchanged.
type MemoryCache struct {
	mu      sync.RWMutex
	entries map[cacheKey]domain.Metadata
}

func NewMemoryCache() *MemoryCache {
	return &MemoryCache{entries: make(map[cacheKey]domain.Metadata)}
}

func (c *MemoryCache) Get(path string, size int64, modTime time.Time) (domain.Metadata, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	m, ok := c.entries[cacheKey{path, size, modTime.UnixNano()}]
	return m, ok
}

func (c *MemoryCache) Put(path string, size int64, modTime time.Time, m domain.Metadata) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[cacheKey{path, size, modTime.UnixNano()}] = m
}

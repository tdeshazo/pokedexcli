package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func newCacheEntry(val []byte) cacheEntry {
	return cacheEntry{createdAt: time.Now(), val: val}
}

type Cache struct {
	mu       sync.Mutex
	entries  map[string]cacheEntry
	interval time.Duration
}

func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		entries:  map[string]cacheEntry{},
		interval: interval,
	}
	ticker := time.NewTicker(interval)
	go c.reapLoop(ticker)

	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	c.entries[key] = newCacheEntry(val)
	c.mu.Unlock()
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	e, ok := c.entries[key]
	c.mu.Unlock()

	return e.val, ok
}

func (c *Cache) reapLoop(ticker *time.Ticker) {
	for t := range ticker.C {
		c.mu.Lock()
		for k, e := range c.entries {
			if t.Sub(e.createdAt) > c.interval {
				delete(c.entries, k)
			}
		}
		c.mu.Unlock()
	}
}

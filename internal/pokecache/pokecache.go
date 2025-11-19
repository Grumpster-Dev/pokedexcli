package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	entries map[string]cacheEntry
	mu      sync.Mutex
}

func NewCache(reapInterval time.Duration) *Cache {
	if reapInterval <= 0 {
		reapInterval = time.Minute
	}
	c := &Cache{
		entries: make(map[string]cacheEntry),
	}
	go func() {
		ticker := time.NewTicker(reapInterval)
		defer ticker.Stop()
		for range ticker.C {
			c.reapLoop(reapInterval)
		}
	}()
	return c
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()         // acquire the key; other goroutines block here
	defer c.mu.Unlock() // release on any exit

	//if c.entries == nil {
	//    c.entries = make(map[string]cacheEntry)
	//}
	c.entries[key] = cacheEntry{
		createdAt: time.Now(),
		val:       append([]byte(nil), val...),
	}

}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	e, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), e.val...), true
}

func (c *Cache) reapLoop(d time.Duration) {
	cutoff := time.Now().Add(-d)
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, e := range c.entries {
		if e.createdAt.Before(cutoff) {
			delete(c.entries, k)
		}
	}

}

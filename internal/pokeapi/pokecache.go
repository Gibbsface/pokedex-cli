package pokeapi

import (
	"sync"
	"time"
)

type Cache struct {
	entries map[string]cacheEntry
	verby   bool
	mu      sync.RWMutex
}

type cacheEntry struct {
	createdAt time.Time
	val       any
}

func NewCache(interval int, verby bool) *Cache {
	c := Cache{
		entries: make(map[string]cacheEntry),
		verby:   verby,
		mu:      sync.RWMutex{},
	}
	//go c.reapLoop(time.Duration(interval))
	return &c
}

func (c *Cache) Add(url string, v any) {
	c.entries[url] = cacheEntry{
		createdAt: time.Now(),
		val:       v,
	}
}

func (c *Cache) Get(url string) (any, bool) {
	entry, ok := c.entries[url]
	if !ok {
		return nil, false
	}
	return entry.val, ok
}

// func (c *Cache) reapLoop(interval time.Duration) {
// 	ticker := time.NewTicker(interval)
// 	for range ticker.C {
// 		c.mu.Lock()
// 		for key, entry := range c.c {
// 			if time.Since(entry.createdAt) > interval {
// 				delete(c.c, key)
// 			}
// 		}
// 		c.mu.Unlock()
// 	}
// }

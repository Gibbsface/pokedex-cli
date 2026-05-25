package pokeapi

import (
	"fmt"
	"sync"
	"time"
)

func NewCache() *cache {

	newCache := &cache{
		entries: make(map[string]*entry),
		mu:      sync.RWMutex{},
	}

	go newCache.reapLoop(REAP_INTERVAL)

	return newCache
}

func (c *cache) reapLoop(interval int) {
	duration := time.Duration(interval * int(time.Second))
	t := time.NewTicker(duration)

	if VERBY {
		fmt.Println("Starting Reap Loop...")
	}

	// loop will activate every tick
	for range t.C {

		// The Reapening!
		c.mu.Lock()
		for url, entry := range c.entries {
			if entry.isStale {
				if VERBY {
					fmt.Printf("reaping!")
				}
				delete(c.entries, url)
			} else {
				if VERBY {
					fmt.Printf("marking %v. ", url)
				}
				entry.isStale = true
			}
		}
		c.mu.Unlock()
	}
}

func (c *cache) Add(url string, value any) {
	if VERBY {
		fmt.Printf("Caching: %v\n", url)
	}

	e := &entry{
		data:    value,
		isStale: false,
	}

	c.mu.Lock()
	c.entries[url] = e
	c.mu.Unlock()
}

func (c *cache) Get(url string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if ans, ok := c.entries[url]; ok {
		return ans.data, ok
	}
	return nil, false
}

package pokeapi

import (
	"fmt"
	"sync"
	"time"
)

func NewCache() *cache {
	entriesMap := make(map[string]map[any]*entry)

	entriesMap[KIND_MAP] = make(map[any]*entry)
	entriesMap[KIND_ENCOUNTERS] = make(map[any]*entry)
	entriesMap[KIND_POKEMON] = make(map[any]*entry)

	newCache := cache{
		entries: entriesMap,
		mu:      sync.RWMutex{},
	}

	go newCache.reapLoop(REAP_INTERVAL)

	return &newCache
}

func (c *cache) reapLoop(interval int) {
	duration := time.Duration(interval * int(time.Second))
	t := time.NewTicker(duration)

	if VERBY {
		fmt.Println("starting reap loop...")
	}

	for range t.C {

		if VERBY {
			fmt.Printf("The Reapening!")
		}

		c.mu.Lock()
		for kind, entryMap := range c.entries {
			for key, entry := range entryMap {

				// inner loop through [kind][key]
				if VERBY {
					fmt.Printf("checking [%v][%v]: ", kind, key)
				}

				if entry.isStale {
					if VERBY {
						fmt.Printf("reaping! ")
					}
					delete(c.entries[kind], key)
				} else {
					if VERBY {
						fmt.Printf("marking...")
					}
					entry.isStale = true
				}
				//finish inner loop

			}
		}
		c.mu.Unlock()

		if VERBY {
			fmt.Println("Done...")
		}
	}
}

func (c *cache) Add(kind string, key any, value any) {
	fmt.Printf("Adding cache: %v, %v", kind, key)

	e := &entry{
		kind:    kind,
		data:    value,
		isStale: false,
	}

	c.mu.Lock()
	c.entries[kind][key] = e
	c.mu.Unlock()
}

func (c *cache) Get(kind string, key any) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	ans, ok := c.entries[kind][key]
	if !ok {
		return nil, false
	}
	return ans.data, ok
}

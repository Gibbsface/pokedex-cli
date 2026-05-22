package pokeapi

func StartPokeCache() error {
	return nil
}

// type cache struct {
// 	entries []entry
// 	mu      sync.RWMutex
// }

// type entry struct {
// 	kind        string
// 	data        any
// 	timeCreated time.Time
// }

// func NewCache(interval int, verby bool) *cache {
// 	//go c.reapLoop(time.Duration(interval))
// 	return &cache{
// 		entries: []entry{},
// 		mu:      sync.RWMutex{},
// 	}
// }

// func (c *cache) Add(kind string, data any) {
// 	e := entry{
// 		kind:        kind,
// 		data:        data,
// 		timeCreated: time.Now(),
// 	}
// 	c.mu.Lock()
// 	c.entries = append(c.entries, e)
// 	c.mu.Unlock()
// }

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

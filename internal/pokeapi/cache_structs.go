package pokeapi

import "sync"

type cache struct {
	entries map[string]*entry
	mu      sync.RWMutex
}

type entry struct {
	isStale bool
	data    any
}

// type mapCacheEntry struct {
// 	locations []string
// 	isStale   bool
// }

// type encountersCacheEntry struct {
// 	pokemen []string
// 	isStale bool
// }

// type pokemonCacheEntry struct {
// 	info    map[string]any
// 	isStale bool
// }

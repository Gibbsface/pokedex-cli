package pokeapi

import "sync"

type cache struct {
	entries map[string]map[any]*entry
	mu      sync.RWMutex
}

type entry struct {
	kind    string
	data    any
	isStale bool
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

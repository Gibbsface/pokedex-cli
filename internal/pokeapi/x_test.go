package pokeapi

import (
	"testing"
)

func TestAddGet(t *testing.T) {
	// cases := []struct {
	// 	kind string
	// 	key  any
	// 	val  any
	// }{
	// 	{
	// 		kind: KIND_MAP,
	// 		key:  5,
	// 		val:  nil,
	// 	},
	// 	{
	// 		key: "https://example.com/path",
	// 		val: []byte("moretestdata"),
	// 	},
	// }

	t.Run("Testing", func(t *testing.T) {
		cache := NewCache()
		cache.Add(KIND_MAP, 6, []string{})
		_, ok := cache.Get(KIND_MAP, 6)
		if !ok {
			t.Errorf("expected to find key")
			return
		}

	})
}

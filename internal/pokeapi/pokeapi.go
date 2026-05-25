package pokeapi

func NewAPI() *API {
	cache := NewCache()
	return &API{
		cache: cache,
	}
}

type API struct {
	cache *cache
}

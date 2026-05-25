package pokeapi

import (
	"encoding/json"
	"net/http"
)

func NewAPI() *API {
	cache := NewCache()
	return &API{
		cache: cache,
	}
}

type API struct {
	cache *cache
}

func fetch(url string) (*json.Decoder, error) {

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	return json.NewDecoder(resp.Body), nil
}

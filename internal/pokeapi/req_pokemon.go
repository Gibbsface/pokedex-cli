package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// return a pokemon map
func GetPokemon(name string) (map[string]any, error) {
	// generate request url based on page parameters
	url := fmt.Sprintf("%slocation-area/%s", BASE_URL, name)

	// make the request
	resp, err := http.Get(url)
	if err != nil {
		return map[string]any{}, err
	}
	defer resp.Body.Close()

	// decode the response
	var pokemon RawPokemon
	err = json.NewDecoder(resp.Body).Decode(&pokemon)
	if err != nil {
		return map[string]any{}, err
	}

	// extract the list of names into a map
	ans := make(map[string]any)

	return ans, nil
}

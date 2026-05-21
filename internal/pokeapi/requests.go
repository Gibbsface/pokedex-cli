package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const baseURL = "https://pokeapi.co/api/v2/"

// return slice of strings, each is a valid location-area
func GetMapPage(offset, limit int) ([]string, error) {
	// generate request url based on page parameters
	url := fmt.Sprintf("%slocation-area?offset=%d&limit=%d", baseURL, offset, limit)

	// check cache first

	// make the request
	resp, err := http.Get(url)
	if err != nil {
		return []string{}, err
	}
	defer resp.Body.Close()

	// decode the response
	var mapPage MapPage
	err = json.NewDecoder(resp.Body).Decode(&mapPage)
	if err != nil {
		return []string{}, err
	}

	// extract the list of names into a string slice
	ans := []string{}
	for _, area := range mapPage.Results {
		ans = append(ans, area.Name)
	}

	return ans, nil
}

// return a slice of strings, each is a valid pokemon name
func GetLocationArea(name string) ([]string, error) {
	// generate request url based on page parameters
	url := fmt.Sprintf("%slocation-area/%s", baseURL, name)

	// make the request
	resp, err := http.Get(url)
	if err != nil {
		return []string{}, err
	}
	defer resp.Body.Close()

	// decode the response
	var area LocationArea
	err = json.NewDecoder(resp.Body).Decode(&area)
	if err != nil {
		return []string{}, err
	}

	// extract the list of names into a string slice
	ans := []string{}
	for _, area := range area.PokemonEncounters {
		ans = append(ans, area.Pokemon.Name)
	}

	return ans, nil
}

// return a pokemon map
func GetPokemon(name string) (map[string]any, error) {
	// generate request url based on page parameters
	url := fmt.Sprintf("%slocation-area/%s", baseURL, name)

	// make the request
	resp, err := http.Get(url)
	if err != nil {
		return map[string]any{}, err
	}
	defer resp.Body.Close()

	// decode the response
	var pokemon PokemonRaw
	err = json.NewDecoder(resp.Body).Decode(&pokemon)
	if err != nil {
		return map[string]any{}, err
	}

	// extract the list of names into a map
	ans := make(map[string]any)

	return ans, nil
}

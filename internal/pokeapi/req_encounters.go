package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// return a slice of strings, each is a valid pokemon name
func GetEncounters(name string) ([]string, error) {
	// generate request url based on page parameters
	url := fmt.Sprintf("%slocation-area/%s", BASE_URL, name)

	// make the request
	resp, err := http.Get(url)
	if err != nil {
		return []string{}, err
	}
	defer resp.Body.Close()

	// decode the response
	var encounters RawEncounters
	err = json.NewDecoder(resp.Body).Decode(&encounters)
	if err != nil {
		return []string{}, err
	}

	// extract the list of names into a string slice
	ans := []string{}
	for _, area := range encounters.PokemonEncounters {
		ans = append(ans, area.Pokemon.Name)
	}

	return ans, nil
}

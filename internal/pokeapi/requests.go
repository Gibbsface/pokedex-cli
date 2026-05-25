package pokeapi

import "fmt"

func (api *API) ReqMap(n int) ([]string, error) {

	//generate URL
	url := fmt.Sprintf("%slocation-area?offset=%d&limit=%d", BASE_URL, MAP_LIMIT*(n-1), MAP_LIMIT)

	//check cache
	if VERBY {
		fmt.Printf("Checking cache: %v\n", url)
	}
	if ans, ok := api.cache.Get(url); ok {
		if ans, ok := ans.([]string); ok {
			return ans, nil
		}
	}

	//cache miss or error, so fetch
	decoder, err := fetch(url)
	if err != nil {
		return []string{}, err
	}

	//decode into raw map struct
	var dest RawMapPage
	err = decoder.Decode(&dest)
	if err != nil {
		return []string{}, err
	}

	// extract from raw map into a []string
	ans := []string{}
	for _, area := range dest.Results {
		ans = append(ans, area.Name)
	}

	// cache it
	api.cache.Add(url, ans)

	return ans, nil
}

func (api *API) ReqEncounters(location string) ([]string, error) {

	//generate URL
	url := fmt.Sprintf("%slocation-area/%s", BASE_URL, location)

	//check cache
	if ans, ok := api.cache.Get(url); ok {
		if ans, ok := ans.([]string); ok {
			return ans, nil
		}
	}

	//cache miss or error, so fetch
	decoder, err := fetch(url)
	if err != nil {
		return []string{}, err
	}

	//decode into raw map struct
	var dest RawEncounters
	err = decoder.Decode(&dest)
	if err != nil {
		return []string{}, err
	}

	// extract from raw map into a []string
	ans := []string{}
	for _, area := range dest.PokemonEncounters {
		ans = append(ans, area.Pokemon.Name)
	}

	// cache it
	api.cache.Add(url, ans)

	return ans, nil
}

func (api *API) ReqPokemon(name string) (map[string]any, error) {
	return make(map[string]any), nil
}

package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func (api *API) ReqMap(n int) ([]string, error) {

	// create url to request map
	url := fmt.Sprintf("%slocation-area?offset=%d&limit=%d", BASE_URL, MAP_LIMIT*(n-1), MAP_LIMIT)

	if value, ok := api.cache.Get(KIND_MAP, n); ok {
		if value, ok := value.([]string); ok {
			fmt.Printf("Cache hit! Map Page %v\n", n)
			return value, nil
		} else {
			fmt.Printf("Cache Yikes! Fetching Map Page %v...", n)
			// somehow the cache returned something weird
		}
	} else {
		fmt.Printf("Cache miss! Fetching Map Page %v...", n)
		//cache missed
	}

	// make the request
	resp, err := http.Get(url)
	if err != nil {
		return []string{}, err
	}
	defer resp.Body.Close()

	// decode the response
	var mapPage RawMapPage
	err = json.NewDecoder(resp.Body).Decode(&mapPage)
	if err != nil {
		return []string{}, err
	}

	// extract the list of names into a string slice
	ans := []string{}
	for _, area := range mapPage.Results {
		ans = append(ans, area.Name)
	}

	// cache it
	api.cache.Add(KIND_MAP, n, ans)

	return ans, nil
}

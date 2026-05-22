package pokeapi

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func ReqMap(n int) ([]string, error) {

	// create url to request map
	url := fmt.Sprintf("%slocation-area?offset=%d&limit=%d", BASE_URL, MAP_LIMIT*(n-1), MAP_LIMIT)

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

	return ans, nil
}

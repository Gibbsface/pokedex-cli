package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gibbsface/pokedex/internal/pokeapi"
)

func commandMap(config *config) error {

	err := mapHelper(config.nextURL, config)
	return err

	/*
		TODO
		Ask Boots:
		I created a separate struct called "Locations" which stores the unmarshaled JSON of a location request. I stored this struct declaration in a new .go file called "json_structs.go". Is this a good way to structure this?
	*/
}

func commandMapb(config *config) error {

	if config.prevURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	err := mapHelper(config.prevURL, config)
	return err
}

// create the req and do the thing
func mapHelper(url string, config *config) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Error forming map request: %w", err)
	}
	defer resp.Body.Close()

	// decode the stuff
	var locations pokeapi.MapList
	err = json.NewDecoder(resp.Body).Decode(&locations)
	if err != nil {
		return fmt.Errorf("Error with map trying to fetch and decode json: %w", err)
	}

	// print da stuff
	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}

	config.nextURL = locations.Next
	hand, _ := locations.Previous.(string)
	config.prevURL = hand

	return nil
}

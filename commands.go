package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exits the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Lists 20 locations in the world",
			callback:    commandMap,
		},
	}
}

func commandExit() error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp() error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

func commandMap() error {
	resp, err := http.Get("https://pokeapi.co/api/v2/location-area/")
	if err != nil {
		return fmt.Errorf("Error forming map request: %w", err)
	}

	var locations Location

	err = json.NewDecoder(resp.Body).Decode(&locations)
	if err != nil {
		return fmt.Errorf("Error with map trying to fetch and decode json: %w", err)
	}

	//TODO right now this just prints out the first place. We want to print all 20
	fmt.Println(locations.Results[0].Name)

	//TODO we also need to store the "next" and "previous" URLS according to:
	// ?offset=20&limit=20

	/*
		TODO
		Ask Boots:
		I created a separate struct called "Locations" which stores the unmarshaled JSON of a location request. I stored this struct declaration in a new .go file called "json_structs.go". Is this a good way to structure this?
	*/

	return nil
}

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	return strings.Fields(lowered)
}

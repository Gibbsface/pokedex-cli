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
	callback    func(*config) error
}

type config struct {
	nextURL string
	prevURL string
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
			description: "Lists (the next) 20 locations in the world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "map",
			description: "Lists the previous 20 locations in the world",
			callback:    commandMapb,
		},
	}
}

func commandExit(config *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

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
	var locations MapList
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

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	return strings.Fields(lowered)
}

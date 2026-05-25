package main

import "github.com/gibbsface/pokedex/internal/pokeapi"

func main() {
	//spin up an object to keep the cache alive in memory
	api := pokeapi.NewAPI()

	// initialize state
	initialState := &state{
		api:         api,
		pokedex:     make([]string, 0),
		nextMapPage: 1,
		prevMapPage: 0,
		verby:       DEFAULT_VERBY,
	}

	// start the thing
	RunREPL(initialState)
}

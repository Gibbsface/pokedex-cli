package main

import (
	"time"

	"github.com/gibbsface/pokedex/internal/pokeapi"
)

func main() {
	//spin up an object to keep the cache alive in memory
	api := pokeapi.NewAPI()
	time.Sleep(time.Second)

	// initialize pokedex
	pokedex := make([]string, 0)

	// initialize state
	initialState := &state{
		api:         api,
		pokedex:     &pokedex,
		nextMapPage: 1,
		prevMapPage: 0,
		verby:       DEFAULT_VERBY,
	}

	// start the thing
	RunREPL(initialState)
}

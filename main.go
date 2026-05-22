package main

func main() {
	// initialize state
	initialState := &state{
		pokedex:     make([]string, 0),
		nextMapPage: 1,
		prevMapPage: 0,
		verby:       DEFAULT_VERBY,
	}

	//spin up an object to keep the cache alive in memory
	// err := pokeapi.StartPokeCache()
	// if err != nil {
	// 	fmt.Println("\tWARNING: Cache failed to start up")
	// }

	// start the thing
	RunREPL(initialState)
}

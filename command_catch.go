package main

import "fmt"

func commandCatch(s *state) error {
	name := s.arg
	if name == "" {
		return fmt.Errorf("the 'catch' command requires an argument...\n")
	}

	_, err := s.api.ReqPokemon(name)
	if err != nil {
		return fmt.Errorf("invalid pokemon '%v'\n", name)
	}

	fmt.Printf("\tThrowing a Pokeball at %s...\n", name)
	//TODO right now there is a 100% catch rate

	fmt.Printf("\tCaught! %v's data added to the pokedex.\n", name)
	*s.pokedex = append(*s.pokedex, name)

	return nil
}

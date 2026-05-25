package main

import (
	"fmt"
	"slices"
)

func commandInspect(s *state) error {
	name := s.arg
	if name == "" {
		return fmt.Errorf("the 'catch' command requires an argument...\n")
	}

	if !slices.Contains(*s.pokedex, name) {
		fmt.Printf("\tCannot inspect %v, not found in Pokedex!\n", name)
		return nil
	}

	data, err := s.api.ReqPokemon(name)
	if err != nil {
		return fmt.Errorf("while fetching data for '%v'\n", name)
	}

	fmt.Printf("\tInspecting %s...\n", name)
	for key, val := range data {
		fmt.Printf("\t%v: %v\n", key, val)
	}

	return nil
}

package main

import "fmt"

func commandPokedex(s *state) error {

	fmt.Println("\tYour Pokedex:")
	for _, name := range *s.pokedex {
		fmt.Printf("\t- %s\n", name)
	}

	return nil
}

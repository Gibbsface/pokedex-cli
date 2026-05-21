package main

import (
	"fmt"
)

func commandHelp(s *state) error {
	fmt.Println("\tWelcome to the Pokedex!")
	fmt.Println("\tUsage:")
	fmt.Println()

	for _, cmd := range getCommands() {
		fmt.Printf("\t%s: %s\n", cmd.name, cmd.description)
	}

	return nil
}

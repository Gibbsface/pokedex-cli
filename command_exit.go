package main

import (
	"fmt"
	"os"
)

func commandExit(s *state) error {
	fmt.Println("\tClosing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

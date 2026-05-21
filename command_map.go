package main

import (
	"fmt"

	"github.com/gibbsface/pokedex/internal/pokeapi"
)

func commandMap(s *state) error {
	s.mapPage += 1

	err := mapHelper(s.mapPage, s.verby)
	if err != nil {
		return err
	}

	return nil
}

func commandMapb(s *state) error {
	if s.mapPage == 1 {
		fmt.Println("\tyou're on the first page")
		return nil
	}

	s.mapPage -= 1
	return mapHelper(s.mapPage, s.verby)
}

func mapHelper(n int, verby bool) error {
	offset := MAP_PAGE_LENGTH * (n - 1)
	limit := MAP_PAGE_LENGTH

	if verby {
		fmt.Printf("\t+++ MAP PAGE %d +++\n", n)
		fmt.Printf("\t(areas %d to %d)\n", offset, offset+limit)
	}

	result, err := pokeapi.GetMapPage(offset, limit)
	if err != nil {
		return err
	}

	for _, area := range result {
		fmt.Printf("\t%s\n", area)
	}

	return nil
}

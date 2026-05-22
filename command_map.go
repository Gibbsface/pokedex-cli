package main

import (
	"fmt"

	"github.com/gibbsface/pokedex/internal/pokeapi"
)

func commandMap(s *state) error {
	// i dont want to keep typing "s.nextMapPage"
	n := s.nextMapPage

	// helper just needs page number to fetch and print
	err := mapHelper(n)
	if err != nil {
		return err
	}

	//update the state
	if n == 1 {
		s.nextMapPage = 2
		s.prevMapPage = 0
	} else {
		s.nextMapPage += 1
		s.prevMapPage += 1
	}

	return nil
}

func commandMapb(s *state) error {
	// i dont want to keep typing "s.nextMapPage"
	n := s.prevMapPage

	if n == 0 {
		fmt.Println("\tyou're on the first page")
		return nil
	}

	// helper just needs page number to fetch and print
	err := mapHelper(n)
	if err != nil {
		return err
	}

	//update the state
	if n == 1 {
		s.nextMapPage = 2
		s.prevMapPage = 0
	} else {
		s.nextMapPage -= 1
		s.prevMapPage -= 1
	}

	return nil
}

func mapHelper(n int) error {

	locations, err := pokeapi.ReqMap(n)
	if err != nil {
		return fmt.Errorf("Error trying to request map page %d\n\t%w", n, err)
	}

	fmt.Printf(OFFSET+"+++ MAP PAGE %d +++\n", n)
	for _, l := range locations {
		fmt.Println(OFFSET + l)
	}

	return nil
}

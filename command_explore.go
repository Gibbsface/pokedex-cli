package main

import "fmt"

func commandExplore(s *state) error {
	location := s.arg
	if location == "" {
		return fmt.Errorf("the 'explore' command requires an argument...\n")
	}

	encounters, err := s.api.ReqEncounters(location)
	if err != nil {
		return fmt.Errorf("invalid location '%v'\n", location)
	}

	fmt.Printf("\tPossible Pokemon Encounters:\n")
	for _, str := range encounters {
		fmt.Printf("\t\t%v\n", str)
	}
	fmt.Println()

	return nil
}

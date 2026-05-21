package main

import (
	"fmt"
)

func commandVerby(s *state) error {
	s.verby = !s.verby
	if s.verby {
		fmt.Println("\tVerbose mode is now ACTIVE!")
	} else {
		fmt.Println("\tVerbose mode is now DISABLED!")
	}
	return nil
}

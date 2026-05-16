package main

import (
	"bufio"
	"fmt"
	"os"
)

const PROMPT = "Pokedex > "

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	config := &config{
		prevURL: "",
		nextURL: "https://pokeapi.co/api/v2/location-area/",
	}

	for {
		fmt.Print(PROMPT)

		//This can go in a "getInput()" function in repl.go. needs to return string slice
		scanner.Scan()
		tokens := cleanInput(scanner.Text())
		if len(tokens) < 1 {
			continue
		}
		cmd, ok := getCommands()[tokens[0]]

		if ok {
			err := cmd.callback(config)
			if err != nil {
				fmt.Printf("Error with %v: %s", cmd.name, err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

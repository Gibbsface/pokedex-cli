package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*state) error
}

type state struct {
	mapPage int
	verby   bool
	//api     *pokeapi
}

func initState() *state {
	return &state{
		mapPage: 0,
		verby:   DEFAULT_VERBY,
	}
}

func RunREPL() {

	commands := getCommands()
	state := initState()

	for {
		//print prompt
		fmt.Print(PROMPT)

		//scan and tokenize user input.
		// ok=false if the input is empty
		tokens, ok := getTokens()
		if !ok {
			continue
		}

		//the first token is the requested command, it could be invalid
		//if its invalid, we'll let the user know and skip it
		user_command := tokens[0]
		command, ok := commands[tokens[0]]
		if !ok {
			fmt.Printf("\tUnkown command \"%v\"\n", user_command)
			continue
		}

		//call the registered callback function and do the thing
		err := command.callback(state)
		if err != nil {
			fmt.Printf("\tError with %v: %s", command.name, err)
		}

	}
}

func getTokens() ([]string, bool) {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Scan()
	input_str := scanner.Text()
	tokens := strings.Fields(strings.ToLower(input_str))

	if len(tokens) < 1 {
		return []string{}, false
	}

	return tokens, true
}

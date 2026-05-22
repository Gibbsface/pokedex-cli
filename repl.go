package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunREPL(s *state) {

	commands := getCommands()

	for {
		//print prompt
		fmt.Print(PROMPT)

		//scan and tokenize user input.
		// ok=false if the input is empty
		tokens, ok := getTokens()
		if !ok {
			continue
		}

		//identify the requested command, continue if unknown
		cmd_token := tokens[0]
		command, ok := commands[cmd_token]
		if !ok {
			fmt.Printf("\tUnkown command \"%v\"\n", cmd_token)
			continue
		}

		//call the registered callback function and do the thing
		err := command.callback(s)
		if err != nil {
			fmt.Printf("\tError with %v: %s", command.name, err)
		}

		//repeat REPL loop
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

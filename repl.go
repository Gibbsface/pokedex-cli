package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunREPL(s *state) {

	commands := getCommands()
	scanner := bufio.NewScanner(os.Stdin)

	for {
		//print prompt
		fmt.Print(PROMPT)

		//scan and tokenize user input.
		// ok=false if the input is empty
		tokens := getTokens(scanner)

		cmd_token := ""
		arg_token := ""
		num_args := len(tokens)

		switch num_args {
		case 2:
			arg_token = tokens[1]
			fallthrough
		case 1:
			cmd_token = tokens[0]
		case 0:
			continue
		}

		//identify the requested command, continue if unknown
		command, ok := commands[cmd_token]
		if !ok {
			fmt.Printf("\tUnkown command \"%v\"\n", cmd_token)
			continue
		}

		// command is valid, pass arg token to state
		s.arg = arg_token

		//call the registered callback function and do the thing
		err := command.callback(s)
		if err != nil {
			fmt.Printf("\tError with %v: %s", command.name, err)
		}

		//repeat REPL loop
	}
}

func getTokens(scanner *bufio.Scanner) []string {
	scanner.Scan()
	input_str := scanner.Text()
	tokens := strings.Fields(strings.ToLower(input_str))

	return tokens
}

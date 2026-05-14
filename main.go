package main

import (
	"bufio"
	"fmt"
	"os"
)

const PROMPT = "Pokedex > "

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print(PROMPT)

		scanner.Scan()
		input := scanner.Text()

		tokens := cleanInput(input)
		if len(tokens) < 1 {
			continue
		}

		cmd, ok := getCommands()[tokens[0]]
		if ok {
			cmd.callback()
		} else {
			fmt.Println("Unknown command")
		}
	}
}

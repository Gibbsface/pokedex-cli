package main

type cliCommand struct {
	name        string
	description string
	callback    func(*state) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exits the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Lists (the next) 20 locations in the world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Lists the previous 20 locations in the world",
			callback:    commandMapb,
		},
		"verby": {
			name:        "verby",
			description: "Toggles verbose mode on/off",
			callback:    commandVerby,
		},
	}
}

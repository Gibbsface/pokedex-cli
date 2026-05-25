package main

type cliCommand struct {
	name        string
	description string
	callback    func(*state) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"catch": {
			name:        "catch",
			description: "Attempts to catch a pokemon and add it to the pokedex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Lists the stats of a pokemon ONLY if it is in the pokedex",
			callback:    commandInspect,
		},
		"exit": {
			name:        "exit",
			description: "Exits the Pokedex",
			callback:    commandExit,
		},
		"explore": {
			name:        "explore",
			description: "Given a location, lists the possible pokemon encounters",
			callback:    commandExplore,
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
		"pokedex": {
			name:        "pokedex",
			description: "Lists your captured pokemon.",
			callback:    commandPokedex,
		},
		"verby": {
			name:        "verby",
			description: "Toggles verbose mode on/off",
			callback:    commandVerby,
		},
	}
}

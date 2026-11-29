package main

import (
	"time"

	pokecache "github.com/Torbenhjl/pokedexCli/cache"
)

func main() {
	cfg := &config{
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    CommandExit,
			},
			"help": {
				name:        "help",
				description: "displays a help message",
				callback:    CommandHelp,
			},
			"map": {
				name:        "map",
				description: "displays locations",
				callback:    CommandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "displays previous 20 locations",
				callback:    CommandMapb,
			},
			"explore": {
				name:        "explore",
				description: "explore the current area",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "catch a pokemon",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "inxpect a pokemon in the pokedex",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "see all pokemon in your pokedex",
				callback:    commandPokedex,
			},
		},
		cache:   pokecache.NewCache(5 * time.Minute),
		pokedex: map[string]Pokemon{},
	}

	StarRepl(cfg)
}

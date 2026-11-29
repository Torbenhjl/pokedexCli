package main

import (
	"fmt"
)

func commandPokedex(args []string, cfg *config) error {
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.pokedex {
		fmt.Printf("- %s\n", pokemon.Name)
	}
	return nil
}

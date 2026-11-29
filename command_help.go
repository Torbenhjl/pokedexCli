package main

import "fmt"

func CommandHelp(_ []string, cfg *config) error {
	fmt.Print("Welcome to the Pokedex! \nUsage:\n \nhelp: Displays a help message \nexit: Exit the Pokedex")
	return nil
}

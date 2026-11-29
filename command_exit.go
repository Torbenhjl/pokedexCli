package main

import (
	"fmt"
	"os"
)

func CommandExit(_ []string, _ *config) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

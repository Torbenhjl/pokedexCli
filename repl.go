package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type config struct {
	commands map[string]cliCommand
	Next     string `json:"next"`
	Previous any    `json:"previous"`
	cache    interface {
		Get(key string) ([]byte, bool)
		Add(key string, val []byte)
	}
	pokedex map[string]Pokemon
}

type cliCommand struct {
	name        string
	description string
	callback    func([]string, *config) error
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func StarRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		command, ok := cfg.commands[words[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}
		if err := command.callback(words[1:], cfg); err != nil {
			fmt.Println(err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
}

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
)

func commandCatch(pokemon []string, cfg *config) error {
	if len(pokemon) != 1 {
		fmt.Println("Provide exactly 1 argument to command catch")
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...", pokemon[0])
	num := rand.Float64()
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemon[0]
	body, hit := cfg.cache.Get(url)
	if !hit {
		fmt.Println("DAMN, cache miss")
		res, err := http.Get(url)
		if err != nil {
			return fmt.Errorf("fetch locations: %w", err)
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status: %s", res.Status)
		}

		body, err = io.ReadAll(res.Body)
		cfg.cache.Add(url, body)
		if err != nil {
			return fmt.Errorf("read locations: %w", err)
		}
	} else {
		fmt.Println("cache hit, yay!")
	}
	var data Pokemon
	if err := json.Unmarshal(body, &data); err != nil {
		return fmt.Errorf("error decoding pokemon: %w", err)
	}
	if num*float64(data.BaseExperience) > 30 {
		fmt.Printf("LETS GOO GOT THAT BIAATCH, congratz, you caught %s\n", data.Name)
		cfg.pokedex[data.Name] = data
	} else {
		fmt.Printf("maaaaaaaaaaaaaaan, %s escaped\n", data.Name)
	}

	return nil
}

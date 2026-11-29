package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func commandExplore(area []string, cfg *config) error {
	baseURL := "https://pokeapi.co/api/v2/location-area"
	if len(area) < 1 {
		fmt.Println("No argument provided for command explore!")
		return nil
	}
	url := baseURL + "/" + area[0]
	body, cacheHit := cfg.cache.Get(url)
	if !cacheHit {
		fmt.Println("Cache miss, fetching from da web")

		res, err := http.Get(baseURL + "/" + area[0])
		cfg.cache.Add(url, body)
		if err != nil {
			return fmt.Errorf("fetch locations: %w", err)
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status: %s with request: %s", res.Status, res.Request.URL)
		}

		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("read locations: %w", err)
		}
	} else {
		fmt.Println("cache hit, yay!")
	}
	var data locationsFull

	if err := json.Unmarshal(body, &data); err != nil {
		return fmt.Errorf("decode locations: %w", err)
	}
	for _, pokemon := range data.PokemonEncounters {
		fmt.Println(pokemon.Pokemon.Name)
	}
	return nil
}

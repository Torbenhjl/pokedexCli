package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func CommandMapb(_ []string, cfg *config) error {
	previous, ok := cfg.Previous.(string)
	if !ok || previous == "" {
		fmt.Println("you're on the first page")
		cfg.Previous = ""
		cfg.Next = "https://pokeapi.co/api/v2/location-area"
		return nil
	}
	body, cacheHit := cfg.cache.Get(previous)
	if !cacheHit {
		cfg.cache.Add(previous, body)
		fmt.Println("maaaan, cache miss :(")
		res, err := http.Get(previous)
		if err != nil {
			return fmt.Errorf("fetch locations: %w", err)
		}
		defer res.Body.Close()

		if res.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status: %s", res.Status)
		}
		body, err = io.ReadAll(res.Body)
		if err != nil {
			return fmt.Errorf("read locations: %w", err)
		}
	} else {
		fmt.Println("cache hit, yay!")
	}

	var data locations
	if err := json.Unmarshal(body, &data); err != nil {
		return fmt.Errorf("decode locations: %w", err)
	}
	cfg.Previous = data.Previous
	cfg.Next = data.Next
	for _, location := range data.Results {
		fmt.Println(location.Name)
	}

	return nil
}

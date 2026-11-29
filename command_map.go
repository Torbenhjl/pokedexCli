package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func CommandMap(_ []string, cfg *config) error {
	url := "https://pokeapi.co/api/v2/location-area"
	if cfg.Next != "" {
		url = cfg.Next
	}

	body, cacheHit := cfg.cache.Get(url)
	if !cacheHit {
		fmt.Println("Cache miss, fetching from da web")
		res, err := http.Get(url)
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

	if !cacheHit {
		cfg.cache.Add(url, body)
	}

	cfg.Previous = data.Previous
	cfg.Next = data.Next

	for _, location := range data.Results {
		fmt.Println(location.Name)
	}

	return nil
}

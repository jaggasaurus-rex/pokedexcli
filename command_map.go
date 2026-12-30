package main

import(
	"fmt"
	"pokedexcli/internal/pokeapi"
)

func commandMap(cfg *serverConfig) error {
	url := "https://pokeapi.co/api/v2/location-area/"

	if cfg.next != nil {
		url = *cfg.next
	}

    pokeMaps, err := pokeapi.FetchMaps(url)
	if err != nil {
		return err
	}

	cfg.next = pokeMaps.Next
	cfg.previous = pokeMaps.Previous
	
	for _, area := range pokeMaps.Results {
		fmt.Println(area.Name)
	}

	return nil
}

func commandMapb(cfg *serverConfig) error {
	url := ""

	if cfg.previous != nil {
		url = *cfg.previous
	} else {
		fmt.Println("you're on the first page")
		return nil
	}

    pokeMaps, err := pokeapi.FetchMaps(url)
	if err != nil {
		return err
	}

	cfg.next = pokeMaps.Next
	cfg.previous = pokeMaps.Previous
	
	for _, area := range pokeMaps.Results {
		fmt.Println(area.Name)
	}

	return nil
}
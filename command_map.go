package main

import(
	"fmt"
	"encoding/json"
	"net/http"
	"time"
	"io"
	"pokedexcli/internal/pokeapi"
)

func commandMap(cfg *serverConfig) error {
	url := "https://pokeapi.co/api/v2/location-area/"

	if cfg.next != nil {
		url = *cfg.next
	}

	

	client := &http.Client{
		Timeout: time.Second * 10,
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var pokeMaps pokeapi.PokeMap

	if err := json.Unmarshal(data, &pokeMaps); err != nil {
		fmt.Printf("error unmarshalling: %s", err)
		return err
	}

	cfg.next = pokeMaps.Next
	cfg.previous = pokeMaps.Previous
	
	for _, area := range pokeMaps.Results {
		fmt.Println(area.Name)
	}

	return nil
}
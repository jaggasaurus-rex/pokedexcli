package main

import(
	"fmt"
	"encoding/json"
	"net/http"
	"time"
	"io"
)

func commandMap(cfg *serverConfig) error {
	url := "https://pokeapi.co/api/v2/location-area/"

	if cfg.next != nil {
		url = *cfg.next
	}

	client := &http.Client{
		Timeout: time.Second * 10,
	}

	type pokeMap struct {
	Count    int    `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

	req, _ := http.NewRequest("GET", url, nil)

	resp, _ := client.Do(req)
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)

	var pokeMaps pokeMap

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
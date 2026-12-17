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

	client := &http.Client{
		Timeout: time.Second * 10,
	}

	type pokeMap struct{
		name string
		url string
	}

	req, _ := http.NewRequest("GET", url, nil)

	resp, _ := client.Do(req)
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)

	var pokeMaps []pokeMap

	if err := json.Unmarshal(data, &pokeMaps); err != nil {
		fmt.Println("error unmarshalling")
	}

	fmt.Println(pokeMaps)

	return nil
}
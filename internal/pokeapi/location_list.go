package pokeapi

import (
	"encoding/json"
	"net/http"
	"io"
)

func (c *Client) FetchMaps(url string) (PokeMap, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokeMap{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return PokeMap{}, err
	}

	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return PokeMap{}, err
	}

	var pokeMaps PokeMap

	if err := json.Unmarshal(data, &pokeMaps); err != nil {
		return PokeMap{}, err
	}

	return pokeMaps, nil
}
package pokeapi

import(
	"fmt"
	"encoding/json"
	"net/http"
	"time"
	"io"
)

func Fetch(url string) error {
	client := NewClient(time.Second * 10)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	resp, err := client.httpClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var pokeMaps PokeMap

	if err := json.Unmarshal(data, &pokeMaps); err != nil {
		fmt.Printf("error unmarshalling: %s", err)
		return err
	}
	
	for _, area := range pokeMaps.Results {
		fmt.Println(area.Name)
	}

	return nil
}
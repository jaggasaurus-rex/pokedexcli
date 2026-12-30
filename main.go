package main

import (
	"pokedexcli/internal/pokeapi"
	"time"
)

func main() {
	cfg := &serverConfig{
		appCommands: getCommands(),
		next: nil,
		previous: nil,
		pokeClient: pokeapi.NewClient(10 * time.Second),
	}
	startRepl(cfg)
}
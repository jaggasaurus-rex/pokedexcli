package main

import (
	"fmt"
)

func commandHelp(cfg *serverConfig) error {
	fmt.Println("Welcome to the Pokedex!\nUsage:\n")

	for _, i := range getCommands() {
		fmt.Printf("%s: %s\n",i.name,i.description)
	}
	return nil
}
package main

import (
	"strings"
	"bufio"
	"os"
	"fmt"
	"pokedexcli/internal/pokeapi"
)

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Display the next 20 locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display the next 20 locations",
			callback:    commandMapb,
		},
	}
}

func cleanInput(text string) []string {
	var clean []string
	clean = strings.Fields(strings.ToLower(text))
	return clean
}

func startRepl(cfg *serverConfig) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		valid := scanner.Scan()
		if !valid {
			return
		}
		userInput := scanner.Text()
		cleaned := cleanInput(userInput)
		//fmt.Printf("Your command was: %s\n", cleaned[0])

		if len(cleaned) <= 0 {
			continue
		}
		value, ok := getCommands()[cleaned[0]]
		if ok {
			exit_command := value.callback(cfg)
			if exit_command != nil {
				fmt.Println(exit_command)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

type cliCommand struct {
	name string
	description string
	callback func(cfg *serverConfig) error
}

type serverConfig struct{
	appCommands map[string]cliCommand
	next *string
	previous *string
	pokeClient pokeapi.Client
}

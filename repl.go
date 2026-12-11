package main

import (
	"strings"
	"bufio"
	"os"
	"fmt"
)

func cleanInput(text string) []string {
	var clean []string
	clean = strings.Fields(strings.ToLower(text))
	return clean
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		valid := scanner.Scan()
		if valid != true {
			return
		}
		userInput := scanner.Text()
		cleaned := cleanInput(userInput)
		fmt.Printf("Your command was: %s\n", cleaned[0])
	}
}
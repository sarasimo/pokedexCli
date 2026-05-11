package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	trimStr := strings.Trim(text, " ")
	lowerStr := strings.ToLower(trimStr)
	words := strings.Split(lowerStr, " ")

	return words
}

func commandExit(*mapConfig) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(*mapConfig) error {
	commands := getCommands()
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for k, v := range commands {
		fmt.Printf("%s: %s\n", k, v.description)
	}
	return nil
}

func commandMap(cfg *mapConfig) error {
	var url string
	if cfg.next == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = cfg.next
	}

	return printAreas(url, cfg)

}

func commandMapB(cfg *mapConfig) error {
	
	if cfg.previous == "" {
		if cfg.next != "" {
			fmt.Println("You are on the first Page")
		} else {
			fmt.Println("Map is not loaded run map to load results")
		}
		return nil

	} else {
		return printAreas(cfg.previous, cfg)
	}

	

}

func printAreas(url string, cfg *mapConfig) error {
	res, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("Request error: %s", err)
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("ReadAll error: %s", err)
	}
	//println(string(body))

	var areaRes mapReply
	err = json.Unmarshal(body, &areaRes)
	if err != nil {
		return fmt.Errorf("Unmarshal error: %s", err)
	}

	cfg.previous = areaRes.Previous
	cfg.next = areaRes.Next

	fmt.Println("----------------------------------------")
	areas := areaRes.Results
	for _, area := range areas {
		fmt.Println(area.Name)
	}

	return nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays in game locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays previous page of locations",
			callback:    commandMapB,
		},
	}
}

package main

import (
	"fmt"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	trimStr := strings.Trim(text, " ")
	lowerStr := strings.ToLower(trimStr)
	words := strings.Split(lowerStr, " ")

	return words
}

func commandExit(*mapConfig,  string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(*mapConfig,  string) error {
	commands := getCommands()
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for k, v := range commands {
		fmt.Printf("%s: %s\n", k, v.description)
	}
	return nil
}

func commandMap(cfg *mapConfig, param string) error {
	var url string
	if cfg.next == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = cfg.next
	}

	return displayMapResults(url, cfg)

}

func commandMapB(cfg *mapConfig, param string) error {

	if cfg.previous == "" {
		if cfg.next != "" {
			fmt.Println("You are on the first Page")
		} else {
			fmt.Println("Map is not loaded run map to load results")
		}
		return nil

	} else {
		return displayMapResults(cfg.previous, cfg)
	}

}

func commandExplore(cfg *mapConfig, param string) error{
	fullUrl := "https://pokeapi.co/api/v2/location-area/"+param
	resData, err := cfg.client.RequestAreaInfo(fullUrl)
	if err != nil {
		return err
	}

	pokeEncounters := resData.PokemonEncounters
	for _, encounter := range pokeEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}

	return nil
}

func displayMapResults(url string, cfg *mapConfig) error {

	resData, err := cfg.client.RequestAreas(url)
	if err != nil {
		return err
	}

	cfg.next = resData.Next
	cfg.previous = resData.Previous

	fmt.Println("----------------------------------------")
	areas := resData.Results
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
		"explore": {
			name: 		 "explore <location-name>",
			description: "Displays the pokemon in the given location",
			callback: 	 commandExplore,
		},

	}
}

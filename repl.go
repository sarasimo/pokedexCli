package main

import (
	"fmt"
	"math/rand"

	//"net/url"
	"os"
	"strings"

	"github.com/sarasimo/pokedexCli/internal/pokeapi"
	//"github.com/sarasimo/pokedexCli/internal/pokeapi"
)

func cleanInput(text string) []string {
	trimStr := strings.Trim(text, " ")
	lowerStr := strings.ToLower(trimStr)
	words := strings.Split(lowerStr, " ")

	return words
}

func commandExit(*mapConfig, string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(*mapConfig, string) error {
	commands := getCommands()
	fmt.Println("Welcome to the Pokedex!\nUsage:")
	for _, v := range commands {
		fmt.Println("")
		fmt.Printf("%s: %s\n", v.name, v.description)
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

func displayMapResults(url string, cfg *mapConfig) error {

	//resData, err := cfg.client.RequestAreas(url)
	resData, err := pokeapi.GetJSON[pokeapi.MapReply](url, &cfg.client.Cache)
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

func commandExplore(cfg *mapConfig, param string) error {
	fullUrl := "https://pokeapi.co/api/v2/location-area/" + param
	//resData, err := cfg.client.RequestAreaInfo(fullUrl)
	resData, err := pokeapi.GetJSON[pokeapi.AreaReply](fullUrl, &cfg.client.Cache)
	if err != nil {
		return err
	}

	pokeEncounters := resData.PokemonEncounters
	for _, encounter := range pokeEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *mapConfig, param string) error {
	fullUrl := "https://pokeapi.co/api/v2/pokemon/" + param
	resData, err := pokeapi.GetJSON[pokeapi.PokemonReply](fullUrl, &cfg.client.Cache)
	if err != nil {
		if err.Error() == "Unmarshal error: invalid character 'N' looking for beginning of value" {
			fmt.Printf("Pokemon %s does not exist. Please try a different name\n", param)
			return nil
		}
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", param)

	throwSkill := rand.Intn(700)
	luck := rand.Intn(5)
	if throwSkill/luck > resData.BaseExperience {
		fmt.Println("You have caught the", param)

		if _, ok := cfg.pokedex[param]; !ok {
			cfg.pokedex[param] = resData
			fmt.Println("A new entry was made in your Pokedex!")
		}

	} else {
		fmt.Printf("\n%s broke free\nexit", param)
	}

	return nil
}

func commandInspect(cfg *mapConfig, param string) error {
	var p pokeapi.PokemonReply
	p, ok := cfg.pokedex[param]
	if ok {
		fmt.Println("Name:", p.Name)
		fmt.Println("Height:", p.Height)
		fmt.Println("STATS:")

		for _, stat := range p.Stats {
			fmt.Printf(" -%s: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, ty := range p.Types {
			fmt.Println("", ty.Type.Name)
		}
	} else {
		fmt.Println("You have not caught a", param)
	}

	return nil
}

func commandPokedex(cfg *mapConfig, param string) error {
	caught := len(cfg.pokedex)
	if caught == 0 {
		fmt.Println("You have not caught any pokemon yet.")
		return nil
	}

	for k, _ := range cfg.pokedex {
		println(" -", k)
	}

	fmt.Printf("You have caught %v pokemon\n", caught)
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
			name:        "explore <location-name>",
			description: "Displays the pokemon in the given location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon>",
			description: "Adds pokemon to pokedex if caught",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon>",
			description: "Display a pokemon's stats",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Lists caught pokemon",
			callback:    commandPokedex,
		},
	}
}

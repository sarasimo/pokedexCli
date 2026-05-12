package main

import (
	"bufio"
	"fmt"
	"os"
	"time"

	"github.com/sarasimo/pokedexCli/internal/pokeapi"
	//"time"
)

func main() {

	scanner := bufio.NewScanner(os.Stdin)
	cliCommands := getCommands()
	cfg := mapConfig{
		client: pokeapi.NewClient(10*time.Second, 10*time.Second),
		pokedex: map[string]pokeapi.PokemonReply{},
	}

	for {
		fmt.Print("Pokedex >")
		if scanner.Scan() {
			inputStr := scanner.Text()
			inputSlice := cleanInput(inputStr)

			userCmd := inputSlice[0]
			userParam := ""
			if len(inputSlice) > 1 {
				userParam = inputSlice[1]
			}

			command, ok := cliCommands[userCmd]
			if ok {
				err := command.callback(&cfg, userParam)
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Println("Unknown command", userCmd)
			}

		}
	}
}

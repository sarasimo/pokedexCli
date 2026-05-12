package main

import "github.com/sarasimo/pokedexCli/internal/pokeapi"

//import "net"

type cliCommand struct {
	name        string
	description string
	callback    func(*mapConfig, string) error
}

type mapConfig struct {
	next     string
	previous string
	client pokeapi.Client
	pokedex map[string]pokeapi.PokemonReply
}

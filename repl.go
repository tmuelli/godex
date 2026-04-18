package main

import (
	"strings"
	"fmt"
	"bufio"
	"os"
	"time"

	"github.com/tmuelli/godex/internal/pokecache"
	"github.com/tmuelli/godex/internal/pokeapi"
)

func cleanInput(text string) []string {
	lowerText := strings.ToLower(text)
	return strings.Fields(lowerText)
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:			"exit",
			description:	"Exit the pokedex",
			callback:		commandExit,
		},
		"help": {
			name:			"help",
			description:	"Displays a help message",
			callback:		commandHelp,
		},
		"map": {
			name:			"map",
			description:	"lists a batch of location areas",
			callback:		commandMap,
		},
		"mapb": {
			name:			"mapb",
			description:	"lists a batch of previous location areas",
			callback:		commandMapB,
		},
		"explore": {
			name:			"explore",
			description:	"lists encounters for a given location area",
			callback:		commandExplore,
		},
		"catch": {
			name:			"catch",
			description:	"catch a pokemon and add it to the pokedex",
			callback:		commandCatch,
		},
		"inspect": {
			name:			"inspect",
			description:	"get pokedex entry information about a pokemon",
			callback:		commandInspect,
		},
		"pokedex": {
			name:			"pokedex",
			description:	"lists all caught pokemon in your pokedex",
			callback:		commandPokedex,
		},
	}
}

func startGodex() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()
	config := &cmdConfig{}
	cache := pokecache.NewCache(5 * time.Second)
	pokedex := make(map[string]pokeapi.PokemonData)
	var input string
	
	for {
		fmt.Print("Godex > ")
		
		input = ""
		scanner.Scan()
		input = scanner.Text()

		words := cleanInput(input)
		
		if len(words) == 0 {
			continue
		}

		cmd, ok := commands[words[0]]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		err := cmd.callback(pokedex, config, cache, words[1:]...)
		if err != nil {
			fmt.Println(err)
		}
	}
}
package main

import (
	"fmt"
	"os"

	"github.com/tmuelli/godex/internal/pokeapi"
	"github.com/tmuelli/godex/internal/pokecache"
	"github.com/tmuelli/godex/internal/pokecalc"
)

type cliCommand struct {
	name 		string
	description	string
	callback	func(pokedex map[string]pokeapi.PokemonData, config *cmdConfig, c *pokecache.Cache, args ...string) error
}

type cmdConfig struct {
	nextURL		string
	prevURL		string
}

func exploreLocation(config *cmdConfig, c *pokecache.Cache, area string) error {
	fmt.Printf("Exploring %s...\n", area)

	encounters, err := pokeapi.GetLocationAreaEncounters(c, area)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, e := range encounters.Encounters {
		fmt.Printf("- %s\n", e.Pokemon.Name)
	}

	return nil
}

func listLocations(url string, config *cmdConfig, c *pokecache.Cache) error {
	areaInfo, err := pokeapi.GetLocationAreas(url, c)
	if err != nil {
		return err
	}

	if areaInfo.Next != nil {
		config.nextURL = *areaInfo.Next
	} else {
		config.nextURL = ""
	}

	if areaInfo.Previous != nil {
		config.prevURL = *areaInfo.Previous
	} else {
		config.prevURL = ""
	}

	for _, a := range areaInfo.Results {
		fmt.Printf("%s\n", a.Name)
	}

	return nil
}

func commandExit(pokedex map[string]pokeapi.PokemonData, config *cmdConfig, c *pokecache.Cache, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(pokedex map[string]pokeapi.PokemonData, config *cmdConfig, c *pokecache.Cache, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	commands := getCommands()
	for key, val := range commands {
		fmt.Printf("%s: %s\n", key, val.description)
	}

	return nil
}

func commandMap(pokedex map[string]pokeapi.PokemonData, config *cmdConfig, c *pokecache.Cache, args ...string) error {
	var url string
	if config.nextURL != "" {
		url = config.nextURL
	}

	err := listLocations(url, config, c)
	if err != nil {
		return err
	}

	return nil
}

func commandMapB(pokedex map[string]pokeapi.PokemonData, config *cmdConfig, c *pokecache.Cache, args ...string) error {
	var url string
	if config.prevURL != "" {
		url = config.prevURL
	} else {
		fmt.Println("you're on the first page")
		return nil
	}

	err := listLocations(url, config, c)
	if err != nil {
		return err
	}

	return nil
}

func commandExplore(pokedex map[string]pokeapi.PokemonData, config *cmdConfig, c *pokecache.Cache, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("To few arguments specified for using command 'explore'.")
	}

	err := exploreLocation(config, c, args[0])
	if err != nil {
		return err
	}

	return nil
}

func commandCatch(pokedex map[string]pokeapi.PokemonData, config *cmdConfig, c *pokecache.Cache, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("To few arguments specified for using command 'catch'.")
	}

	pokemonData, err := pokeapi.GetPokemonData(c, args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonData.Name)

	if wasCatched := pokecalc.CalculateCatch(pokemonData.BaseExperience); !wasCatched {
		fmt.Printf("%s escaped!\n", pokemonData.Name)
		return nil
	}
	
	fmt.Printf("%s was caught!\n", pokemonData.Name)
	pokedex[pokemonData.Name] = pokemonData

	return nil
}

func commandInspect(pokedex map[string]pokeapi.PokemonData, config *cmdConfig, c *pokecache.Cache, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("To few arguments specified for using command 'inspect'.")
	}

	pokemonData, ok := pokedex[args[0]]
	if !ok {
		return fmt.Errorf("you have not caught that pokemon")
	}

	fmt.Println("Name:", pokemonData.Name)
	fmt.Println("Height:", pokemonData.Height)
	fmt.Println("Weight:", pokemonData.Weight)
	fmt.Println("Stats:")
	for _, s := range pokemonData.Stats {
		fmt.Printf("\t-%s: %v\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemonData.Types {
		fmt.Println("\t-", t.Type.Name)
	}

	return nil
}

func commandPokedex(pokedex map[string]pokeapi.PokemonData, config *cmdConfig, c *pokecache.Cache, args ...string) error {
	fmt.Println("Your Pokedex:")
	for name, _ := range pokedex {
		fmt.Println("\t-", name)
	}
	
	return nil
}

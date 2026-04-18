package main

import (
	"fmt"
	"os"

	"github.com/tmuelli/godex/internal/pokeapi"
	"github.com/tmuelli/godex/internal/pokecache"
)

type cliCommand struct {
	name 		string
	description	string
	callback	func(config *cmdConfig, c *pokecache.Cache, args ...string) error
}

type cmdConfig struct {
	nextURL		string
	prevURL		string
}

func commandExit(config *cmdConfig, c *pokecache.Cache, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *cmdConfig, c *pokecache.Cache, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	commands := getCommands()
	for key, val := range commands {
		fmt.Printf("%s: %s\n", key, val.description)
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

func commandMap(config *cmdConfig, c *pokecache.Cache, args ...string) error {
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

func commandMapB(config *cmdConfig, c *pokecache.Cache, args ...string) error {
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

func commandExplore(config *cmdConfig, c *pokecache.Cache, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("To few arguments specified for using command 'explore'.")
	}

	err := exploreLocation(config, c, args[0])
	if err != nil {
		return err
	}

	return nil
}

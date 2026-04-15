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
	callback	func(config *cmdConfig, c *pokecache.Cache) error
}

type cmdConfig struct {
	nextURL		string
	prevURL		string
}

func commandExit(config *cmdConfig, c *pokecache.Cache) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(config *cmdConfig, c *pokecache.Cache) error {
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

func commandMap(config *cmdConfig, c *pokecache.Cache) error {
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

func commandMapB(config *cmdConfig, c *pokecache.Cache) error {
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
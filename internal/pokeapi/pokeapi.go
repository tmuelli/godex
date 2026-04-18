package pokeapi

import (
	"net/http"
	"encoding/json"
	"io"

	"github.com/tmuelli/godex/internal/pokecache"
)

const (
	baseUrl = "https://pokeapi.co/api/v2"
	locationAreaEndpoint = "location-area"
	pokemonEndpoint = "pokemon"
)

type LocationArea struct {
	Count    int    `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type LocationAreaEncounters struct {
	Name		string `json:"name"`
	Encounters	[]struct {
		Pokemon struct {
			Name	string	`json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type PokemonData struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Abilities      []struct {
		IsHidden bool `json:"is_hidden"`
		Slot     int  `json:"slot"`
		Ability  struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"ability"`
	} `json:"abilities"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
}

func GetLocationAreaEncounters(c *pokecache.Cache, area string) (LocationAreaEncounters, error) {
	URL := baseUrl + "/" + locationAreaEndpoint  + "/" + area

	var data []byte
	cacheData, exists := c.Get(URL)

	if exists {
		data = cacheData
	} else {
		resp, err := http.Get(URL)
		if err != nil {
			return LocationAreaEncounters{}, err
		}
		defer resp.Body.Close()

		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return LocationAreaEncounters{}, err
		}

		c.Add(URL, data)
	}

	var encounters LocationAreaEncounters
	if err := json.Unmarshal(data, &encounters); err != nil {
		return LocationAreaEncounters{}, err
	}

	return encounters, nil
}

func GetLocationAreas(URL string, c *pokecache.Cache) (LocationArea, error) {
	if URL == "" {
		URL = baseUrl + "/" + locationAreaEndpoint
	}
	
	var data []byte
	cacheData, exists := c.Get(URL)

	if exists {
		data = cacheData
	} else {
		resp, err := http.Get(URL)
		if err != nil {
			return LocationArea{}, err
		}
		defer resp.Body.Close()

		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return LocationArea{}, err
		}

		c.Add(URL, data)
	}

	var areas LocationArea
	if err := json.Unmarshal(data, &areas); err != nil {
		return LocationArea{}, err
	}

	return areas, nil
}

func GetPokemonData(c *pokecache.Cache, name string) (PokemonData, error) {
	URL := baseUrl + "/" + pokemonEndpoint + "/" + name

	var data []byte
	cacheData, exists := c.Get(URL)

	if exists {
		data = cacheData
	} else {
		resp, err := http.Get(URL)
		if err != nil {
			return PokemonData{}, err
		}
		defer resp.Body.Close()

		data, err = io.ReadAll(resp.Body)
		if err != nil {
			return PokemonData{}, err
		}

		c.Add(URL, data)
	}

	var pokemonData PokemonData
	if err := json.Unmarshal(data, &pokemonData); err != nil {
		return PokemonData{}, err
	}

	return pokemonData, nil
}
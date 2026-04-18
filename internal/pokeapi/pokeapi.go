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
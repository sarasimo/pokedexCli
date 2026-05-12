package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type MapReply struct {
	Count    int    `json:"count"`
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type AreaReply struct {
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID        int `json:"id"`
	Location  struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Name  string `json:"name"`
	Names []struct {
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			EncounterDetails []struct {
				Chance          int   `json:"chance"`
				ConditionValues []any `json:"condition_values"`
				MaxLevel        int   `json:"max_level"`
				Method          struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				MinLevel int `json:"min_level"`
			} `json:"encounter_details"`
			MaxChance int `json:"max_chance"`
			Version   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

func (c *Client) RequestAreaInfo(url string) (AreaReply, error) {

	if val, ok := c.Cache.Get(url); ok {
		areaRes := AreaReply{}
		err := json.Unmarshal(val, &areaRes)
		if err != nil {
			return AreaReply{}, err
		}
		fmt.Println("Retrieved from cache!")
		return areaRes, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return AreaReply{}, fmt.Errorf("Request error: %s", err)
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return AreaReply{}, fmt.Errorf("ReadAll error: %s", err)
	}

	c.Cache.Add(url, body)

	var areaRes AreaReply
	err = json.Unmarshal(body, &areaRes)
	if err != nil {
		return AreaReply{}, fmt.Errorf("Unmarshal error: %s", err)
	}

	fmt.Println("Fresh Request!")
	return areaRes, nil
}

func (c *Client) RequestAreas(url string) (MapReply, error) {

	if val, ok := c.Cache.Get(url); ok {
		areaRes := MapReply{}
		err := json.Unmarshal(val, &areaRes)
		if err != nil {
			return MapReply{}, err
		}
		fmt.Println("Retrieved from cache!")
		return areaRes, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return MapReply{}, fmt.Errorf("Request error: %s", err)
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return MapReply{}, fmt.Errorf("ReadAll error: %s", err)
	}

	c.Cache.Add(url, body)

	var areaRes MapReply
	err = json.Unmarshal(body, &areaRes)
	if err != nil {
		return MapReply{}, fmt.Errorf("Unmarshal error: %s", err)
	}

	fmt.Println("Fresh Request!")
	return areaRes, nil
}

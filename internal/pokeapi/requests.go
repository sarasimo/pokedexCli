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

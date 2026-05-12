package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/sarasimo/pokedexCli/internal/pokecache"
)

// generic json function
func GetJSON[T any](url string, c *pokecache.Cache) (T, error) {
	var data T

	if val, ok := c.Get(url); ok {

		err := json.Unmarshal(val, &data)
		if err != nil {
			return data, err
		}
		fmt.Println("Retrieved from cache!")
		return data, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return data, fmt.Errorf("Request error: %s", err)
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return data, fmt.Errorf("ReadAll error: %s", err)
	}

	c.Add(url, body)

	err = json.Unmarshal(body, &data)
	if err != nil {
		return data, fmt.Errorf("Unmarshal error: %s", err)
	}

	fmt.Println("Fresh Request!")
	return data, nil
}

package pokeapi

import (
	"net/http"
	"time"

	"github.com/sarasimo/pokedexCli/internal/pokecache"
)

type Client struct {
	Cache pokecache.Cache
	HttpC http.Client
}

func NewClient(timeout, cacheInterval time.Duration) Client {
	return Client{
		Cache: pokecache.NewCache(cacheInterval),
		HttpC: http.Client{
			Timeout: timeout,
		},
	}
}

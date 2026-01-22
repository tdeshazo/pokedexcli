package pokeapi

import (
	"io"
	"net/http"
	"time"

	"github.com/tdeshazo/pokedexcli/internal/pokecache"
)

const baseURL string = "https://pokeapi.co/api/v2"

type Client struct {
	httpClient http.Client
	cache      *pokecache.Cache
}

func NewClient(timeout time.Duration) Client {
	return Client{
		httpClient: http.Client{
			Timeout: timeout,
		},
		cache: pokecache.NewCache(5 * time.Second),
	}
}

// Helper for caching requests
func (c *Client) DoRequest(url string) ([]byte, error) {
	var dat []byte

	dat, ok := c.cache.Get(url)
	if ok {
		return dat, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return dat, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return dat, err
	}
	defer resp.Body.Close()

	dat, err = io.ReadAll(resp.Body)
	if err != nil {
		return dat, err
	}

	c.cache.Add(url, dat)

	return dat, nil
}

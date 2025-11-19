// go
package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/Grumpster-Dev/pokedexcli/internal/pokecache"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	cache      *pokecache.Cache
}

type httpError struct {
	status string
	body   string
}

type LocationAreaListResponse struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func NewClient(httpClient *http.Client, baseURL string, cache *pokecache.Cache) *Client {
	return &Client{
		httpClient: httpClient,
		baseURL:    baseURL,
		cache:      cache,
	}
}

func (c *Client) fetchJSON(url string, into any) error {
	// go
	if data, ok := c.cache.Get(url); ok {
		fmt.Println("cache hit:", url)
		return json.Unmarshal(data, into)
	}
	fmt.Println("cache miss:", url)
	res, err := c.httpClient.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		b, _ := io.ReadAll(res.Body)
		return &httpError{status: res.Status, body: string(b)}
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	c.cache.Add(url, body)
	return json.Unmarshal(body, into)
}

func (e *httpError) Error() string { return "request failed: " + e.status + "\n" + e.body }

func (c *Client) ListLocationAreas(url string) (LocationAreaListResponse, error) {
	if url == "" {
		url = c.baseURL + "/location-area/?offset=0&limit=20"
	}
	var out LocationAreaListResponse
	if err := c.fetchJSON(url, &out); err != nil {
		return LocationAreaListResponse{}, err
	}
	return out, nil
}

// var pokemonNames []string

// func areaEncounters(area string) ([]string, error) {
//     for err, encounter := range pokemonEncounters {
// 		if err != nil { return nil, err }
//     // 'encounter' here is a single PokemonEncounter struct
// 	pokemonNames = append(pokemonNames, encounter.Pokemon.Name)
// }
// }

func (c *Client) GetLocationArea(name string) (Welcome, error) {
	url := c.baseURL + "/location-area/" + name
	var out Welcome
	if err := c.fetchJSON(url, &out); err != nil {
		return Welcome{}, err
	}
	return out, nil
}

func (c *Client) GetPokemon(name string) (Pokemon, error) {
	url := c.baseURL + "/pokemon/" + name
	var out Pokemon
	if err := c.fetchJSON(url, &out); err != nil {
		return Pokemon{}, err
	}
	return out, nil
}

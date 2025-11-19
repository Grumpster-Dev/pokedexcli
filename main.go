// go
package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/Grumpster-Dev/pokedexcli/internal/pokeapi"
	"github.com/Grumpster-Dev/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, args []string) error
}

// go
type config struct {
	next     string
	previous string
	client   *pokeapi.Client
	pokedex  map[string]pokeapi.Pokemon
	r        *rand.Rand
}

// type apiResponse struct {
// 	Next     *string `json:"next"`
// 	Previous *string `json:"previous"`
// 	Results  []struct {
// 		Name string `json:"name"`
// 		URL  string `json:"url"`
// 	} `json:"results"`
// }

var commands map[string]cliCommand
var commandKeys []string

func init() {
	commands = map[string]cliCommand{
		"exit":    {name: "exit", description: "Exit the Pokedex", callback: commandExit},
		"help":    {name: "help", description: "Show help information", callback: commandHelp},
		"map":     {name: "map", description: "Show the next 20 locations", callback: commandMap},
		"mapb":    {name: "mapb", description: "Show the previous 20 locations", callback: commandMapBack},
		"explore": {name: "explore", description: "Explore a location", callback: commandExplore},
		"catch":   {name: "catch", description: "Catch a Pokemon ", callback: commandCatch},
		"pokedex": {name: "pokedex", description: "List caught Pokemon", callback: commandPokedex},
		"inspect": {name: "inspect", description: "Inspect a caught Pokemon", callback: commandInspect},
	}

	commandKeys = make([]string, 0, len(commands))
	for k := range commands {
		commandKeys = append(commandKeys, k)
	}
	sort.Strings(commandKeys)
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	// go
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// ... rest of main

	cache := pokecache.NewCache(5 * time.Second) // or your chosen interval
	client := pokeapi.NewClient(&http.Client{Timeout: 10 * time.Second}, "https://pokeapi.co/api/v2", cache)

	cfg := &config{
		client:  client,
		pokedex: make(map[string]pokeapi.Pokemon),
		r:       r,
	}

	for {
		fmt.Print("Pokedex > ")
		if !scanner.Scan() {
			break
		}
		parts := strings.Fields(scanner.Text())
		if len(parts) == 0 {
			continue
		}
		first := strings.ToLower(parts[0])

		cmd, ok := commands[first]
		if !ok {
			fmt.Printf("Unknown command: %s\n", first)
			continue
		}
		if err := cmd.callback(cfg, parts[1:]); err != nil {
			fmt.Println(err)
		}
	}
}

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, k := range commandKeys {
		c := commands[k]
		fmt.Printf("%s: %s\n", c.name, c.description)
	}
	return nil
}

func commandMap(cfg *config, args []string) error {
	fmt.Println("requesting (next:")
	resp, err := cfg.client.ListLocationAreas(cfg.next)
	if err != nil {
		return err
	}

	for _, r := range resp.Results {
		fmt.Println(r.Name)
	}
	if resp.Next != nil {
		cfg.next = *resp.Next
	} else {
		cfg.next = ""
	}
	if resp.Previous != nil {
		cfg.previous = *resp.Previous
	} else {
		cfg.previous = ""
	}
	return nil
}

// go
func commandMapBack(cfg *config, args []string) error {
	if cfg.previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	fmt.Println("requesting (prev):", cfg.previous)
	resp, err := cfg.client.ListLocationAreas(cfg.previous)
	if err != nil {
		return err
	}
	for _, r := range resp.Results {
		fmt.Println(r.Name)
	}
	if resp.Next != nil {
		cfg.next = *resp.Next
	} else {
		cfg.next = ""
	}
	if resp.Previous != nil {
		cfg.previous = *resp.Previous
	} else {
		cfg.previous = ""
	}
	return nil
}

func commandExplore(cfg *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: explore <area_name>")
	}
	area := args[0]
	fmt.Printf("Exploring %s...\n", area)
	data, err := cfg.client.GetLocationArea(area)
	if err != nil {
		return err
	}
	fmt.Println("Found Pokemon:")
	for _, pe := range data.PokemonEncounters {
		fmt.Printf(" - %s\n", pe.Pokemon.Name)
	}
	return nil
}

// go
func commandCatch(cfg *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: catch <pokemon_name>")
	}
	pokemonName := strings.ToLower(args[0])
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	data, err := cfg.client.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	ex := int(data.BaseExperience)
	// clamp experience to a reasonable range
	minExp, maxExp := 50, 300
	if ex < minExp {
		ex = minExp
	}
	if ex > maxExp {
		ex = maxExp
	}

	// map base exp to a chance between 15% and 70%
	maxChance := 0.70
	minChance := 0.15
	chance := minChance + (float64(ex-maxExp)/float64(minExp-maxExp))*(maxChance-minChance)

	roll := cfg.r.Intn(100)
	if float64(roll) < chance*100 {
		fmt.Printf("%s was caught!\n", data.Name)
		cfg.pokedex[data.Name] = data
		return nil
	}

	fmt.Printf("%s escaped!\n", data.Name)
	return nil
}

func commandPokedex(cfg *config, args []string) error {
	if len(cfg.pokedex) == 0 {
		fmt.Println("Your Pokedex is empty.")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name := range cfg.pokedex {
		fmt.Printf(" - %s\n", strings.ToLower(name))
	}
	return nil
}

func commandInspect(cfg *config, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: inspect <pokemon_name>")
	}

	name := strings.ToLower(args[0])

	p, ok := cfg.pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)

	fmt.Println("Stats:")
	for _, s := range p.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}

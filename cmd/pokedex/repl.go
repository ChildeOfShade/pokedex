package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"
)

// cliCommand stores a command's info and callback
type cliCommand struct {
	name        string
	description string
	callback    func(*Config, ...string) error
}

// commands map holds all CLI commands
var commands map[string]cliCommand

func init() {
	commands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Show next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Show previous 20 location areas",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Show Pokémon in a location area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Attempt to catch a Pokémon by name",
			callback:    commandCatch,
		},
	}
}

// commandExit closes the program
func commandExit(cfg *Config, args ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

// commandHelp prints usage info
func commandHelp(cfg *Config, args ...string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Available commands:")

	for _, cmd := range commands {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println()
	return nil
}

// cleanInput sanitizes user input
func cleanInput(text string) []string {
	text = strings.TrimSpace(text)
	text = strings.ToLower(text)
	words := strings.Fields(text)
	return words
}

// startRepl starts the command loop
func startRepl(cfg *Config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			fmt.Println("\nGoodbye!")
			return
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		cmdName := words[0]
		cmd, exists := commands[cmdName]
		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		// Pass remaining words as arguments
		err := cmd.callback(cfg, words[1:]...)
		if err != nil {
			fmt.Println("Error:", err)
		}
	}
}

// ✅ catch command implementation
func commandCatch(cfg *Config, args ...string) error {
	if len(args) < 1 {
		fmt.Println("You must specify a Pokemon name.")
		return nil
	}

	name := strings.ToLower(args[0])
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemonURL := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s", name)
	resp, err := http.Get(pokemonURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("Could not find pokemon %s\n", name)
		return nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var p Pokemon
	err = json.Unmarshal(body, &p)
	if err != nil {
		return err
	}

	// Catch probability based on base experience
	rand.Seed(time.Now().UnixNano())
	chance := rand.Intn(100)
	difficulty := p.BaseExperience / 10

	if chance > difficulty {
		fmt.Printf("%s was caught!\n", p.Name)
		cfg.Caught[p.Name] = p
	} else {
		fmt.Printf("%s escaped!\n", p.Name)
	}

	return nil
}

package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	adventureDef, err := parseYAML("data/adventure-1.yaml")
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error parsing YAML:", err)
		os.Exit(1)
	}

	fmt.Printf("Welcome to '%s'\n", adventureDef.Title)

	machine, strStore, err := loadAdventure(adventureDef)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error loading adventure:", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)

	// Simple game loop
	for !machine.Current().IsTerminal() {
		events := machine.Events()
		slices.Sort(events)
		current := machine.Current()

		// Print the current state and available events
		fmt.Printf("\n%s\n%s\n", strStore.GetStateTitle(current), strStore.GetStateText(current))
		for i, event := range events {
			desc := strStore.GetEventText(current, event)
			fmt.Printf(" %d: %s\n", i, desc)
		}

		fmt.Print("What will you do? ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "Error reading input:", err)
				os.Exit(1)
			}

			fmt.Println()
			return
		}

		index, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil || index < 0 || index >= len(events) {
			fmt.Println("Invalid action. Try again.")
			continue
		}
		if !machine.Execute(events[index]) {
			fmt.Println("Invalid action. Try again.")
		}
	}

	fmt.Printf("\n%s\nThe End.\n", strStore.GetStateText(machine.Current()))

}

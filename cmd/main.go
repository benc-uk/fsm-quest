package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

const (
	Reset       = "\033[0m"
	Red         = "\033[31m"
	Green       = "\033[32m"
	Yellow      = "\033[33m"
	Blue        = "\033[34m"
	Cyan        = "\033[36m"
	Magenta     = "\033[35m"
	Bold        = "\033[1m"
	ClearScreen = "\033[2J\033[H"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run main.go <adventure-file>")
		os.Exit(1)
	}

	filename := os.Args[1]
	adventureDef, err := parseYAML("data/" + filename)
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

	fmt.Printf(ClearScreen)

	// Simple game loop
	for !machine.Current().IsTerminal() {
		events := machine.Events()
		slices.Sort(events)
		current := machine.Current()

		// Print the current state and available events
		fmt.Printf(Green+"%s\n\n"+Reset, strStore.GetStateTitle(current))
		fmt.Printf("%s. ", strStore.GetStateText(current))
		for _, event := range events {
			if desc := strStore.GetEventDescription(current, event); desc != "" {
				fmt.Printf("%s. ", desc)
			}
		}

		fmt.Println()

		for i, event := range events {
			desc := strStore.GetEventText(current, event)
			fmt.Printf(Cyan+" %d: %s\n"+Reset, i+1, desc)
		}

		fmt.Print(Yellow + "What will you do? " + Reset)
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "Error reading input:", err)
				os.Exit(1)
			}

			fmt.Println()
			return
		}

		fmt.Printf(ClearScreen)

		text := scanner.Text()
		if strings.TrimSpace(text) == "" {
			continue
		}

		index, err := strconv.Atoi(strings.TrimSpace(text))
		if err != nil || index <= 0 || index > len(events) {
			fmt.Println("Invalid action. Try again.")
			continue
		}

		ok := machine.Execute(events[index-1])
		if !ok {
			fmt.Println("Invalid action. Try again.")
		}

		// Result of the event if any
		if result := strStore.GetEventResult(current, events[index-1]); result != "" {
			fmt.Println(Magenta + result + Reset)
		}
	}

	fmt.Printf("\n%s\n\n✨ The End ✨\n", strStore.GetStateText(machine.Current()))
}

package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"text/template"

	"fsm-quest/pkg/adventure"
	"fsm-quest/pkg/fsm"
)

//go:embed screen.tmpl
var screenTemplate string

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "Usage: go run main.go <adventure-file>")
		os.Exit(1)
	}

	filename := os.Args[1]
	adventureDef, err := adventure.ParseYAML("data/" + filename)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error parsing YAML:", err)
		os.Exit(1)
	}

	machine, strStore, err := adventure.Compile(adventureDef)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error loading adventure:", err)
		os.Exit(1)
	}

	if err := play(machine, strStore, os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Error playing adventure:", err)
		os.Exit(1)
	}
}

// play runs the main game loop, rendering the screen and handling player input.
func play(machine *fsm.FSM, store *adventure.StringStore, in io.Reader, out io.Writer) error {
	tmpl, err := template.New("screen.tmpl").Funcs(ansiFuncs).Parse(screenTemplate)
	if err != nil {
		return fmt.Errorf("parsing template: %w", err)
	}

	scanner := bufio.NewScanner(in)
	notice := fmt.Sprintf("Welcome to '%s'", store.Get("title"))
	result := ""

	for {
		screen := adventure.BuildView(machine, store, notice, result)

		// Clear screen
		if _, err := fmt.Fprint(out, ClearScreen); err != nil {
			return fmt.Errorf("clearing screen: %w", err)
		}

		// Render the screen to the output writer
		err := tmpl.Execute(out, screen)
		if err != nil {
			return fmt.Errorf("executing template: %w", err)
		}

		// If the current state is terminal, end the game
		if screen.Terminal {
			return nil
		}

		// Reset notice and result for the next turn
		notice = ""
		result = ""

		// Read player input for the next action
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("reading input: %w", err)
			}
			_, err := fmt.Fprintln(out)
			return err
		}

		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}

		// Handle special commands like "help" or "exit"
		switch text {
		case "h", "?", "help":
			fmt.Printf(ClearScreen)
			fmt.Println("Enter the number of your chosen action.")
			continue
		case "x", "exit", "q", "quit":
			return nil
		}

		choice, ok := selectChoice(text, screen.Choices)
		if ok {
			result, ok = adventure.ExecuteChoice(machine, store, choice)
		}

		if !ok {
			notice = "Invalid action. Try again"
		}
	}
}

func selectChoice(text string, choices []adventure.Choice) (adventure.Choice, bool) {
	number, err := strconv.Atoi(text)
	if err != nil || number < 1 || number > len(choices) {
		return adventure.Choice{}, false
	}

	return choices[number-1], true
}

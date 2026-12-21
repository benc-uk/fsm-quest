package adventure

import (
	"fsm-quest/pkg/fsm"
	"slices"
)

type Screen struct {
	Notice       string
	Title        string
	Text         string
	Result       string
	Descriptions []string
	Choices      []Choice
	Terminal     bool
}

type Choice struct {
	Number int
	Text   string
	Event  string
}

func BuildScreen(machine *fsm.FSM, store *StringStore, notice, result string) Screen {
	current := machine.Current()
	events := machine.Events()
	slices.Sort(events)

	// Prepare choices and descriptions for the current state
	var choices []Choice
	var descriptions []string
	for i, event := range events {
		choices = append(choices, Choice{
			Number: i + 1,
			Text:   store.GetEventText(current, event),
			Event:  event,
		})

		if desc := store.GetEventDescription(current, event); desc != "" {
			descriptions = append(descriptions, desc)
		}
	}

	// Build the screen for the current turn
	screen := Screen{
		Notice:       notice,
		Title:        store.GetStateTitle(current),
		Text:         store.GetStateText(current),
		Result:       result,
		Descriptions: descriptions,
		Choices:      choices,
		Terminal:     current.IsTerminal(),
	}

	return screen
}

// ExecuteChoice executes the chosen event on the FSM and returns the result and success status.
func ExecuteChoice(machine *fsm.FSM, store *StringStore, choice Choice) (string, bool) {
	current := machine.Current()

	if !machine.Execute(choice.Event) {
		return "", false
	}

	return store.GetEventResult(current, choice.Event), true
}

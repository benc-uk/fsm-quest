package adventure

import (
	"fmt"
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
	Labels       map[string]string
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

	labels := make(map[string]string)
	for key, label := range store.memoryLabels {
		v, ok := machine.Get(key)
		if ok {
			switch v.Kind {
			case fsm.IntKind:
				labels[label] = fmt.Sprintf("%d", v.Int)
			case fsm.StringKind:
				labels[label] = v.String
			}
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
		Labels:       labels,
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

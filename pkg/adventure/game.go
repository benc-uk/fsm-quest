package adventure

import (
	"fmt"
	"fsm-quest/pkg/fsm"
	"slices"
)

type View struct {
	Notice       string
	Title        string
	Text         string
	Result       string
	Descriptions []string
	Choices      []Choice
	Terminal     bool
	Labels       map[string]map[string]string
}

type Choice struct {
	Number     int
	Text       string
	Event      string
	IsMovement bool
}

// BuildView constructs the view for the current state of the FSM, including choices, descriptions, and labels.
// Previous result text can be passed to display the outcome of the last action.
func BuildView(machine *fsm.FSM, store *StringStore, notice, result string) View {
	current := machine.Current()
	events := machine.Events()
	slices.Sort(events)

	// Prepare choices and descriptions for the current state
	var moves, actions []Choice
	var descriptions []string
	for _, event := range events {
		target, ok := current.Target(event)

		choice := Choice{
			Text:       interpolate(store.GetEventText(current, event), machine, nil, store),
			Event:      event,
			IsMovement: ok && target != current.Name,
		}
		if choice.IsMovement {
			moves = append(moves, choice)
		} else {
			actions = append(actions, choice)
		}

		if desc := store.GetEventDescription(current, event); desc != "" {
			descriptions = append(descriptions, interpolate(desc, machine, nil, store))
		}
	}

	choices := append(moves, actions...)
	for i := range choices {
		choices[i].Number = i + 1
	}

	labels := make(map[string]map[string]string)
	for labelGroupKey, labelSet := range store.memoryLabels {
		labels[labelGroupKey] = make(map[string]string)
		for subKey, subLabel := range labelSet {
			v, ok := machine.Get(subKey)
			if ok {
				switch v.Kind {
				case fsm.IntKind:
					labels[labelGroupKey][subLabel] = fmt.Sprintf("%d", v.Int)
				case fsm.StringKind:
					labels[labelGroupKey][subLabel] = v.String
				}
			}
		}
	}

	// Build the screen for the current turn
	screen := View{
		Notice:       notice,
		Title:        store.GetStateTitle(current),
		Text:         interpolate(store.GetStateText(current), machine, nil, store),
		Result:       result,
		Descriptions: descriptions,
		Choices:      choices,
		Terminal:     current.IsTerminal(),
		Labels:       labels,
	}

	return screen
}

// ExecuteChoice executes the chosen event on the FSM and returns the result string and success status.
// It's only called by external handlers to process a player's choice.
func ExecuteChoice(machine *fsm.FSM, store *StringStore, choice Choice) (resultText string, success bool) {
	current := machine.Current()

	locals, ok := machine.Execute(choice.Event)
	if !ok {
		return "", false
	}

	resultText = store.GetEventResult(current, choice.Event)

	return interpolate(resultText, machine, locals, store), true
}

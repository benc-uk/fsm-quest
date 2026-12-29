package adventure

import (
	"fmt"
	"fsm-quest/pkg/fsm"
	"slices"
	"strings"
)

type View struct {
	Notice        string
	Title         string
	Text          string
	Result        string
	Descriptions  []string
	Choices       []Choice
	SharedChoices []Choice
	Terminal      bool
	Labels        map[string]map[string]string
}

type Choice struct {
	Number     int
	Text       string
	Event      string
	IsMovement bool
}

// BuildView constructs the view for the current state of the FSM, including choices, descriptions, and labels.
// Previous result text can be passed to display the outcome of the last action.
func BuildView(machine *fsm.FSM, stringStore *StringStore, notice, result string) View {
	current := machine.Current()
	local, shared := machine.Events()
	slices.Sort(local)
	slices.Sort(shared)

	// Prepare choices and descriptions for all the available events
	var moves, actions []Choice
	var sharedChoices []Choice
	var descriptions []string
	makeChoice := func(event string) Choice {
		if desc := stringStore.GetEventDescription(current, event); desc != "" {
			descriptions = append(descriptions, interpolate(desc, machine, nil, stringStore))
		}
		return Choice{
			Text:  interpolate(stringStore.GetEventText(current, event), machine, nil, stringStore),
			Event: event,
		}
	}

	for _, event := range local {
		choice := makeChoice(event)
		target, ok := current.Target(event)
		choice.IsMovement = ok && target != current.Name
		if choice.IsMovement {
			moves = append(moves, choice)
		} else {
			actions = append(actions, choice)
		}
	}

	// Shared actions follow the local menu so opening it never renumbers local choices.
	choices := append(moves, actions...)
	for i := range choices {
		choices[i].Number = i + 1
	}
	for i, event := range shared {
		choice := makeChoice(event)
		choice.Number = len(choices) + i + 1
		sharedChoices = append(sharedChoices, choice)
	}

	// Prepare labels for display, grouping them by their label group keys.
	labels := make(map[string]map[string]string)
	for labelGroupKey, labelSet := range stringStore.labels {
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
		Notice:        notice,
		Title:         interpolate(stringStore.GetStateTitle(current), machine, nil, stringStore),
		Text:          interpolate(stringStore.GetStateText(current), machine, nil, stringStore),
		Result:        result,
		Descriptions:  descriptions,
		Choices:       choices,
		SharedChoices: sharedChoices,
		Terminal:      current.IsTerminal(),
		Labels:        labels,
	}

	return screen
}

// ExecuteChoice executes the chosen event on the FSM and returns the result string and success status.
// It's only called by external handlers to process a player's choice.
func ExecuteChoice(machine *fsm.FSM, store *StringStore, choice Choice) (string, bool) {
	current := machine.Current()

	exeResult, ok := machine.Execute(choice.Event)
	if !ok {
		return "", false
	}

	results := make([]string, 0, 1+len(exeResult.Automatics))
	if text := store.GetEventResult(current, choice.Event); text != "" {
		results = append(results, text)
	}

	for _, autoIndex := range exeResult.Automatics {
		if text := store.Get(fmt.Sprintf("__auto__.%d.result", autoIndex)); text != "" {
			results = append(results, text)
		}
	}

	return interpolate(strings.Join(results, "\n"), machine, exeResult.LetResults, store), true
}

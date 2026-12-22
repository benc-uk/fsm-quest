package fsm_test

import (
	"slices"
	"testing"

	"fsm-quest/pkg/fsm"
)

func TestFSMTransitions(t *testing.T) {
	machine, err := fsm.NewFSM(fsm.Definition{
		Initial: "idle",
		States: map[string]fsm.StateDefinition{
			"idle": {Transitions: map[string]fsm.Transition{"start": {Target: "running"}}},
			"running": {Transitions: map[string]fsm.Transition{
				"pause":  {Target: "paused"},
				"finish": {Target: "done"},
			}},
			"paused": {Transitions: map[string]fsm.Transition{"resume": {Target: "running"}}},
			"done":   {Transitions: map[string]fsm.Transition{}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	if got := machine.Current().Name; got != "idle" {
		t.Fatalf("initial state = %q, want idle", got)
	}

	for _, step := range []struct {
		event      string
		wantState  string
		wantEvents []string
	}{
		{"start", "running", []string{"finish", "pause"}},
		{"pause", "paused", []string{"resume"}},
		{"resume", "running", []string{"finish", "pause"}},
		{"finish", "done", nil},
	} {
		if !machine.Execute(step.event) {
			t.Fatalf("state %q rejected %q", machine.Current().Name, step.event)
		}
		state := machine.Current()
		if state.Name != step.wantState {
			t.Fatalf("after %q: state = %q, want %q", step.event, state.Name, step.wantState)
		}
		events := machine.Events()
		slices.Sort(events)
		if !slices.Equal(events, step.wantEvents) {
			t.Fatalf("state %q: events = %v, want %v", state.Name, events, step.wantEvents)
		}
		if state.IsTerminal() != (step.wantState == "done") {
			t.Fatalf("state %q: unexpected terminal status", state.Name)
		}
	}

	if machine.Execute("start") || machine.Current().Name != "done" {
		t.Fatal("terminal state should reject further events and remain done")
	}
}

func TestNewFSMAcceptsTerminalInitialState(t *testing.T) {
	machine, err := fsm.NewFSM(fsm.Definition{
		Initial: "done",
		States: map[string]fsm.StateDefinition{
			"done": {Transitions: map[string]fsm.Transition{}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if state := machine.Current(); state.Name != "done" || !state.IsTerminal() {
		t.Fatalf("expected to start in terminal state done, got %+v", state)
	}
	if events := machine.Events(); len(events) != 0 {
		t.Fatalf("terminal state advertised events: %v", events)
	}
}

func TestNewFSMRejectsInvalidDefinitions(t *testing.T) {
	terminal := fsm.StateDefinition{Transitions: map[string]fsm.Transition{}}
	for _, tc := range []struct {
		name    string
		initial string
		states  map[string]fsm.StateDefinition
		wantErr string
	}{
		{
			name:    "empty state name",
			initial: "idle",
			states: map[string]fsm.StateDefinition{
				"idle": {Transitions: map[string]fsm.Transition{"wait": {Target: "idle"}}},
				"":     terminal,
			},
			wantErr: "state name cannot be empty",
		},
		{
			name:    "nil transitions",
			initial: "idle",
			states: map[string]fsm.StateDefinition{
				"idle": {Transitions: map[string]fsm.Transition{"finish": {Target: "done"}}},
				"done": {Transitions: nil},
			},
			wantErr: "transitions map cannot be nil",
		},
		{
			name:    "missing initial state",
			initial: "",
			states:  map[string]fsm.StateDefinition{"idle": terminal},
			wantErr: "initial state not found in state definitions",
		},
		{
			name:    "undefined initial state",
			initial: "missing",
			states:  map[string]fsm.StateDefinition{"idle": terminal},
			wantErr: "initial state not found in state definitions",
		},
		{
			name:    "undefined destination from a non-initial state",
			initial: "idle",
			states: map[string]fsm.StateDefinition{
				"idle": {Transitions: map[string]fsm.Transition{"start": {Target: "running"}}},
				"running": {Transitions: map[string]fsm.Transition{
					"stop": {Target: "idle"},
					"skip": {Target: "missing"},
				}},
			},
			wantErr: `event "skip" in state "running": undefined target state "missing"`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine, err := fsm.NewFSM(fsm.Definition{Initial: tc.initial, States: tc.states})
			if err == nil || err.Error() != tc.wantErr {
				t.Errorf("NewFSM error = %v, want %q", err, tc.wantErr)
			}
			if machine != nil {
				t.Error("NewFSM returned a machine for an invalid definition")
			}
		})
	}
}

func startStopDefinition() fsm.Definition {
	return fsm.Definition{
		Initial: "idle",
		States: map[string]fsm.StateDefinition{
			"idle":    {Transitions: map[string]fsm.Transition{"start": {Target: "running"}}},
			"running": {Transitions: map[string]fsm.Transition{"stop": {Target: "idle"}}},
		},
	}
}

func TestFSMRejectsUnavailableEventsWithoutChangingState(t *testing.T) {
	machine, err := fsm.NewFSM(startStopDefinition())
	if err != nil {
		t.Fatal(err)
	}
	if !machine.Execute("start") {
		t.Fatal("could not enter running state")
	}

	for _, event := range []string{"unknown", "start"} {
		if machine.Execute(event) {
			t.Fatalf("unexpectedly accepted %q", event)
		}
		if got := machine.Current().Name; got != "running" {
			t.Fatalf("after rejecting %q: state = %q, want running", event, got)
		}
	}
	if !machine.Execute("stop") || machine.Current().Name != "idle" {
		t.Fatal("valid transition failed after rejected events")
	}
}

func TestNewFSMIsolatesCallerMaps(t *testing.T) {
	def := startStopDefinition()
	machine, err := fsm.NewFSM(def)
	if err != nil {
		t.Fatal(err)
	}
	def.States["idle"].Transitions["start"] = fsm.Transition{Target: "idle"}
	delete(def.States, "running")

	if !machine.Execute("start") || machine.Current().Name != "running" {
		t.Fatal("modifying the input maps changed the machine's transitions")
	}
}

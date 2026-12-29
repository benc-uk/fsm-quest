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
			"idle": {Transitions: map[string]fsm.TransitionDefinition{"start": {Target: "running"}}},
			"running": {Transitions: map[string]fsm.TransitionDefinition{
				"pause":  {Target: "paused"},
				"finish": {Target: "done"},
			}},
			"paused": {Transitions: map[string]fsm.TransitionDefinition{"resume": {Target: "running"}}},
			"done":   {Transitions: map[string]fsm.TransitionDefinition{}},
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
		if _, ok := machine.Execute(step.event); !ok {
			t.Fatalf("state %q rejected %q", machine.Current().Name, step.event)
		}
		state := machine.Current()
		if state.Name != step.wantState {
			t.Fatalf("after %q: state = %q, want %q", step.event, state.Name, step.wantState)
		}
		events, _ := machine.Events()
		slices.Sort(events)
		if !slices.Equal(events, step.wantEvents) {
			t.Fatalf("state %q: events = %v, want %v", state.Name, events, step.wantEvents)
		}
		if state.IsTerminal() != (step.wantState == "done") {
			t.Fatalf("state %q: unexpected terminal status", state.Name)
		}
	}

	if _, ok := machine.Execute("start"); ok || machine.Current().Name != "done" {
		t.Fatal("terminal state should reject further events and remain done")
	}
}

func TestNewFSMAcceptsTerminalInitialState(t *testing.T) {
	machine, err := fsm.NewFSM(fsm.Definition{
		Initial: "done",
		Shared:  map[string]fsm.TransitionDefinition{"wait": {}},
		States: map[string]fsm.StateDefinition{
			"done": {Transitions: map[string]fsm.TransitionDefinition{}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if state := machine.Current(); state.Name != "done" || !state.IsTerminal() {
		t.Fatalf("expected to start in terminal state done, got %+v", state)
	}
	if local, shared := machine.Events(); len(local) != 0 || len(shared) != 0 {
		t.Fatalf("terminal state advertised events: local %v, shared %v", local, shared)
	}
}

func TestNewFSMRejectsInvalidDefinitions(t *testing.T) {
	terminal := fsm.StateDefinition{Transitions: map[string]fsm.TransitionDefinition{}}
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
				"idle": {Transitions: map[string]fsm.TransitionDefinition{"wait": {Target: "idle"}}},
				"":     terminal,
			},
			wantErr: "state name cannot be empty",
		},
		{
			name:    "nil transitions",
			initial: "idle",
			states: map[string]fsm.StateDefinition{
				"idle": {Transitions: map[string]fsm.TransitionDefinition{"finish": {Target: "done"}}},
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
				"idle": {Transitions: map[string]fsm.TransitionDefinition{"start": {Target: "running"}}},
				"running": {Transitions: map[string]fsm.TransitionDefinition{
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
			"idle":    {Transitions: map[string]fsm.TransitionDefinition{"start": {Target: "running"}}},
			"running": {Transitions: map[string]fsm.TransitionDefinition{"stop": {Target: "idle"}}},
		},
	}
}

func TestNewFSMRejectsInvalidDynamicTargetKey(t *testing.T) {
	for _, target := range []string{"$missing", "$count"} {
		t.Run(target, func(t *testing.T) {
			def := startStopDefinition()
			def.Memory = map[string]fsm.Value{"count": {Kind: fsm.IntKind}}
			def.States["idle"].Transitions["start"] = fsm.TransitionDefinition{Target: target}
			if machine, err := fsm.NewFSM(def); err == nil || machine != nil {
				t.Fatalf("accepted dynamic target %q without a string memory key", target)
			}
		})
	}
}

func TestFSMRejectsUnavailableEventsWithoutChangingState(t *testing.T) {
	machine, err := fsm.NewFSM(startStopDefinition())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := machine.Execute("start"); !ok {
		t.Fatal("could not enter running state")
	}

	for _, event := range []string{"unknown", "start"} {
		if _, ok := machine.Execute(event); ok {
			t.Fatalf("unexpectedly accepted %q", event)
		}
		if got := machine.Current().Name; got != "running" {
			t.Fatalf("after rejecting %q: state = %q, want running", event, got)
		}
	}
	if _, ok := machine.Execute("stop"); !ok || machine.Current().Name != "idle" {
		t.Fatal("valid transition failed after rejected events")
	}
}

func TestNewFSMIsolatesCallerMaps(t *testing.T) {
	def := startStopDefinition()
	machine, err := fsm.NewFSM(def)
	if err != nil {
		t.Fatal(err)
	}
	def.States["idle"].Transitions["start"] = fsm.TransitionDefinition{Target: "idle"}
	delete(def.States, "running")

	if _, ok := machine.Execute("start"); !ok || machine.Current().Name != "running" {
		t.Fatal("modifying the input maps changed the machine's transitions")
	}
}

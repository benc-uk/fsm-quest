package fsm

import (
	"maps"
	"slices"
	"testing"
)

func TestFSMTransitionAssignments(t *testing.T) {
	machine, err := NewFSM(Definition{
		Initial: "idle",
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]Transition{
				"configure": {Target: "idle", Set: map[string]string{"profile": "night shift", "status": "ready"}},
				"start":     {Target: "running"},
			}},
			"running": {Transitions: map[string]Transition{
				"stop": {Target: "idle", Set: map[string]string{"status": "stopped"}},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	configured := map[string]string{"profile": "night shift", "status": "ready"}
	for _, step := range []struct {
		event      string
		accepted   bool
		wantState  string
		wantMemory map[string]string
	}{
		{"configure", true, "idle", configured},
		{"start", true, "running", configured},
		{"configure", false, "running", configured},
		{"stop", true, "idle", map[string]string{"profile": "night shift", "status": "stopped"}},
	} {
		if got := machine.Execute(step.event); got != step.accepted {
			t.Fatalf("Execute(%q) = %t, want %t", step.event, got, step.accepted)
		}
		if got := machine.Current().Name; got != step.wantState {
			t.Fatalf("after %q: state = %q, want %q", step.event, got, step.wantState)
		}
		if !maps.Equal(machine.memory, step.wantMemory) {
			t.Fatalf("after %q: memory = %v, want %v", step.event, machine.memory, step.wantMemory)
		}
	}
}

func TestFSMGuardsRequireExactStringMatches(t *testing.T) {
	for _, tc := range []struct {
		name    string
		set     map[string]string
		enabled bool
	}{
		{"missing is not empty", map[string]string{"mode": "auto"}, false},
		{"different case", map[string]string{"mode": "Auto", "fault": ""}, false},
		{"unlisted mode", map[string]string{"mode": "standby", "fault": ""}, false},
		{"second mode matches but fault fails", map[string]string{"mode": "manual", "fault": "jammed"}, false},
		{"first mode and explicit empty fault", map[string]string{"mode": "auto", "fault": ""}, true},
		{"second mode and explicit empty fault", map[string]string{"mode": "manual", "fault": ""}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine, err := NewFSM(Definition{
				Initial: "idle",
				States: map[string]StateDefinition{
					"idle": {Transitions: map[string]Transition{
						"configure": {Target: "idle", Guard: map[string][]string{}, Set: tc.set},
						"start": {
							Target: "running",
							Guard:  map[string][]string{"mode": {"auto", "manual"}, "fault": {""}},
							Set:    map[string]string{"status": "started"},
						},
					}},
					"running": {Transitions: map[string]Transition{}},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if !machine.Execute("configure") {
				t.Fatal("could not configure machine")
			}
			if got := slices.Contains(machine.Events(), "start"); got != tc.enabled {
				t.Errorf("start advertised = %t, want %t", got, tc.enabled)
			}
			if got := machine.Execute("start"); got != tc.enabled {
				t.Fatalf("start accepted = %t, want %t", got, tc.enabled)
			}
			if tc.enabled {
				if machine.Current().Name != "running" || machine.memory["status"] != "started" {
					t.Fatal("accepted start did not update state and memory")
				}
			} else if machine.Current().Name != "idle" || !maps.Equal(machine.memory, tc.set) {
				t.Fatalf("rejected start changed state or memory: %s, %v", machine.Current().Name, machine.memory)
			}
		})
	}
}

func TestNewFSMRejectsEmptyGuardValues(t *testing.T) {
	for name, values := range map[string][]string{"empty": {}, "nil": nil} {
		t.Run(name, func(t *testing.T) {
			machine, err := NewFSM(Definition{
				Initial: "idle",
				States: map[string]StateDefinition{
					"idle": {Transitions: map[string]Transition{
						"wait": {Target: "idle", Guard: map[string][]string{"mode": values}},
					}},
				},
			})
			if err == nil || machine != nil {
				t.Fatal("expected a nil machine and an error for a guard key with no allowed values")
			}
		})
	}
}

func TestFSMIsolatesGuardsAssignmentsAndMemory(t *testing.T) {
	set := map[string]string{"mode": "auto"}
	modes := []string{"manual", "auto"}
	guard := map[string][]string{"mode": modes}
	def := Definition{
		Initial: "idle",
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]Transition{
				"configure": {Target: "idle", Set: set},
				"start":     {Target: "running", Guard: guard},
			}},
			"running": {Transitions: map[string]Transition{}},
		},
	}
	first, err := NewFSM(def)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewFSM(def)
	if err != nil {
		t.Fatal(err)
	}

	set["mode"] = "manual"
	guard["mode"] = []string{"standby"}
	if !first.Execute("configure") || first.memory["mode"] != "auto" {
		t.Fatal("mutating the caller's assignments changed the constructed machine")
	}
	if !slices.Contains(first.Events(), "start") {
		t.Fatal("replacing a guard in the caller's map changed the constructed machine")
	}
	modes[1] = "standby"
	if !first.Execute("start") {
		t.Fatal("mutating the caller's guard slice changed the constructed machine")
	}
	if len(second.memory) != 0 {
		t.Fatalf("executing the first machine changed the second machine's memory: %v", second.memory)
	}
}

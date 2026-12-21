package fsm

import (
	"maps"
	"slices"
	"testing"
)

func matchesString(value Value, want string) bool {
	return value == (Value{Kind: StringKind, String: want})
}

func assignString(value string) Assignment {
	return Assignment{Operation: Assign, Operand: Value{Kind: StringKind, String: value}}
}

func TestFSMTransitionAssignments(t *testing.T) {
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory: map[string]Value{
			"profile": {Kind: StringKind, String: ""},
			"status":  {Kind: StringKind, String: "idle"},
		},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]Transition{
				"configure": {
					Target: "idle",
					Guard:  map[string]Predicate{},
					Set:    map[string]Assignment{"profile": assignString("night shift"), "status": assignString("ready")},
				},
				"start": {Target: "running"},
			}},
			"running": {Transitions: map[string]Transition{
				"stop": {Target: "idle", Set: map[string]Assignment{"status": assignString("stopped")}},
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
		if !maps.EqualFunc(machine.memory, step.wantMemory, matchesString) {
			t.Fatalf("after %q: memory = %v, want %v", step.event, machine.memory, step.wantMemory)
		}
	}
}

func TestFSMIntegerAssignments(t *testing.T) {
	count := Value{Kind: IntKind, Int: 0, Min: -2, Max: 10}
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory:  map[string]Value{"count": count},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]Transition{
				"reset": {Target: "idle", Set: map[string]Assignment{
					"count": {Operation: Assign, Operand: Value{Kind: IntKind, Int: 20}},
				}},
				"raise": {Target: "idle", Set: map[string]Assignment{
					"count": {Operation: Add, Operand: Value{Kind: IntKind, Int: 5}},
				}},
				"lower": {Target: "idle", Set: map[string]Assignment{
					"count": {Operation: Subtract, Operand: Value{Kind: IntKind, Int: 7}},
				}},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct {
		event string
		want  int
	}{
		{"reset", 10},
		{"lower", 3},
		{"raise", 8},
		{"raise", 10},
		{"lower", 3},
		{"lower", -2},
	} {
		if !machine.Execute(step.event) {
			t.Fatalf("rejected %q", step.event)
		}
		count.Int = step.want
		if got := machine.memory["count"]; got != count {
			t.Fatalf("after %q: count = %+v, want %+v", step.event, got, count)
		}
	}
}

func TestFSMGuardsRequireExactStringMatches(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mode    string
		fault   string
		enabled bool
	}{
		{"different case", "Auto", "", false},
		{"different mode", "manual", "", false},
		{"mode matches but fault fails", "auto", "jammed", false},
		{"matching mode and explicit empty fault", "auto", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			memory := map[string]Value{
				"status": {Kind: StringKind, String: "idle"},
				"mode":   {Kind: StringKind, String: tc.mode},
				"fault":  {Kind: StringKind, String: tc.fault},
			}
			machine, err := NewFSM(Definition{
				Initial: "idle",
				Memory:  memory,
				States: map[string]StateDefinition{
					"idle": {Transitions: map[string]Transition{
						"start": {
							Target: "running",
							Guard: map[string]Predicate{
								"mode":  {Operator: Equal, Operand: Value{Kind: StringKind, String: "auto"}},
								"fault": {Operator: Equal, Operand: Value{Kind: StringKind, String: ""}},
							},
							Set: map[string]Assignment{"status": assignString("started")},
						},
					}},
					"running": {Transitions: map[string]Transition{}},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := slices.Contains(machine.Events(), "start"); got != tc.enabled {
				t.Errorf("start advertised = %t, want %t", got, tc.enabled)
			}
			if got := machine.Execute("start"); got != tc.enabled {
				t.Fatalf("start accepted = %t, want %t", got, tc.enabled)
			}
			if tc.enabled {
				if machine.Current().Name != "running" || !matchesString(machine.memory["status"], "started") {
					t.Fatal("accepted start did not update state and memory")
				}
			} else if machine.Current().Name != "idle" || !maps.Equal(machine.memory, memory) {
				t.Fatalf("rejected start changed state or memory: %s, %v", machine.Current().Name, machine.memory)
			}
		})
	}
}

func TestFSMIntegerGuards(t *testing.T) {
	for _, tc := range []struct {
		name     string
		operator Operator
		operand  int
		enabled  bool
	}{
		{"equal", Equal, 5, true},
		{"not equal", NotEqual, 5, false},
		{"strictly greater", GreaterThan, 5, false},
		{"strictly less", LessThan, 5, false},
		{"inclusive lower bound", GreaterOrEqual, 5, true},
		{"inclusive upper bound", LessOrEqual, 5, true},
		{"above threshold", GreaterThan, 4, true},
		{"below threshold", LessThan, 6, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine, err := NewFSM(Definition{
				Initial: "idle",
				Memory:  map[string]Value{"count": {Kind: IntKind, Int: 5, Max: 10}},
				States: map[string]StateDefinition{
					"idle": {Transitions: map[string]Transition{
						"wait": {Target: "idle", Guard: map[string]Predicate{
							"count": {Operator: tc.operator, Operand: Value{Kind: IntKind, Int: tc.operand}},
						}},
					}},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got := slices.Contains(machine.Events(), "wait"); got != tc.enabled {
				t.Errorf("wait advertised = %t, want %t", got, tc.enabled)
			}
			if got := machine.Execute("wait"); got != tc.enabled {
				t.Errorf("wait accepted = %t, want %t", got, tc.enabled)
			}
		})
	}
}

func TestNewFSMRejectsInvalidGuards(t *testing.T) {
	for _, tc := range []struct {
		name      string
		key       string
		predicate Predicate
	}{
		{"undeclared key", "fault", Predicate{Operator: Equal, Operand: Value{Kind: StringKind, String: ""}}},
		{"wrong operand type", "mode", Predicate{Operator: Equal, Operand: Value{Kind: IntKind, Int: 1}}},
		{"ordered string comparison", "mode", Predicate{Operator: GreaterThan, Operand: Value{Kind: StringKind, String: "auto"}}},
		{"unknown operator", "mode", Predicate{Operator: Operator(99), Operand: Value{Kind: StringKind}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			machine, err := NewFSM(Definition{
				Initial: "idle",
				Memory:  map[string]Value{"mode": {Kind: StringKind, String: "auto"}},
				States: map[string]StateDefinition{
					"idle": {Transitions: map[string]Transition{
						"wait": {Target: "idle", Guard: map[string]Predicate{tc.key: tc.predicate}},
					}},
				},
			})
			if err == nil || machine != nil {
				t.Fatal("expected a nil machine and an error for an invalid guard")
			}
		})
	}
}

func TestNewFSMRejectsUndeclaredAssignment(t *testing.T) {
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory:  map[string]Value{"mode": {Kind: StringKind, String: "manual"}},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]Transition{"start": {Target: "running"}}},
			"running": {Transitions: map[string]Transition{
				"reset": {
					Target: "idle",
					Guard:  map[string]Predicate{"mode": {Operator: Equal, Operand: Value{Kind: StringKind, String: "auto"}}},
					Set:    map[string]Assignment{"mode": assignString("manual"), "status": assignString("idle")},
				},
			}},
		},
	})
	if err == nil || machine != nil {
		t.Fatal("expected an undeclared assignment in a guarded transition to fail construction")
	}
}

func TestNewFSMRejectsStringAssignmentToInteger(t *testing.T) {
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory:  map[string]Value{"count": {Kind: IntKind, Int: 1, Max: 2}},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]Transition{
				"reset": {Target: "idle", Set: map[string]Assignment{"count": assignString("0")}},
			}},
		},
	})
	if err == nil || machine != nil {
		t.Fatal("string assignments must not silently write to an integer's string field")
	}
}

func TestFSMIsolatesGuardsAssignmentsAndMemory(t *testing.T) {
	set := map[string]Assignment{"mode": assignString("auto")}
	guard := map[string]Predicate{
		"mode": {Operator: NotEqual, Operand: Value{Kind: StringKind, String: "off"}},
	}
	count := Value{Kind: IntKind, Int: 0, Min: -1, Max: 2}
	def := Definition{
		Initial: "idle",
		Memory:  map[string]Value{"count": count, "mode": {Kind: StringKind, String: "off"}},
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

	set["mode"] = assignString("manual")
	guard["mode"] = Predicate{Operator: NotEqual, Operand: Value{Kind: StringKind, String: "auto"}}
	delete(def.Memory, "count")
	if slices.Contains(first.Events(), "start") || first.Execute("start") {
		t.Fatal("start should be disabled while the mode is off")
	}
	if !first.Execute("configure") || !matchesString(first.memory["mode"], "auto") {
		t.Fatal("mutating the caller's assignments changed the constructed machine")
	}
	if !slices.Contains(first.Events(), "start") || !first.Execute("start") {
		t.Fatal("replacing a guard in the caller's map changed the constructed machine")
	}
	if first.memory["count"] != count || second.memory["count"] != count {
		t.Fatal("changing the definition or assigning a string changed the bounded integer")
	}
	if len(second.memory) != 2 || !matchesString(second.memory["mode"], "off") {
		t.Fatalf("executing the first machine changed the second machine's memory: %v", second.memory)
	}
}

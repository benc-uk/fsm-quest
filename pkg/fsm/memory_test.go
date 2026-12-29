package fsm

import (
	"maps"
	"reflect"
	"slices"
	"testing"
)

func matchesString(value Value, want string) bool {
	return value.Kind == StringKind && value.String == want
}

func TestFSMTransitionAssignments(t *testing.T) {
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory: map[string]Value{
			"profile": {Kind: StringKind, String: "", Values: []string{"", "night shift"}},
			"status":  {Kind: StringKind, String: "idle", Values: []string{"idle", "ready", "stopped"}},
		},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]TransitionDefinition{
				"configure": {
					Target: "idle",
					Set:    map[string]string{"profile": "'night shift'", "status": "'ready'"},
				},
				"start": {Target: "running"},
			}},
			"running": {Transitions: map[string]TransitionDefinition{
				"stop": {Target: "idle", Set: map[string]string{"status": "'stopped'"}},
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
		if _, got := machine.Execute(step.event); got != step.accepted {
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
		Memory: map[string]Value{
			"count": count,
			"step":  {Kind: IntKind, Int: 5, Max: 5},
		},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]TransitionDefinition{
				"reset": {Target: "idle", Set: map[string]string{"count": "20"}},
				"raise": {Target: "idle", Set: map[string]string{"count": "count + step"}},
				"lower": {Target: "idle", Set: map[string]string{"count": "count - 7"}},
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
		if _, ok := machine.Execute(step.event); !ok {
			t.Fatalf("rejected %q", step.event)
		}
		count.Int = step.want
		if got := machine.memory["count"]; !reflect.DeepEqual(got, count) {
			t.Fatalf("after %q: count = %+v, want %+v", step.event, got, count)
		}
	}
}

func TestFSMAssignmentsReadTheSameSnapshot(t *testing.T) {
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory: map[string]Value{
			"left":  {Kind: IntKind, Int: 1, Max: 10},
			"right": {Kind: IntKind, Int: 2, Max: 10},
		},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]TransitionDefinition{
				"swap": {Target: "idle", Set: map[string]string{"left": "right", "right": "left"}},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := machine.Execute("swap"); !ok || machine.memory["left"].Int != 2 || machine.memory["right"].Int != 1 {
		t.Fatalf("expected the two original values to swap, got %v", machine.memory)
	}
}

func TestFSMStringAssignmentUsesDestinationDomain(t *testing.T) {
	memory := map[string]Value{
		"mode":    {Kind: StringKind, String: "idle", Values: []string{"idle", "ready"}},
		"request": {Kind: StringKind, String: "paused", Values: []string{"paused", "ready"}},
	}
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory:  memory,
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]TransitionDefinition{
				"apply": {Target: "done", Set: map[string]string{"mode": "request", "request": "'ready'"}},
				"retry": {Target: "idle", Set: map[string]string{"request": "'ready'"}},
			}},
			"done": {Transitions: map[string]TransitionDefinition{}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := machine.Execute("apply"); ok || machine.Current().Name != "idle" || !reflect.DeepEqual(machine.memory, memory) {
		t.Fatalf("out-of-domain assignment changed state or memory: %s, %v", machine.Current().Name, machine.memory)
	}
	if _, ok := machine.Execute("retry"); !ok {
		t.Fatal("could not set a valid request")
	}
	if _, ok := machine.Execute("apply"); !ok || !matchesString(machine.memory["mode"], "ready") {
		t.Fatal("a value allowed by both domains should be accepted")
	}
}

func TestFSMRollsBackFailedAutomaticAssignment(t *testing.T) {
	memory := map[string]Value{
		"count":   {Kind: IntKind, Int: 0, Max: 10},
		"divisor": {Kind: IntKind, Int: 0, Max: 2},
	}
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory:  memory,
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]TransitionDefinition{
				"start": {
					Target: "running",
					Let:    map[string]string{"nextCount": "count + 1"},
					Set:    map[string]string{"count": "nextCount"},
				},
				"enable": {Target: "idle", Set: map[string]string{"divisor": "2"}},
			}},
			"running": {Transitions: map[string]TransitionDefinition{}},
			"done":    {Transitions: map[string]TransitionDefinition{}},
		},
		Automatics: []TransitionDefinition{
			{Guard: "count == 1", Target: "done", Set: map[string]string{"count": "count + 2"}},
			{Guard: "count == 3", Set: map[string]string{"count": "count % divisor"}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result, ok := machine.Execute("start"); ok || !reflect.DeepEqual(result, ExecutionResult{}) {
		t.Fatalf("failed turn returned result = %+v, success = %t", result, ok)
	}
	if machine.Current().Name != "idle" || !reflect.DeepEqual(machine.memory, memory) {
		t.Fatalf("failed automatic did not roll back the turn: %s, %v", machine.Current().Name, machine.memory)
	}
	if _, ok := machine.Execute("enable"); !ok {
		t.Fatal("could not set a nonzero divisor")
	}
	result, ok := machine.Execute("start")
	if !ok || result.LetResults["nextCount"] != 1 || !slices.Equal(result.Automatics, []int{0, 1}) {
		t.Fatalf("retry returned result = %+v, success = %t", result, ok)
	}
	if _, ok := machine.Get("nextCount"); ok {
		t.Fatal("let result persisted in memory")
	}
	if machine.Current().Name != "done" || machine.memory["count"].Int != 1 {
		t.Fatalf("expected both automatics in order: %s, %v", machine.Current().Name, machine.memory)
	}
}

func TestAutomaticGuardErrorRollsBackTurn(t *testing.T) {
	def := Definition{
		Initial: "idle",
		Memory: map[string]Value{
			"count":  {Kind: IntKind, Max: 10},
			"period": {Kind: IntKind, Max: 2},
		},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]TransitionDefinition{
				"start": {Target: "running", Let: map[string]string{"step": "1"}, Set: map[string]string{"count": "step"}},
			}},
			"running": {Transitions: map[string]TransitionDefinition{}},
		},
		Automatics: []TransitionDefinition{
			{Set: map[string]string{"count": "count + 1"}},
			{Guard: "count % period == 0", Target: "idle"},
		},
	}
	machine, err := NewFSM(def)
	if err != nil {
		t.Fatal(err)
	}
	result, ok := machine.Execute("start")
	if ok || !reflect.DeepEqual(result, ExecutionResult{}) || machine.Current().Name != "idle" || !reflect.DeepEqual(machine.memory, def.Memory) {
		t.Fatalf("failed guard committed part of the turn: %s, %v, %+v", machine.Current().Name, machine.memory, result)
	}
}

func TestRandomLetResultAndAutomaticAssignment(t *testing.T) {
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory: map[string]Value{
			"count": {Kind: IntKind, Min: -10, Max: 10},
			"copy":  {Kind: IntKind, Min: -10, Max: 10},
		},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]TransitionDefinition{
				"sample": {Target: "idle", Let: map[string]string{"roll": "d6()"}, Set: map[string]string{"count": "roll"}},
				"bad":    {Target: "idle", Let: map[string]string{"roll": "rand(2, 1)"}, Set: map[string]string{"count": "-1"}},
			}},
		},
		Automatics: []TransitionDefinition{{Set: map[string]string{"copy": "rand(count, count)"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	result, ok := machine.Execute("sample")
	roll, isInt := result.LetResults["roll"].(int)
	if !ok || !isInt || roll < 1 || roll > 6 || machine.memory["count"].Int != roll || machine.memory["copy"].Int != roll {
		t.Fatalf("expected one shared die result: let results %v, memory %v", result.LetResults, machine.memory)
	}
	if result, ok := machine.Execute("bad"); ok || !reflect.DeepEqual(result, ExecutionResult{}) || machine.memory["count"].Int != roll {
		t.Fatal("an invalid random range must not commit the turn")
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
				"status": {Kind: StringKind, String: "idle", Values: []string{"idle", "started"}},
				"mode":   {Kind: StringKind, String: tc.mode, Values: []string{"auto", "Auto", "manual"}},
				"fault":  {Kind: StringKind, String: tc.fault, Values: []string{"", "jammed"}},
			}
			machine, err := NewFSM(Definition{
				Initial: "idle",
				Memory:  memory,
				States: map[string]StateDefinition{
					"idle": {Transitions: map[string]TransitionDefinition{
						"start": {
							Target: "running",
							Guard:  "mode == 'auto' and fault == ''",
							Set:    map[string]string{"status": "'started'"},
						},
					}},
					"running": {Transitions: map[string]TransitionDefinition{}},
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			events, _ := machine.Events()
			if got := slices.Contains(events, "start"); got != tc.enabled {
				t.Errorf("start advertised = %t, want %t", got, tc.enabled)
			}
			if _, got := machine.Execute("start"); got != tc.enabled {
				t.Fatalf("start accepted = %t, want %t", got, tc.enabled)
			}
			if tc.enabled {
				if machine.Current().Name != "running" || !matchesString(machine.memory["status"], "started") {
					t.Fatal("accepted start did not update state and memory")
				}
			} else if machine.Current().Name != "idle" || !reflect.DeepEqual(machine.memory, memory) {
				t.Fatalf("rejected start changed state or memory: %s, %v", machine.Current().Name, machine.memory)
			}
		})
	}
}

func TestFSMIntegerGuards(t *testing.T) {
	machine, err := NewFSM(Definition{
		Initial: "idle",
		Memory: map[string]Value{
			"count":     {Kind: IntKind, Int: 0, Max: 3},
			"threshold": {Kind: IntKind, Int: 1, Max: 3},
		},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]TransitionDefinition{
				"advance":   {Target: "idle", Set: map[string]string{"count": "count + 1"}},
				"below":     {Target: "idle", Guard: "count < threshold"},
				"equal":     {Target: "idle", Guard: "count == threshold"},
				"above":     {Target: "idle", Guard: "count > threshold"},
				"different": {Target: "idle", Guard: "count != threshold"},
				"atMost":    {Target: "idle", Guard: "count <= threshold"},
				"atLeast":   {Target: "idle", Guard: "count >= threshold"},
			}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	for count, want := range [][]string{
		{"advance", "atMost", "below", "different"},
		{"advance", "atLeast", "atMost", "equal"},
		{"above", "advance", "atLeast", "different"},
	} {
		if count > 0 {
			if _, ok := machine.Execute("advance"); !ok {
				t.Fatal("advance was rejected")
			}
		}
		got, _ := machine.Events()
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Fatalf("count %d: events = %v, want %v", count, got, want)
		}
		for _, event := range []string{"below", "equal", "above", "different", "atMost", "atLeast"} {
			if _, ok := machine.Execute(event); ok != slices.Contains(want, event) {
				t.Errorf("count %d: execution of %q disagrees with menu", count, event)
			}
		}
	}
}

func TestNewFSMRejectsInvalidExpressions(t *testing.T) {
	for name, trans := range map[string]TransitionDefinition{
		"undeclared guard key":     {Guard: "fault == ''"},
		"wrong guard operand type": {Guard: "mode == 1"},
		"non-boolean guard":        {Guard: "mode"},
		"malformed guard":          {Guard: "mode =="},
		"random guard":             {Guard: "rand(1, 6) > 1"},
		"dice guard":               {Guard: "d4() > 1"},
		"time-dependent guard":     {Guard: "now() == now()"},
		"let shadows variable":     {Let: map[string]string{"count": "1"}},
		"let shadows function":     {Let: map[string]string{"d6": "1"}},
		"let shadows builtin":      {Let: map[string]string{"max": "1"}},
		"let reads sibling":        {Let: map[string]string{"first": "1", "other": "first + 1"}},
		"environment as output":    {Let: map[string]string{"snapshot": "$env"}},
		"undeclared destination":   {Guard: "mode == 'auto'", Set: map[string]string{"status": "'idle'"}},
		"undeclared source":        {Set: map[string]string{"count": "count + missing"}},
		"string to integer":        {Set: map[string]string{"count": "'0'"}},
		"integer to string":        {Set: map[string]string{"mode": "count"}},
		"malformed assignment":     {Set: map[string]string{"count": "count +"}},
	} {
		t.Run(name, func(t *testing.T) {
			trans.Target = "idle"
			def := Definition{
				Initial: "idle",
				Memory: map[string]Value{
					"mode":  {Kind: StringKind, String: "manual", Values: []string{"manual", "auto"}},
					"count": {Kind: IntKind, Int: 1, Max: 2},
				},
				States: map[string]StateDefinition{
					"idle":    {Transitions: map[string]TransitionDefinition{"start": {Target: "running"}}},
					"running": {Transitions: map[string]TransitionDefinition{"reset": trans}},
				},
			}
			if machine, err := NewFSM(def); err == nil || machine != nil {
				t.Error("expected an invalid event expression to prevent construction")
			}

			delete(def.States["running"].Transitions, "reset")
			def.Automatics = []TransitionDefinition{trans}
			if machine, err := NewFSM(def); err == nil || machine != nil {
				t.Error("expected an invalid automatic expression to prevent construction")
			}
		})
	}
}

func TestFSMIsolatesGuardsAssignmentsAndMemory(t *testing.T) {
	set := map[string]string{"mode": "'auto'"}
	modes := []string{"off", "auto", "manual"}
	count := Value{Kind: IntKind, Int: 0, Min: -1, Max: 2}
	def := Definition{
		Initial: "idle",
		Memory:  map[string]Value{"count": count, "mode": {Kind: StringKind, String: "off", Values: modes}},
		States: map[string]StateDefinition{
			"idle": {Transitions: map[string]TransitionDefinition{
				"configure": {Target: "idle", Set: set},
				"start":     {Target: "running", Guard: "mode != 'off'"},
			}},
			"running": {Transitions: map[string]TransitionDefinition{}},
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

	modes[1] = "changed"
	mode, ok := first.Get("mode")
	if !ok || !slices.Equal(mode.Values, []string{"off", "auto", "manual"}) {
		t.Fatalf("modifying the definition changed the allowed values: %v", mode.Values)
	}
	mode.Values[1] = "changed"
	if got, _ := first.Get("mode"); got.Values[1] != "auto" {
		t.Fatalf("modifying a returned value changed the allowed values: %v", got.Values)
	}

	set["mode"] = "'manual'"
	def.States["idle"].Transitions["start"] = TransitionDefinition{Target: "running", Guard: "mode != 'auto'"}
	delete(def.Memory, "count")
	events, _ := first.Events()
	if slices.Contains(events, "start") {
		t.Fatal("start should not be advertised while the mode is off")
	}
	if _, ok := first.Execute("start"); ok {
		t.Fatal("start should be disabled while the mode is off")
	}
	if _, ok := first.Execute("configure"); !ok || !matchesString(first.memory["mode"], "auto") {
		t.Fatal("mutating the caller's assignments changed the constructed machine")
	}
	events, _ = first.Events()
	if !slices.Contains(events, "start") {
		t.Fatal("start should be advertised after configuration")
	}
	if _, ok := first.Execute("start"); !ok {
		t.Fatal("replacing a guard in the caller's map changed the constructed machine")
	}
	if !reflect.DeepEqual(first.memory["count"], count) || !reflect.DeepEqual(second.memory["count"], count) {
		t.Fatal("changing the definition or assigning a string changed the bounded integer")
	}
	if len(second.memory) != 2 || !matchesString(second.memory["mode"], "off") {
		t.Fatalf("executing the first machine changed the second machine's memory: %v", second.memory)
	}
}

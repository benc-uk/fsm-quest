package adventure

import (
	"slices"
	"testing"
)

func TestBuildViewListsMovesBeforeActions(t *testing.T) {
	def, err := ParseTestYAML(t, `initial: idle
shared:
  status: {text: Status}
  check: {text: Check}
  disabled: {text: Disabled, guard: "false"}
states:
  idle:
    events:
      adjust: {text: Adjust, target: idle}
      start: {text: Start, target: running}
      hidden: {text: Hidden, target: running, guard: "false"}
      wait: {text: Wait, target: idle}
      exit: {text: Exit, target: done}
  running: {events: {}}
  done: {events: {}}
`)
	if err != nil {
		t.Fatal(err)
	}
	machine, store, err := Compile(def)
	if err != nil {
		t.Fatal(err)
	}

	view := BuildView(machine, store, "", "")
	got := view.Choices
	want := []Choice{
		{Number: 1, Text: "Exit", Event: "exit", IsMovement: true},
		{Number: 2, Text: "Start", Event: "start", IsMovement: true},
		{Number: 3, Text: "Adjust", Event: "adjust"},
		{Number: 4, Text: "Wait", Event: "wait"},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("choices = %+v, want %+v", got, want)
	}
	wantShared := []Choice{
		{Number: 5, Text: "Check", Event: "check"},
		{Number: 6, Text: "Status", Event: "status"},
	}
	if !slices.Equal(view.SharedChoices, wantShared) {
		t.Fatalf("shared choices = %+v, want %+v", view.SharedChoices, wantShared)
	}
}

func TestCompileGuardsAndAssignments(t *testing.T) {
	def, err := ParseTestYAML(t, `initial: idle
memory:
  strings:
    mode: {initial: "", values: ["", auto]}
    status: {initial: idle, values: [idle, ready]}
  integers:
    count: {initial: 0, min: 0, max: 1}
states:
  idle:
    events:
      configure:
        text: Configure
        target: idle
        guard: "mode == ''"
        set:
          mode: "'auto'"
          status: "'ready'"
          count: "count + 1"
      finish:
        text: Finish
        result: Completed
        target: done
        guard: "mode == 'auto' and status != 'idle' and count >= 1"
  done:
    events: {}
`)
	if err != nil {
		t.Fatal(err)
	}

	machine, store, err := Compile(def)
	if err != nil {
		t.Fatal(err)
	}

	start := BuildView(machine, store, "", "")
	if _, ok := machine.Execute("finish"); ok || len(start.Choices) != 1 || start.Choices[0].Text != "Configure" {
		t.Fatalf("only configure should be available initially: %+v", start.Choices)
	}
	if _, ok := ExecuteChoice(machine, store, start.Choices[0]); !ok || machine.Current().Name != def.Initial {
		t.Fatal("the self-transition should succeed without changing state")
	}
	updated := BuildView(machine, store, "", "")
	if _, ok := machine.Execute("configure"); ok || len(updated.Choices) != 1 || updated.Choices[0].Event != "finish" {
		t.Fatalf("only finish should be available after the assignments: %+v", updated.Choices)
	}
	result, ok := ExecuteChoice(machine, store, updated.Choices[0])
	if !ok || !machine.Current().IsTerminal() || result != "Completed" {
		t.Fatalf("expected a terminal transition with its source event result, got %q", result)
	}
}

func TestCompileOnceWithGuardExpressions(t *testing.T) {
	def, err := ParseTestYAML(t, `initial: idle
memory:
  integers:
    level: {initial: 0, min: 0, max: 2}
    total: {initial: 0, min: 0, max: 10}
states:
  idle:
    events:
      advance: {target: idle, once: true, set: {level: "level + 1"}}
      acknowledge: {target: idle, once: true}
      wait: {target: idle}
automatic:
  - once: true
    guard: "level == 1 or level == 2"
    set: {total: "total + level"}
  - once: true
    guard: "total > 0"
    set: {total: "total + 2"}
`)
	if err != nil {
		t.Fatal(err)
	}
	machine, _, err := Compile(def)
	if err != nil {
		t.Fatal(err)
	}

	for _, step := range []struct {
		event    string
		accepted bool
		total    int
	}{
		{"acknowledge", true, 0},
		{"acknowledge", false, 0},
		{"advance", true, 3},
		{"advance", false, 3},
		{"wait", true, 3},
	} {
		if _, got := machine.Execute(step.event); got != step.accepted {
			t.Fatalf("Execute(%q) = %t, want %t", step.event, got, step.accepted)
		}
		if got, ok := machine.Get("total"); !ok || got.Int != step.total {
			t.Fatalf("after %q: total = %+v, present = %t, want %d", step.event, got, ok, step.total)
		}
	}
}

func TestCompileRejectsInvalidMemory(t *testing.T) {
	for name, memory := range map[string]string{
		"duplicate name":                "strings: {n: {initial: none, values: [none, ready]}}, integers: {n: {initial: 1, min: 0, max: 2}}",
		"dotted string":                 "strings: {a.b: {initial: idle, values: [idle, ready]}}",
		"dotted integer":                "integers: {a.b: {initial: 1, min: 0, max: 2}}",
		"missing string initial":        "strings: {mode: {values: [idle, ready]}}",
		"null string initial":           "strings: {mode: {initial: null, values: [idle, ready]}}",
		"empty string domain":           "strings: {mode: {initial: idle, values: []}}",
		"initial outside string domain": "strings: {mode: {initial: paused, values: [idle, ready]}}",
		"reversed bounds":               "integers: {n: {initial: 1, min: 2, max: 0}}",
		"below minimum":                 "integers: {n: {initial: -2, min: -1, max: 0}}",
		"above maximum":                 "integers: {n: {initial: 3, min: 0, max: 2}}",
		"empty display name":            `strings: {x: {initial: a, values: [a]}}, labels: {stats: {x: ""}}`,
		"duplicate display name":        `strings: {x: {initial: a, values: [a]}, y: {initial: b, values: [b]}}, labels: {stats: {x: Name, y: Name}}`,
	} {
		t.Run(name, func(t *testing.T) {
			def, err := ParseTestYAML(t, "initial: a\nstates: {a: {events: {}}}\nmemory: {"+memory+"}")
			if err != nil {
				t.Fatal(err)
			}
			if machine, store, err := Compile(def); err == nil || machine != nil || store != nil {
				t.Fatal("expected invalid memory to prevent compilation")
			}
		})
	}
}

func TestCompileExpandsStateDomainWithoutChangingDefinition(t *testing.T) {
	for name, values := range map[string]string{
		"first, all states already listed": `["$states", "", idle, done]`,
		"middle":                           `["", "$states", idle]`,
		"last":                             `["", idle, "$states"]`,
		"repeated":                         `["$states", "", "$states"]`,
	} {
		t.Run(name, func(t *testing.T) {
			def, err := ParseTestYAML(t, `initial: idle
states: {idle: {events: {}}, done: {events: {}}}
memory:
  strings:
    route: {initial: "", values: `+values+`}
`)
			if err != nil {
				t.Fatal(err)
			}
			authored := slices.Clone(def.Memory.Strings["route"].Values)
			for range 2 {
				machine, _, err := Compile(def)
				if err != nil {
					t.Fatal(err)
				}
				if got := def.Memory.Strings["route"].Values; !slices.Equal(got, authored) {
					t.Fatalf("Compile changed the authored domain from %q to %q", authored, got)
				}
				route, _ := machine.Get("route")
				slices.Sort(route.Values)
				if !slices.Equal(route.Values, []string{"", "done", "idle"}) {
					t.Fatalf("expanded domain = %q, want the empty string and both states", route.Values)
				}
			}
		})
	}
}

func TestDynamicTargetsReadBeforeSetAndRollBack(t *testing.T) {
	def, err := ParseTestYAML(t, `initial: idle
memory:
  strings:
    route: {initial: waiting, values: ["", "$states", nowhere]}
states:
  idle:
    events:
      start: {target: $route, set: {route: "''"}}
  waiting:
    events:
      bad: {let: {dest: "'nowhere'"}, set: {route: dest}}
      finish: {set: {route: "'done'"}}
  done: {events: {}}
automatic:
  - {guard: "route != ''", target: idle}
  - {guard: "route != ''", target: $route, set: {route: "''"}}
`)
	if err != nil {
		t.Fatal(err)
	}
	machine, _, err := Compile(def)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := machine.Execute("start"); !ok || machine.Current().Name != "waiting" {
		t.Fatal("event did not follow the saved route before clearing it")
	}
	if result, ok := machine.Execute("bad"); ok || result.LetResults != nil || result.Automatics != nil {
		t.Fatalf("invalid automatic destination returned %+v, success = %t", result, ok)
	}
	if route, _ := machine.Get("route"); route.String != "" || machine.Current().Name != "waiting" {
		t.Fatalf("rejected turn left state %q, route %q", machine.Current().Name, route.String)
	}
	if result, ok := machine.Execute("finish"); !ok || !slices.Equal(result.Automatics, []int{0, 1}) ||
		machine.Current().Name != "done" {
		t.Fatalf("automatic did not follow the saved route: state %q, result %+v", machine.Current().Name, result)
	}
	if route, _ := machine.Get("route"); route.String != "" {
		t.Fatalf("successful return did not clear the saved route: %q", route.String)
	}
}

func TestInterpolateLetResultsWithFinalMemory(t *testing.T) {
	def, err := ParseTestYAML(t, `initial: idle
memory:
  integers:
    count: {initial: 2, min: 0, max: 9}
  labels:
    stats: {count: Count}
    totals: {count: Count}
states:
  idle:
    text: "Count {count}"
    events:
      add:
        text: "Add to {count}"
        description: "Room for {9 - count}."
        target: idle
        let: {amount: "min(count, rand(3, 3))"}
        set: {count: "count + amount"}
        result: "Added {amount}. {count == 5 ? 'Done' : 'Waiting'}."
  done: {events: {}}
automatic:
  - guard: "count == 4"
    set: {count: "count + 1"}
    target: done
`)
	if err != nil {
		t.Fatal(err)
	}
	machine, store, err := Compile(def)
	if err != nil {
		t.Fatal(err)
	}
	view := BuildView(machine, store, "", "")
	if view.Text != "Count 2" || len(view.Choices) != 1 || view.Choices[0].Text != "Add to 2" ||
		!slices.Equal(view.Descriptions, []string{"Room for 7."}) {
		t.Fatalf("unexpected initial view: %+v", view)
	}
	result, ok := ExecuteChoice(machine, store, view.Choices[0])
	if !ok || result != "Added 2. Done." {
		t.Fatalf("result = %q, success = %t", result, ok)
	}
	view = BuildView(machine, store, "", result)
	if !view.Terminal || view.Labels["stats"]["Count"] != "5" || view.Labels["totals"]["Count"] != "5" {
		t.Fatalf("unexpected final view: %+v", view)
	}
}

func TestAutomaticResultsSkipSilentSteps(t *testing.T) {
	def, err := ParseTestYAML(t, `initial: idle
states:
  idle:
    events:
      start: {target: idle}
  done: {events: {}}
automatic:
  - {target: idle, result: Started.}
  - {target: idle}
  - {target: done, result: Finished.}
`)
	if err != nil {
		t.Fatal(err)
	}
	machine, store, err := Compile(def)
	if err != nil {
		t.Fatal(err)
	}
	result, ok := ExecuteChoice(machine, store, Choice{Event: "start"})
	if !ok || result != "Started.\nFinished." {
		t.Fatalf("result = %q, success = %t", result, ok)
	}
}

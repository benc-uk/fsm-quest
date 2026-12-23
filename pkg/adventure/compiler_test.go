package adventure

import "testing"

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
        guard:
          mode: "== ''"
        set:
          mode: "= auto"
          status: "= ready"
          count: "+= 1"
      finish:
        text: Finish
        result: Completed
        target: done
        guard:
          mode: "== auto"
          status: "!= idle"
          count: ">= 1"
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

	start := BuildScreen(machine, store, "", "")
	if len(start.Choices) != 1 || start.Choices[0].Text != "Configure" || machine.Execute("finish") {
		t.Fatalf("only configure should be available initially: %+v", start.Choices)
	}
	if _, ok := ExecuteChoice(machine, store, start.Choices[0]); !ok || machine.Current().Name != def.Initial {
		t.Fatal("the self-transition should succeed without changing state")
	}
	updated := BuildScreen(machine, store, "", "")
	if len(updated.Choices) != 1 || updated.Choices[0].Event != "finish" || machine.Execute("configure") {
		t.Fatalf("only finish should be available after the assignments: %+v", updated.Choices)
	}
	result, ok := ExecuteChoice(machine, store, updated.Choices[0])
	if !ok || !machine.Current().IsTerminal() || result != "Completed" {
		t.Fatalf("expected a terminal transition with its source event result, got %q", result)
	}
}

func TestCompileRejectsInvalidMemory(t *testing.T) {
	for name, memory := range map[string]string{
		"duplicate name":  "strings: {n: {initial: none, values: [none, ready]}}, integers: {n: {initial: 1, min: 0, max: 2}}",
		"reversed bounds": "integers: {n: {initial: 1, min: 2, max: 0}}",
		"below minimum":   "integers: {n: {initial: -2, min: -1, max: 0}}",
		"above maximum":   "integers: {n: {initial: 3, min: 0, max: 2}}",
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

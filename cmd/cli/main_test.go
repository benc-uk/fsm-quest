package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fsm-quest/pkg/adventure"
)

func TestInventoryToggleAndSharedChoices(t *testing.T) {
	path := filepath.Join(t.TempDir(), "story.yaml")
	const story = `initial: idle
memory:
  integers:
    tokens: {initial: 1, min: 0, max: 1}
  labels:
    stats: {tokens: Remaining}
    inventory: {tokens: Tokens}
shared:
  spend:
    text: Spend token
    guard: "tokens > 0"
    set: {tokens: "tokens - 1"}
    result: Token spent.
states:
  idle:
    text: Ready.
    events:
      wait: {text: Wait, target: idle}
      leave: {text: Leave, target: done}
  done: {text: Finished, events: {}}
`
	if err := os.WriteFile(path, []byte(story), 0600); err != nil {
		t.Fatal(err)
	}
	def, err := adventure.ParseYAML(path)
	if err != nil {
		t.Fatal(err)
	}
	machine, store, err := adventure.Compile(def)
	if err != nil {
		t.Fatal(err)
	}

	var out strings.Builder
	if err := play(machine, store, strings.NewReader("i\ni\n3\nI\n3\n1\n"), &out); err != nil {
		t.Fatal(err)
	}
	screens := strings.Split(out.String(), ClearScreen)[1:]
	if len(screens) != 7 {
		t.Fatalf("unexpected playthrough: %s", out.String())
	}
	for i, screen := range screens[:6] {
		if !strings.Contains(screen, "1: 👣 Leave") || !strings.Contains(screen, "2: ✋ Wait") {
			t.Fatalf("local choices changed on screen %d: %s", i, screen)
		}
		wantAction := i == 1 || i == 4
		if strings.Contains(screen, "3: ⭐ Spend token") != wantAction || strings.Contains(screen, "Tokens") != wantAction {
			t.Fatalf("unexpected inventory on screen %d: %s", i, screen)
		}
	}
	remaining := screens[1]
	for _, part := range []string{"Remaining", "Tokens", "Ready.", "1: 👣 Leave", "2: ✋ Wait", "3: ⭐ Spend token"} {
		_, after, found := strings.Cut(remaining, part)
		if !found {
			t.Fatalf("missing or misplaced %q: %s", part, screens[1])
		}
		remaining = after
	}
	if strings.Contains(out.String(), "[I]") ||
		!strings.Contains(screens[3], "Invalid action") ||
		!strings.Contains(screens[5], "Token spent.") || !strings.Contains(screens[5], "Your pack is empty.") ||
		!strings.Contains(screens[6], "Finished") {
		t.Fatalf("unexpected inventory flow: %s", out.String())
	}
}

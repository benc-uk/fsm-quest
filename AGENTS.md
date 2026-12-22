# FSM Quest - agent guide

**The subject of FSM Quest is the FSM and EFSM, not the adventure.** The
stories are experiments in what a domain-independent machine can express.
Lead design discussions, phase reports and release notes with the model,
system changes, evidence and limitations. Use small gameplay examples to
illustrate those findings. Keep balance and walkthroughs secondary.

The machine decides what can happen. The narrative describes it. The CLI
and web client present it. Keep game concepts out of the Go runtime.

[Phase 4](docs/phase-4.md) is complete. Read it for the current model and
verified routes. [Phase 1](docs/phase-1.md), [Phase 2](docs/phase-2.md)
and [Phase 3](docs/phase-3.md) are historical snapshots. The
[original handoff](docs/adventure-fsm-handoff.md) and possible Phase 5
ideas (variable references and random inputs) are discussion, not a backlog.

## Run and verify

Run commands from the repository root using the Go toolchain specified in
[go.mod](go.mod). The CLI takes a filename relative to [data/](data/);
`ADVENTURE` overrides the Makefile's CLI and map defaults, not the web server.

```sh
make help                            # List available targets
make cli                             # go run ./cmd/cli adventure-4.yaml
make cli ADVENTURE=my-adventure.yaml  # Another current-format file in data/
make map                             # Generate map.html from data/$(ADVENTURE)
make web                             # Air on http://localhost:8080
go run ./cmd/web                     # Same web app without Air
make test                            # go test -v ./...
go test ./pkg/fsm                    # Machine behaviour
go test ./pkg/adventure              # Parser, compiler and shared turn logic
go vet ./...                         # Check Go code and tests
```

Format changed Go files with `gofmt`. Test functionality with small, self-contained
definitions. Do not load adventures from `data/` or test their specific routes,
items or prose in automated tests. Check story changes through manual playthroughs.
For changes to compilation, guards, memory, narrative or menus, exercise
the affected routes from fresh starts. Use the [Phase 4 report](docs/phase-4.md)
for complete winning routes, both gem orders and the automatic death ending.
Use the corresponding Git tag for older releases; their formats differ.

```sh
printf '%s\n' 2 2 | make cli                   # No torch: stay outside
printf '%s\n' 1 3 2 2 2 | make cli             # Unlit branch: same outcome
printf '%s\n' 1 3 2 2 1 1 2 2 2 2 | make cli   # Lit torch: enter with 11 health
printf '%s\n' 3 1 1 3 | make cli               # Pickup stays gone on revisit
printf '%s\n' 1 1 2 4 | make cli               # Two failed routes without the map
```

For web changes, check the initial page, a choice, a self-transition,
the ending and **Play again** in a browser. The server loads Phase 4 and
shares one machine across requests. Avoid advancing a user's live game.
Air restarts reset the machine; refresh any stale browser page.

## Where changes belong

- [Runtime](pkg/fsm/fsm.go): Keep the machine independent of YAML, prose
  and input. `Get` returns a value copy and a presence flag, not writable
  access to the machine. Only successful transitions change memory.
- [Construction](pkg/fsm/definition.go): `NewFSM` validates the whole
  definition, including disabled events and automatics. Keep memory private
  and writable, and copy the automatic slice and each guard and assignment
  map. Keep type-specific checks in [value.go](pkg/fsm/value.go),
  [predicate.go](pkg/fsm/predicate.go) and [assignment.go](pkg/fsm/assignment.go).
- [Parser](pkg/adventure/parser.go): Decode one YAML document with strict field checking.
  Keep tagged fields exported so the decoder can populate them. Do not duplicate
  graph validation here.
- [Compiler](pkg/adventure/compiler.go): Combine string and integer declarations
  into one memory namespace. Use `compileTransition` for events and automatics,
  resolve operands using the declared type, and propagate construction errors.
  Keep titles, prose, event text, descriptions, results and display labels in
  the [string store](pkg/adventure/string_store.go), not the FSM.
- [Shared turn logic](pkg/adventure/game.go): `BuildScreen` calls `Events()`
  once, sorts by ID and builds descriptions and choices from that list.
  `ExecuteChoice` executes the event and looks up its result using the
  **source** state and event ID, even on an automatic redirect. Render the
  final state and labelled values. Never infer legal moves from prose or labels.
- [CLI](cmd/cli/main.go): Parse a one-based number against the displayed
  `Screen.Choices`, not a fresh event list. Keep terminal layout in
  [screen.tmpl](cmd/cli/screen.tmpl) and colours in [ansi.go](cmd/cli/ansi.go).
- [Web](cmd/web/main.go): `GET /` renders [index.html](cmd/web/index.html).
  HTMX 4 posts the event ID as `choice` to `/choose`. Both that endpoint and
  `POST /restart` return [screen.html](cmd/web/screen.html) for `#game`.
  Protect shared reads, updates and the resulting screen construction with
  the same mutex. Unlock before rendering. Keep CSS and SVGs in the embedded
  [static directory](cmd/web/static/).
- [Map](cmd/map/graph.go): Validate with `Compile`, then use the authored
  graph rather than the current menu. Self-transitions are local actions.
  The map does not expand memory configurations or draw automatic rules.

## Invariants to preserve

- `Events()` and `Execute()` must use the same guard check. Every advertised
  event must be executable from that configuration (control state and memory).
  A rejected event changes neither. A self-transition can change memory and
  therefore the next menu.
- Declare keys under `memory.strings` or `memory.integers` before use.
  Integers require `min <= initial <= max`. Only `memory.labels` entries
  are displayed; use distinct, non-empty labels for declared keys.
- Each `guard` or `set` entry is an operator and one literal token, not a
  list or script. Both types support `==`, `!=` and assignment `=`. Integers
  also support `<`, `<=`, `>`, `>=`, `+=` and `-=`. Use `"== ''"` for an
  empty string. Guards are ANDed; an omitted or empty guard passes.
  Assignments preserve bounds, clamp integer results and leave other keys alone.
- Ordinary events require a target. An `automatic` rule needs a target or
  assignments. Process all rules once in declaration order after each successful
  event, never on initialisation, rejected input or rendering. Each sees earlier
  writes. A redirect does not stop the pass; the last matching target wins.
- A state with no **defined** transitions is terminal, even at startup. Display
  its narrative, not its ID. The FSM does not distinguish winning from losing.
  A state with transitions but none enabled is a deadlock, not an ending.

## Editing the adventure

- Edit [data/adventure-4.yaml](data/adventure-4.yaml) for the current demo.
  Earlier adventures are historical examples, not copies to keep in sync.
  Give each choice `text` and `target`. Use `events: {}` for endings and
  avoid dots in IDs because narrative keys use dots as separators.
- Keep permanent `text` true on revisits. Use `description` for clues visible
  only while an event is enabled and `result` for the consequence shown once
  after successful execution. Put punctuation in the prose.
- For narrative-only edits, preserve IDs, targets, memory, guards and
  assignments. Changing event IDs can also change menu order. Recheck
  documented routes after intentional changes to choices or rules.

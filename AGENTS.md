# FSM Quest - agent guide

FSM Quest is a Go experiment in running a choose-your-own-adventure game on a
deterministic extended finite state machine (EFSM). **The machine decides what
can happen. The narrative describes it. The CLI and web client present it.**
Preserve that separation.

Read [Phase 3](docs/phase-3.md) for the current model, diagrams, verified
routes and conclusions. [Phase 1](docs/phase-1.md) and [Phase 2](docs/phase-2.md)
are historical snapshots. Phase 3 is complete. The [original handoff](docs/adventure-fsm-handoff.md)
and possible Phase 4 ideas (such as bounded arithmetic) are discussion,
not a backlog of features to implement.

## Run and verify

Run commands from the repository root using the Go toolchain specified in
[go.mod](go.mod). The CLI takes a filename relative to [data/](data/);
`ADVENTURE` overrides the Makefile's CLI and map defaults, not the web server.

```sh
make help                            # List available targets
make cli                             # go run ./cmd/cli adventure-3.yaml
make cli ADVENTURE=adventure-2.yaml   # Earlier adventure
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
For changes to loading, guards, memory, narrative or menus, exercise the
affected routes. Start fresh for each. Check the [Phase 3 playthroughs](docs/phase-3.md#1-run-the-experiment)
when changing the current adventure:

```sh
printf '%s\n' 2 2 2 | make cli           # No torch: stay at the cave entrance
printf '%s\n' 1 3 3 2 2 2 | make cli     # Unlit branch: same outcome
printf '%s\n' 1 3 1 1 2 2 2 1 2 2 2 3 2 2 1 1 1 3 1 2 2 1 1 1 1 | make cli  # Direct win
printf '%s\n' 1 2 1 1 2 1 3 3 1 1 2 2 2 2 2 1 1 1 1 1 1 2 2 2 3 2 1 1 1 1 | make cli  # Stair win
```

Exactly one deeper-cave choice should appear for each torch value. The
branch and gem descriptions disappear with their pickup choices. Crafting
at either site consumes the cord and coins permanently. Hanging the chime
opens the stair in both directions. Either gem can be placed first; both
are needed to reach the spring.

For shared behaviour, also check the Phase 2 locked gate, key revisit and
both endings. The key description and pickup disappear together and stay
gone. Only one gate choice appears, with or without the key.

```sh
printf '%s\n' 1 2 | make cli ADVENTURE=adventure-2.yaml                # Cave death
printf '%s\n' 2 1 2 1 2 1 3 1 1 | make cli ADVENTURE=adventure-2.yaml  # Locked, then tunnel win
printf '%s\n' 1 3 3 1 3 2 1 1 | make cli ADVENTURE=adventure-2.yaml    # Revisit, then village win
```

For web changes, check the initial page, a choice, a self-transition,
the ending and **Play again** in a browser. The server loads Phase 3 and
shares one machine across requests. Avoid advancing a user's live game.
Air restarts reset the machine; refresh any stale browser page.

## Where changes belong

- [pkg/fsm](pkg/fsm/fsm.go): Keep the runtime independent of YAML, narrative,
  input and game concepts. `NewFSM` validates the whole graph, including
  guarded targets, and returns errors for invalid definitions. Copy the
  caller's maps and each guard's value slices. Each machine needs private,
  writable memory even when the definition omits initial values.
- [Parser](pkg/adventure/parser.go): Decode one YAML document with strict field checking.
  Keep tagged fields exported so the decoder can populate them. Do not duplicate
  graph validation here.
- [Loader](pkg/adventure/loader.go): Split the adventure in one pass. Pass `initial`,
  `memory` and each transition's `target`, `guard` and `set` to `fsm.NewFSM`
  via `fsm.Definition`. Propagate errors. Put titles, scene text and each
  event's `description`, `text` and `result` in the [string store](pkg/adventure/string_store.go).
- [Shared turn logic](pkg/adventure/game.go): `BuildScreen` calls `Events()`
  once, sorts by ID and builds descriptions and choices from that list.
  `ExecuteChoice` executes the event and looks up its result using the
  **source** state and event ID, even when the destination is an ending.
  Both clients use these functions. Never infer legal moves from prose.
- [CLI](cmd/cli/main.go): Parse a one-based number against the displayed
  `Screen.Choices`, not a fresh event list. Keep terminal layout in
  [screen.tmpl](cmd/cli/screen.tmpl) and colours in [ansi.go](cmd/cli/ansi.go).
- [Web](cmd/web/main.go): `GET /` renders [index.html](cmd/web/index.html).
  HTMX 4 posts the event ID as `choice` to `/choose`. Both that endpoint and
  `POST /restart` return [screen.html](cmd/web/screen.html) for `#game`.
  Protect shared reads, updates and the resulting screen construction with
  the same mutex. Unlock before rendering. Keep CSS and SVGs in the embedded
  [static directory](cmd/web/static/).

## Invariants to preserve

- `Events()` and `Execute()` must use the same guard check. Every advertised
  event must be executable from that configuration (control state and memory).
  A rejected event changes neither. A self-transition can change memory and
  therefore the next menu.
- Every `guard` key takes a **non-empty list** of strings, even for one
  value: `torch: ["held_lit"]`. Match any listed value per key and all keys
  together. Missing differs from `""`, `"none"` and `"false"`. An omitted
  guard or `{}` always passes. Scalar guards are invalid. `memory` and `set`
  use single strings. Apply `set` only after validation, preserving unmentioned
  values. Values come from the definition, not expressions or player input.
- A state with no **defined** transitions is terminal, even at startup. Display
  its narrative, not its ID. The FSM does not distinguish winning from losing.
  A state with transitions but none enabled is a deadlock, not an ending.

## Editing the adventure

- Edit [data/adventure-3.yaml](data/adventure-3.yaml) for the current demo.
  Earlier adventures are historical examples, not copies to keep in sync.
  Give each choice `text` and `target`. Use `events: {}` for endings and
  avoid dots in IDs because narrative keys use dots as separators.
- Keep permanent `text` true on revisits. Use `description` for clues visible
  only while an event is enabled and `result` for the consequence shown once
  after successful execution. Put punctuation in the prose.
- For narrative-only edits, preserve IDs, targets, memory, guards and
  assignments. Changing event IDs can also change menu order. Recheck
  documented routes after intentional changes to choices or rules.

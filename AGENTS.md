# FSM Quest - agent guide

FSM Quest is a Go experiment in running a choose-your-own-adventure game on a
deterministic extended finite state machine (EFSM). **The machine decides what
can happen. The narrative describes it. The CLI presents it.** Preserve that
separation.

Read [Phase 2](docs/phase-2.md) for the current model, diagrams and playthroughs.
[Phase 1](docs/phase-1.md) describes the original machine without variables.
The [original handoff](docs/adventure-fsm-handoff.md) records design alternatives,
not a backlog of features to implement.

## Run and verify

Run commands from the repository root using the Go toolchain specified in
[go.mod](go.mod). The CLI takes a filename relative to [data/](data/).

```sh
make help          # List available targets
make demo          # Play Phase 2 (go run ./cmd adventure-2.yaml)
make test          # Run all Go tests (go test -v ./...)
go test ./pkg/fsm  # Focus on machine behaviour
go test ./cmd      # Focus on the adventure application
go vet ./...       # Check Go code and tests
```

Format changed Go files with `gofmt`. Add focused tests for changed behaviour.
For changes to loading, guards, memory, narrative or menus, also exercise both
endings and the locked gate:

```sh
printf '1\n2\n' | make demo                       # Cave death
printf '2\n1\n2\n1\n2\n1\n3\n1\n1\n' | make demo  # Locked gate, backtrack, win via tunnel
printf '1\n3\n3\n1\n3\n2\n1\n1\n' | make demo     # Revisit cave, win via village
```

Check that the key description and pickup choice disappear together and stay
gone on a revisit. Exactly one gate choice should appear with or without the
key. Menu numbers start at 1 and depend on the enabled event IDs, so recheck
the routes when changing the adventure.

## Where changes belong

- [pkg/fsm](pkg/fsm/fsm.go): Keep the runtime independent of YAML, narrative,
  input and game concepts. `NewFSM` validates the whole graph, including
  guarded targets, and returns errors for invalid definitions. Copy the
  caller's maps, including guards and assignments. Each machine needs private,
  writable memory even when the definition omits initial values.
- [Parser](cmd/parser.go): Decode one YAML document with strict field checking.
  Keep tagged fields exported so the decoder can populate them. Do not duplicate
  graph validation here.
- [Loader](cmd/loader.go): Split the adventure in one pass. Pass `initial`,
  `memory` and each transition's `target`, `guard` and `set` to `fsm.NewFSM`
  via `fsm.Definition`. Propagate errors. Put titles, scene text and each
  event's `description`, `text` and `result` in the string store.
- [String store](cmd/strings.go): Keep lookup keys consistent with the loader.
  Use the state and event helpers in the CLI. Look up a transition result
  using the **source** state and event ID, even when the destination is an ending.
- [CLI](cmd/main.go): Get `Events()` once per turn, sort by ID and reuse that
  slice for descriptions, menu labels, bounds checking and execution. Go map
  order is unstable. Never infer legal moves from prose, numbers or memory.
  Display a non-empty result once after successful execution.

## Invariants to preserve

- `Events()` and `Execute()` must use the same guard check. Every advertised
  event must be executable from that configuration (control state and memory).
  A rejected event changes neither. A self-transition can change memory and
  therefore the next menu.
- All guard entries must match existing strings exactly. Missing differs from
  `""` and `"false"`. An empty guard always passes. Apply `set` only after
  validation, preserving unmentioned values. Values come from the definition,
  not expressions or player input.
- A state with no **defined** transitions is terminal, even at startup. Display
  its narrative, not its ID. The FSM does not distinguish winning from losing.
  A state with transitions but none enabled is a deadlock, not an ending.
- Edit [data/adventure-2.yaml](data/adventure-2.yaml) for the demo. Give each
  choice `text` and `target`. Use `events: {}` for endings and avoid dots in
  IDs because narrative keys use dots as separators. The [Phase 1 adventure](data/adventure-1.yaml)
  and [machine-only example](data/adventure-0.yaml) are historical, not copies
  to keep in sync.

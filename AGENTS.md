# FSM Quest - agent guide

FSM Quest is a Go experiment in running a choose-your-own-adventure game on a
pure, deterministic finite state machine. **The FSM decides what can happen.
The narrative describes it. The CLI presents it.** Preserve that separation.

Read the [Phase 1 write-up](docs/phase-1.md) for the rationale and diagrams.
The [original handoff](adventure-fsm-handoff.md) records design alternatives,
not a backlog of features to implement.

## Run and verify

Run commands from the repository root. The demo resolves its YAML path relative
to the working directory. Use the Go toolchain specified in [go.mod](go.mod).

```sh
make help          # List available targets
make demo          # Play the adventure (go run ./cmd)
make test          # Run all Go tests (go test -v ./...)
go test ./pkg/fsm  # Focus on machine behaviour
go test ./cmd      # Focus on the adventure application
go vet ./...       # Check Go code and tests
```

Format changed Go files with `gofmt`. Add focused tests for changed behaviour.
For changes to loading, menus or endings, also exercise both demo outcomes:

```sh
printf '0\n1\n' | make demo       # Cave death
printf '1\n0\n0\n' | make demo    # Victory via the village
```

These numbers depend on the current event IDs. Check the displayed choices if
the adventure changes.

## Where changes belong

- [pkg/fsm](pkg/fsm/fsm.go): Keep the runtime independent of YAML, narrative,
  input and game concepts. `NewFSM` owns graph validation and copies the
  caller's maps. Return errors for invalid definitions, not panics.
- [Parser](cmd/parser.go): Decode one YAML document with strict field checking.
  Keep tagged fields exported so the decoder can populate them. Do not duplicate
  graph validation here.
- [Loader](cmd/loader.go): Split the adventure in one pass. An event's `target`
  goes to the transition map; its `text` goes to the string store. Pass the
  complete graph to `fsm.NewFSM` and propagate errors.
- [String store](cmd/strings.go): Keep lookup keys consistent with the loader.
  Use the state and event helpers in the CLI. The same event can have different
  descriptions in different states.
- [CLI](cmd/main.go): Get `Events()` once per turn, sort that slice, and reuse it
  for display, bounds checking and execution. Go map iteration order is not
  stable. Never infer legal moves from narrative text or menu numbers.

## Invariants to preserve

- Every advertised event must lead to a defined state when executed from the
  state that advertised it. A rejected event must leave the machine unchanged.
- A state with no outgoing transitions is terminal, even if it is the initial
  state. Display its narrative, not its internal ID. The FSM does not distinguish
  winning from losing.
- The current adventure is [data/adventure-1.yaml](data/adventure-1.yaml).
  Author each choice once with `text` and `target`. Use `events: {}` for
  endings and avoid dots in IDs because narrative keys use dots as separators.
  [data/adventure-0.yaml](data/adventure-0.yaml) is the earlier machine-only
  example, not a second file to keep in sync.

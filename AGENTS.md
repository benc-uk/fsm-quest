# FSM Quest - agent guide

**The subject of FSM Quest is the FSM and EFSM, not the adventure.** The
stories are experiments in what a domain-independent machine can express.
Lead design discussions, phase reports and release notes with the model,
system changes, evidence and limitations. Use small gameplay examples to
illustrate those findings. Keep balance and walkthroughs secondary.

The machine decides what can happen. The narrative describes it. The CLI
and web client present it. Keep game concepts out of the Go runtime.

[Phase 5](docs/phase-5.md) is complete. Read it for the expression model,
measurements and verified routes. Use the [README](README.md) for current
YAML syntax and the Go API. [Phase 1](docs/phase-1.md),
[Phase 2](docs/phase-2.md), [Phase 3](docs/phase-3.md) and
[Phase 4](docs/phase-4.md) are historical snapshots. The
[original handoff](docs/adventure-fsm-handoff.md) and
[harness proposal](docs/adventure-harness-plan.md) are discussion, not a backlog.

## Run and verify

Run commands from the repository root using the Go toolchain specified in
[go.mod](go.mod). The CLI takes a filename relative to [data/](data/);
`ADVENTURE` selects a file in [data/](data/) for `make cli`, `make map` and `make web`.

```sh
make help                            # List available targets
make cli                             # go run ./cmd/cli adventure-5.yaml
make cli ADVENTURE=my-adventure.yaml  # Another current-format file in data/
make map                             # Generate map.html from data/$(ADVENTURE)
make web                             # Air on http://localhost:8080
go run ./cmd/web data/adventure-5.yaml # Same web app without Air
make test                            # go test -v ./...
go test ./pkg/fsm                    # Machine behaviour
go test ./pkg/adventure              # Parser, compiler and shared turn logic
go test -race ./...                  # Include concurrent browser turns
go vet ./...                         # Check Go code and tests
go build ./...                       # Build all packages
```

Format changed Go files with `gofmt`. Test functionality with small, self-contained
definitions. Do not load adventures from `data/` or test their specific routes,
items or prose in automated tests. Check story changes through manual playthroughs.
For changes to compilation, guards, memory, narrative or menus, exercise
the affected routes from fresh starts. Use the [Phase 5 report](docs/phase-5.md#verified-routes-spoilers)
for complete winning routes, both gem orders and the automatic death ending.
Follow the menu during random actions: an extra strike can change every
subsequent choice. In tests, use fixed bounds such as `rand(2, 2)` or
check ranges and relationships, never a particular random sequence.
Use the corresponding Git tag for older releases; their formats differ.

```sh
printf '%s\n' 2 3 | make cli                   # No torch: stay outside
printf '%s\n' 1 3 2 2 3 | make cli             # Unlit branch: same outcome
printf '%s\n' 1 3 2 2 1 1 3 2 2 2 | make cli   # Lit torch: enter with 11 health
printf '%s\n' 3 3 1 3 | make cli               # Pickup stays gone on revisit
printf '%s\n' 1 1 3 4 | make cli               # Two failed routes without the map
printf '%s\n' 2 4 2 2 4 | make cli             # One purse, 1-3 gold, stale choice rejected
```

For web changes, check the initial page, travel, a self-transition with
Inventory open, the visited map, an ending and **Play again** (cancel and
confirm). Use two separate cookie stores to check isolation. Tabs in one
profile share a game. Avoid advancing a user's live game. Air restarts
clear all sessions; refresh any stale browser page.

## Where changes belong

- [Runtime](pkg/fsm/fsm.go): Keep the machine independent of YAML, prose
  and clients. `Get` returns a value copy and a presence flag. Clone string
  domains on input and readback. Don't expose a bulk memory accessor.
  `Execute` returns `(ExecutionResult, bool)`. On success, `LetResults`
  holds the event's named `let` results and `Automatics` lists the indices
  of fired rules in order. On failure return `ExecutionResult{}, false`.
- [Construction](pkg/fsm/definition.go): `NewFSM` validates the whole
  graph and compiles `TransitionDefinition` source to Expr programs,
  including disabled events and automatics. Keep domain validation in
  [value.go](pkg/fsm/value.go) and the built-in allowlist in `exprOptions`.
  Infer `let` result types without evaluating expressions during compilation.
- [Parser](pkg/adventure/parser.go): Decode one YAML document with strict field checking.
  Keep tagged fields exported so the decoder can populate them. Do not duplicate
  graph validation here. Use `yamlInt` for integer declarations, including
  procedure parameters, so fractional YAML values are rejected, not truncated.
- [Compiler](pkg/adventure/compiler.go): Combine string and integer declarations
  into one namespace. Validate grouped labels and capture authored keys
  before expanding `once` into hidden integer flags. Use `applyOnce`
  for events and automatics; copy `set` before extending it. Propagate
  construction errors. Keep prose, labels and authored key names in the
  [string store](pkg/adventure/string_store.go), not live values.
- [Shared turn logic](pkg/adventure/game.go): `BuildView` calls `Events()`
  once for choices and descriptions. Use `State.Target` for movement versus
  self-transition, not the eventual redirect. Put moves before actions,
  sort by event ID within each group and number afterwards. `ExecuteChoice`
  finds the result using the **source** state and event ID. Append non-empty
  automatic results in firing order. Interpolate the combined text with
  `LetResults` and **final** memory.
- [Interpolation](pkg/adventure/interpolation.go): Read authored keys
  through `Get`. State titles and text, choice text and enabled descriptions
  see only current memory. Never roll or change memory while
  rendering. Never infer legal moves from prose or labels.
- [CLI](cmd/cli/main.go): Parse a one-based number against the displayed
  `View.Choices` followed by `View.SharedChoices` only when the inventory
  is open, not a fresh event list. Keep terminal layout in
  [screen.tmpl](cmd/cli/screen.tmpl) and colours in [ansi.go](cmd/cli/ansi.go).
- [Web](cmd/web/main.go): `GET /` renders [index.html](cmd/web/index.html).
  HTMX 4 posts the event ID as `choice` to `/choose`. Both that endpoint and
  `POST /restart` return [screen.html](cmd/web/screen.html) for `#game`.
  The [session registry](cmd/web/session.go) lock protects lookups and
  expiry (two hours idle). Use the player's mutex for the machine, journey
  and resulting view or map snapshot, then unlock before rendering. Never
  log cookies. Never replay an expired choice on a new machine.
  [GET /map](cmd/web/map.go) returns only visited titles, actually travelled
  directed paths and the current index. Record the final state on success
  and reset the journey with the machine. Keep CSS and SVGs in the embedded
  [static directory](cmd/web/static/).
- [Map](cmd/map/graph.go): Validate with `Compile`, then use the authored
  graph rather than the current menu. Preserve `guard`, `once`, `let`
  and `set` in the details. Self-transitions are local actions. This author
  map does not expand memory configurations or draw automatic rules.

## Invariants to preserve

- `Events()` and `Execute()` share a boolean `guard` check against
  current memory. An omitted guard passes. Don't evaluate `let` or
  assignments to build a menu. Enabled doesn't guarantee a valid result.
- Call the temporary values **`let` results**. A `let` result lasts one
  turn and isn't a memory key. Local events belong to a state, in contrast
  to shared events.
- Event `let` expressions read pre-turn memory, not one another's results.
  Their names cannot shadow memory or functions. Only `let` and `set` can
  draw random values. Capture a draw in `let` to reuse it; don't depend on
  map order.
- Each `set` reads a single snapshot and writes to a fresh map. Only the
  event's own assignments can read its `let` results. Work on a private copy
  through the automatic pass. An evaluation error or invalid string discards **all**
  writes, redirects and execution results. Draws are not rewound.
- Declare keys under `memory.strings` or `memory.integers` before use.
  Strings require `initial` in `values`. Integers require integral
  `min <= initial <= max`. Expr truncates fractional integer assignments
  toward zero before clamping. Quote string literals, e.g. `torch: "'lit'"`.
- `memory.labels` groups must be non-empty with distinct, non-blank labels
  per group. Only clients treat `inventory` specially: hide `none` and `0`
  there, not in stats. Keep CLI inventory on one line with a blank line
  after it. Preserve the web inventory's open state across turns.
- Omitting an event's target keeps the current state. Resolve a `$key`
  target before that rule's assignments. An `automatic` rule needs a target or
  assignments. Process all rules once in declaration order after each successful
  event, never on initialisation, rejected input or rendering. Each sees earlier
  writes, not the event's `let` results. A redirect does not stop the pass; the last
  matching target wins. Automatic rules cannot declare `let`.
- A state with no **defined** transitions is terminal, even at startup. Display
  its narrative, not its ID. The FSM does not distinguish winning from losing.
  A state with transitions but none enabled is a deadlock, not an ending.

## Editing the adventure

- Edit [data/adventure-5.yaml](data/adventure-5.yaml) for the current demo.
  Earlier adventures are historical examples, not copies to keep in sync.
  Give each choice `text` and specify `target` for moves. Use `events: {}`
  for endings and avoid dots in IDs because narrative keys use dots as separators.
- Keep permanent `text` true on revisits. Use `description` for clues visible
  only while an event is enabled and `result` for the consequence shown once
  after successful execution. Put punctuation in the prose.
- For narrative-only edits, preserve IDs, targets, memory, guards, `once`,
  `let` expressions and assignments. Changing event IDs can also change menu
  order. Recheck documented routes after intentional changes to choices or rules.

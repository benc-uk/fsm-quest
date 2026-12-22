# FSM Quest

**How much of a game system can a state machine express without knowing
anything about games?**

FSM Quest explores two ways to model game rules in Go: a plain finite
state machine (FSM) and an extended finite state machine (EFSM) with
variables, guards and assignments. The choose-your-own-adventure stories
let us compare what each model can express, how much the author has to
write and what decisions the player actually gets to make.

The constraint throughout is that **the machine decides what can happen,
the narrative describes it, and the interface presents it**. If the
terminal or browser needs to check whether the player has a key, the
experiment has failed.

## The experiments

The [original design discussion](docs/adventure-fsm-handoff.md) drew a
distinction that shaped the project: a machine can know how to test and
change a variable without knowing what that variable means. The phase
reports trace that idea through working examples, diagrams and measurements.

| Experiment | Question | Authored states | Reachable configurations |
|---|---|---:|---:|
| [Phase 1: A pure FSM](docs/phase-1.md) | Can a graph alone handle branching, convergence, revisits and endings? | 6 | 6 |
| [Phase 2: Memory, guards and assignments](docs/phase-2.md) | Can a decision in one place change what happens elsewhere without duplicating locations? | 6 | 11 |
| [Phase 3: Interacting puzzles and two interfaces](docs/phase-3.md) | Can the same model support crafting, persistent changes and two clients? Does that make for interesting decisions? | 14 | 1,260 |
| [Phase 4: A typed EFSM and a compiler](docs/phase-4.md) | Can the machine handle quantities and automatic consequences while staying finite, deterministic and independent of the game? | 25 | 4,406,656 |

**Phase 4 is complete.** The [report](docs/phase-4.md) explains how
expressions become typed operations, what happens between a choice and
the next screen, and where the literal-only model starts to cost us.

## From FSM to EFSM

Imagine two players returning to the same forest. One picked up a key in
the cave. The other left it behind. They see the same forest and the same
choices. Both take the road to the castle. Only one can open the gate.

In a plain FSM, the current state is the entire memory of the past. If both
players return to exactly the same state, the machine can no longer tell
them apart. The same sequence of events must produce the same outcome.

We could split `forest` into `forest` and `forest_with_key`, then do the
same for the village, the castle and every other place where that distinction
must survive. With ten independent items, a single location could need up
to 1,024 variants.

An EFSM lets us write the location once. It separates the **control state**
from **memory**. Together they form a **configuration**.

```text
 FSM: (state, event)                 -> state
EFSM: (control state, memory, event) -> (control state, memory)
```

Both models are deterministic and partial: for a given configuration and
event there is at most one outcome, and the event may be unavailable.

### A transition that changes the future without changing location

Here's the key pickup from the [Phase 2 experiment](docs/phase-2.md),
expressed in today's syntax. The source state is `cave` and so is the
target. The author declares `has_key: "false"` under `memory.strings`.

```yaml
pick_up_key:
  description: A rusty key lies on the ground in the darkness.
  text: Pick up the mysterious key
  result: You pick up the rusty key.
  target: cave
  guard:
    has_key: "== false"
  set:
    has_key: "= true"
```

The **guard** determines when the event is enabled. The **assignment**
changes memory on execution. This self-transition makes its own guard
fail, so both the pickup and its description disappear on the next turn.
The change persists even after leaving the cave.

At the castle, two events share the label **Open the castle gate**. Their
guards make exactly one available:

| Memory | Enabled event | Next state |
|---|---|---|
| `has_key = "false"` | `try_gate` | `castle` |
| `has_key = "true"` | `open_gate` | `victory` |

Trying the locked gate is a **successful transition**. The story describes
a failed attempt. Asking the machine to execute `open_gate` without the
key is a **rejected event** and changes nothing. That distinction keeps
the rules out of the interface.

### Is it still finite?

Yes. A string can only take its initial value or a value assigned by a
transition in the definition. Transitions cannot create new keys. Each
integer has a finite domain between its declared minimum and maximum.
The machine can't store arbitrary player input.

We could therefore expand each reachable configuration into a state of a
plain FSM. In Phase 2, five locations or endings are reachable both with
and without the key. Victory requires it. That's `5 × 2 + 1 = 11` states
in the expanded machine, described by just six control states in the EFSM.

**The EFSM saves the author from writing out the combinations. It doesn't
remove them from the analysis.**

## Where the rules live

The author writes **one YAML file**. The [parser](pkg/adventure/parser.go)
reads it and the [compiler](pkg/adventure/compiler.go) translates the rules
into a typed [machine definition](pkg/fsm/definition.go). The words the
player sees go into a separate catalogue.

```mermaid
flowchart TD
    YAML["Adventure YAML"] --> Parser["Parser"]
    Parser --> Compiler["Adventure compiler"]
    Compiler -->|"Typed memory, events and automatic rules"| FSM["Extended finite state machine"]
    Compiler -->|"Scene text, descriptions, labels and results"| Store["String store"]
    FSM -->|"State, enabled event IDs and selected values"| Game["Shared turn logic"]
    Store -->|"Story text and display labels"| Game
    Game -->|"Screen"| CLI["Terminal UI"]
    Game -->|"Screen"| Web["Go templates + HTMX"]
    CLI -->|"Choice selected by number"| Game
    Web -->|"Choice submitted by event ID"| Game
    Game -->|"Event ID"| FSM
```

- **[pkg/fsm](pkg/fsm/fsm.go) owns the graph and memory.** It validates
  every target at construction. `Events()` and `Execute()` use the same
  guard check, so every advertised event is executable from the configuration
  that advertised it. The package knows nothing about YAML, prose or games.
- **[pkg/adventure](pkg/adventure/game.go) connects rules to narrative.**
  `BuildScreen` sorts the enabled event IDs once per turn and pairs them
  with descriptions and labels from the [string store](pkg/adventure/string_store.go).
  `ExecuteChoice` sends the selected event to the machine. On success it
  looks up the result using the **source** state, even if the player moved.
- **[cmd/cli](cmd/cli/main.go) and [cmd/web](cmd/web/main.go) present the
  same turn.** One maps a menu number to an event ID. The other submits
  the ID from a button. Neither decides whether the event is legal.

The [machine tests](pkg/fsm/fsm_test.go) exercise an unrelated workflow
with states such as `idle`, `running` and `paused`. They don't need an
adventure definition, a parser or a client.

## Phase 4: What happens in one step?

In [Phase 3](docs/phase-3.md), a string could describe an injury, but
assigning `injured` to someone already `critical` could heal them. A
bounded integer lets the author express a relative change once.

Here are two excerpts from the [Phase 4 definition](data/adventure-4.yaml):

```yaml
memory:
  strings:
    pickaxe: ""
  integers:
    health: {initial: 12, min: 0, max: 12}
    rations: {initial: 0, min: 0, max: 100}
  labels:
    health: Health
    rations: Rations
```

```yaml
eat_rations:
  text: Eat a day's rations by the campfire (restore up to 2 health)
  target: campsite
  guard:
    rations: ">= 1"
    health: "< 12"
  set:
    rations: "-= 1"
    health: "+= 2"
```

The compiler resolves the keys and converts each expression into a
[predicate](pkg/fsm/predicate.go) or [assignment](pkg/fsm/assignment.go).
The machine evaluates the guards against current memory. At 11 health,
eating consumes one ration and restores one point. At 12 the event isn't
available. Bounds constrain the result; guards determine eligibility.

After a successful event the machine makes one ordered pass over global
`automatic` rules. This lets a single rule handle zero health regardless
of which action caused it. The clients see the final configuration, with
`memory.labels` deciding which values to show. The machine knows neither
what health means nor that anyone is looking at it.

The experiment also exposed two limits. Each weapon and opponent needs
its own fixed-damage case, and the outcome of each exchange is predictable.
Variable references and bounded random inputs are [open design questions](docs/phase-4.md#9-the-next-limit-is-the-operand),
not features of this release.

## Run the experiments

From the repository root, use the [Go](https://go.dev/) toolchain specified
in [go.mod](go.mod). Run `make cli` or `go run ./cmd/cli adventure-4.yaml`.
Try `3 1 1 3` to see a self-transition change the menu and persist across
a revisit. The [Phase 4 report](docs/phase-4.md#8-reproduce-the-findings-spoilers)
includes verified routes to both endings.

For historical experiments, use the corresponding source snapshot:
[v0.1.0](https://github.com/benc-uk/fsm-quest/tree/v0.1.0),
[v0.2.0](https://github.com/benc-uk/fsm-quest/tree/v0.2.0) or
[v0.3.0](https://github.com/benc-uk/fsm-quest/tree/v0.3.0). The earlier
flat memory and list guards are not the Phase 4 format.

The CLI takes a filename relative to [data/](data/) and numbers choices
from 1. To experiment with your own definition, copy an example there and
run `go run ./cmd/cli my-adventure.yaml`.

<details>
<summary>Definition rules</summary>

- `initial` and every event's `target` must name a defined state.
  A state with `events: {}` is terminal. A state with transitions but
  none enabled is a deadlock, not an ending.
- Declare each key once under `memory.strings` or `memory.integers`.
  Integers require `min <= initial <= max`. Label only the values you
  want players to see, using distinct, non-empty names.
- Each expression has an operator and one literal token separated by
  whitespace. Both types support `==`, `!=` and assignment `=`. Integers
  also support `<`, `<=`, `>`, `>=`, `+=` and `-=`. Use `"== ''"` for an
  empty string. All guard keys must match. An omitted guard always passes.
- `automatic` is an ordered list of rules with a target, assignments or
  both. Each sees changes from earlier rules. They never appear as choices.
- State `text` appears on every visit. Event `text` labels a choice,
  `description` appears while it is enabled and `result` appears once
  after it executes.

</details>

### Explore the world map

```sh
make map                                    # Phase 4 -> map.html
make map ADVENTURE=my-adventure.yaml
go run ./cmd/map -o my-map.html data/adventure-4.yaml
```

Open the generated HTML file directly in a browser. No server is needed,
but the browser loads [G6](https://g6.antv.antgroup.com/en/) from jsDelivr
over the internet. The [map command](cmd/map/) accepts a path to any
current-format adventure, with `-o` defaulting to `map.html`.

**Spoilers:** the map shows every authored scene and player choice, not
just what a player can currently reach. It doesn't draw automatic rules
or expand memory configurations. Drag a scene to reposition it or drag
the background to pan. Scroll to zoom and use **Fit** to see the whole
world. Reload the page to restore the original layout. Select a scene to
highlight its connections or an arrow to inspect its choices, conditions
and effects.

- Green marks the start and gold marks endings. A numbered badge counts
  actions that stay in the same scene.
- Each arrow groups choices from one scene to another in that direction.
  A number on the arrow means multiple choices share the route. A dashed
  arrow means every choice along it has a guard.

### Compare the clients

Run `make web` for development with Air, or `go run ./cmd/web` without
live reload. Open [localhost:8080](http://localhost:8080). The web server
always loads Phase 4 and uses HTMX 4 from a CDN. All tabs share one
machine. **Play again** or a server restart resets it for everyone.

### Verify the implementation

Automated tests use self-contained definitions so changing a story doesn't
break the suite. Check story changes through manual playthroughs.

```sh
go test ./pkg/fsm        # Graph validation, transitions, guards and memory
go test ./pkg/adventure  # Parsing, compilation and shared turn logic
go test -v ./...         # All tests (also: make test)
go vet ./...
```

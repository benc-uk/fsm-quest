# FSM Quest

**How much of a game system can a state machine express without knowing
anything about games?**

FSM Quest explores two ways to model game rules in Go: a plain finite
state machine (FSM) and an extended finite state machine (EFSM) with
variables, guards and assignments. The choose-your-own-adventure stories
are test cases. They let us compare what each model can express, how much
the author has to write and what decisions the player actually gets to make.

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

Here's the key pickup from the [Phase 2 definition](data/adventure-2.yaml).
The source state is `cave` and so is the target:

```yaml
pick_up_key:
  description: A rusty key lies on the ground in the darkness
  text: Pick up the mysterious key
  result: You pick up the rusty key
  target: cave
  guard:
    has_key: ["false"]
  set:
    has_key: true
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

Yes. In the current implementation, each memory key can only hold its
initial value or a string assigned by a transition in the definition.
A key may also start absent. The machine can't invent new values or store
arbitrary player input.

We could therefore expand each reachable configuration into a state of a
plain FSM. In Phase 2, five locations or endings are reachable both with
and without the key. Victory requires it. That's `5 × 2 + 1 = 11` states
in the expanded machine, described by just six control states in the EFSM.

**The EFSM saves the author from writing out the combinations. It doesn't
remove them from the analysis.**

## Where the rules live

The author writes **one YAML file**. The [parser](pkg/adventure/parser.go)
reads it and the [loader](pkg/adventure/loader.go) separates the rules from
the words the player sees.

```mermaid
flowchart TD
    YAML["Adventure YAML"] --> Parser["Parser"]
    Parser --> Loader["Adventure loader"]
    Loader -->|"Initial state, memory and transitions"| FSM["Extended finite state machine"]
    Loader -->|"Scene text, descriptions, labels and results"| Store["String store"]
    FSM -->|"Current state and enabled event IDs"| Game["Adventure"]
    Store -->|"Story text"| Game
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

## What 1,260 configurations taught us

In [Phase 3](docs/phase-3.md#7-how-much-behaviour-is-in-the-file), we
explored the reachable configurations of a larger definition. Every
authored transition was reachable. There were no deadlocks. From every
configuration there was a path to the ending.

There was also **only one ending**, and 18 of the 25 choices on the
shortest route were travel. Making a silver chime consumed two items and
opened a shortcut. Neither item had a competing use, and the shortest
route that used the shortcut took five more turns than ignoring it.

The machine captured all of those interactions. Counting configurations
told us very little about how often the player faced a meaningful trade-off.

### Open questions for Phase 4

- Could bounded integers, comparisons and relative updates express scarce
  resources without giving up a finite configuration space?
- Could a random outcome be supplied as an explicit input, keeping the
  machine deterministic for a given configuration and complete input?

These are design questions. The current runtime uses string memory,
membership guards and literal assignments.

## Run the experiments

From the repository root, use the [Go](https://go.dev/) toolchain specified
in [go.mod](go.mod). The current runtime can load all three definitions:

| Definition | Command |
|---|---|
| [Phase 1: Transitions only](data/adventure-1.yaml) | `make cli ADVENTURE=adventure-1.yaml` |
| [Phase 2: Persistent memory](data/adventure-2.yaml) | `make cli ADVENTURE=adventure-2.yaml` |
| [Phase 3: Interacting guards and assignments](data/adventure-3.yaml) | `make cli` |

To reproduce the gate example, try it without the key, backtrack, pick up
the key and try again in the same run:

```sh
printf '%s\n' 2 1 2 1 2 1 3 1 1 | make cli ADVENTURE=adventure-2.yaml
```

The CLI takes a filename relative to [data/](data/) and numbers choices
from 1. To experiment with your own definition, copy an example there and
run `go run ./cmd/cli my-adventure.yaml`.

<details>
<summary>Definition rules</summary>

- `initial` and every event's `target` must name a defined state.
  A state with `events: {}` is terminal. A state with transitions but
  none enabled is a deadlock, not an ending.
- `memory` supplies initial strings. `set` replaces only the listed keys.
  A missing key differs from `""`, `"false"` and `"none"`.
- Each `guard` key takes a non-empty list of allowed strings, even for
  one value. Match any value within a list and all keys together.
  For example, `torch: ["none", "held_unlit"]` covers both ways to
  arrive at the cave without light. An omitted guard always passes.
- State `text` appears on every visit. Event `text` labels a choice,
  `description` appears while it is enabled and `result` appears once
  after it executes.

</details>

### Compare the clients

Run `make web` for development with Air, or `go run ./cmd/web` without
live reload. Open [localhost:8080](http://localhost:8080). The web server
always loads Phase 3 and uses HTMX 4 from a CDN. All tabs share one
machine. **Play again** or a server restart resets it for everyone.

### Verify the implementation

```sh
go test ./pkg/fsm        # Graph validation, transitions, guards and memory
go test ./pkg/adventure  # Parsing, loading and interactions in the demo
go test -v ./...         # All tests (also: make test)
go vet ./...
```

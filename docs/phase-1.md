# FSM Quest - Phase 1: A pure state machine and a playable adventure

**18 December 2026 | Working Go prototype | Demo: The Forgotten Kingdom**

Can a choose-your-own-adventure game run on a finite state machine that has no
concept of a player, a location, a story or even winning and losing?

**Yes, for the branching adventure built in Phase 1.** The machine decides which
events are available and where each one leads. The narrative gives those events
meaning. The command-line interface (CLI) brings the two together.

The clearest example is the choice to return to the forest. In the cave, the
player sees **Retreat to daylight**. In the village, they see **Return to the
forest**. Both choices send the same event, `return_to_forest`, to the same
machine. The machine never sees either sentence.

This report describes the implementation at the end of Phase 1. The
[original design discussion](../adventure-fsm-handoff.md) records the ideas
that preceded it, including alternatives that were not implemented.

## 1. Run the experiment

From the project root, use the Go toolchain specified in [go.mod](../go.mod).
The [Makefile](../Makefile) provides these entry points:

```sh
make help    # List the available commands
make test    # Run the Go tests
make demo    # Play The Forgotten Kingdom
```

Without Make, use `go test -v ./...` and `go run ./cmd`. The CLI reads
[data/adventure-1.yaml](../data/adventure-1.yaml) relative to the working
directory. There is no adventure filename argument in this version.

The first screen is:

```text
Welcome to 'The Forgotten Kingdom'

The Dark Forest
You stand beneath the twisted branches of an ancient forest. A winding path stretches out before you, and to the west a cave opens.
 0: Enter the mysterious cave
 1: Follow the winding road
What will you do?
```

Enter one number at each prompt. Choices are numbered from zero. These routes
work with the Phase 1 file and its sorted event identifiers:

| Inputs | Route | Outcome |
|---|---|---|
| `0 0 0` | Forest, cave, tunnel to the castle, open the gate | Victory |
| `1 0 0` | Forest, village, approach the castle, open the gate | Victory |
| `0 1` | Forest, cave, peer into the hole | Cave death |
| `0 2 1 0 1 1 0 0 0` | Return from the cave, visit the castle and backtrack through the village, then take the tunnel | Victory |

## 2. The adventure as a graph

The diagram uses the **actual identifiers** in the adventure file. A node is a
state. A labelled arrow is a transition triggered by an event. The unlabelled
start and end arrows are diagram notation, not extra events.

```mermaid
stateDiagram-v2
    [*] --> forest
    forest --> cave : enter_cave
    forest --> village : follow_road
    cave --> castle : follow_tunnel
    cave --> cave_death : investigate_hole
    cave --> forest : return_to_forest
    village --> castle : approach_castle
    village --> forest : return_to_forest
    castle --> victory : open_gate
    castle --> village : return_to_village
    cave_death --> [*]
    victory --> [*]
```

The demo has **6 reachable states, 9 transitions, 8 distinct event identifiers
and 2 terminal states**. `return_to_forest` accounts for the difference between
the transition and event counts: it occurs in two source states.

Three properties explain why a graph works well here:

- **Branching:** the first choice leads to the cave or the village.
- **Convergence:** both routes reach the same castle. The player gets the same
  choices there regardless of how they arrived.
- **Cycles:** the player can revisit the forest or go back and forth between
  the village and castle. No passages need to be copied to support revisits.

Every state in this particular adventure is reachable, and an ending is
reachable from every non-terminal state. The player can nevertheless choose
to loop forever. A reachable ending is not a guarantee of termination.

## 3. What "pure FSM" means here

Phase 1 deliberately separates two questions from the original discussion:

1. Can the runtime be independent of the game domain?
2. Can it also work without variables, guards, assignments or callbacks?

The implementation answers both with a **deterministic finite state machine
with a partial transition function**. Its only memory of a playthrough is the
current state. "Pure" describes the machine model, not functional purity:
executing an event changes the current state of the Go object.

| Element | Meaning | Phase 1 example |
|---|---|---|
| `Q` | Finite set of states | `forest`, `cave`, `village`, `castle`, `cave_death`, `victory` |
| `E` | Finite set of event identifiers | `enter_cave`, `open_gate`, ... |
| `q0` | Initial state | `forest` |
| `delta(q, e)` | Destination for state `q` and event `e`, if defined | `delta(cave, follow_tunnel) = castle` |

For a given state and event there is at most one destination. The transition
function is *partial* because an event need not be available in every state.
For example, `open_gate` is defined at the castle and undefined in the forest.
An unavailable event is rejected without moving the machine.

The corresponding Go representation is a nested map:

```go
states["cave"]["follow_tunnel"] = "castle"
```

The outer key supplies the source state, the inner key supplies the event, and
the value supplies the destination. The entire entry is the transition.

### Endings are not acceptance states

A state is terminal precisely when it has no outgoing transitions. The machine
has no separate set of accepting states, no `win` flag and no special handling
of `victory` or `cave_death`. Both endings have `events: {}`. The distinction
between them exists in the story.

Even a one-state adventure that starts and ends in the same terminal state is
valid. It can present an ending without ever asking for input.

## 4. One source for the author, two representations at runtime

The [early machine-only example](../data/test-1.yaml) made the transition
table easy to see, but players saw identifiers rather than prose. It is a
historical example, not an input to the current adventure parser. Its graph
also differs from the final demo.

Separate machine and narrative files would have required an author to keep
state and event identifiers synchronised across both. Instead, the author
declares each choice once, next to its label and destination. The loader
separates them **after parsing**.

```mermaid
flowchart TB
    File["Adventure YAML"] --> Parser["parseYAML"]
    Parser --> Definition["Adventure definition"]
    Definition --> Loader["loadAdventure"]
    Loader -->|"Initial state and transition maps"| Constructor["NewFSM"]
    Constructor --> Machine["Finite state machine"]
    Loader -->|"Titles, descriptions and choice labels"| Store["String store"]
    Definition -->|"Welcome title"| CLI["Command-line interface"]
    Machine -->|"Current state and available event IDs"| CLI
    CLI -->|"Selected event ID"| Machine
    Store -->|"Text by key"| CLI
    CLI -->|"Story and numbered choices"| Player["Player"]
    Player -->|"Menu number"| CLI
```

The arrows show data flow. The only separately packaged runtime is the FSM.
The parser, loader, string store and CLI are distinct responsibilities within
Go's `main` package.

| Component | Responsibility | Deliberately outside its scope |
|---|---|---|
| [Parser](../cmd/parser.go) | Decode one YAML document into typed adventure data | Deciding whether a destination exists |
| [Loader](../cmd/loader.go) | Construct the transition maps and populate the string store | Executing turns or interpreting prose |
| [FSM](../pkg/fsm/fsm.go) | Validate the graph, own the current state and execute events | YAML, narrative, menus and game-specific rules |
| [String store](../cmd/strings.go) | Associate string keys with string values | Tracking the current scene or deciding which events are legal |
| [CLI](../cmd/main.go) | Read input, display text and send selected events to the machine | Choosing a transition destination |

### A choice from source to runtime

This is an excerpt from the cave's `events` mapping:

```yaml
return_to_forest:
  text: Retreat to daylight
  target: forest
```

The two important lines in [the loader](../cmd/loader.go) are:

```go
store.Set(name+".events."+input, eventDef.Text)
fsmTransitions[input] = eventDef.Target
```

For this choice, `name` is `cave` and `input` is `return_to_forest`.
The loader produces two independent facts:

| Consumer | Lookup | Result |
|---|---|---|
| FSM | `states["cave"]["return_to_forest"]` | `forest` |
| String store | `cave.events.return_to_forest` | `Retreat to daylight` |

There is no need for a builder or a second copy of the adventure on disk.
The entire definition is available when loading starts. The loader builds
the maps in one traversal and passes the completed graph to the existing
constructor. A destination can be declared later in the file.

### The narrative key convention

| Key | Example value |
|---|---|
| `title` | The Forgotten Kingdom |
| `forest.title` | The Dark Forest |
| `village.text` | You arrive at a small village, its streets empty and silent. |
| `cave.events.return_to_forest` | Retreat to daylight |
| `village.events.return_to_forest` | Return to the forest |
| `victory.text` | You have successfully entered the castle and claimed your reward. |

The state prefix lets the same event have different wording in different
places. The store itself has no knowledge of the key format. The loader writes
the keys with `Set`; the CLI reads them with `Get`. `GetOk` is available to
distinguish a missing entry from an empty string. The store is used as a
read-only catalogue during play, although its API allows writes.

As an author, keep identifiers stable and use simple names such as
`follow_tunnel`. Change `text` to reword a choice and `target` to change its
effect. Avoid dots in identifiers because the key format uses dots as
separators without escaping them.

## 5. The runtime contract

The public operations in [pkg/fsm](../pkg/fsm/fsm.go) are small enough to
describe completely:

| Operation | Contract |
|---|---|
| `NewFSM(initial, states)` | Return a validated `*FSM` or a nil machine and an error. |
| `machine.Current()` | Return the current `State` by value. Its name is public; its transitions are private. |
| `machine.Events()` | Return a fresh slice of available event IDs. No order is promised. |
| `machine.Execute(event)` | Move to the defined destination and return `true`, or return `false` without changing state. |
| `state.IsTerminal()` | Report whether there are zero outgoing transitions. |

### The central invariant

> For a successfully constructed machine, every event advertised in the
> current state is executable from that state and leads to a defined state.

The qualification **from that state** matters. Once the player moves, an old
menu is no longer authoritative.

The constructor establishes this guarantee by rejecting empty state names,
nil transition maps, an undefined initial state and any undefined destination.
It checks the whole graph, including states that are not initial. It returns
errors rather than panicking on invalid definitions.

The runtime preserves the guarantee by constructing its own state map,
cloning each transition map and keeping both the graph and current state
private. Mutating the caller's original map cannot rewrite a running machine.
Only the current state changes during normal play.

An empty transition map is valid; a nil map passed directly to `NewFSM` is
not. The adventure loader allocates a map for every state, so omitting
`events` in YAML also results in an empty map. Writing `events: {}` makes
an intended ending explicit.

### What is validated, and where

- **YAML boundary:** [parseYAML](../cmd/parser.go) uses
  `go.yaml.in/yaml/v3` with known-field checking. It rejects malformed YAML,
  unknown fields, a null document and multiple documents. Go requires the
  decoded fields to be exported even though the definition types are private.
- **Machine boundary:** [NewFSM](../pkg/fsm/fsm.go) validates state references
  independently of how the definition was authored. The loader propagates
  construction errors to the CLI.
- **Presentation boundary:** the loader generates a text entry for each
  declared choice. Non-empty prose and unique generated string keys are not
  currently enforced. A mechanically valid adventure can still have a blank
  label. The UI must not use missing text as a rule for hiding a legal choice.

## 6. One turn, from a number to a new scene

The following turn starts in the cave. The player chooses `2`, which the
CLI has displayed as *Retreat to daylight*.

```mermaid
sequenceDiagram
    actor Player
    participant CLI
    participant FSM as State machine
    participant Store as String store
    CLI->>FSM: Current(), Events()
    FSM-->>CLI: cave and its three event IDs
    CLI->>CLI: Sort the IDs once and keep this slice
    CLI->>Store: Look up cave title, prose and event labels
    Store-->>CLI: Scene and choice text
    CLI-->>Player: 0 Follow the tunnel, 1 Peer into the hole, 2 Retreat to daylight
    Player->>CLI: 2
    CLI->>FSM: Execute("return_to_forest")
    FSM-->>CLI: true
    CLI->>FSM: Current()
    FSM-->>CLI: forest
    CLI->>Store: Look up forest title and text
    Store-->>CLI: The Dark Forest and its description
    CLI-->>Player: Display the forest and its choices
```

The number `2` has no meaning to the FSM. It belongs to one rendering of one
menu. The player-facing text is never parsed to infer an action.

### Two different ordering problems

An early CLI called `Events()` separately when displaying the menu and when
executing the selection. Go does not guarantee map iteration order. The two
calls could therefore put different events at index zero, sending the player
to the village after they selected the cave.

Two changes solved different problems:

1. **Correctness:** capture one event slice per turn and use it for display,
   bounds checking and execution. The selected event is the one shown.
2. **Usability:** sort that slice by event ID in the CLI. Revisiting a state
   gives a stable menu, independent of map iteration or YAML declaration order.

The FSM still has no ordering policy. A different presentation could order
the choices differently without changing the transition rules.

### Input and endings

The CLI reads a complete line with `bufio.Scanner`, trims whitespace, parses
the number with `strconv.Atoi` and checks the bounds. `0abc`, a blank line or
an out-of-range number does not advance the machine. EOF exits cleanly without
inventing an ending. A scanner error is reported to standard error.

Once a terminal state is reached, the CLI displays its narrative text followed
by `The End.` It does not print the internal state name or ask for another
choice. For example, entering the castle ends the demo with:

```text
You have successfully entered the castle and claimed your reward.
The End.
```

## 7. Evidence and limitations

The automated checks and playthroughs answer different questions.

| Check | What it establishes |
|---|---|
| [FSM tests](../pkg/fsm/fsm_test.go) | Transitions, cycles, terminal states including an initially terminal machine, rejected events, invalid definitions and isolation from caller-owned maps. |
| [Parser tests](../cmd/parser_test.go) | Nested adventure data, multiline prose, separate choice text and targets, empty event maps and rejection of invalid documents. |
| Demo playthroughs | Both routes to victory, the cave ending, all three return transitions and the text presented to the player. |

The FSM tests use an unrelated `idle` / `running` / `paused` / `done` workflow.
They do not need an adventure, a YAML parser or a string store. That is a
practical check of the original domain-independence goal.

At the Phase 1 snapshot the tests and `go vet ./...` passed. Statement
coverage was **96.7% for `pkg/fsm` and 20.3% for `cmd`**. The latter includes
the loader, store and interactive loop, which do not yet have dedicated
automated tests. The playthroughs above are reproducible checks, not part of
the test suite.

```sh
go test -count=1 -cover ./...
go vet ./...
printf '0\n1\n' | make demo       # Cave ending
printf '1\n0\n0\n' | make demo    # Victory via the village
```

The constructor guarantees valid references, not a good adventure. It does
not detect unreachable scenes, require an ending, or prove that the player
can escape every cycle. The CLI still fixes the adventure path and contains
its own prompts and closing line. No localisation system, persistent
inventory, random checks or save mechanism is part of Phase 1.

## 8. Where the pure model starts to cost us

The castle currently behaves identically whether the player took the road
or the tunnel. Suppose the player could find a key in the cellar and later
unlock a door in the hall. Returning to exactly the same machine state would
lose the distinction between carrying the key and leaving it behind.

A pure FSM can model this without knowing what a key is. The following is a
**design example, not part of The Forgotten Kingdom**:

```mermaid
stateDiagram-v2
    [*] --> hall
    hall --> cellar : downstairs
    cellar --> hall : upstairs
    cellar --> cellar_with_key : take_key
    cellar_with_key --> hall_with_key : upstairs
    hall_with_key --> cellar_with_key : downstairs
    hall_with_key --> vault : unlock
    vault --> [*]
```

`hall` and `hall_with_key` can have identical descriptions. Only the latter
advertises `unlock`. The UI never checks for a key. A room is a place in the
story; a machine state represents everything about the situation that can
affect future behaviour.

The cost is the number of combinations. With `L` locations and `N` independent
items that can each be present or absent, there are up to `L * 2^N`
location/inventory configurations if every combination is reachable and
relevant. At 50 locations and 10 items that is 51,200 configurations.

An extended finite state machine (EFSM) could represent those distinctions
using variables, guards and assignments. It could still be domain-independent.
Bounded variables make the definition more compact, but do not remove the
worst-case number of configurations to analyse.

Phase 1 gives us a baseline for that decision. The next experiment can compare
the explicit key-and-door graph with a more compact representation. The test
is whether the player sees the same descriptions, legal choices and outcomes
without moving any rule into the presentation layer.

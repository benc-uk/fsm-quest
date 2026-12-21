# FSM Quest - Phase 2: Memory, guards and a locked gate

**19 December 2026 | Working Go prototype | Demo: The Forgotten Kingdom**

Can a player pick up a key, leave the cave and use it much later, without
the machine knowing what a key is or the author writing two versions of
every location?

**Yes.** In [Phase 1](phase-1.md), both routes to the castle led to the
same choice and the same outcome. In Phase 2, take the road to the castle
and choose **Open the castle gate**:

> You push against the heavy iron gate. It is locked

Go back, find the key in the cave and choose **Open the castle gate** again:

> You use the key to unlock the castle gate, and it swings open with a creak

The player sees the same gate and expresses the same intention. The machine
offers a different event. Neither the command-line interface (CLI) nor the
narrative needs to ask whether the player has the key.

This report describes the Phase 2 implementation of
[The Forgotten Kingdom](../data/adventure-2.yaml). It picks up the question
of memory from the [original design discussion](adventure-fsm-handoff.md).

## 1. Run the experiment

Run from the project root with the Go toolchain specified in
[go.mod](../go.mod). The [Makefile](../Makefile) now selects the Phase 2
adventure:

```sh
make demo                         # Play Phase 2
go run ./cmd adventure-2.yaml     # The same demo without Make
go run ./cmd adventure-1.yaml     # Play the earlier story with the new CLI
```

The CLI now expects a filename relative to [data/](../data/), and choices
start at **1**, not 0. Enter one number per prompt. The CLI uses ANSI colours
and clears the screen between turns.

| Inputs | Route | Outcome |
|---|---|---|
| `2 1 2` | Take the road, approach the castle, try the gate | Locked. You are still at the castle and can keep playing. |
| `2 1 2 1 2 1 3 1 1` | Try the locked gate, backtrack through the village and forest, take the key, follow the tunnel | Victory on the second attempt |
| `1 3 1 1` | Enter the cave, take the key, follow the tunnel, open the gate | Victory |
| `1 3 3 1 3 2 1 1` | Take the key, leave and revisit the cave, then take the road through the village | The key stays gone. Victory via the village. |
| `1 2` or `1 3 2` | Peer into the hole before or after taking the key | Cave death |

The second route is the most revealing. On the first visit the gate is
option **2**. On the second it is option **1**. The numbers belong to the
current menu, not to the gate.

## 2. The same map, different circumstances

Imagine two players back in the forest. One took the key; the other left
it behind. They see the same trees and the same two choices. They can both
take the road to the village and approach the castle. Only then does the
difference become apparent.

If both players had returned to exactly the same machine state in Phase 1,
the same subsequent inputs would have produced identical behaviour. A pure
FSM could remember the difference by splitting the forest into `forest` and
`forest_with_key`, and doing the same wherever that distinction matters.

Phase 2 uses a **deterministic extended finite state machine (EFSM)** instead.
It separates the **control state** (for example, `forest`) from **memory**
(for example, `has_key = "true"`). Together they form a **configuration**.

```text
Phase 1:  (state, event)                 -> state
Phase 2:  (control state, memory, event) -> (control state, memory)
```

Both functions are partial: an event can be unavailable. In Phase 2 an event
can be defined at a state but unavailable in the current configuration.

### The authored graph

The diagram uses the actual state and event IDs. A condition in brackets is
a **guard** evaluated before the move. An assignment after `/` takes effect
when the move succeeds. Unlabelled start and end arrows are diagram notation.

```mermaid
stateDiagram-v2
    [*] --> forest
    forest --> cave : enter_cave
    forest --> village : follow_road
    cave --> cave : pick_up_key [has_key = false] / has_key = true
    cave --> castle : follow_tunnel
    cave --> cave_death : investigate_hole
    cave --> forest : return_to_forest
    village --> castle : approach_castle
    village --> forest : return_to_forest
    castle --> castle : try_gate [has_key = false]
    castle --> victory : open_gate [has_key = true]
    castle --> village : return_to_village
    cave_death --> [*]
    victory --> [*]
```

The two new arrows are both self-transitions. They do quite different jobs:

- **`pick_up_key` changes memory but not location.** Its assignment makes
  its own guard fail on the next turn.
- **`try_gate` changes neither.** The player learns that the gate is locked.
  The machine does not have to remember that the player tried it.

Trying a locked gate is a **successful execution** of `try_gate`. Asking
the machine to execute `open_gate` without the key is a **rejected event**.
The distinction lets the adventure tell a story about failure without
treating it as invalid input.

## 3. One choice, two responsibilities

The [adventure file](../data/adventure-2.yaml) specifies the initial
configuration at the top level:

```yaml
title: The Forgotten Kingdom
initial: forest

memory:
  has_key: false
```

The key is authored once under `states.cave.events`. The current YAML format
uses a list for each guard value, even when it contains only one entry:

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

| Field | Meaning | Consumer |
|---|---|---|
| `description` | Optional detail to add to the scene while the event is available | Narrative |
| `text` | Label to show in the menu | Narrative |
| `result` | Optional account of what just happened | Narrative |
| `target` | Destination control state, possibly the source itself | Machine |
| `guard` | Allowed values for each memory key; every listed key must match one | Machine |
| `set` | Values to write when the event executes | Machine |

The [parser](../cmd/parser.go) decodes one YAML document with known-field
checking. The [loader](../cmd/loader.go) walks the states and events once,
building a machine definition and a separate catalogue of prose.

```mermaid
flowchart TB
    YAML["Adventure YAML"] --> Parser["parseYAML"]
    Parser --> Loader["loadAdventure"]
    Loader -->|"Initial state, memory, targets, guards and assignments"| Def["fsm.Definition"]
    Def --> New["NewFSM"]
    New --> Machine["Running machine"]
    Loader -->|"Titles, scene text, descriptions, labels and results"| Store["String store"]
    Machine -->|"Control state and enabled event IDs"| CLI["CLI"]
    CLI -->|"Selected event ID"| Machine
    Store -->|"Prose by state and event ID"| CLI
```

The two stores happen to use strings, but they have different lifetimes.
The [string store](../cmd/strings.go) holds the words for **every** choice,
including unavailable ones. The machine owns a private, writable copy of
the memory for **one** playthrough. Taking the key changes that memory.
It does not delete a sentence from the catalogue.

## 4. What the machine actually does

In [Phase 1](phase-1.md), the value at the intersection of a state and an
event was a destination string. In [Phase 2](../pkg/fsm/fsm.go) it is a
transition:

```go
type Transition struct {
    Target string
    Guard  map[string]string
    Set    map[string]string
}
```

There is still at most one transition per source state and event ID.
`NewFSM(def Definition)` accepts the initial state, the state definitions
and optional initial memory. It validates state names, transition maps,
the initial state and all destinations, including those behind guards.

The constructor builds its own transition maps and clones each guard and
assignment map. It copies the initial values into a fresh, writable memory
map. This last detail matters: cloning a nil map would leave a machine with
no initial memory unable to make its first assignment.

### Reading and writing memory

`Events()` and `Execute()` share the same test, `Transition.enabled`:

```go
for key, required := range t.Guard {
    if val, ok := memory[key]; !ok || val != required {
        return false
    }
}
return true
```

- An omitted or empty guard imposes no conditions.
- **Every** entry must match. Comparison is exact and case-sensitive.
- A missing key fails the test, even when the required value is `""`.
- `set` writes only the listed entries. Everything else survives the move.

`Events()` returns the enabled IDs without changing anything. `Execute()`
looks up the transition and destination and checks the guard again before
writing memory or moving. A caller cannot bypass a guard by sending an event
that the menu did not offer.

> Every advertised event is executable from the configuration that
> advertised it. A rejected event changes neither control state nor memory.

The word *configuration* matters. Immediately after taking the key,
`Current().Name` is still `cave`, but the old menu is already out of date.

### Why the initial value matters

The first version used Boolean flags. Looking up a missing Boolean in a Go
map gave `false`, so the key appeared without an explicit initial value.
Moving to strings exposed that assumption. Without `memory.has_key`, neither
gate guard matches and the key cannot be picked up in the first place.

The current parser decodes the demo's `false` and `true` into the strings
`"false"` and `"true"`. The machine has no notion of truthiness. `"no"` and
`"0"` are different values from `"false"`. An author could equally choose
`castle_key: in_cave` and later assign `castle_key: carried`. Consistent
vocabulary is an authoring choice, not a game rule built into the runtime.

## 5. Making the key disappear

The cave's permanent text describes the air and the hole. The sentence
about the key belongs to the **event**, not the cave. The CLI appends the
descriptions of enabled events to the permanent text, then uses the very
same event list to build the menu.

| Moment | What the player sees | String store key |
|---|---|---|
| Before taking the key | A rusty key lies on the ground in the darkness | `cave.events.pick_up_key.description` |
| Choosing an action | Pick up the mysterious key | `cave.events.pick_up_key` |
| After taking it | You pick up the rusty key | `cave.events.pick_up_key.result` |

```mermaid
sequenceDiagram
    actor Player
    participant CLI
    participant FSM as Machine
    participant Store as String store
    CLI->>FSM: Current(), Events()
    FSM-->>CLI: cave, four enabled events
    CLI->>Store: Look up scene, enabled descriptions and labels
    Store-->>CLI: Cave prose, visible key and four choices
    CLI-->>Player: 3: Pick up the mysterious key
    Player->>CLI: 3
    CLI->>FSM: Execute("pick_up_key")
    FSM->>FSM: Check has_key = false, set has_key = true
    FSM-->>CLI: true, still in cave
    CLI->>Store: GetEventResult(cave, pick_up_key)
    Store-->>CLI: You pick up the rusty key
    CLI-->>Player: You pick up the rusty key
    CLI->>FSM: Current(), Events()
    FSM-->>CLI: cave, three enabled events
    CLI-->>Player: Cave without the key sentence or pickup choice
```

The [CLI](../cmd/main.go) keeps the **source** state and the chosen event
ID for the result lookup. This is especially important when a move changes
location: the unlocking sentence belongs to `castle.events.open_gate.result`,
even though the machine is already in `victory`. The terminal scene then
supplies its own ending text. A move such as `follow_tunnel` omits `result`;
arriving at the next scene is enough.

### One intention, two event IDs

Both gate events have the same description and the label **Open the castle
gate**. The guards are mutually exclusive for the two values in this story.

| `has_key` | Enabled gate event | Other enabled event | Gate option | Destination |
|---|---|---|---|---|
| `"false"` | `try_gate` | `return_to_village` | 2 | `castle` |
| `"true"` | `open_gate` | `return_to_village` | 1 | `victory` |

The CLI sorts the enabled IDs once per turn and reuses that slice for
descriptions, numbering, bounds checking and execution. `open_gate` sorts
before `return_to_village`; `try_gate` sorts after it. That explains the
change of number without any special treatment of the gate.

This also reverses the example that opened Phase 1. There, one event ID
had two different labels depending on the source state. Here, two event
IDs share one label in the same state. In neither case does the machine
interpret the label.

## 6. Is it still finite?

Strings can hold arbitrary text, but the running machine cannot invent
new strings. For a fixed definition, each memory key can only take its
initial value or a literal assigned to that key by a transition. A key
that starts absent also has an *absent* possibility. There are finitely
many keys and finitely many such values. The machine never stores the
player's input as data or concatenates a history of moves.

| Measure | [Phase 1](../data/adventure-1.yaml) | [Phase 2](../data/adventure-2.yaml) |
|---|---:|---:|
| Authored control states | 6 | 6 |
| Authored transitions | 9 | 11 |
| Distinct event IDs | 8 | 10 |
| Memory variables | 0 | 1 |
| Reachable configurations | 6 | 11 |
| Terminal control states | 2 | 2 |

With six control states and two possible values of `has_key`, there are
at most twelve configurations. The forest, cave, village and castle are
each reachable with or without the key. So is `cave_death`: the hole is
just as dangerous after collecting the key. Only `victory` requires it.
That gives **five pairs plus one**, or eleven reachable configurations.

An ordinary FSM could represent these eleven configurations explicitly.
The EFSM lets the author write the forest once and carry the distinction
through it. It saves repetition, not the cost of exploring every combination
when analysing a larger adventure.

## 7. Evidence and limitations

At the Phase 2 snapshot, the tests and `go vet` passed. Statement coverage
was **97.8% for `pkg/fsm` and 37.6% for `cmd`**.

```sh
go test -count=1 -cover ./...
go vet ./...
```

| Automated check | What it establishes |
|---|---|
| [FSM tests](../pkg/fsm/fsm_test.go) | Graph validation, cycles, rejection, terminal states and isolation from caller-owned maps. |
| [Memory tests](../pkg/fsm/memory_test.go) | Assignments, persistence, exact multi-key guards, missing versus empty values and independent machine instances. |
| [Parser tests](../cmd/parser_test.go) | String guards and assignments, multiline text and rejection of malformed or unexpected input. |
| [Loader test](../cmd/loader_test.go) | A guarded move is unavailable before an assignment and both advertised and executable afterwards. |

The playthroughs in section 1 check the actual YAML, initial memory,
conditional descriptions, transition results and endings together. These
are reproducible checks, not automated CLI tests:

```sh
printf '2\n1\n2\n1\n2\n1\n3\n1\n1\n' | make demo  # Locked, then victory
printf '1\n3\n3\n1\n3\n2\n1\n1\n' | make demo     # Revisit the cave
printf '1\n2\n' | make demo                       # Cave death
```

Three limits are worth keeping in view:

- **Visibility follows availability.** The key is visible precisely when
  it can be picked up. A visible but unreachable key would need a different
  way to describe it. There is no general-purpose conditional prose engine.
- **A deadlock is not an ending.** `State.IsTerminal()` checks for zero
  defined transitions, not zero enabled ones. If all guards fail in a
  non-terminal state, the CLI prompts with no choices. This does not occur
  in the reachable configurations of the demo.
- **Memory lasts for one playthrough.** Starting another machine restores
  the initial configuration. There is no save file or replay log.

Phase 1 showed that the machine could decide where a player could go.
Phase 2 shows it can remember a decision long after the player leaves the
room. The test is the return to the forest: nothing there looks different,
yet the next visit to the castle ends differently.

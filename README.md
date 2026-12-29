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
| [Phase 5: An expression-driven EFSM](docs/phase-5.md) | Can one rule read several variables, sample a value once and explain the outcome without adding game logic to Go? | 25 | 9,207,083 |

**Phase 5 is complete.** At release (v0.5.0), the same 25 control states
described more than twice as many reachable configurations, with six fewer
authored choices. The [report](docs/phase-5.md) explains how we counted every
possible roll, why the machine is still finite and why replaying the
same choices no longer guarantees the same result.

Run `make cli` to try [The Forgotten Kingdom V](data/adventure-5.yaml),
or `make web` and open [localhost:8080](http://localhost:8080).
Use the Go toolchain in [go.mod](go.mod).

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
       Plain FSM: (state, event)                 -> state
    Phase 4 EFSM: (state, memory, event)         -> (state, memory)
    Phase 5 EFSM: (state, memory, event, draws)  -> (state, memory, let results)
```

All three can reject an event. In Phase 5, guards still decide availability
without rolling anything. A successful event can have several possible
outcomes. The draws are made inside the machine, not supplied by the player.
`let` results describe this turn; only the new state and memory persist.

### A transition that changes the future without changing location

Here's the key pickup from the [Phase 2 experiment](docs/phase-2.md),
expressed in today's syntax. The source state is `cave` and so is the
target. The author declares `key: {initial: none, values: [none, held]}`
under `memory.strings`.

```yaml
pick_up_key:
  description: A rusty key lies on the ground in the darkness.
  text: Pick up the mysterious key
  result: You pick up the rusty key.
  target: cave
  guard: "key == 'none'"
  set:
    key: "'held'"
```

The **guard** determines when the event is enabled. The **assignment**
changes memory on execution. This self-transition makes its own guard
fail, so both the pickup and its description disappear on the next turn.
The change persists even after leaving the cave.

At the castle, two events share the label **Open the castle gate**. Their
guards make exactly one available:

| Memory | Enabled event | Next state |
|---|---|---|
| `key = "none"` | `try_gate` | `castle` |
| `key = "held"` | `open_gate` | `victory` |

Trying the locked gate is a **successful transition**. The story describes
a failed attempt. Asking the machine to execute `open_gate` without the
key is a **rejected event** and changes nothing. That distinction keeps
the rules out of the interface.

### Is it still finite?

Yes. Every persistent string has an explicit list of allowed values.
Every integer has inclusive bounds. A transition cannot create a key,
change its type or store a result outside its declared domain.

We can expand each reachable configuration into a node of a finite graph.
In Phase 2, five locations or endings are reachable both with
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
    Compiler -->|"Memory and transition definitions"| Constructor["NewFSM: validate and compile Expr"]
    Constructor --> FSM["Extended finite state machine"]
    Compiler -->|"Scene text, descriptions, labels and results"| Store["String store"]
    FSM -->|"State, enabled event IDs, named values and execution results"| Game["Shared turn logic"]
    Store -->|"Story text and display labels"| Game
    Game -->|"View"| CLI["Terminal UI"]
    Game -->|"View"| Web["Go templates + HTMX"]
    CLI -->|"Choice selected by number"| Game
    Web -->|"Choice submitted by event ID"| Game
    Game -->|"Event ID"| FSM
```

- **[pkg/fsm](pkg/fsm/fsm.go) owns the graph, expressions and memory.**
  `Events()` and `Execute()` use the same guard check. An enabled event
  can still fail during evaluation, for example if it computes a string
  outside the destination's domain. `Execute` returns `(ExecutionResult, bool)`.
  On success, `LetResults` holds the values computed by `let` and `Automatics`
  lists the indices of the rules that fired, in order. On failure, the turn
  rolls back and the caller gets `ExecutionResult{}, false`.
  The package knows nothing about YAML, prose or games.
- **[pkg/adventure](pkg/adventure/game.go) connects rules to narrative.**
  `BuildView` lists moves before local actions, ordered by event ID within
  each group. The web app uses footprints for moves and a hand for actions.
  The CLI numbers shared actions after the local choices. Descriptions
  and labels come from the [string store](pkg/adventure/string_store.go).
  `ExecuteChoice` looks up the event result using the **source** state,
  then appends results from fired automatic rules in order, skipping empty
  messages. It renders the text with the event's `let` results and **final** memory.
- **[cmd/cli](cmd/cli/main.go) and [cmd/web](cmd/web/main.go) present the
  same turn.** One maps a menu number to an event ID. The other submits
  the ID from a button. Neither decides whether the event is legal.

The [machine tests](pkg/fsm/fsm_test.go) exercise an unrelated workflow
with states such as `idle`, `running` and `paused`. They don't need an
adventure definition, a parser or a client.

## Phase 5: What happens in one step?

In [Phase 4](docs/phase-4.md) an assignment could add a fixed amount
but couldn't read another variable. Here's a complete Phase 5 example.
Save it under [data/](data/) and run `make cli ADVENTURE=my-adventure.yaml`.

```yaml
title: A short rest
initial: camp
memory:
  strings:
    fire: {initial: lit, values: [lit, out]}
  integers:
    health: {initial: 10, min: 0, max: 12}
    rations: {initial: 1, min: 0, max: 3}
  labels:
    stats: {health: Health}
    inventory: {rations: Rations}
states:
  camp:
    title: Camp
    text: The fire is {fire}.
    events:
      eat:
        text: Eat a ration
        target: camp
        guard: "fire == 'lit' and rations > 0 and health < 12"
        let:
          recovery: "min(rand(1, 3), 12 - health)"
        set:
          health: "health + recovery"
          rations: "rations - 1"
        result: "You recover {recovery} health. You now have {health}."
  done:
    title: Time to leave
    text: The fire is {fire}.
    events: {}
automatic:
  - guard: "rations == 0"
    set: {fire: "'out'"}
    target: done
```

1. The guard reads current memory. Showing the choice doesn't consume a roll.
2. `let` evaluates `recovery` once. At 10 health, rolls of 2 and 3 both
   give 2 points. This is the actual gain, not the raw roll.
3. Both `set` expressions read the same old memory. The health assignment
   uses `recovery` from `let`. Both writes take effect together.
4. The automatic rule sees zero rations, puts out the fire and redirects
   to `done`. The result still comes from `camp.eat`. It reports the gain
   and the final health without rolling again.

The [Phase 5 report](docs/phase-5.md) applies the same idea to combat.
Six weapon-specific events became two, one per opponent. The
[current demo](data/adventure-5.yaml) adds a cellar spider with one more
attack event and a bounded health variable, without adding a control state.

## Run the experiments

From the repository root, use the [Go](https://go.dev/) toolchain specified
in [go.mod](go.mod). Run `make cli` or `go run ./cmd/cli adventure-5.yaml`.
Try `3 3 1 3` to see a self-transition change the menu and persist across
a revisit. The [Phase 5 report](docs/phase-5.md#verified-routes-spoilers)
includes verified routes to both endings.

For historical experiments, use the corresponding source snapshot:
[v0.1.0](https://github.com/benc-uk/fsm-quest/tree/v0.1.0),
[v0.2.0](https://github.com/benc-uk/fsm-quest/tree/v0.2.0),
[v0.3.0](https://github.com/benc-uk/fsm-quest/tree/v0.3.0) or
[v0.4.0](https://github.com/benc-uk/fsm-quest/tree/v0.4.0).
Phase 5 changes the YAML format and the Go API; older definitions are
not compatible.

The CLI takes a filename relative to [data/](data/) and numbers choices
from 1. Press `i` to show your inventory below the stats and shared actions
at the end of the choice list. Press `i` again to hide both. Toggling the
inventory doesn't take a turn or renumber local choices. Shared actions
are selectable only while the inventory is open.

[Adventure 6](data/adventure-6.yaml) is a design draft, not a playable demo.
It experiments with [procedures](docs/procedures-and-sequences.md).
The parser recognises `procs` but not the draft's state-level `locals:` field.

To experiment with your own definition, copy an example into [data/](data/)
and run `go run ./cmd/cli my-adventure.yaml`.

<details>
<summary>Definition rules</summary>

- `initial` must name a defined state. A `target` can name a state or
  reference a string memory key (`$destination`), read before that rule's
  assignments. Omitting the target keeps the current state. Events under
  `shared` are available in non-terminal states when their guards pass.
  A state with `events: {}` is terminal. A state with transitions but
  none enabled is a deadlock, not an ending.
- Declare each key once under `memory.strings` or `memory.integers`. Use
  simple identifiers without dots. A string's `initial` must appear in
  its `values`. Integers require `min <= initial <= max`. Labels are
  grouped by name; use non-empty groups and non-blank, unique display
  names within each group.
- Both clients hide `memory.labels.inventory` entries whose
  value is `none` or `0`. Zero-valued `stats` such as gold stay visible.
  In the web app, expand **Inventory** to see your items. It stays open
  across turns without hiding your stats.
- `guard` is one boolean [Expr](https://expr-lang.org/docs/language-definition)
  expression. Omit it to enable a choice unconditionally. `set` maps
  declared destinations to expressions, not assignment statements.
  Quote string literals inside the YAML string, e.g. `torch: "'lit'"`.
- Machine expressions allow `min`, `max`, `abs`, `hasPrefix` and `hasSuffix`.
  Only `let` and `set` also have inclusive `rand(low, high)` and `d4()`,
  `d6()`, `d8()`, `d10()`, `d12()`, `d20()` and `d100()`. Don't use
  these function names for variables.
- Event `let` expressions read pre-turn memory, not one another's results.
  Each runs once. Refer to a `let` result by name in `set` or `result`,
  e.g. `recovery` above. It isn't stored in memory for the next turn.
  Integer writes clamp to bounds. Strings outside their domain fail.
- `automatic` is an ordered list of rules with a target, assignments or
  both. Automatic guards and assignments see earlier writes, not the event's
  `let` results. They cannot declare `let`. There is one pass after the event,
  and the last matching target wins. Use `once: true`
  on an event or automatic rule to allow only one successful use per game.
- State `title` and `text` appear on every visit. Event `text` labels a
  choice and `description` appears while it is enabled. The event and
  any automatic rules that fire can each supply a `result` shown once
  after the turn. These fields support `{expression}` over authored
  memory. Only `result` text also sees the event's `let` results.

</details>

**Integer assignments.** When a `set` expression targets an
integer, Expr truncates fractional results toward zero before the FSM checks
the bounds. For example, `set: {count: "1.7"}` assigns `1`, not `2`, and
`-1.7` becomes `-1`. This applies to events and automatic rules. The `initial`,
`min` and `max` declarations still require integers.

### Explore the world map

```sh
make map                                    # Phase 5 -> map.html
make map ADVENTURE=my-adventure.yaml
go run ./cmd/map -o my-map.html data/adventure-5.yaml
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
  A number on the arrow means multiple choices share the route. An arrow
  is dashed only when every choice along it has a `guard` or `once`
  restriction. The details panel shows guards, `let` expressions and assignments.

### Compare the clients

Run `make web` for development with Air. It defaults to
[the Phase 5 adventure](data/adventure-5.yaml). Use `make web ADVENTURE=my-adventure.yaml`
to select another file in [data/](data/). Without Air, pass the path directly:
`go run ./cmd/web data/adventure-5.yaml`.

Open [localhost:8080](http://localhost:8080). The web client uses HTMX 4 from
a CDN. Each browser profile gets its own playthrough, identified by a random
HTTP-only session cookie. Refreshing or opening another tab in the same
profile continues that game. **Play again** asks for confirmation before
resetting only that playthrough. New games and restarts read the adventure
file afresh. Existing games and their maps keep the version they started
with. If the file can't be loaded, a failed restart leaves the game intact.

Progress and the map stay in server memory. Sessions expire after two hours
of inactivity. Clearing the cookie starts a fresh game, and restarting the
server clears all sessions. No account or database is required.

**Map** opens a parchment map of this playthrough. It marks your current
location and shows only the places you've visited and the paths you've
taken. Arrows show the direction travelled, not which moves are available
now. Unlike the full map above, it never sends the browser undiscovered
locations, shortcuts or rules. **Play again** clears the map too.

### Verify the implementation

Automated tests use self-contained definitions so changing a story doesn't
break the suite. Check story changes through manual playthroughs.

```sh
go test ./pkg/fsm        # Graph validation, transitions, guards and memory
go test ./pkg/adventure  # Parsing, compilation and shared turn logic
go test -v ./...         # All tests (also: make test)
go test -race ./...
go vet ./...
go build ./...
```

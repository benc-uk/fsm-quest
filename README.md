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

### Phase 4: Bounded integer memory

The [Phase 4 definition](data/adventure-4.yaml) groups initial values by
type. The loader combines them into a single memory keyed by name:

```yaml
memory:
  strings:
    pickaxe: "none"
  integers:
    health: {initial: 12, min: 0, max: 12}
```

Names must be unique across both groups. Each integer requires all three
fields, with `min <= initial <= max`. Searching the rocks at the base of
the cliffs adds two coins with `gold: "+= 2"`. A separate string,
`cliff_coins`, records that the purse has been emptied.

Two questions remain open: can comparisons and relative updates turn those
quantities into scarce resources? Can an external random input introduce
uncertainty while keeping the machine deterministic for a given configuration
and complete input?

## Run the experiments

From the repository root, use the [Go](https://go.dev/) toolchain specified
in [go.mod](go.mod). Run `make cli` for the current Phase 4 experiment.
Earlier phase reports describe their respective versions of the runtime
and YAML format.

In Adventure 4, try `3 1 1 3` to visit the campsite, take the pickaxe,
leave and return. The pickup and its description stay gone because the
assignment changed `pickaxe` from `""` to `held`.

Try `1 3 2 2 1 1 2 2 2 2` from a fresh start to pick up a pine branch at the
forest edge, light it at the fire in the cliff-top ruins, descend and enter
the cave. You need a lit torch to get inside. Climbing the cliffs costs
no health, but the descent costs one point.

At the cave entrance, squeeze through the gap to the underground stream.
Defeat the cave goblin to open the side tunnel to the ruby seam. You can
return for the campsite pickaxe if you need it to mine the ruby.

The watchtower puzzle separates carrying a key from opening a door. Visit
the cliff-top ruins, then look in the crow's nest at the top of the ancient
tree. Each climb down the tree costs one health point. Once you unlock the
wooden trapdoor, the cellar stays accessible on later visits.
You can look for the Root Shrine and the Thorn Tunnels from the Deep Forest
at any time. Without the map from the cellar, both trails lead you back to
the ancient tree. In the tunnels, follow the tracks in the mud to find the
giant centipede's den. You can back out into the tunnels, but the drop from
there to the forest edge is one-way.

From a fresh start, `3 3 1 1` takes you through the campsite and the
Barren Farmlands to Ashwick Village and its general store. The shopkeeper
pays 3 gold for the freshwater pearl from the Sunken Grotto. With the two
coins from the cliffs, you can afford a sword (4 gold) and one day's
rations (1 gold). A coin in the Heart-Spring buys another day's rations.
Defeating the goblin or the giant centipede automatically awards one gold
coin per enemy, once only. When injured, eat a day's rations at the
Abandoned Campsite or Cliff Top Ruins fire to recover up to 2 health,
to a maximum of 12.

The miller by the village well knows an old rhyme about the dry river.
At the Root Shrine, you can place the ruby and emerald in Eira's statue
in either order, even on separate visits. Both are needed to restore the
river and reach **Balance Restored**.

The CLI takes a filename relative to [data/](data/) and numbers choices
from 1. To experiment with your own definition, copy an example there and
run `go run ./cmd/cli my-adventure.yaml`.

<details>
<summary>Definition rules</summary>

- `initial` and every event's `target` must name a defined state.
  A state with `events: {}` is terminal. A state with transitions but
  none enabled is a deadlock, not an ending.
- Declare each `set` key under `memory.strings` or `memory.integers`.
  Both types support `=`, and integers also support `+=` and `-=`.
- Each `guard` key takes one comparison, such as `cliff_coins: "== hidden"`.
  All comparisons must pass. An omitted guard always passes.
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

**Spoilers:** the map shows every authored scene and choice, not just
what a player can currently reach. Drag a scene to reposition it or drag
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
break the suite. Use the playthroughs above to check the adventure itself.

```sh
go test ./pkg/fsm        # Graph validation, transitions, guards and memory
go test ./pkg/adventure  # Parsing, compilation and shared turn logic
go test -v ./...         # All tests (also: make test)
go vet ./...
```

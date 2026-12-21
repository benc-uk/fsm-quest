# FSM Quest - Phase 3: Two interfaces, 1,260 configurations and one ending

**20 December 2026 | Working Go prototype | Demo: The Forgotten Kingdom III**

Can the machine that remembered a single rusty key run a complete adventure
with several interacting puzzles, in a terminal and a browser? Does that
make for an interesting game?

**Yes to the first question. The second is where the experiment got
interesting.** In [The Forgotten Kingdom III](../data/adventure-3.yaml),
you can climb a tree, recover a length of cord, find three silver coins,
make a chime and hang it in a ruined building. The sound opens a hidden
stair between the cliffs and the forest. Neither the machine nor either
interface knows how to make a chime.

The stair is a genuine shortcut. The shortest way to finish the adventure
is to ignore it.

[Phase 1](phase-1.md) established that the machine could handle a branching
story. [Phase 2](phase-2.md) showed that a decision in one place could
affect what happened somewhere else. Phase 3 deliberately put the author
under more pressure: write a larger adventure, see where the model gets
awkward, and resist adding game-specific rules to Go.

## 1. Run the experiment

From the repository root, use the Go toolchain in [go.mod](../go.mod).
The [Makefile](../Makefile) provides two ways to play:

```sh
make cli    # Terminal: go run ./cmd/cli adventure-3.yaml
make web    # Browser: open http://localhost:8080
```

`make web` uses Air to rebuild and restart the server during development.
Run `go run ./cmd/web` for a normal start. The web server loads Phase 3 at
startup. All tabs share one playthrough, and **Play again** resets it for
everyone. A separate CLI process starts its own game.

Try going straight to the cave, then try it carrying an unlit branch.
In both cases you can choose **Head deeper into the cave**:

> You cannot proceed into the cave without a source of light.

That's a successful transition back to the cave entrance. An unknown or
disabled event, by contrast, is rejected and produces no story result.

### Playthroughs (spoilers)

Start a fresh CLI game for each route. Enter one number per prompt.
Numbers start at 1 and are assigned to the enabled event IDs in sorted
order. The browser presents the same labels as buttons instead.

| Inputs | What to look for |
|---|---|
| `2 2 2` | Try to go deeper without a torch. Stay at the entrance. |
| `1 3 3 2 2 2` | Take the branch but skip the fire. The same choice is still available and still fails. |
| `1 2 2` | Visit the Root Shrine empty-handed. Both sockets are described, but neither gem can be placed. |
| `2 1 1 2 3 1 2 1 1 2 2` | Find the coins first, take the cord and make the chime at the treetop. The cord does not reappear. |

One shortest route to **Balance Restored** takes 25 choices. Collect the
branch and pickaxe, light the torch, free the blue gem in the ruins and
mine the red one in the cave. Take both to the shrine and restore the flow:

```sh
printf '%s\n' 1 3 1 1 2 2 2 1 2 2 2 3 2 2 1 1 1 3 1 2 2 1 1 1 1 | make cli
```

The shortest route that uses the stair takes 30 choices. This time take
the cord first, mine the red gem before climbing the cliffs, and make
the chime in the ruins. Hang it, free the blue gem and descend into the
forest:

```sh
printf '%s\n' 1 2 1 1 2 1 3 3 1 1 2 2 2 2 2 1 1 1 1 1 1 2 2 2 3 2 1 1 1 1 | make cli
```

## 2. The map and the puzzle

The diagram shows all 14 control states. Arrows show changes of location,
not every event. A two-way link stands for a move in each direction.
The labels on the gated routes describe the requirements in story terms.

```mermaid
flowchart TD
    start["A Barren Place"] <--> forest_entrance["Edge of the Forest"]
    start <--> campsite["Abandoned Campsite"]
    campsite <--> forest_entrance
    start <--> cliff_base["Base of the Cliffs"]
    cliff_base <--> cave_entrance["Cave Entrance"]
    cave_entrance -->|Lit torch| deep_cave["Deep Cave"]
    deep_cave --> cave_entrance
    cliff_base <--> cliff_top["Top of the Cliffs"]
    cliff_top <--> cliff_top_ruins["Cliff Top Ruins"]
    forest_entrance <--> deep_forest["Deep Forest"]
    deep_forest --> halfway_up_tree["Halfway Up the Tree"]
    halfway_up_tree --> deep_forest
    halfway_up_tree --> tree_top["Top of the Tree"]
    tree_top --> deep_forest
    cliff_top_ruins <-->|Stair open| deep_forest
    deep_forest <--> root_shrine["The Root Shrine"]
    root_shrine -->|Both gems placed| heart_spring["The Heart-Spring"]
    heart_spring --> root_shrine
    heart_spring -->|Restore the flow| victory["Balance Restored"]
```

The missing arrows are the interesting ones. **All 12 transitions that
write memory are self-transitions.** Lighting the torch leaves you at the
campsite. Mining a gem leaves you in the cave. Hanging the chime leaves
you in the ruins but changes the exits available in *two* places.

There are two more self-transitions that write nothing. Trying to proceed
in darkness tells you what you lack. Exploring the ruins tells you about
the ruins. Both can be repeated indefinitely.

### The mandatory route

The [pickaxe](../data/adventure-3.yaml) is in the campsite backpack.
It frees both gems, but only the red one requires a lit torch to reach.
You can take the gems in either order and visit the shrine between trips.
Placing one changes its value from `held` to `placed`. Only when both
values are `placed` can you follow the roots to the spring.

At the edge of the forest, the first hint that something is wrong was:

> You listen for birdsong, but none comes.

Turning the stone channel at the spring leads to the sole terminal state:

> Eldoria's spring flows freely once more. Warmth and water spread through
> the roots, the forest stirs back to life, and the first birds sing again
> beneath the ancient tree.

## 3. The guard that exposed a missing case

The locked gate in Phase 2 had two cases: key or no key. The torch has
three. The first version of the cave puzzle covered `none` and `held_lit`
but forgot `held_unlit`. Picking up a branch made the option to try going
deeper *disappear*.

The machine could already express the missing case with a third event.
That would have meant repeating the label, destination and result for
two circumstances with identical consequences. Instead we extended the
guard language to support **membership**:

```yaml
head_deeper_no_torch:
  text: Head deeper into the cave
  target: cave_entrance
  result: You cannot proceed into the cave without a source of light.
  guard:
    torch: ["none", "held_unlit"]
```

| `torch` | Enabled event | Destination |
|---|---|---|
| `none` | `head_deeper_no_torch` | `cave_entrance` |
| `held_unlit` | `head_deeper_no_torch` | `cave_entrance` |
| `held_lit` | `head_deeper` | `deep_cave` |

There is exactly one **Head deeper into the cave** choice in every
reachable configuration at the entrance. The author made these two guards
mutually exclusive. The machine does not group events by their labels.

### OR within a key, AND across keys

In [the FSM](../pkg/fsm/fsm.go), `Transition.Guard` is now a
`map[string][]string`. Memory and `Set` remain `map[string]string`.
A variable holds one value; a guard can accept several.

For each guarded key, the value must exist and exactly match **one** entry
in its list. **Every** key must pass. An omitted guard or `{}` imposes no
conditions. `torch: []` is a definition error, not an unconditional guard.
A missing key matches neither `""` nor `"none"`.

We tried accepting both scalar and list guards in YAML. The convenience
of omitting two brackets required a custom decoder. We dropped it.
The [parser](../pkg/adventure/parser.go) now expects a list even for one
value, such as `torch: ["held_lit"]`. The [Phase 2 adventure](../data/adventure-2.yaml)
uses the new syntax but plays the same way.

There was also a less visible Go change. Cloning the guard map no longer
isolates the machine from its caller: the slices would still share their
backing arrays. `NewFSM` validates and clones each list. `Events()` and
`Execute()` use the same predicate, so a choice advertised in a given
configuration can be executed in that configuration.

## 4. Making something without a crafting system

The silver chime is optional. You can make it at the top of the tree or
in the ruins, whichever you reach with both ingredients. Here is the
transition in the ruins:

```yaml
make_silver_chime:
  text: Tie the silver coins to the cord
  description: The three coins could make a small chime if tied together.
  target: cliff_top_ruins
  result: You tie the silver coins to the cord, making a delicate silver chime.
  guard:
    silver_coins: ["held"]
    cord: ["held"]
    silver_chime: ["none"]
  set:
    silver_coins: "consumed"
    cord: "consumed"
    silver_chime: "held"
```

Initially, crafting set the two ingredients back to `none`. That seemed
reasonable: you no longer had either item. But `none` also meant *still
available to collect*. At the treetop you could tie the coins to the cord
and immediately pick up the same cord again.

The fix was a third value, `consumed`. **Never collected** and **already
used** look identical in the player's hands but have different futures.
The existing pickup guards now distinguish them without a new operation
or another location.

Hanging the chime writes `silver_chime: "hung"` and `hidden_stair: "open"`.
Both ends of the stair have a `take_hidden_stair` event guarded by the
latter value. The same ID leads to different destinations from the two
source states. The author wrote two transitions, not a special rule for
opening passages.

## 5. What can the player see?

A player without a pickaxe ought to notice that the cave is worth
returning to. A player who has already mined the gem shouldn't be told it
is still there. The distinction matters because [BuildScreen](../pkg/adventure/game.go)
only includes event descriptions for **enabled** events.

We kept the Phase 2 mechanism and changed the writing:

| Layer | Deep Cave example | When it appears |
|---|---|---|
| Location `text` | A vein of crimson crystal and old pick marks | Every visit |
| Event `description` | A protruding gem and a crack wide enough for the pickaxe | Holding the pickaxe, before mining |
| Event `result` | You carefully extract the red gem from the cave wall. | Once, after mining |

At the shrine, two sockets are carved into the statue. The permanent text
doesn't say they're empty. Carrying a gem adds a clue about its shape.
Placing both enables the path and its description of the awakened statue.
An early visitor can discover the puzzle before finding either gem.

This is a writing convention, not a general solution to observability.
After placing only the red gem and leaving, a player who returns without
the blue one has the same menu and scene text as a player who has found
neither. The machine remembers the difference. The screen can't express
it independently of an available action.

## 6. One adventure, two interfaces

The second experiment was to take the adventure out of the terminal
application. The CLI waits for a line of input. The web server waits for
an HTTP request. Neither needs its own implementation of a turn.

```mermaid
flowchart TD
    YAML["Adventure YAML"] --> Parser["ParseYAML"]
    Parser --> Loader["LoadAdventure"]
    Loader --> Machine["pkg/fsm: state and private memory"]
    Loader --> Store["String store: narrative"]
    Machine -->|State and enabled IDs| Build["BuildScreen"]
    Store -->|Scene and event text| Build
    Build --> Screen["Screen"]
    Screen --> CLI["cmd/cli: terminal template"]
    Screen --> Web["cmd/web: HTML fragment"]
    CLI -->|Number selects a Choice| Execute["ExecuteChoice"]
    Web -->|Button submits an event ID| Execute
    Execute -->|Event ID| Machine
    Store -->|Source state and event result| Execute
    Execute -->|Result for next screen| Build
```

The [loader](../pkg/adventure/loader.go) still splits one definition into a
machine and a [string store](../pkg/adventure/string_store.go). The shared
[adventure package](../pkg/adventure/game.go) now also owns two operations:

- `BuildScreen` gets the enabled IDs once, sorts them and builds the
  descriptions and choices together. Each `Choice` keeps its number,
  label and event ID. The screen also carries the title, text, notice,
  previous result and terminal status.
- `ExecuteChoice` remembers the source state, asks the machine to execute
  the event and retrieves the result only on success. The sentence about
  turning the stone channel belongs to `heart_spring`, even though the
  screen that displays it is already `victory`.

The [CLI](../cmd/cli/main.go) maps a one-based number to the choice it
just displayed. Its embedded [text template](../cmd/cli/screen.tmpl)
handles layout and [ANSI functions](../cmd/cli/ansi.go) supply colours.
The [web server](../cmd/web/main.go) uses Go's `html/template` and HTMX 4:

| Request | Response |
|---|---|
| `GET /` | [Full document](../cmd/web/index.html) including the current screen |
| `POST /choose` | The clicked button's `choice` value is the event ID. Return the updated [screen fragment](../cmd/web/screen.html). |
| `POST /restart` | Build a fresh machine and store from the parsed definition. Return the initial screen fragment. |

HTMX replaces the contents of `#game`. The restart button stays outside
the swap. There is no client-side inventory or JSON game API. The
browser needs JavaScript and access to the HTMX script loaded from a CDN.

One mutex protects the shared machine. Executing a choice and building
the corresponding screen happen under the same lock; rendering happens
after unlocking. This prevents overlapping updates, not stale submissions
or one player moving another player's game. There are no player sessions.

## 7. How much behaviour is in the file?

| Measure | [Phase 1](../data/adventure-1.yaml) | [Phase 2](../data/adventure-2.yaml) | [Phase 3](../data/adventure-3.yaml) |
|---|---:|---:|---:|
| Authored control states | 6 | 6 | 14 |
| Authored transitions | 9 | 11 | 43 |
| Distinct event IDs | 8 | 10 | 38 |
| Initial memory keys | 0 | 1 | 9 |
| Reachable configurations | 6 | 11 | 1,260 |
| Terminal control states | 2 | 2 | 1 |

A configuration is the control state and the complete memory, not the
text on screen or the route taken to get there. Values come only from
initial memory and literal assignments. Even `health`, with five possible
conditions suggested in a YAML comment, has only one reachable value:
`healthy`. No transition changes it.

Multiplying the individual domain sizes gives an upper bound of 40,824
configurations. Most combinations are impossible. For example, you can't
have placed the red gem without first lighting the torch. We can account
for the reachable configurations by hand:

1. The cord, coins, chime and stair have **six** joint possibilities:
   four combinations of collecting the two ingredients, a crafted chime
   in hand, or a hung chime with the stair open.
2. The torch, pickaxe and gems have **18** joint possibilities. Without
   the pickaxe both gems are `none` (three torch values). With the pickaxe
   but no light, only the blue gem can progress (two torch values times
   three blue gem values). With the pickaxe and light, each gem can be
   `none`, `held` or `placed` (nine combinations). That's `3 + 6 + 9`.
3. Eleven locations admit all `6 × 18 = 108` combinations. The deep cave
   requires light, leaving `6 × (1 + 9) = 60`. The spring and victory each
   require both gems placed, leaving six apiece.

```text
11 × 108 + 60 + 6 + 6 = 1,260 reachable configurations
```

### Checking the count

A one-off breadth-first exploration of the final YAML gave the same
answer. Start at `(initial, memory)`, follow each enabled event, apply
its assignments to a copy of memory and queue each previously unseen
`(target, sorted memory entries)` pair. Record every enabled edge, even
one that returns to a configuration already seen. Then follow the edges
backwards from the terminal configurations.

This found **2,994 enabled edges** between the 1,260 configurations.
Every authored state and transition was reachable. There were no
non-terminal configurations with zero enabled events, and every
configuration had a path to victory. Players can still loop forever.
Six different configurations reach the same ending; only the optional
chime puzzle distinguishes them.

For the shortest route using the stair, also track whether the route has
actually traversed it. Opening the stair and walking away doesn't count.
These measurements describe this adventure, not a built-in analyser or
guarantees made by `NewFSM`.

### Automated checks

```sh
go test -count=1 -cover ./...
go vet ./...
```

Both passed at the Phase 3 snapshot. Statement coverage was **98.1% for
`pkg/fsm`** and **59.3% for `pkg/adventure`**. Neither executable has its
own automated tests. The routes in section 1 exercise the CLI separately.

| Tests | What they check |
|---|---|
| [Machine](../pkg/fsm/fsm_test.go) and [memory](../pkg/fsm/memory_test.go) | Graph validation, rejection, list membership, multi-key guards and isolation from caller-owned maps and slices. |
| [Parser](../pkg/adventure/parser_test.go) | Strict YAML fields, single and multiple alternatives, and rejection of scalar or nested guard values. |
| [Loader](../pkg/adventure/loader_test.go) | Guarded moves after assignments, crafting at either location, consumed ingredients staying gone and the stair leading into the forest. |

## 8. The adventure is boring

That was the playtesting conclusion. The machine works, the puzzles fit
together, and the world still feels static and lifeless.

| Shortest winning route | Changes of location | Actions that change memory | Total choices |
|---|---:|---:|---:|
| Direct | 18 | 7 | 25 |
| Using the hidden stair | 19 | 11 | 30 |

The direct route spends 18 of its 25 choices moving between locations.
The other seven are taking the branch, finding the pickaxe, lighting the
torch, recovering both gems and placing both gems. Every winning route
requires those same seven actions, although their order can vary.

The items are essentially **keys**. The torch unlocks a passage. The
pickaxe unlocks two pickups. The gems unlock the spring. There is no
reason to save the torch for later or put a gem to a different use.
The chime consumes two items, but neither has a competing use. Its stair
cuts the trip from ruins to deep forest from five moves to one, yet the
shortest complete route using it costs five more choices than going
without. Most of the play is discovering where to go back to.

The game is entirely deterministic. Given the same configuration and
event, the result is fixed. But determinism alone doesn't explain the
problem. Nothing else acts while you explore. The embers never cool.
Trying the dark passage costs nothing. No decision rules out a different
ending. Being able to win from everywhere was reassuring as a correctness
check; it didn't tell us whether the player cared which move to make.

**Phase 3 ends here.** The experiment demonstrated that a small,
domain-independent machine can run a complete adventure through two
interfaces. It also demonstrated how little the number of reachable
configurations says about the number of meaningful decisions.

If we return for Phase 4, one concrete limitation is worth remembering.
`set` can assign `injured`, but doing that to a `critical` player could
heal them. Moving down one health level requires a separate guarded case
for each starting value. Bounded integers, comparisons and relative
updates could express that without abandoning a finite configuration
space. Whether they give the player a reason to take a risk is a separate
experiment. Neither that extension nor independent conditional descriptions
are part of Phase 3.

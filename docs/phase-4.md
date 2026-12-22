# FSM Quest - Phase 4: A typed EFSM and a compiler for adventures

**22 December 2026 | Go prototype v0.4.0 | Demo: The Forgotten Kingdom IV**

How far can we extend the machine's understanding of **values** without
giving it any understanding of **what those values mean**?

Consider a rule from [The Forgotten Kingdom IV](../data/adventure-4.yaml):

```yaml
set:
  giant_centipede_health: "-= 2"
  health: "-= 1"
```

To the player, this is an exchange of blows. To the author, it is part
of a choice about using a pickaxe. To the machine, it is two subtractions
on bounded integers. There is no combat function in Go.

The biggest change in Phase 4 is where that translation happens. The
adventure has acquired a small expression language. A compiler translates
it into typed predicates and assignments. The EFSM executes those
operations, then applies rules that can fire without another player choice.
Both clients can observe selected values without deciding what they allow.

## 1. Run the experiment

From the repository root, use the toolchain in [go.mod](../go.mod).
These commands describe the `v0.4.0` snapshot:

```sh
make cli    # go run ./cmd/cli adventure-4.yaml
make web    # Air on http://localhost:8080
make map    # Generate map.html from the adventure definition
```

For a short demonstration of the model, try this from a fresh game:

```sh
printf '%s\n' 2 4 3 2 4 | make cli
```

The first visit to the cliffs offers a search. The search adds two gold
coins and records that the purse has been found. The location doesn't
change, but the description and choice disappear together. Leave and come
back: the coins are still yours and there is no fourth choice. The last
input is rejected without changing the configuration.

The screen shows **Gold Coins: 2**. It never shows `cliff_coins`. The
distinction between what the machine remembers and what the player can
see is now explicit in the definition.

## 2. What changed in the model?

[Phase 1](phase-1.md) encoded everything in the current state.
[Phase 2](phase-2.md) introduced memory, guards and assignments.
[Phase 3](phase-3.md) allowed several acceptable strings per guarded key.
That worked for a torch with three conditions. It was awkward for values
that could change by degrees.

Suppose an injury sets `health` to `injured`. That could make a healthy
player worse or a critically injured player better. To express *lose one
point* with literal strings, the author would need a separate guarded
transition for each starting value. A relative assignment expresses the
relationship once.

| Concept | Phase 3 | Phase 4 |
|---|---|---|
| Memory | Strings, possibly introduced by `set` | Declared strings and bounded integers |
| Guard | Membership in a list of strings | One typed comparison per key |
| Assignment | Replace a string | Assign a literal, add or subtract an integer |
| Trigger | Event in the current state | Player event followed by ordered global rules |
| Observation | Current state and enabled events | Also read a named memory value by copy |
| Adventure layer | Split rules from prose | Compile expressions and collect presentation metadata |

The configuration is still a pair `(q, m)` of control state and memory.
For each configuration and event there is at most one resulting
configuration. There may be none. An automatic rule adds work **within**
a successful step, not another input for the player to supply.

### One namespace, two types

An excerpt from the current memory declaration:

```yaml
memory:
  strings:
    cliff_coins: ""
    torch: ""
  integers:
    health: { initial: 12, min: 0, max: 12 }
    gold: { initial: 0, min: 0, max: 100 }
  labels:
    health: Health
    gold: Gold Coins
    torch: Torch
```

Grouping by type keeps ordinary strings simple to write. The YAML decoder
doesn't have to guess whether each entry is a scalar or an object. Keeping
labels alongside the two groups lets either type have a display name.

The grouping disappears at compilation. The runtime has one
`map[string]Value`. A [Value](../pkg/fsm/value.go) carries a kind, the
corresponding payload and, for an integer variable, its inclusive bounds.
The compiler rejects names declared in both groups. A transition cannot
introduce another variable or change its type.

The domains remain finite. A string can only take its initial value or a
literal written in the definition. An integer can take any value in its
declared interval, including values that never appear in the file.
`health` needs only two bounds to describe thirteen possible values.

## 3. Why the loader became a compiler

In Phase 3 the loader could copy a guard from YAML into a transition.
In Phase 4, `">= 4"` is source text. The machine needs a comparison
operator and an integer operand. It should never need to split a string
while deciding which events to advertise.

```mermaid
flowchart TD
    YAML["One adventure YAML file"] --> Parser["ParseYAML"]
    Parser --> Source["AdventureDefinition"]
    Source --> Compiler["Compile"]
    Compiler -->|"States, typed memory, transitions, automatics"| Def["fsm.Definition"]
    Compiler -->|"Prose and memory labels"| Store["StringStore"]
    Def --> Constructor["NewFSM"]
    Constructor --> Runtime["Running EFSM"]
    Runtime -->|"Current, Events, Get"| Screen["BuildScreen"]
    Store --> Screen
    Screen --> CLI["CLI"]
    Screen --> Web["Web"]
    CLI --> Choice["ExecuteChoice"]
    Web --> Choice
    Choice -->|"Event ID"| Runtime
```

There are three distinct boundaries:

1. The [parser](../pkg/adventure/parser.go) decodes one document with
   known-field checking. The integer fields distinguish a missing bound
   from an explicit zero. Fractional values are rejected rather than
   silently truncated.
2. The [compiler](../pkg/adventure/compiler.go) resolves each memory key,
   translates the operator token and converts the operand using the key's
   declared type. Ordinary events and automatic rules use the same
   `compileTransition` function. Narrative stays in the
   [string store](../pkg/adventure/string_store.go).
3. The [FSM constructor](../pkg/fsm/definition.go) validates the graph,
   initial values and typed operations, including rules behind false
   guards. It copies the definitions so callers can't rewrite a running
   machine. The same checks apply to a definition built directly in Go.

For example, `health: ">= tired"` fails during operand conversion.
`torch: "> lit"` has a recognisable operator and a valid string operand,
but the machine rejects ordering comparisons on strings. A misspelt
destination is a graph error, even if no player would ever take that route.

`Compile` currently returns a running machine and a string store. The
typed definition is an intermediate Go value, not a second file for the
author to maintain.

## 4. Reading and writing memory

The language has a deliberately small grammar: an operator followed by a
literal, separated by whitespace. The map key supplies the left operand.

| Expression | Strings | Integers |
|---|---|---|
| `guard` | `==`, `!=` | `==`, `!=`, `<`, `<=`, `>`, `>=` |
| `set` | `=` | `=`, `+=`, `-=` |

The same text `== 5` can compare a string with `"5"` or an integer with
`5`. Use `"== ''"` to compare with the empty string. Operands are single
tokens: quotes around the YAML expression don't turn it into a general
expression evaluator. There are no variable references or multi-word
string operands.

The symmetry is visible in Go:

| | [Predicate](../pkg/fsm/predicate.go) | [Assignment](../pkg/fsm/assignment.go) |
|---|---|---|
| Holds | Operator and typed operand | Operation and typed operand |
| Checked at construction | `Validate(kind)` | `Validate(kind)` |
| Evaluated at execution | `Evaluate(value) bool` | `Apply(value) Value` |

For example, the [campsite](../data/adventure-4.yaml) has this rule:

```yaml
eat_rations:
  text: Eat a day's rations by the campfire (restore up to 2 health)
  target: campsite
  result: You warm the cheese over the embers and eat it with the dried apples. You feel stronger.
  guard:
    rations: ">= 1"
    health: "< 12"
  set:
    rations: "-= 1"
    health: "+= 2"
```

Both conditions must hold. At 11 health, the action consumes one ration
and restores one point. At 12 it isn't offered. **The guard determines
eligibility; the bounds constrain the result.** Clamping alone would let
the player waste food at full health or spend money they didn't have.

Each assignment reads only its own current value and a constant. There is
at most one assignment per key in a transition. Consequently, the order
in which Go visits the assignment map cannot affect the result. That
property becomes important if we later allow one variable to read another.

### What we gave up

The Phase 3 list `torch: ["none", "held_unlit"]` was an explicit allowlist.
Phase 4 uses `torch: "!= lit"` for the unsuccessful cave attempt and
`torch: "== lit"` for entry. The two guards cover all current values, but
an exclusion will also match a new value added later. Arbitrary membership
and two comparisons on the same key aren't expressible directly.

## 5. Automatic transitions

Health can reach zero in several places. Repeating a death check on every
attack and descent would scatter one rule across the graph. Checking it
in the clients would break the separation we set out to test.

Instead, the definition contains an ordered list of global transitions.
Here are two of the three rules, omitting the equivalent centipede reward:

```yaml
automatic:
  - guard:
      goblin_health: "== 0"
      goblin_coin: "== ''"
    set:
      gold: "+= 1"
      goblin_coin: "= found"
  - guard:
      health: "== 0"
    target: death
```

Both use the same `Transition` type as an ordinary choice. An event
requires a target. An automatic rule may instead have assignments only,
in which case it leaves the control state alone.

```mermaid
flowchart TD
    E["Execute event ID"] --> G{"Defined and enabled?"}
    G -->|No| R["Reject without changes"]
    G -->|Yes| T["Apply assignments and move to event target"]
    T --> A{"Another automatic rule?"}
    A -->|Yes| P{"Guard matches latest memory?"}
    P -->|No| A
    P -->|Yes| S["Apply assignments and any target"]
    S --> A
    A -->|No| F["Return success in the final configuration"]
```

The [runtime](../pkg/fsm/fsm.go) makes **one pass in declaration order**
after every successful event, including a self-transition or a move that
writes nothing. It does not run the pass at startup, on a rejected event
or when rendering a screen. Automatic rules are never menu choices.

Each rule sees the changes made so far. A redirect does **not** stop the
pass. If multiple rules move the machine, the last matching target wins.
Earlier rules are not revisited. A list gives this ordering a defined
meaning; a Go map would not.

The goblin reward illustrates why *once per event* and *once per game*
are different. Its health stays at zero. Without the `goblin_coin` flag,
every subsequent choice would award another coin. On a mutually fatal
strike, the reward can be credited and the last rule still sends the
machine to `death`. There is no intermediate screen.

## 6. Observability without moving the rules

Phase 3 exposed the control state and enabled events. That was enough
to make a key disappear. It wasn't enough to show a changing quantity
independently of a choice.

### Why introduce labels?

Imagine returning to the same campsite with the same choices, first with
eleven health points and then with two. If all the player sees is the
location and the menu, those situations can look identical. Yet the
decision to spend a ration is quite different. We wanted to make that
difference visible without making the player keep a tally or teaching
each client what `health` means.

We could have printed the entire memory map. That would also reveal
implementation details such as `goblin_coin` and give away information
the author might want to withhold. Hardcoding a status panel for this
particular adventure in both clients would have the opposite problem:
every new variable we wanted to show would require a change to Go.

A **memory label** is the author's declaration that a particular variable
belongs on the player's screen, together with the name to display. It
answers two questions with one entry: *should the player see this value,
and what should we call it?* The default is hidden.

```yaml
memory:
  strings:
    pickaxe: ""
    cliff_coins: ""
  integers:
    gold: { initial: 0, min: 0, max: 100 }
  labels:
    pickaxe: Pickaxe
    gold: Gold Coins
```

The left side is the **memory key** used by the rules. The right side
is the **human-readable label**. After taking the pickaxe and searching
the rocks, this example would show `Pickaxe: held` and `Gold Coins: 2`.
The same search also sets `cliff_coins` to `found`. That value still
prevents a second pickup, but it has no label so it stays off the screen.
Removing `gold: Gold Coins` would hide the balance without changing a
single purchase rule.

Our first idea was to put `label` inside each integer declaration. That
worked for integers, which already had several fields. Adding a label to
a string would have meant turning `pickaxe: ""` into an object or
supporting two YAML shapes for the same type. A separate `memory.labels`
mapping keeps the scalar form and gives both types the same visibility
rule. We don't need a `visible` flag or a third compiler output.

### From a declaration to a live value

The [compiler](../pkg/adventure/compiler.go) checks that each labelled
key exists and the label isn't empty. It puts the key-to-label mapping
in the [string store](../pkg/adventure/string_store.go), **not the current
value**. The display name is fixed for the adventure; the value belongs
to one playthrough.

```text
At compile time:   memory.labels.gold  ->  "Gold Coins" in the string store
At screen time:    machine.Get("gold") ->  2 in the current configuration
For either client: screen.Labels       ->  {"Gold Coins": "2", "Pickaxe": "held"}
```

`BuildScreen` reads the values afresh each turn, formats integers as
decimal strings and leaves strings as written. Use distinct display names:
the screen map is keyed by label, so two identical labels would compete
for the same entry. Hiding a value is a presentation choice, not an
access restriction on the machine.

`Get(key)` returns a copy of the value and a presence flag. There is no
public setter. The machine treats every variable alike; it never receives
the presentation labels. The [shared turn logic](../pkg/adventure/game.go)
reads only the labelled keys for display. Eleven of the demo's eighteen
variables are labelled. Enemy health and one-time reward flags stay hidden.

The [CLI](../cmd/cli/screen.tmpl) and [web client](../cmd/web/screen.html)
render the same screen. Choices and descriptions come from one sorted
list of enabled IDs. The result comes from the selected event in the
**source** state. The scene, labels and ending status come from the
**final** configuration, after automatic transitions.

The [map generator](../cmd/map/graph.go) takes another view of the same
definition. It compiles the adventure to check it, then draws all authored
player choices, including those currently disabled. There are 52 arrows
between states and 30 local actions. It doesn't expand memory or draw
global rules. That's why `death` can look disconnected on the map even
though it is reachable in play.

## 7. How much behaviour is in the file?

| Measure | [Phase 1](phase-1.md) | [Phase 2](phase-2.md) | [Phase 3](phase-3.md) | [Phase 4](../data/adventure-4.yaml) |
|---|---:|---:|---:|---:|
| Control states | 6 | 6 | 14 | 25 |
| Player transitions | 9 | 11 | 43 | 82 |
| Distinct player event IDs | 8 | 10 | 38 | 75 |
| Global automatic rules | 0 | 0 | 0 | 3 |
| Memory keys | 0 | 1 | 9 | 18 |
| Reachable configurations | 6 | 11 | 1,260 | **4,406,656** |
| Terminal control states | 2 | 2 | 1 | 2 |

The final definition has thirteen string variables and five integers.
Multiplying the individual domain sizes by the number of control states
gives a loose upper bound:

```text
25 × 2⁹ × 3⁴ × 13 × 101 × 101 × 6 × 9 = 7,424,630,553,600
```

Most combinations cannot occur. For example, gold and rations are each
bounded at 100, but there are only eight coins to find or earn in total.
Neither variable ever exceeds eight. The EFSM saves the author from
enumerating combinations; it doesn't remove the cost of analysing them.

### Checking the count

As in Phase 3, we performed a one-off breadth-first exploration. We
compiled the adventure, identified configurations by the control state
and **all** memory values in fixed key order, and followed each enabled
event using the real `Execute`. A temporary Go build overlay let the
explorer restore a configuration before trying its next choice. No
snapshot or mutation API was added to the package.

One edge represents one player event and its entire automatic pass.
We counted edges even when they led to a previously seen configuration.
The previous result and the route taken aren't part of the configuration.

We found **10,924,417 enabled edges**. Every authored state and player
transition was reachable. There were no non-terminal deadlocks. Following
the edges backwards from both endings showed that every configuration had
a path to at least one ending. That doesn't guarantee termination: a
player can still loop indefinitely.

### A brief lesson from balancing

In the first playable draft, every win required buying the sword even
though no victory guard mentioned it. With ten health, the unavoidable
travel and pickaxe fights cost exactly ten. The player died on the last
blow. Changing the starting health, travel costs, rewards and use of
rations **in YAML alone** made the sword optional. The shortest win now
skips the shop entirely.

This also exposed the difference between a **deadlock** and an **unwinnable
position**. The latter still offers choices. Of 4,377,415 non-terminal
configurations, 89,891 have no path to victory. That's a property of the
graph, not an estimate of a player's chance of losing.

## 8. Reproduce the findings (spoilers)

<details>
<summary>Verified CLI inputs for both endings</summary>

The following are manual playthroughs, not tests tied to a particular
story. Run each in a fresh CLI. Numbers refer to the `v0.4.0` menus.

**Shortest win, 49 choices.** Take the silver key, branch and pickaxe.
Get the map and light the torch in one trip to the ruins. Fight both
creatures with the pickaxe. Place the emerald first, then the ruby.
The final screen shows **Balance Restored**, 3 health and 2 gold.

```sh
printf '%s\n' \
  1 1 1 2 1 3 3 2  3 1 1 \
  2 1 1 1 2 1 1 1 2 2 2 2 \
  2 3 1 1 1 2 1 1 4 1 3 \
  1 1 4 4 1 1 1 1 2 1 2 2 2 2 4 | make cli
```

**Sword route, 60 choices.** The pearl and the goblin's automatic reward
pay for the sword. Place the ruby first. Finish with 5 health and 1 gold.

```sh
printf '%s\n' \
  1 1 1 2 1 3 3 2  3 1 1 \
  2 1 1 1 2 1 1 1 2 2 2 2 \
  2 2 3 3 2 1 1 1 2 1 1 4 1 3 \
  3 2 1 1 3 2 1 2 2 1 \
  1 1 4 4 1 1 2 1 2 2 3 2 4 | make cli
```

**Automatic ending, 25 choices.** Go to the cliffs and climb up and down
twelve times. The last descent leads directly to `death` with the result
of the descent, zero health and no further prompt.

```sh
printf '%s\n' 2  1 2 1 2 1 2 1 2 1 2 1 2  1 2 1 2 1 2 1 2 1 2 1 2 | make cli
```

</details>

The automated suite uses small, self-contained definitions. It checks
functionality independently of the changing adventure.

```sh
go test -count=1 -cover ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
```

All passed. Statement coverage was 78.8% for `pkg/fsm`, 76.5% for
`pkg/adventure` and 67.3% for `cmd/map`. The CLI and web client have no
dedicated automated tests.

## 9. The next limit is the operand

The centipede example at the start works, but we wrote it three times:
once each for bare hands, a pickaxe and a sword. The goblin needs another
three events. Each set of guards selects the strongest available weapon.
The player sees one attack choice, the author maintains six definitions,
and each exchange is entirely predictable.

Two different limitations meet at the same place in the design:

- **Repetition.** `giant_centipede_health: "-= player_power"` would let
  one rule read another variable. Today the compiler expects an integer
  literal. With references, we would also have to define which value is
  read if the same transition writes `player_power`.
- **Predictability.** A bounded external input could vary the damage.
  Supplying the roll as part of the input would keep execution deterministic
  given that input, and make a run replayable. Building or refreshing a
  menu must not consume a roll.

**Phase 4 ends here.** The machine understands types, comparisons,
assignments and ordered consequences. It still knows nothing about
weapons, shops, wounds or winning. Whether a richer operand model can
reduce repetition and introduce uncertainty without turning the adventure
language into a scripting language is a question for a possible Phase 5.

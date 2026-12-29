# FSM Quest - Phase 5: An expression-driven EFSM

**24 December 2026 | Go prototype v0.5.0 | Demo: The Forgotten Kingdom V**

The measurements in this report describe the [v0.5.0 adventure](https://github.com/benc-uk/fsm-quest/blob/v0.5.0/data/adventure-5.yaml).
The [current demo](../data/adventure-5.yaml) adds one bounded integer and
one self-transition for a third opponent. Each attack now uses two independent
draws: one for the player's strike and one for the opponent's 1-2 damage.
Each `let` expression caps the loss at the remaining health so the result reports
the actual change. The [verified routes](#verified-routes-spoilers) below
use these rules.

**Version note:** This report uses the v0.5.0 `guard_expr` spelling and
`Execute` return type. The [current API](../README.md#where-the-rules-live)
uses `guard` and returns the `let` results in `ExecutionResult.LetResults`
alongside the indices of fired automatic rules in `Automatics`.

How can a transition **compute a value once**, use it to change several
variables and tell the caller what happened, without teaching the machine
what any of those variables mean?

[Phase 4](phase-4.md#9-the-next-limit-is-the-operand) ended with six
attack events. There were two opponents and three ways to attack each.
The player saw one choice. The author had to write all six because an
assignment could subtract a literal but couldn't read another variable.
The result was also entirely predictable.

Here is the rule for one opponent in the original Phase 5 release,
with the longer description and result shortened:

```yaml
attack:
  text: Strike the goblin
  target: cave_stream
  guard_expr: "goblin_health > 0"
  let:
    damage: "min(goblin_health, player_atk + d4())"
  set:
    goblin_health: "goblin_health - damage"
    health: "health - 1"
    gold: "gold + (damage == goblin_health ? 1 : 0)"
  result: "You strike the goblin for {damage} damage."
```

Suppose the opponent has 3 points left, `player_atk` is 2 and the die
comes up 4. The potential hit is 6, but the actual loss is **3**. The
assignment subtracts 3, the reward compares 3 with the **old** value of
3 and the result reports 3. Reading the new value would miss the reward.
Rolling again in the narrative could describe an entirely different turn.

The solution was to separate **eligibility**, **calculation**, **persistent
change** and **observation**. The Go runtime still has no notion of an
opponent, weapon, reward or even a player.

## 1. What changed in the machine?

| | Phase 4 | Phase 5 |
|---|---|---|
| Persistent memory | Strings and bounded integers | Explicit string domains and bounded integers |
| Guard | One literal comparison per key, ANDed | One boolean expression over memory |
| Assignment | A literal, increment or decrement | An expression per destination, evaluated simultaneously |
| Intermediate values | Another memory key or repeated rules | Independent, typed `let` results |
| Variability | At most one successor for an enabled event | A set of possible successors when a rule draws a value |
| Output of `Execute` | Success flag | `let` results and success flag |
| Presentation | Static prose and flat labels | Expressions in prose and grouped labels |

A **configuration** is still the pair `(q, m)` of control state and
memory. The enabling question is still a function of that pair and an
event ID. The difference is in the step that follows:

```text
enabled(q, m, event)               -> yes or no
step(q, m, event, draws)           -> (q', m', letResults) or failure
next persistent configuration      = (q', m')
```

`draws` here means the outcomes of the random calls in this step. It
isn't a new argument to `Execute`. The runtime draws internally. If we
know only the current configuration and the event, there may now be
several possible next configurations. If we also know the value returned
at each random call, we can explain the particular outcome.

The distinction matters even when nothing moves. At the cliffs, the
search is a self-transition. There are three possible new balances,
but the same choice disappears in every case.

```sh
printf '%s\n' 2 4 2 2 4 | make cli
```

The result reports one, two or three coins. After leaving and returning,
the balance persists, the clue has gone and the final `4` is rejected.
Refreshing a menu never consumes a draw.

## 2. From source text to a running machine

```mermaid
flowchart TD
    YAML["One YAML document"] --> Parse["ParseYAML"]
    Parse --> Compile["Adventure compiler"]
    Compile -->|"Declared memory, expanded once, rule source"| Def["fsm.Definition"]
    Compile -->|"Prose, label groups, authored key names"| Store["StringStore"]
    Def --> Build["NewFSM: check graph and domains, compile Expr"]
    Build --> FSM["Running EFSM"]
    FSM -->|"Current, Events, Get"| View["BuildView"]
    Store --> View
    View --> Clients["CLI and web"]
    Clients -->|"Event ID"| Choice["ExecuteChoice"]
    Choice -->|"Execute"| FSM
    FSM -->|"let results on success"| Result["Interpolate source result with final memory"]
    Store --> Result
    Result --> View
```

The [parser](../pkg/adventure/parser.go) still reads a single YAML
document with strict field checking. The [compiler](../pkg/adventure/compiler.go)
combines both kinds of memory in one namespace. It collects the words
and labels separately and expands adventure shorthand. It no longer has
to recognise operators or parse operands.

The [FSM constructor](../pkg/fsm/definition.go) accepts Go
`TransitionDefinition` values containing source expressions. It checks
the graph and compiles them into `Transition` values containing
[Expr](https://expr-lang.org/docs/language-definition) programs. This
happens for **every** rule, even one behind a false guard. An application
using the Go package directly gets the same expression semantics without
having to use the adventure compiler or YAML.

### Explicit domains

```yaml
memory:
  strings:
    torch: {initial: none, values: [none, unlit, lit]}
  integers:
    health: {initial: 12, min: 0, max: 12}
  labels:
    stats: {health: Health}
    inventory: {torch: Torch}
```

In Phase 4 we could inspect every literal assigned to a string. That no
longer tells us its possible values: an assignment can read a different
string or construct a new one. A [string variable](../pkg/fsm/value.go)
now declares a non-empty domain containing its initial value. Copying a
string from another variable can type-check perfectly and still produce
a value outside the destination's domain. That rejects the turn.

Integer declarations require integral `min <= initial <= max`. Integer
writes clamp to those inclusive bounds. This is deliberately different
from rejecting an unknown string: there is a nearest end of a numeric
interval, but no obvious nearest valid name.

Memory stays private. Construction copies the allowed-value slices, as
does `Get(key)` on readback. A caller cannot widen a domain by editing
the slice it supplied or received.

### A different environment for each question

| Expression | Reads | Expected result |
|---|---|---|
| Event or automatic `guard_expr` | Current memory | Boolean; omitted means true |
| Event `let` | Pre-event memory and random helpers | Inferred `int`, `float64`, `string` or `bool` |
| Event `set` | Pre-event memory, `let` results and random helpers | Type of the destination |
| Automatic `set` | Memory at the start of that rule and random helpers | Type of the destination |

The machine enables five Expr built-ins: `min`, `max`, `abs`, `hasPrefix`
and `hasSuffix`. The random helpers are inclusive `rand(low, high)` and
`d4()`, `d6()`, `d8()`, `d10()`, `d12()`, `d20()` and `d100()`. Their
names and the enabled built-ins are reserved. A guard cannot roll a die.

`let` is a map, not a sequence of instructions. A `let` name cannot shadow
memory or a function. Its expression cannot read another `let` result.
The compiler supplies the assignment compiler with a zero value of each
expression's inferred type. It doesn't execute the program to find out
its type. That would consume a roll before play even began.

### `once` is shorthand, not a new kind of transition

The compiler turns `once: true` into a private integer in `[0, 1]`,
an extra guard and an extra write. The purse uses the equivalent of:

```yaml
guard_expr: '$env["__once__cliff_base.search_rocks"] == 0'
set:
  __once__cliff_base.search_rocks: "1"
  gold: "gold + coins"
```

An existing guard is parenthesised and ANDed with the new check. The
flag participates in the same commit as the reward. Automatic rules can
also use `once`, with an index in the generated name. An empty automatic
rule isn't made valid by the generated assignment.

Generated keys are real memory for analysis, but aren't included in the
authored key list used for narrative. The prefix is a convention, not
an access-control mechanism. An author who knows a generated key can
reference it in a machine expression.

## 3. A turn is one transaction

The [runtime](../pkg/fsm/fsm.go) does the following:

1. Resolve the event in the current state and check the same guard as
   `Events()`. An unknown event, false guard or guard error rejects it.
2. Evaluate each `let` expression once. Evaluate every assignment against
   the same pre-event memory and `let` results, writing to a fresh memory map.
3. Move to the authored target on a working copy of the machine.
4. Visit each global automatic rule **once, in declaration order**.
   A false guard skips that rule. A matching rule sees earlier writes,
   makes its own simultaneous assignments and may redirect. A redirect
   does not restart or stop the pass. The last matching target wins.
5. Commit state and memory and return the original event's `let` results.

For example, `set: {a: "b", b: "a"}` swaps two compatible values. It
doesn't matter which key Go visits first. Two calls to `d6()` are still
two draws. Capture one draw in `let` when the values have to agree.

No automatic rules run at startup, on a rejected choice or while
rendering. They cannot declare `let` or read the event's `let` results.
The demo now needs only one global rule:

```yaml
automatic:
  - guard_expr: "health == 0"
    target: death
```

An error evaluating a `let` expression, assignment or automatic guard discards the
whole working copy. The v0.5.0 caller gets `nil, false`, not partial `let` results
or an intermediate state. The review caught a case where an automatic
guard error was treated like a false condition. A [regression test](../pkg/fsm/memory_test.go)
now checks that an error after an earlier rule has written memory undoes
both that write and the original event.

This also qualifies an old guarantee. **Enabled means the guard passed.**
It doesn't prove that every possible calculation will succeed. Evaluating
the assignments speculatively to build a menu would consume random values
and still wouldn't prove that the next draw would be valid.

## 4. What the caller can observe

The [shared turn logic](../pkg/adventure/game.go) remembers the source
state and selected event. After successful execution it retrieves their
`result` and [interpolates](../pkg/adventure/interpolation.go) expressions
inside braces using final memory and the returned `let` results. The source
selects **which sentence** to show. The outcome supplies **what it says**.

State text, choice text and enabled descriptions can also read authored
memory, but not a previous event's `let` results. Titles remain literal
in v0.5.0. In the demo, the ruby choice changes from examination to
extraction when a tool is available. The rule still decides whether the
ruby changes hands.

`BuildView` reads the enabled IDs once. It puts moves before local actions,
sorting each group by ID before numbering. A move means the authored
target differs from the source, not that a later automatic rule will
necessarily take the player there.

Labels are an independent projection. Eleven values are labelled: two
under `stats` and nine under `inventory`. The compiler rejects blank or
duplicate display names in a group, since a view keyed by that name
would lose one of the values. The same name can appear in another group.
The clients hide `none` and `0` only in `inventory`. They don't infer
ownership from other values such as `sold` or `placed`. The CLI uses one
inventory line; the browser uses a collapsible section. There is no
inventory type in the machine or the YAML schema.

### One machine per playthrough, two different maps

The [web server](../cmd/web/main.go) associates a machine, string store
and journey with a random HTTP-only [session cookie](../cmd/web/session.go).
Tabs sharing the cookie share a game. The registry handles expiry; a
per-session lock protects execution, journey updates and view construction.
Rendering happens after unlocking. A restart resets only that session.
Sessions expire after two hours idle and don't survive a server restart.
Logs identify creation and restart by process-local numbers, not cookies.

The [author map](../cmd/map/graph.go) shows 52 directed routes and 24
local actions, including disabled ones. It shows the authored expressions,
not expanded configurations or automatic rules. The [player map](../cmd/web/map.go)
only sends visited titles, directed paths actually taken and the current
index. It records the final state after redirects. Picking up a branch
adds no route. A fatal descent adds a route to the ending rather than
to the intended destination. Neither map is part of EFSM memory.

## 5. Fewer rules, more reachable configurations

| Measure | [Phase 4](../data/adventure-4.yaml) | [Phase 5](https://github.com/benc-uk/fsm-quest/blob/v0.5.0/data/adventure-5.yaml) |
|---|---:|---:|
| Control states | 25 | 25 |
| Player transitions | 82 | 76 |
| Distinct player event IDs | 75 | 71 |
| Between-state choices | 52 | 52 |
| Self-transitions | 30 | 24 |
| Global automatic rules | 3 | 1 |
| Authored strings / integers | 13 / 5 | 9 / 6 |
| Generated one-use flags | 0 | 2 |
| Terminal states | 2 | 2 |
| Reachable configurations | 4,406,656 | **9,207,083** |
| Enabled configuration/event pairs | 10,924,417 | **22,989,616** |

All six removed choices were local. Six attacks became two. Trying and
opening the trapdoor became one event, as did examining and extracting
the ruby. The attacks now award gold on the killing blow, so two global
reward rules disappeared. There are 27 authored player guards, 33 writes
across 22 events and five `let` expressions. These capture the two attack
rolls, two opportunities to eat and the purse reward.

Five two-valued strings, four three-valued strings, six integer intervals,
two generated bits and the control state give this loose upper bound:

```text
25 × 2⁵ × 3⁴ × 13 × 101 × 101 × 8 × 10 × 4 × 2² = 10,999,452,672,000
```

Most combinations are impossible. For example, gold and rations each
have an upper bound of 100 but at most nine coins can be earned. The
number of reachable configurations more than doubled, but the graph,
domains and rewards all changed. We can't attribute that increase to
randomness alone.

### Counting possible outcomes, not sampling playthroughs

Following one execution of each enabled event, as in Phase 4, could now
miss entire branches. For this release we used a one-off breadth-first
exploration outside the repository:

1. Identify each configuration by its state and **all 17** persistent
   values in fixed key order, including both `once` flags. Exclude the
   last result text, `let` results, session and journey.
2. Each random event in this particular definition has **one** draw.
   Compile variants replacing the draw with each possible integer: 1-4
   for `d4()` or 1-3 for `rand(1, 3)`. At each step try every applicable
   variant independently. This allows a different roll at every visit.
3. Use a temporary Go build overlay to restore configurations. Run the
   compiled guard and the real `Execute`, including the automatic pass.
   Cache changes by source event and the values it reads or writes,
   including the death rule's dependency on health. Check the encoding
   round trip and spot-check cached results against direct execution.
4. Queue unseen configurations and retain incoming edges for a backwards
   search from the endings. Count a distinct successor once **per source
   and event**, even when several die faces lead to it.

| Phase 5 observation | Count |
|---|---:|
| Enabled pairs with more than one distinct successor | 905,444 |
| Outcomes counting each possible roll separately | 25,818,637 |
| Edges after merging equivalent outcomes of the same event | 24,859,632 |
| Configurations ending in `victory` / `death` | 3,326 / 41,588 |
| Non-terminal configurations | 9,162,169 |
| Non-terminal deadlocks | **0** |
| Non-terminal configurations with no path to victory | **107,158** |

The difference between rolls and edges is observable in a simple case.
At 11 health, all three recovery rolls lead to 12. At 9 health, they
lead to three different configurations. Counting each distinct successor
equally would therefore give the wrong probabilities in general.

All 25 states and all 76 player transitions were reached. Every
non-terminal configuration had some path to an ending. That doesn't
mean the player must finish or can always win. A path to victory can
depend on favourable rolls; a lack of any such path is different from
having no choices. These are reachability results, not win rates.

The shortest possible victory was **46 choices** and the shortest death
was **25**. These counts apply to this definition under the possible-draw
model. The exploration was not a general Expr analyser, an enumeration
of Go's random generator state or a new public snapshot API.

## 6. Verification

From the repository root with the toolchain in [go.mod](../go.mod):

```sh
go test -count=1 -cover ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
```

All passed. Statement coverage was 87.0% for `pkg/fsm`, 89.7% for
`pkg/adventure`, 80.3% for `cmd/web` and 67.3% for `cmd/map`. The CLI
has no dedicated automated tests. Tests use small, unrelated definitions;
the following checks used the actual demo.

- The CLI rejected cave entry with no torch or an unlit branch and
  admitted the lit torch at 11 health. We checked the locked and unlocked
  trapdoor, both failed forest routes without a map, persistent pickups,
  both one-time rewards and capped recovery from 11 to 12 at both fires.
- In the browser we checked movement, an open inventory across a pickup,
  the visited-only map, a fatal redirect, cancellation and confirmation
  of restart. One session restarted with an empty route list while the
  other retained its branch, location and path.
- We generated the full map and checked the purse's one-use restriction,
  `let` expression and assignment in the browser.

### Verified routes (spoilers)

<details>
<summary>Two winning routes and the automatic ending</summary>

Start each route with a fresh `make cli`. Enter the numbers one at a
time. **Stop attacking when the choice disappears**: after a killing
blow the same number may mean something else. Opponents deal damage
even on the last strike. Neither route uses rations, so bad rolls can
be fatal. You can retreat to eat at the campsite or the watchtower fire
without resetting an opponent's health.

**Reach the Watchtower Cellar.** Both routes collect the key and branch.
Choose one route and follow its numbers to the cellar:

- **Pickaxe, emerald first:** `1 1 1 2 1 2 3 2   3 3 1   2 1 1 1 2 1`
- **Purse, then sword, ruby first:** `1 1 1 2 1 2 3 2   2 4 1 1 1 2 1`

Choose `2` while it says **Strike the spider**. When it changes to
**Take the forest map**, enter `2 1 2 3 2 2` to take the map, light the
torch and descend the cliffs.

**Reach the Underground Stream:**

- **Pickaxe:** Enter `2 3`.
- **Sword:** Enter `2 2 3   3 1 1 1 3   3 2 1 1` to collect the pearl and
  reach the store. Choose **Sell the freshwater pearl** (`4` if the purse
  and spider gave you 4 gold, otherwise `3`). Enter `3 1 2 2 3 1   2 2 3`
  to buy the sword, collect the pickaxe and return to the cave. The
  pickaxe's `max(player_atk, 2)` preserves the sword's 4.

**Continue either route:**

1. Choose `4` while it says **Strike the goblin**.
2. Enter `2 2 1 4 1 3 1 1 4 4` to extract the ruby and reach the den.
3. Choose `2` while it says **Strike the centipede**.
4. Enter `2 1 3 2` to take the emerald and reach the shrine.
5. Enter `4 4 4` for emerald first or `5 4 4` for ruby first.

Both ended at **Balance Restored** with 3 health left. Our pickaxe run
took 47 choices and finished with 3 gold. Our sword run took 64 choices
and finished with 4 gold. The centipede cost us 2 health then 1 on the
pickaxe run, and 1 then 2 on the sword run. These are observations,
not fixed expectations.

**Automatic death.** Climb and descend twelve times. The last result
describes the descent, but the final state is **Death**, with zero health
and no further prompt.

```sh
printf '%s\n' 2  1 2 1 2 1 2 1 2 1 2 1 2  1 2 1 2 1 2 1 2 1 2 1 2 | make cli
```

</details>

## 7. Compatibility and limits

- **Breaking format and API.** Replace scalar string declarations with
  `initial` and `values`, flat labels with groups and `guard` maps with
  `guard_expr`. Write `health: "health - 1"` rather than `"-= 1"` and
  `torch: "'lit'"` rather than `"= lit"`. Go callers supply
  `TransitionDefinition`, receive `(letResults, ok)` from `Execute` and use
  `View` / `BuildView`. For the old format use the
  [v0.4.0 sources](https://github.com/benc-uk/fsm-quest/tree/v0.4.0).
- **No deterministic replay.** Draws use Go's process-wide `math/rand`.
  There is no per-machine seed, recorded input stream or guaranteed
  evaluation order between map entries. Failed turns restore memory,
  not consumed draws. A list of event IDs alone isn't a replay log.
- **Bounded storage is not checked arithmetic.** Expr truncates fractional
  integer assignments toward zero before clamping (`-1.7` becomes `-1`).
  Intermediate integer arithmetic can overflow before the bounds apply.
  A random interval must be ordered and its inclusive width fit an `int`.
- **Prose isn't validated like a transition.** Placeholders compile at
  render time in a separate Expr environment. They don't get the random
  helpers or `now()`, but do not share the machine's built-in allowlist.
  Nested braces aren't supported. A bad expression is logged and left
  visible; it doesn't undo a completed turn.

Phase 5 answered the question about operands. The author can now express
a relationship between variables once, introduce uncertainty and report
the actual outcome. The cost is that checking a menu, executing a turn
and exploring every possible successor are now three different tasks.

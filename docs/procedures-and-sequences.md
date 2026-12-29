# Procedures and sequences: making interactive encounters easier to author

**27 December 2026 | Design proposal and implementation handoff, not a released format**

The EFSM can already run a fight. The problem is that a scene author has to
program the call, return, progress counter and revisit rules. **Can the
adventure compiler generate that bookkeeping from a finite list of calls?**
Keep the rules of combat in YAML. Neither the Go machine nor either client
should know what a fight, a wound or a win is.

Start with [the current baseline](#where-the-work-stopped).
The [implementation plan](#implementation-plan) is staged; the
syntax below is for discussion. No procedure API or Phase 6 design has been
agreed. Confirm the first slice before implementing it.

## What the scene author should write

One encounter and a compulsory pair, both using the same procedure.
These are **proposed** fragments of [The Bell Below](../data/adventure-6.yaml).

```yaml
states:
  seabed:
    title: The Sunken Village
    events:
      fight_drowned:
        text: Fight the drowned guard
        call: combat
        with: { name: Drowned Guard, skill: 2, hp: 10 }
        target: village_wreck

  ruined_church:
    title: The Ruined Church
    text: Only the walls of the old church remain.
    before:
      once: true
      text: Fight the fishmen
      description: Two fishmen bar the way. They attack one at a time.
      sequence:
        - call: combat
          with: { name: Fishman 1, skill: 3, hp: 8 }
        - call: combat
          with: { name: Fishman 2, skill: 3, hp: 5 }
    events:
      explore_nook:
        text: Explore the nook
        target: ruined_church_nook
      return_to_village:
        text: Return to the village wreck
        target: village_wreck
```

The village and nook **always** point at `ruined_church`. Neither needs to
know if the church has been cleared. Adding a third opponent should take
one more list entry, not changes to guards, destinations or the round rules.

| Point in the sequence | What the player sees |
|---|---|
| First arrival | The church, the encounter description and one local action to start it. No exploration yet. |
| During a round | Roll, then see the strengths before deciding whether to spend Luck. A draw needs no wound decision. |
| First opponent defeated | Final damage and the **first** opponent's defeat message, then the **second** opponent's fresh stats. No "Continue" prompt. |
| Last opponent defeated | Final damage, defeat message and the church's ordinary choices on the same turn. |
| Revisit from village or nook | Ordinary choices immediately. No encounter description or repeat fights. |
| Player defeated at either step | The authored failure ending. No success, next opponent or completion flag. |

`before` here means **gate the ordinary local choices**, not "run code when
rendering a state". The proposed first version keeps the explicit start
action so it also works at startup, on redirects and on refresh. Shared
actions still follow their own guards. Fully automatic entry without that
first action is a separate decision.

## What the procedure author should write

Use a top-level `procs` map, analogous to `shared` but extending a **state**
rather than an event. The procedure itself has a title, text and events;
it needs no separate `entry` pointing into `states`. A single state already
supports an interactive loop with many turns. Keep multi-state procedures
out of the first version.

This sketch shows the preferred **explicit scope** option. It illustrates
the roll and exits, not the entire round; retain the existing `accept` and
`test_luck` events when migrating.

```yaml
procs:
  combat:
    params:
      strings:
        name: {}  # Proposed: derive the finite domain from literal arguments
      integers:
        skill: { min: 0, max: 100 }
        hp: { min: 0, max: 100 }
    memory:
      integers:
        player_attack: { initial: 0, min: 0, max: 24 }
        foe_attack: { initial: 0, min: 0, max: 112 }
    title: "Combat - {proc.name}"
    text: "Skill: {proc.skill}   Stamina: {proc.hp}"
    events:
      attack:
        text: Roll both attack strengths
        guard: "proc.hp > 0 and stamina > 0 and proc.player_attack == proc.foe_attack"
        set:
          proc.player_attack: "skill + d6() + d6()"
          proc.foe_attack: "proc.skill + d6() + d6()"
    automatic:
      - guard: "stamina == 0"
        target: combat_defeat
      - guard: "proc.hp == 0 and stamina > 0"
        return: true
        result: "You have defeated {proc.name}!"
```

### Names, types and lifetimes

| Reference inside the procedure | Meaning |
|---|---|
| `skill`, `stamina`, `luck` | Ordinary global memory. Changes persist across calls. |
| `proc.name`, `proc.skill`, `proc.hp` | Required inputs copied by value on each call. Changing `proc.hp` changes this opponent, not the caller's argument. |
| `proc.player_attack`, `proc.foe_attack` | Private working memory. Reset on call, retained between choices, including inventory use. |
| `roll`, `damage` in `let` | One-turn `let` results. Available to the event's assignments and result text, not later decisions or automatic guards and assignments. |

**This is the main open design choice.** There are two separable problems:
how to return from a call and how to make its data private.

- **Smallest prototype:** `params: {name: combat_name, skill: combat_skill, hp: combat_hp}`
  maps caller names to ordinary declared global keys. The procedure still
  uses `combat_hp` etc. No new expression scope, but globals can leak and
  must be reset. A useful experiment for single calls, not a second syntax
  to support indefinitely.
- **Preferred author experience:** declare parameters and scratch memory
  on the procedure as above. Reserve `proc.` in its body. The compiler
  knows which declaration each name refers to; it allocates private,
  collision-checked keys. For example, `skill + proc.skill` could become
  `skill + __p17_skill`. The author never spells a generated key. Avoid
  implicit shadowing: it would be too easy to damage the wrong character.

Bind scoped reads in guards, `let`, `set`, scoped automatics **and** every
interpolated field, including titles and results. Bind `set` destinations
too. Use parsed Expr identifiers/member access or a typed environment,
not string replacement inside arbitrary prose or quoted expressions.
[Interpolation](../pkg/adventure/interpolation.go) reads memory keys and
supplied `let` results; it needs the owning procedure's bindings
even after a redirect. Do not expose all private memory to every template.

Propose literal, typed `with` arguments first, so `name: Fishman` doesn't
need nested Expr quotes. Validate required/unknown arguments, types, integer
bounds and string domains at compile time. Either infer string domains from
the finite set of literal calls or require explicit `values` initially;
never introduce unbounded strings. Private slots still need valid initial
values before invocation. Ordinary `set` remains Expr. Defer calculated
arguments until there is an explicit syntax and a timing rule for them.

## Control flow and completion

1. **Call.** A normal event may invoke `call` or `sequence`, never both.
   Bind inputs and reset scratch once, then enter the first step. An omitted
   target on an ordinary procedure action stays there. A call's `target`
   instead describes **where to resume on success**, defaulting to the
   enclosing state. Start with literal continuations.
2. **Return.** Prefer scoped `automatic` rules over a separate
   `complete_when`. An enabled `return: true` completes the current step;
   a direct exit such as `target: combat_defeat` abandons the sequence.
   Reject `return` outside a procedure or combined with a target. A rule
   that only writes memory doesn't return. No procedure-specific guard
   should fire in the village just because an old HP value is zero.
3. **Sequence.** Advance only on successful return. Initialise the next
   step without rolling, rerunning the automatic pass or consuming another
   choice. The last step resumes the caller or its specified destination.
   An event-level sequence is optional; `before` uses the same mechanism
   but blocks ordinary events until completion.
4. **Completion.** Track it per *use*, not per procedure or opponent name.
   Ordinary event `once` still means executed once. On a call or sequence,
   `once` must mean **completed successfully**. Do not apply the existing
   `applyOnce` at launch. For the first `before` prototype support the
   persistent `once: true` case only; define repeat-on-entry later.
5. **Failure.** A valid failure exit commits its effects but never marks
   success. A rejected event or invalid calculation commits nothing,
   including no progress or messages. Draws are not rewound. Keep all
   generated guards in the machine so stale choices are rejected too.

### One finite compilation strategy to evaluate

Expand the authored definitions in [the adventure compiler](../pkg/adventure/compiler.go)
before constructing the [ordinary FSM](../pkg/fsm/definition.go). Reuse
the existing transition validation, expression compilation and string store.
Do not implement a second turn loop in the clients.

- For a first implementation, generate a private state per static call site
  or sequence step, with literal return edges. The church needs two steps
  and one persistent completion bit. Its active step is already encoded
  by control state; don't add a global `more_combat` counter too.
- Give each step its own bindings. On the first victory, initialise step 2
  but preserve step 1's final values for its result. Otherwise "defeated
  Fishman 2" or even negative damage can appear on the first victory:
  the existing result expression reads **final** opponent HP. Distinct
  bindings avoid snapshots. Measure the extra states, keys and compiled
  expressions against the alternative of one shared state, a bounded
  continuation slot and captured result values.
- Automatics are global today, with **no current-state variable in Expr**.
  A compiler-only option is a private bounded active-step tag, maintained
  on every entry and exit. Gate generated rules on it. A handoff must not
  make the next step's rules eligible later in the same pass. For a linear
  sequence, emitting step groups in reverse step order achieves this while
  preserving declaration order *within* a step. An alternative is a generic
  source-state filter in the FSM; weigh that change before adding it.
- Specify precedence before coding. A candidate is existing global rules
  first, then the active step's rules. A global redirect out must cancel
  the active call, not be overwritten by a success return. Account for
  shared actions with explicit destinations too. Stop eligibility for a
  step on exit. Preserve existing ordered, single-pass behaviour for
  adventures without procedures.
- Keep generated IDs deterministic, private and out of authored `$states`,
  labels and public navigation. Reject collisions, invalid references,
  empty sequences, direct jumps into procedures and nested/recursive calls.
  Map errors back to scene, event, step and parameter. Don't mutate the
  parsed definition; web sessions may compile it repeatedly.

## Where the work stopped

Read [AGENTS.md](../AGENTS.md), [Phase 5](phase-5.md) and the
[original investigation](warlock-investigation.md). The handoff includes
changes made after `858261f` (shared inventory actions). Check
`git status --short` and `git diff` first. Preserve the author's edits.

- [FSM](../pkg/fsm/fsm.go): implicit self-targets, `$key` targets for events
  and automatics, and `ExecutionResult{LetResults, Automatics}`. A target reads
  memory **before its own assignments**. A victory rule can read the saved
  destination and clear it on the same turn. Fired indices are in order.
- [Compiler](../pkg/adventure/compiler.go) and [turn logic](../pkg/adventure/game.go):
  `$states` domain expansion, interpolated titles and combined event and
  automatic results. A single fight returned correctly with both damage
  and victory text in CLI runs **before** the `procs` sketch.
- The [procedure prototype](../pkg/adventure/procedures.go) uses `procs`,
  `call.proc`, `call.with`, `param.` and `return_guard`. Parameters reset
  on each call and persist between choices, unlike `let` results.
  The `proc.` and `sequence` examples above remain proposals.
- [Adventure 6](../data/adventure-6.yaml) is a **non-running design sketch**.
  The [strict parser](../pkg/adventure/parser.go) rejects the state-level
  `locals:` placeholder. Persistent state memory is a separate proposal,
  not another spelling of `let`. A `set` on the call runs at launch,
  so it cannot record whether the procedure eventually succeeded.

**Baseline on 27 December:** [FSM tests](../pkg/fsm/memory_test.go) check
ordered automatic indices and empty results on rollback. [Adventure tests](../pkg/adventure/compiler_test.go)
check that silent steps don't add blank lines. These tests use independent
definitions; passing them does not make the `procs` draft playable.

## Implementation plan

1. **Target-handling baseline.** The compiler expands `$states` anywhere in
   a string's allowed values without changing the parsed list. The same
   definition can be compiled for another session. A `$key` target requires
   a declared string key and reads its value before its own assignments.
   If it names no state, the whole turn is rejected, including earlier
   automatic redirects and results. The demo remains a non-running sketch.
2. **Prove one procedure with two independent callers.** Agree on the
   parameter model and exit ordering. Compile a minimal non-game example with
   a self-loop, scoped return and failure exit. Exercise both implicit
   and explicit continuations. Verify that shared actions don't restart
   the procedure, and that repeated calls reset scratch but not globals.
3. **Compose two steps.** Add ordered `sequence`, completion on last
   success and the `before` gate. Check independent completion for two
   uses of one definition. Test rejection, failure on either step, a
   shared action mid-step, competing redirects, final memory and message
   order. No automatic cascade or extra continuation prompt.
4. **Migrate the experiment and check presentation.** Move combat exits
   into the procedure. Replace all three old calls and remove obsolete
   bookkeeping. Restore normal character creation and initial values for
   the playable route. Check [menu classification](../pkg/adventure/game.go),
   [author map](../cmd/map/graph.go) and [player map](../cmd/web/map.go):
   both maps consult authored states, so generated states need an explicit
   mapping, not blank titles, fake destinations or leaked private IDs.
   Update author documentation and the agent guide for agreed semantics.
5. **Measure before extending.** Compare authored versus compiled states,
   events, hidden keys, rules, repeated assignments and forced prompts.
   Try a third opponent and an unrelated procedure. Record which other
   definitions an author must edit. Keep [Adventure 5](../data/adventure-5.yaml)
   as a compatibility check.

### Verification for the next session

From the repository root with [the specified Go toolchain](../go.mod):

```sh
go test -count=1 ./pkg/fsm ./pkg/adventure ./cmd/cli ./cmd/web ./cmd/map
make cli ADVENTURE=adventure-6.yaml
make web ADVENTURE=adventure-6.yaml
make map ADVENTURE=adventure-6.yaml
```

Use small inline definitions for automated tests, fixed draws or assertions
on relationships. Never load the demo or the book in tests. For the actual
story, play from fresh starts. Follow the live menu, not a fixed sequence
of numbers. Verify:

- Roll, reroll, choose Fortune, travel to the guard. Both strengths use
  Skill + two independent d6s. A tie deals nothing. A pending wound
  survives opening inventory and using a dose. Accept costs no Luck;
  testing compares against old Luck and spends one on either outcome.
  Outgoing damage is 2/4/1 and incoming 2/1/3 (normal/lucky/unlucky).
- Win the guard fight and reach the wreck. Run the church trace above,
  including both revisits and a fresh restart. Check damage and victory
  text exactly once and in order, including a Luck-modified final blow.
  Test lethal wounds with a small controlled fixture, not a lucky demo run.
- For web changes check inventory, visited map, ending, restart cancel
  and confirm, and isolated sessions. Run `go test -race ./...`,
  `go vet ./...` and `go build ./...` before closing the implementation.

## Later experiments, not prerequisites

The [investigation](warlock-investigation.md) motivated the priorities.
In a follow-up count of 39 stat-led encounter variants, nine featured
sequential opponents, one simultaneous pairs, and 17 offered escape in
some phase (six had round restrictions). Categories overlap. These are
observations about one book, not evidence that every variant is playable.

Try escape next: a round counter, a minimum round threshold and a pending
escape wound. Named returns such as `victory`, `escape`, `defeat` with
caller-supplied destinations (`on`) could also express a reusable check
with two outcomes. Decide whether an interrupted sequence restarts or
resumes before adding escape; neither should mark it completed. Test a
roaming encounter with two saved continuations, including resuming *after*
a trigger in the same scene. Defer simultaneous targets, procedure nesting,
arbitrary inventory discards and specialised overrides until a concrete
example demonstrates the need.

# Can FSM Quest express a Fighting Fantasy gamebook?

**25 December 2026 | Investigation and handoff | Phase 5 working tree**

**Follow-up, 27 December:** see [Procedures and sequences](procedures-and-sequences.md)
for the current working-tree status, proposed authoring syntax and staged
implementation plan. The playable snapshot and literal-target limitations
below describe the earlier investigation, not the current `procs` draft.

**Yes, for the bounded mechanics we examined.** The most interesting gap
isn't rolling dice or tracking equipment. It's composing smaller interactive
processes inside a larger machine without rewriting their rules at every
point of use. One literal rule, repeatable gambling with no ceiling on
winnings, also exposes a real limit of our finite memory model.

This is an investigation, **not a completed port or an agreed Phase 6
design**. The experiment is a small original adventure, not a conversion
of all 400 sections. Start with the existing EFSM and measure where it
becomes awkward.

**Playable so far:** [The Bell Below](../data/adventure-6.yaml) implements
character generation and the potion choice using the existing EFSM. Run
`make cli ADVENTURE=adventure-6.yaml`. Roll, then reroll all three scores
as often as you like before choosing a potion. Keep character creation
non-narrative. The story begins at the causeway, where current and maximum
scores should match the last roll. Choose Fortune to try the shared action:
press `i` to open the CLI inventory and use each dose. The action disappears
after the second dose. Following the footprints leads to the temporary ending.

## 1. The proposed experiment

> Can we compose complex, reusable, multi-stage behaviour from smaller
> EFSM definitions without giving the runtime any knowledge of games?

Keep **one playable adventure** small enough to inspect by hand. Make the
mechanics interact rather than building ten disconnected demonstrations.
For example, the player could risk the same scarce resource in a fight and
at a later obstacle, or trade away an object needed for a puzzle.

The ten cases below are the scope of the proposed experiment. The checks
are suggestions for showing that each works.

1. **Random character generation.** Each explicit roll or reroll sets
   current and maximum values from the same draws. Redisplaying the menu
   must never reroll them. Choosing a potion locks in the latest set.
2. **A choice of limited-use restorative items.** Choose one supply at
   setup. Offer its use at several decision points. Check the final dose,
   recovery near the maximum and an effect that also raises the maximum.
3. **A diminishing attribute used for optional risk-taking.** Compare a
   draw with the old value, then spend one point on success or failure.
   Declining the risk must spend nothing. Make the cost matter later.
4. **A reusable combat sequence.** Enter the same round procedure from
   at least two encounters with different parameters and exits. Handle a
   draw, a win, a loss and the decision to modify a pending wound.
5. **An opponent with exceptional combat rules.** Change one rule, such as
   an escape threshold or a consequence every third wound. Check that the
   exception doesn't leak into the next ordinary encounter.
6. **Simultaneous opponents.** Choose which opponent to attack while
   defending against both. A successful defence against the unselected
   opponent must not harm it. Stop its attacks once defeated.
7. **A roaming encounter with a saved continuation.** Interrupt two routes
   with one shared encounter. Resume each at the right point, including
   one that returns to the same scene *after* the trigger. See section 4.
8. **An inventory exchange requiring an arbitrary discard.** Let the player
   choose any eligible held object, not one preselected by the author.
   Remove it and grant the new object together. Cover declining the trade
   and having nothing eligible.
9. **An arithmetic puzzle with calculated outcomes.** Choose distinct
   objects, compute a total and route to a finite set of outcomes. Include
   two objects with the same value. Check retries and exhausted options.
10. **An encounter that ends in failure without the player dying.** Reach
    an explicit terminal state while still healthy. Don't simulate an
    ending by disabling every event.

**First useful milestone:** combine cases 3, 4 and 7. Two callers, one
shared encounter, a decision after the roll and two different continuations
exercise the central hypothesis. Prove that works with ordinary states,
guards and assignments before designing any new syntax.

## 2. What was examined

Read the [original design discussion](adventure-fsm-handoff.md), the
[Phase 5 report](phase-5.md) and the [current demo](../data/adventure-5.yaml)
for the project's constraints and baseline. The investigation also covered
the earlier phase reports, definitions, Go implementation, tests, clients
and maps. The two comparison sources were:

- `local/The Warlock of Firetop Mountain - Game System.md` - a summary of
  character creation, checks, combat, recovery and equipment.
- `local/The Warlock of Firetop Mountain.yaml` - an OCR-derived transcription
  of the numbered sections of Steve Jackson and Ian Livingstone's gamebook.
  Section numbers below refer to this file, not PDF pages.

`local/` is ignored by Git. Another checkout may not have these files.
The experiment should stand on its own, with original prose, encounters
and layout. The reference material is useful for analysing interaction
patterns, not a dependency of the runtime or test suite.

### The navigation graph is not the executable machine

| Observation | Count |
|---|---:|
| Current FSM Quest demo: control states / player events | 25 / 77 |
| Gamebook: numbered sections / navigation entries | 400 / 705 |
| Numeric targets / distinct directed section pairs | 701 / 695 |
| Numeric targets referring to missing sections | 0 |
| Entries with a rule instead of a numeric target | 4 |
| Calls recording a return reference | 5 |
| Sections with zero / one navigation entry | 4 / 169 |
| Sections containing a SKILL/STAMINA stat line or table header | 40 |
| Sections explicitly saying to test Luck | 20 |
| Single-entry sections with either of those markers | 26 |

These are structural counts and text indicators, not a count of battles,
decisions or executable events. The Phase 5 release had 76 events; the
working demo adds a third opponent. Its current behaviour is not what the
release's 9,207,083 reachable configurations measured.

The source maps `sectionN` to `section`, `pages`, `text` and `choices`.
Each choice has a label and a target, sometimes `save_return` or `rule`.
The labels are navigation aids. They do not say who decides the outcome:

- **Two links, no choice of outcome:** section 2 resolves a Luck test.
  Offering both destinations would let the player choose the roll.
- **One link, many decisions:** section 130 contains repeated bets; 140
  contains a multi-opponent fight; 313 asks for two objects from five.
- **Same destination, different effects:** both routes in 361 lead to
  the same section, but only one outcome reduces attributes.
- **A link doesn't guarantee survival:** 379 can end the adventure even
  though it has a continuation. Conversely, running out of suitable
  objects in 139 can end the adventure without killing the player.

For each passage, distinguish **intent, mandatory calculation, decision
window, persistent effects and continuation**. One section may need several
control states. Several sections may share one procedure. Neither a section
nor a control state is necessarily a physical location.

## 3. What the current EFSM can already do

The [parser](../pkg/adventure/parser.go) accepts one strict YAML document.
The [compiler](../pkg/adventure/compiler.go) separates narrative from
rules and expands `once` into guarded writes to hidden memory. The
[constructor](../pkg/fsm/definition.go) validates fixed destinations and
compiles expressions. The [runtime](../pkg/fsm/fsm.go) knows nothing about
opponents, money, equipment or victory. Keep that boundary.

**Version note:** at handoff the working parser, demo and tests use `guard:`
for both events and automatics. The Phase 5 report and older examples use
`guard_expr:`. Check the parser in the checkout you actually have; unknown
fields are rejected. The earlier test failures from mixing the two spellings
were no longer present when the baseline was rechecked.

| Mechanic | Existing representation | Important detail |
|---|---|---|
| Character creation | Setup event with `let` and simultaneous `set` | Skill and Luck each use `d6() + 6`; Stamina uses `d6() + d6() + 12`. A uniform draw from 2 to 12 is not two dice. |
| Changing maxima | Separate bounded current and maximum integers | Storage limits are fixed. Use `min(current + gain, maximum)` for ordinary recovery. To raise a maximum and refill, assign both from the old maximum plus the increase. |
| Standard checks | One roll captured in `let`, boolean comparison, conditional writes | Luck falls on either result. Skill and Stamina tests normally have no such cost. Section 55 compares **one** roll against two attributes without spending Luck. |
| Consecutive checks | A loop with progress in bounded memory | Section 125 repeats until success or death. Section 305 stops on the first failure, spending only for tests actually taken. |
| Provisions and potions | Counters, a selected type and guarded actions | A meal normally costs one provision and restores four Stamina. Distinguish once per opportunity from `once` per playthrough. Sections 143 and 44 separate starting and finishing a meal. |
| Equipment | Finite ownership states, equipped slots and conditional modifiers | Distinguish never collected, held and consumed. Avoid stacking mutually exclusive bonuses. Section 155 combines a discard with future damage mitigation. |
| History | Authored flags or a small enumerated context | Sections 179, 206 and 227 depend on prior events. Section 260 depends on direction of arrival. The browser's visited map isn't machine memory. |
| Knowledge | A flag, or a deliberate test of player recall | Sections 296 and 126 raise a design question: should the menu reveal the solution just because the character learned it? |
| Endings | Distinct states with `events: {}` | An automatic redirect can handle depleted health. Other losses need their own rules. A non-terminal state with no enabled events is a deadlock. |

For a useful numerical check, three consecutive standard Luck tests starting
at 9 succeed with probability `(30/36) * (26/36) * (21/36) = 35.11%`,
not `57.87%` as they would if the threshold stayed at 9. This assumes no
intervening restoration. A correct graph with incorrect draw timing is
still the wrong game.

### Combat: the decision is inside the round

In the current demo, the player strikes and both parties lose health in
one transition. In the reference system, each party rolls two dice plus
Skill. A tie does no damage. Otherwise the player **sees who won before
deciding whether to risk Luck**.

| Pending wound | Accept | Successful Luck test | Failed Luck test |
|---|---:|---:|---:|
| Inflicted on opponent | 2 | 4 | 1 |
| Received by player | 2 | 1 | 3 |

```text
Ready -> roll both strengths -> draw: return to Ready
                            -> win/loss: record pending wound
Pending -> accept OR test Luck -> apply final damage exactly once
        -> check death, victory, special thresholds or next round
```

**Do not apply the normal wound and refund it later.** At two Stamina
the death rule would already have ended the game. Record the pending
recipient and amount in memory, or encode the recipient in the control
state. `let` results don't survive the next player input. If the roll must
remain visible on refresh, don't rely solely on the previous event result.

A temporary independent definition exercised this timing through the real
CLI with fixed draws. It started with two energy and two pending damage:

| Decision | Luck before | Roll | Luck after | Energy after | Final state |
|---|---:|---:|---:|---:|---|
| Accept | 12 | - | 12 | 0 | Exhausted |
| Risk mitigation | 12 | 12 | 11 | 1 | Survived |
| Risk mitigation | 11 | 12 | 10 | 0 | Exhausted |

All three behaved as expected. The probe was removed. This verified the
decision window, use of pre-event Luck and final death redirect, **not**
a complete combat implementation.

For exceptions, try counters that retain only relevant history. Section 16
allows escape after two rounds; 333 imposes a six-round wait after a failed
escape attempt. Section 24 counts every third wound, and 230 can end combat
after four wounds regardless of health. Section 140 distinguishes attack
from defence against a pair. Sections 86 and 350 carry the fact that an
earlier opponent was wounded into a different encounter. These are different
requirements from merely varying an opponent's starting numbers.

## 4. A roaming encounter with a saved continuation

Section 161 is a shared procedure. On entry, one die selects one of six
opponents. Resolve the fight; on victory continue at the reference recorded
by the caller. The five `save_return` entries are part of the 701 numeric
links, not additional links.

| Calling section | Shared section | Resume at |
|---:|---:|---:|
| 12 | 161 | 12, after the interruption |
| 14 | 161 | 117 |
| 234 | 161 | 43 |
| 295 | 161 | 48 |
| 306 | 161 | 291 |

**Save what to do next, not where you came from.** Returning to the caller
would be wrong in four cases. In the fifth, blindly re-entering the caller
would trigger another encounter. The exits described after victory are not
alternatives to fighting on first entry.

For the original experiment, give a bounded `resume` variable values such
as `none`, `after_alarm` and `far_bank`. These are authored values, not
special FSM keywords:

1. Each caller sets its continuation and enters the same encounter.
2. Select and initialise the opponent once, not on every round or refresh.
3. Run the shared round procedure. Defeat must not resume exploration.
4. On victory, use mutually exclusive guards on fixed return edges. Clear
   the continuation and encounter-only memory as part of the return.
5. Verify both callers, including reusing the procedure later without
   inheriting a defeated opponent, stale counter or previous destination.

A single return slot suffices for these non-nested calls. It would be
overwritten by a nested call. Don't introduce an unbounded stack: that
would change the finite model. A separate decision state, a bounded second
slot or compile-time expansion may be enough if nesting becomes necessary.

## 5. Calculated destinations and limits of the analysis

The four null targets are `return_to_saved_section` in 161 and
`sum_of_three_keys` in 139, 182 and 198. The current FSM requires literal
targets, but neither example requires arbitrary computed jumps.

The arithmetic puzzle distinguishes **object identity from numeric value**.
The six acquisition sites are 50, 75, 145, 258, 322 and 361. Two different
objects carry the same number. Don't deduplicate the inventory by number.
Select three distinct held objects, calculate the total and dispatch to
fixed targets. Decide whether a retry records the chosen objects or their
sum. Different selections can have the same sum. Model exhaustion of
available attempts explicitly.

To reproduce the structural findings from the local YAML:

1. Index records by section number. Check that all 400 IDs agree with their
   keys. Follow all non-null targets from section 1 without interpreting
   prose, guards or dice. This reaches **380** sections.
2. Enumerate the `6 choose 3 = 20` triples of acquisition sites using
   their printed values. They give **14** distinct totals. Adding all
   those destinations to each sum rule reaches **399** sections. Section
   192 remains unexplained; check the source rather than inventing a link.
3. Separately, search from 1 to the first arrival at 139, retaining
   `(section, set of acquisition sites visited)`. For a wandering encounter
   use the caller's post-victory continuation, not an arbitrary return.
   Enumerate triples within each arrival set. Only **13** distinct triples
   and **12** totals occur together in this relaxed graph.

These are **not proof of playable reachability**. The second calculation
deliberately ignores whether the objects can be collected together. The
third treats a visit as potential acquisition and ignores ordinary guards,
discards, survival and resource costs. The OCR and rule summary also leave
questions open, including tied wagers, modifier ordering and how to handle
an item-only menu when no qualifying item is held (section 105).

### A genuine limit: unbounded accumulation

Section 130 allows repeated wagers of 1-20 gold, limited by the current
balance, but specifies no upper limit on winnings. An arbitrarily long
sequence of wins can produce arbitrarily many distinguishable balances.
An exact, observable balance of that kind cannot fit a fixed finite domain.
An indefinitely repeated combat round, by contrast, can revisit the same
configuration without growing memory.

Keep the proposed experiment bounded. If modelling gambling later, specify
a cap or another explicit rule and document the behavioural difference.
Silently clamping winnings is not equivalent to the source.

## 6. Where to look if the YAML becomes unwieldy

These are **candidate abstractions**, not prerequisites. First measure the
cost of expressing the ten cases with today's language.

| Pressure | Try now | Investigate only if justified |
|---|---|---|
| Repeated procedures | Shared states, parameter values and finite continuations | Compiler-expanded parameterised subgraphs with explicit exits |
| Branching after a draw | Store the outcome, then use guarded edges or automatic redirects | Conditional destinations checked against a finite target set |
| Actions available in many places | Repeat guarded actions at permitted decision points | Shared event definitions expanded by the compiler |
| Mandatory effects on arrival | Incoming writes or an explicit intermediate phase | Generic state-entry semantics, including startup, self-transitions and redirects |
| Choosing any held object | One guarded event per eligible object; two slots for ordered picks in 313/221/319 | Generate event families from finite declarations before adding collection types |
| Several states in one physical place | Keep a phase in memory where practical | Presentation metadata grouping control states into locations |

Remember the execution contract when comparing alternatives:

- Guards read memory without rolling. Sibling `let` expressions can't
  read one another. Event assignments read one snapshot plus the `let` results.
- Global automatics run once, in order, only after a successful event.
  They see earlier writes, not `let` results or a built-in current-state
  variable. Gate encounter redirects on a phase or pending flag and clear
  it. The last matching target wins; a later redirect can override death.
- Invalid calculations roll back the turn, not consumed random draws.
  Rendering never executes rules. The [shared turn logic](../pkg/adventure/game.go)
  renders the source event's result with `let` results and final memory.
- The [author map](../cmd/map/graph.go) omits automatic redirects.
  The [player map](../cmd/web/map.go) records final control states, and
  menus classify movement by the authored target. A combat decision can
  otherwise look like travel. Don't fix this by giving clients game rules.

## 7. How to resume and evaluate the experiment

1. Check [AGENTS.md](../AGENTS.md), [go.mod](../go.mod) and the actual
   parser. Extend `causeway` in [the experiment](../data/adventure-6.yaml),
   keeping the Phase 5 demo intact. `ADVENTURE` selects the file for the
   CLI, author map and [web server](../cmd/web/main.go) via Make.
2. Build the two-caller milestone. Record a trace of source state, enabled
   IDs, chosen event, relevant old values, draws, final values and final
   state. Check what the player sees and when, not just the destination.
3. Add the remaining cases. Count authored states/events, repeated rule
   blocks, memory keys, generated flags and extra prompts that offer no
   meaningful decision. If proposing compiler expansion, report authored
   and expanded counts separately. Compare behaviour before and after.
4. Check a win, death, non-fatal failure, revisit, both continuations,
   inventory depletion and a rejected stale event from fresh starts. Use
   manual playthroughs for story routes. Automated tests should use small
   self-contained definitions, not the gamebook or files from `data/`.
5. Record limitations and open questions before choosing a language
   extension. In particular, decide which decision windows permit a
   restorative action and how simultaneous effects are ordered.

At handoff, `go test ./pkg/fsm ./pkg/adventure ./cmd/map ./cmd/web`
passed. To run the experiment from the repository root:

```sh
make cli ADVENTURE=adventure-6.yaml
make map ADVENTURE=adventure-6.yaml
make web ADVENTURE=adventure-6.yaml
```

Don't make exhaustive exploration a prerequisite. Even 400 sections and
30 independent bits give a loose upper bound of 429,496,729,600
configurations before quantitative attributes. Prefer isolated encounter
checks, structural analysis and targeted traces. The [harness proposal](adventure-harness-plan.md)
is not an implemented tool. Event IDs alone cannot reproduce internal
draws; use fixed bounds in small tests or verify ranges and relationships.
The web session is also not a durable save.

The result worth reporting is **which behaviours we can compose, how much
an author has to repeat, and whether the player retains the same decisions
and information**. The number of rooms is secondary.

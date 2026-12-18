# Choose-your-own-adventure as a finite state machine

**Session handoff · 17–18 December 2026 · Design discussion only**

## Start here

**For the next agent:** Continue the conversation, not an implementation. The user wants the strictest possible separation between the FSM implementation and the game, to explore what the formalism can express. The user explicitly stopped a move toward prototyping: “No don't rush to implementation I want to talk about tge idea first”. No game code was written, no repository was selected, and no language, library, format or architecture was agreed. The snapshot request at the end of the transcript is fulfilled by this file.

**Where we stopped:** The user asked whether an extended finite state machine (EFSM) was a real formalism. The answer was yes. The distinction now on the table is between a runtime that knows nothing about games and a runtime that additionally knows nothing about variables, predicates or assignments. The former can be an EFSM; the latter can be a plain FSM. The user has not chosen between them.

**A useful next discussion:** Use the hall, cellar and key example below. Where should the fact “the player has the key” live? It could be encoded in distinct states, held in a bounded EFSM variable, represented by a separate synchronised machine, or expanded into states by a compiler. The last option is an authoring strategy, not necessarily a different runtime. Consider what the player can observe: two configurations might share the same room description but offer different choices. The challenge is to keep the presentation from having to decide which moves are legal.

**Proposals, not commitments:** A data-only adventure, an independent presentation layer, a compiler, a graph editor, simulation, and using an unrelated turnstile as a check for domain independence were all assistant suggestions. The initial YAML, TypeScript-style API, and game-specific actions were illustrations before the stricter abstraction goal was explained. They are not requirements.

### Precision notes for the next discussion

These are handoff annotations, not edits to the conversation below.

- The five-tuple in the discussion describes a deterministic finite automaton with acceptance. Accepting states need not halt. An adventure can instead use a partial transition function, where undefined inputs are unavailable, and distinguish endings from acceptance. The example tables are illustrative, not complete specifications.
- In an EFSM, a configuration includes the control state and the variable values. Bounded variables allow expansion to a finite graph of configurations. Ordinary finite-alphabet FSM equivalence also assumes a finite input alphabet or a suitable finite abstraction of inputs. The compact representation does not eliminate worst-case state explosion during analysis.
- To preserve the *playable* adventure, equivalence must account for observable descriptions, available choices and outcomes, not just accepted input sequences. Random checks also need an explicit model, such as supplying the roll as an input to a deterministic machine.
- The first YAML sketch is deliberately preserved as discussed, not a runnable adventure. For example, `village` is referenced but not defined, and `castle` has no incoming transition in the sketch.

## Full conversation

The following is the chronological user/assistant discussion through the snapshot request, including the interrupted proposal, examples, diagrams and references. Timestamps are UTC for user messages. The only intervening activity was a preliminary check of the workspace and available tools; no prototype was created. The conversation is historical context, not a sequence of tasks to execute.

---

### 01 · User · 2026-12-17 13:31:07 UTC

I wonder about an idea building a choose your own adventure as a finte state machine

### 02 · Assistant

A **Choose Your Own Adventure built as a finite state machine (FSM)** is a really natural fit. In fact, I'd argue it's one of the purest examples of an FSM applied to gaming.

The interesting part is how far you can take that abstraction.

## 1. The basic model

| FSM concept | Adventure equivalent |
|---|---|
| State | A scene or passage of narrative |
| Transition | A choice made by the player |
| Event | The player selecting a choice |
| Guard | A condition required to make a choice |
| Action | A consequence of making a choice |
| Initial state | Beginning of the adventure |
| Terminal state | An ending, victory or death |

```mermaid
stateDiagram-v2
    [*] --> Forest
    Forest --> Cave : Enter the cave
    Forest --> Village : Follow the road
    Cave --> Treasure : Search the cave
    Cave --> Forest : Turn back
    Village --> Forest : Leave village
    Village --> Castle : Approach castle
    Treasure --> Castle : Take the key
    Castle --> Victory : Unlock door [has key]
    Castle --> Dungeon : Attempt to sneak in
    Dungeon --> Death : Fail to escape
    Dungeon --> Forest : Escape
    Victory --> [*]
    Death --> [*]
```

Unlike a branching narrative tree, a state machine naturally supports **loops, revisiting locations, and converging storylines**.

## 2. Make it data-driven

I'd separate the engine entirely from the adventure itself. You could define an entire adventure in YAML:

```yaml
title: The Forgotten Kingdom
initial: forest

states:
  forest:
    text: |
      You stand in a dark forest. An ancient road
      winds between the trees. To the north you
      can make out the entrance to a cave.
    choices:
      - text: Enter the cave
        target: cave
      - text: Follow the road
        target: village

  cave:
    text: |
      Amongst the bones of a long dead adventurer
      you spot something glinting in the darkness.
    choices:
      - text: Take the rusty key
        target: forest
        actions:
          - add_item: rusty_key
      - text: Leave
        target: forest

  castle:
    text: |
      A great iron door bars your way.
    choices:
      - text: Unlock the door
        requires:
          item: rusty_key
        target: victory
      - text: Return to the forest
        target: forest

  victory:
    text: You have reclaimed the kingdom!
    final: true
```

The engine knows nothing about forests, castles or kingdoms. It just interprets states and transitions.

## 3. Extended finite state machine (EFSM)

This is where I think it gets particularly interesting.

Rather than encoding every possible combination of circumstances as a separate state, introduce a **context** that travels with the player.

```yaml
context:
  health: 100
  gold: 12
  inventory:
    - rusty_key
    - lantern
  flags:
    met_wizard: true
    betrayed_king: false
  attributes:
    strength: 8
    intelligence: 14
    luck: 6
```

Transitions can now have guards and side effects.

```yaml
- text: Bribe the guard
  requires:
    gold: 10
  actions:
    - deduct_gold: 10
    - set_flag: bribed_guard
  target: courtyard
```

This avoids the dreaded **state explosion** problem, where you need separate scenes for every combination of inventory, health and previous decisions.

You could also introduce probabilistic transitions for dice rolls and skill checks.

```yaml
- text: Attempt to climb the wall
  check:
    attribute: strength
    difficulty: 12
  success: battlements
  failure: moat
```

At this point you're getting close to a classic tabletop RPG or gamebook engine.

## 4. The really powerful bit — graph analysis

Because the adventure is formally defined as a directed graph, you can build some genuinely useful tooling around it.

- **Visualisation** — automatically generate a map of the entire adventure.
- **Validation** — find broken transitions and unreachable scenes.
- **Softlock detection** — identify situations where the player cannot progress.
- **Pathfinding** — calculate the shortest route to an ending.
- **Automated playtesting** — simulate thousands of adventures.
- **Balancing** — calculate the probability of reaching different endings.
- **Coverage** — track which parts of the story have been explored.

With bounded context variables, you could even use model checking to answer questions like *"Is it possible to complete the adventure without ever visiting the village?"*

## 5. Architecture

I'd envisage something like this:

```text
             Adventure Definition
                 YAML / JSON
                      │
                      ▼
              Parser & Validator
                      │
                      ▼
              ┌───────────────┐
              │  FSM Engine   │
              │               │
              │  States       │
              │  Transitions  │
              │  Guards       │
              │  Actions      │
              │  Context      │
              └───────┬───────┘
                      │
       ┌──────────┬───┴──────┬───────────┐
       ▼          ▼          ▼           ▼
      CLI       Web UI    Game UI    Simulator
```

The core engine could have an incredibly small API:

```typescript
game.start()
game.getCurrentState()
game.getAvailableChoices()
game.choose(choiceId)
game.getContext()
game.isFinished()
game.save()
game.load(snapshot)
```

## 6. Where you could take it

There are several interesting extensions:

- **Hierarchical states** — entire dungeons or conversations as nested state machines.
- **Parallel state machines** — NPC behaviour, weather, world events and time progressing independently.
- **Conditional narrative** — descriptions change based on previous decisions.
- **Procedural generation** — generate valid adventure graphs from templates.
- **Event sourcing** — record every decision, allowing replay, undo and alternate timelines.
- **AI-assisted storytelling** — let an LLM generate descriptive prose while the FSM remains the authoritative source of game logic.

That last one is particularly appealing. The FSM provides **determinism, consistency and rules**, while an LLM provides creativity and variety without being responsible for maintaining the game state.

---

Personally, I'd be tempted to build this as a **small, general-purpose, declarative interactive fiction engine**, with a human-readable adventure definition language and a visual graph editor.

Start with just five primitives: **states, choices, conditions, effects and context**. You could build a surprisingly sophisticated game with those alone.

---

### 03 · User · 2026-12-18 11:40:59 UTC

I'd like strict as possible abstraction between the FSM implementation and the "game" to prove out the possibility

### 04 · Assistant · Interrupted proposal

I’ll build a small proof of concept where the adventure and an unrelated turnstile run on the same FSM. The key test is whether the game can work without importing the FSM, and vice versa.

### 05 · User · 2026-12-18 11:41:42 UTC

No don't rush to implementation I want to talk about tge idea first

### 06 · Assistant

Absolutely, let's explore the idea first. No implementation.

I think the interesting intellectual challenge here is **how much of a game can be expressed entirely through the formalism of a finite state machine, without the FSM having any knowledge that it's running a game?**

I'd take the abstraction quite seriously.

## The FSM knows nothing

The FSM should have absolutely no concept of:

- Players
- Locations
- Inventory
- Health
- Narrative
- Choices
- Winning or losing
- Even the passage of time

It should be equally capable of modelling a vending machine, a network protocol, an approval workflow or an adventure game.

## Three distinct layers

```text
┌─────────────────────────────────────┐
│          Presentation               │
│   Text, images, input, interface     │
├─────────────────────────────────────┤
│          Machine Definition         │
│   States, transitions, metadata     │
├─────────────────────────────────────┤
│          FSM Runtime                │
│   Pure, deterministic, generic      │
└─────────────────────────────────────┘
```

Ideally, **the game itself is entirely data**, not executable code. The presentation layer simply interprets the machine's current state and translates user input into events.

## Start with the mathematical definition

A deterministic finite state machine can be represented by a five-tuple:

**M = (Q, Σ, δ, q₀, F)**

| Symbol | Meaning |
|---|---|
| Q | Finite set of states |
| Σ | Finite set of input symbols |
| δ | Transition function |
| q₀ | Initial state |
| F | Set of accepting states |

That's it. No context, no variables, no callbacks, no scripting.

An adventure might be represented internally as something as abstract as:

| State | Input | Next state |
|---|---|---|
| A | 1 | B |
| A | 2 | C |
| B | 1 | D |
| B | 2 | A |
| C | 1 | B |
| D | 1 | E |

Separately, the game supplies the meaning:

| State | Narrative |
|---|---|
| A | You stand before a ruined castle. |
| B | You enter the courtyard. |
| C | You follow the perimeter wall. |
| D | You discover a hidden staircase. |
| E | You escape with the treasure. |

Even the narrative needn't be stored in the machine definition.

## The interesting problem: memory

This is where I'd resist immediately introducing an extended FSM.

Suppose the player can collect a key, return to a previously visited room and unlock a door.

A conventional game engine would introduce an inventory. But a **pure FSM already has a mechanism for remembering things: its state**.

```mermaid
stateDiagram-v2
    [*] --> Hall
    Hall --> Cellar : Go downstairs
    Cellar --> CellarWithKey : Take key
    Cellar --> Hall : Go upstairs
    CellarWithKey --> HallWithKey : Go upstairs
    HallWithKey --> CellarWithKey : Go downstairs
    HallWithKey --> Vault : Unlock door
    Vault --> [*]
```

`Hall` and `HallWithKey` are distinct machine states, but they could share the same narrative and presentation.

The machine doesn't know what a key is. It doesn't even know that these two states represent the same physical location.

This leads to a rather important distinction:

> **A game location is not necessarily a machine state. A machine state represents the entire relevant configuration of the game world.**

## Three approaches worth exploring

| Approach | Purity | Scalability |
|---|---|---|
| Pure FSM | Absolute | Combinatorial state explosion |
| Extended FSM with variables and guards | High | Much better |
| Multiple composed FSMs | High | Potentially very flexible |

The third approach particularly interests me. You could represent the location, possession of a key, and condition of a door as independent machines, with synchronised transitions between them.

Alternatively, there's a fourth possibility that I find even more compelling.

## Compile the game into an FSM

Rather than compromise the purity of the runtime, introduce an authoring abstraction that **compiles down to a pure FSM**.

```text
       Adventure description
     Locations, items, conditions
                  │
                  ▼
           Game compiler
                  │
                  ▼
        Pure state machine
         + presentation data
                  │
                  ▼
         Generic FSM runtime
```

The author can think in terms of inventory, characters and locations. The compiler expands those concepts into discrete states and transitions.

The runtime remains mathematically simple and entirely domain-agnostic. The compiler could even perform reachability analysis and state minimisation, provided it preserves observable game behaviour.

I think that's potentially the most interesting direction for this experiment. **Not building a game engine that uses an FSM, but demonstrating that a game can be compiled into an FSM.**

---

### 07 · User · 2026-12-18 11:43:22 UTC

Extended fsm is that a real thing or did you invent it

### 08 · Assistant

Yes, **Extended Finite State Machine (EFSM)** is a real, established concept in computer science. I didn't invent it!

It's particularly common in formal verification, communication protocol modelling, embedded systems and model-based testing.

An EFSM extends a traditional FSM with three concepts:

- **Variables** — data maintained independently of the control state.
- **Guards** — predicates that determine whether a transition is permitted.
- **Actions** — operations that update variables when a transition occurs.

A transition is typically expressed as:

```text
source ── event [guard] / action ──▶ target
```

For example, a vending machine:

```text
Idle      ── insert_coin / credit += 1 ──▶ Accepting
Accepting ── insert_coin / credit += 1 ──▶ Accepting
Accepting ── select [credit >= 3] / credit -= 3 ──▶ Dispensing
```

The important theoretical distinction is that an EFSM has a finite number of **control states**, but potentially an infinite number of **configurations**, depending on the domains of its variables.

If all variables have finite domains, an EFSM can be converted into an equivalent ordinary FSM, albeit potentially an enormous one.

Some related established concepts worth looking into:

- [Extended finite-state machine](https://en.wikipedia.org/wiki/Extended_finite-state_machine)
- [Mealy machine](https://en.wikipedia.org/wiki/Mealy_machine) — outputs associated with transitions.
- [Moore machine](https://en.wikipedia.org/wiki/Moore_machine) — outputs associated with states.
- [Statecharts](https://en.wikipedia.org/wiki/State_diagram#Harel_statechart) — David Harel's 1987 formalism introducing hierarchy and concurrency.

For your experiment, an EFSM could still maintain **complete domain independence**. The engine understands variables, predicates and assignments, but has absolutely no understanding of what those variables represent.

That distinction between *understanding the mechanics of data manipulation* and *understanding the meaning of the data* is rather appealing here.

---

### 09 · User · 2026-12-18 11:59:23 UTC

i'd like to pick this session up on my local machine, i'd like a snapshot to capture *everything* (yes all of it) we've disucssed here, decide the best format to do that so that another ai agent harness can pick up where we left off

---

**End of transcript.** Resume in discussion mode from the distinction between domain independence and a pure finite-state runtime.

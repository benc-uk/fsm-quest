# FSM Quest

A branching terminal adventure written in Go. The experiment: **how much of a
game can you build with a finite state machine (FSM) that knows nothing about
games?**

Try to **Open the castle gate** and you'll find it locked. Come back with the
rusty key and the same choice opens it. The machine remembers what changed
without knowing what a key is. The terminal shows the consequences without
checking your inventory.

## Play The Forgotten Kingdom

With [Go](https://go.dev/) 1.27.3 or later, run either command from the
repository root:

```sh
make demo
go run ./cmd adventure-2.yaml
```

The CLI looks for the named file in [data/](data/). Use a terminal that
supports ANSI colours and screen clearing.

```text
The Dark Forest

You stand beneath the twisted branches of an ancient forest. A winding path stretches out before you, and to the west a cave opens.
 1: Enter the mysterious cave
 2: Follow the winding road
What will you do?
```

Type a number and press Enter. Try `1` to enter the cave, then `3` to pick
up the key. You're still in the cave, but both the sentence about the key
and the option to take it have gone. Leave and come back: they stay gone.
Starting a new game resets memory.

## How it works

Phase 2 uses a deterministic **extended finite state machine (EFSM)**.
Its current state and memory together describe the situation. The author
writes **one YAML file**. The [loader](cmd/loader.go) separates the rules
from the words the player sees.

```mermaid
flowchart TD
    YAML["Adventure YAML"] --> Parser["Parser"]
    Parser --> Loader["Adventure loader"]
    Loader -->|"Initial state, memory and transitions"| FSM["Extended finite state machine"]
    Loader -->|"Scene text, descriptions, labels and results"| Store["String store"]
    FSM -->|"Current state and enabled event IDs"| CLI["Terminal UI"]
    Store -->|"Story text"| CLI
    CLI -->|"Selected event"| FSM
```

- The [machine](pkg/fsm/fsm.go) checks guards against its private memory.
  It applies assignments and moves to the target only when an event is
  enabled. A rejected event changes nothing.
- The [string store](cmd/strings.go) supplies the prose for each scene and
  event. It never decides which choices are legal.
- The [terminal UI](cmd/main.go) uses the same list of enabled events for
  scene details and numbered choices. It sends the selected ID to the
  machine and displays the result before the next scene.

The adventure still has six authored states, but eleven reachable
combinations of state and memory. Memory stays finite because the machine
can only assign values written into the adventure.

## Change the story

In [data/adventure-2.yaml](data/adventure-2.yaml), the starting location and
initial memory are declared together:

```yaml
initial: forest
memory:
  has_key: false
```

Here's the key under `states.cave.events`:

```yaml
pick_up_key:
  description: A rusty key lies on the ground in the darkness
  text: Pick up the mysterious key
  result: You pick up the rusty key
  target: cave
  guard:
    has_key: false
  set:
    has_key: true
```

`text` labels the choice and `target` says where it leads. The optional
`description` adds detail while the choice is available. The optional
`result` tells the player what just happened.

The `guard` requires every listed value to match before the move. The `set`
assignments change only the listed values. Here, taking the key disables
its own choice without moving the player. Omit both fields for an ordinary
move.

Memory values are strings. The demo's `false` and `true` are compared as
`"false"` and `"true"`, not interpreted as truth values. An absent key
matches neither. You can just as easily use `weather: raining`.

To add a scene, give it a unique ID under `states`, a `title`, some `text` and
an `events` mapping. Point an existing choice at the new ID so players can
reach it. Use `events: {}` for an ending. The `initial` state and every
`target` must refer to a defined state. To play your own file, save it in
[data/](data/) and pass its filename to `go run ./cmd`.

## Development

| Task | Go | Make |
|---|---|---|
| Play the demo | `go run ./cmd adventure-2.yaml` | `make demo` |
| Run the tests | `go test -v ./...` | `make test` |
| Check the code | `go vet ./...` | |

## Design notes (spoilers)

- [Phase 1: A pure state machine and a playable adventure](docs/phase-1.md)
  explains the original graph and the separation of rules from narrative.
  Play that version with `go run ./cmd adventure-1.yaml`.
- [Phase 2: Memory, guards and a locked gate](docs/phase-2.md) traces the
  key from YAML to the screen, with diagrams, playable routes and the
  limits of tying visibility to available actions.

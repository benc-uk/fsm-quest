# FSM Quest

A branching terminal adventure written in Go. The experiment: **how much of a
game can you build with a finite state machine (FSM) that knows nothing about
games?**

In the cave, you can **Retreat to daylight**. In the village, you can **Return
to the forest**. The player sees two different descriptions. The machine
receives the same event, `return_to_forest`, and never sees a word of the story.

## Play The Forgotten Kingdom

The first playable adventure has six states, two endings and more than one
route to the castle. You can retrace your steps, but not every choice gives
you that luxury.

With [Go](https://go.dev/) 1.27.3 or later, run this from the repository root:

```sh
go run ./cmd
```

```text
Welcome to 'The Forgotten Kingdom'

The Dark Forest
You stand beneath the twisted branches of an ancient forest. A winding path stretches out before you, and to the west a cave opens.
 0: Enter the mysterious cave
 1: Follow the winding road
What will you do?
```

Type the number next to a choice and press Enter. To see how the story handles
a loop, enter `0` to explore the cave, then `2` to retreat to daylight.

## How it works

The author writes **one YAML file**. The [loader](cmd/loader.go) splits it
into a transition graph and a catalogue of strings. Only the graph and the
initial state go to the FSM.

```mermaid
flowchart TD
    YAML["Adventure YAML"] --> Parser["Parser"]
    Parser --> Loader["Adventure loader"]
    Loader -->|"Initial state and transitions"| FSM["Finite state machine"]
    Loader -->|"Titles, descriptions and labels"| Store["String store"]
    FSM -->|"Current state and available events"| CLI["Terminal UI"]
    Store -->|"Story text"| CLI
    CLI -->|"Selected event"| FSM
```

- The [FSM](pkg/fsm/fsm.go) validates destinations and decides which events
  are available. An invalid event leaves the current state unchanged.
- The [string store](cmd/strings.go) supplies the words for each scene and
  choice. It never decides which choices are legal.
- The [terminal UI](cmd/main.go) numbers the available events, displays their
  descriptions and sends the selected event ID back to the machine.

The machine's only memory is its current state. It has no inventory, scripts
or special rules for victory and defeat. An ending is simply a state with no
outgoing transitions.

## Change the story

The demo reads [data/adventure-1.yaml](data/adventure-1.yaml) at startup.
Here's one choice from the cave's `events` mapping:

```yaml
return_to_forest:
  text: Retreat to daylight
  target: forest
```

Change `text` to reword the choice without changing the route. Change `target`
to redirect it to another state. Run the demo again to play your edit.

To add a scene, give it a unique ID under `states`, a `title`, some `text` and
an `events` mapping. Point an existing choice at the new ID so players can
reach it. Use `events: {}` for an ending. The `initial` state and every
`target` must refer to a defined state.

## Development

| Task | Go | Make |
|---|---|---|
| Play the demo | `go run ./cmd` | `make demo` |
| Run the tests | `go test -v ./...` | `make test` |
| Check the code | `go vet ./...` | |

The [Phase 1 write-up](docs/phase-1.md) includes the full adventure map
(spoilers), a turn-by-turn sequence diagram, the design decisions behind the
runtime, and the next challenge: remembering a key when the player revisits a
room.

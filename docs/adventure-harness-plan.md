# Adventure test harness - mini plan

**Status: Proposal only.** No implementation scheduled.

Unit tests check the EFSM. The harness would answer a different question:
what behaviour can a particular adventure definition produce?

Build a standalone Go executable under `cmd/harness` using the existing
[parser](../pkg/adventure/parser.go), [compiler](../pkg/adventure/compiler.go)
and [FSM](../pkg/fsm/fsm.go). Start each run with a fresh machine. Choose
from enabled event IDs, not menu numbers, and let the machine execute the
entire turn, including automatic rules. Don't hardcode which endings mean
victory or defeat.

## Proposed stages

1. **Validate.** Parse and compile the adventure. Report definition errors
   and counts of states, events, automatic rules and memory variables.
   Distinguish structural reachability from what guards permit in play.
2. **Replay.** Read a separate YAML scenario of event IDs with optional
   assertions about the resulting state, memory and available events.
   Report the first failing step, expected and actual values, and the trace.
3. **Autoplay.** Sample from sorted enabled IDs using a seed, run count and
   step limit. Report terminal states, non-terminal deadlocks, execution
   errors, step-limit stops and state/transition coverage. Save failing
   traces for replay. A seed for choosing events won't reproduce Phase 5
   draws inside `let` or `set`. Exact replay would also need control of
   those draws. Hitting the step limit isn't a deadlock. A state that
   autoplay never visits may still be reachable.
4. **Explore later.** Revisit the [Phase 4 exploration](phase-4.md#checking-the-count).
   Track control state and all memory values, including generated `once`
   flags. Account for every possible outcome, not just one roll per event.
   Find shortest routes and deadlocks. Investigate snapshot or cloning
   support and resource limits before attempting exhaustive searches.

Offer human-readable and JSON reports from the outset. Keep scenarios
separate from the machine's self-contained Go tests.

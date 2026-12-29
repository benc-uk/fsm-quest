package adventure

import (
	"fmt"
	"fsm-quest/pkg/fsm"
	"strings"
)

func preProcess(definition *AdventureDefinition) error {
	returnDefs := []automaticDefinition{}

	for stateName := range definition.States {
		if strings.HasPrefix(stateName, "__") {
			return fmt.Errorf("state name cannot start with __: %s", stateName)
		}
	}

	if definition.Memory.Strings == nil {
		definition.Memory.Strings = make(map[string]stringDefinition)
	}
	if definition.Memory.Integers == nil {
		definition.Memory.Integers = make(map[string]integerDefinition)
	}

	// Proceedures are different from states, expand them into states and add memory keys before compiling the FSM
	// There's reasons trust me bro
	for procName, proc := range definition.Procs {
		stateDef, err := expandProcedure(procName, proc)
		if err != nil {
			return err
		}

		// Create memory location for the procedure return value
		definition.Memory.Strings[RETURN_PREFIX+procName] = stringDefinition{
			Initial: new(""),
			Values:  []string{"", "$states"},
		}

		// Create memory locations for the procedure parameters with the appropriate prefix
		prefix := PROC_PREFIX + procName + "_"
		for key, value := range proc.Params.Integers {
			definition.Memory.Integers[prefix+key] = value
		}

		for key, value := range proc.Params.Strings {
			definition.Memory.Strings[prefix+key] = value
		}

		definition.States[PROC_PREFIX+procName] = stateDef

		// Inject a special automatic transition to handle procedure return
		returnDefs = append(returnDefs, automaticDefinition{
			Guard:  fmt.Sprintf(`%s%s != "" and (%s)`, RETURN_PREFIX, procName, strings.ReplaceAll(proc.ReturnGuard, "param.", prefix)),
			Target: "$" + RETURN_PREFIX + procName,
			Set: map[string]string{
				RETURN_PREFIX + procName: "\"\"",
			},
		})
	}

	for stateName, stateDef := range definition.States {
		hasLocals := len(stateDef.Locals.Integers) > 0 || len(stateDef.Locals.Strings) > 0
		if hasLocals {
			prefix := LOCALS_PREFIX + stateName + "_"
			for key, value := range stateDef.Locals.Integers {
				// check for very rare collisions with existing memory keys
				if _, exists := definition.Memory.Integers[prefix+key]; exists {
					return fmt.Errorf("local variable collision: %s", prefix+key)
				}

				definition.Memory.Integers[prefix+key] = value
			}

			for key, value := range stateDef.Locals.Strings {
				// check for very rare collisions with existing memory keys
				if _, exists := definition.Memory.Strings[prefix+key]; exists {
					return fmt.Errorf("local variable collision: %s", prefix+key)
				}

				definition.Memory.Strings[prefix+key] = value
			}

			stateDef.Text = replaceInPlaceholders(stateDef.Text, "local.", prefix)
			stateDef.Title = replaceInPlaceholders(stateDef.Title, "local.", prefix)

			definition.States[stateName] = stateDef
		}

		for eventName, eventDef := range stateDef.Events {
			// Handle events that should only occur once by expanding them with a "once" guard.
			if eventDef.Once {
				err := expandOnce(&eventDef.TransitionDefinition, ONCE_PREFIX+stateName+"_"+eventName, &definition.Memory)
				if err != nil {
					return fmt.Errorf("state %s, event %s: %w", stateName, eventName, err)
				}

			}

			// Calls to shared procedures,
			if eventDef.Call.Proc != "" {
				err := convertProcCall(&eventDef, definition.Procs, stateName)
				if err != nil {
					return fmt.Errorf("state %s, event %s: %w", stateName, eventName, err)
				}
			} else if eventDef.Call.With != nil {
				return fmt.Errorf("state %s, event %s: call to procedure missing proc field", stateName, eventName)
			}

			// Handle local variables for the state, replace all references to local.foo with the appropriate prefix
			if hasLocals {
				prefix := LOCALS_PREFIX + stateName + "_"
				eventDef.Guard = strings.ReplaceAll(eventDef.Guard, "local.", prefix)
				eventDef.Result = replaceInPlaceholders(eventDef.Result, "local.", prefix)
				eventDef.Description = replaceInPlaceholders(eventDef.Description, "local.", prefix)
				eventDef.Text = replaceInPlaceholders(eventDef.Text, "local.", prefix)

				newSets := make(map[string]string, len(eventDef.Set))
				for oldKey, oldAction := range eventDef.Set {
					key := strings.ReplaceAll(oldKey, "local.", prefix)
					action := strings.ReplaceAll(oldAction, "local.", prefix)
					newSets[key] = action
				}
				eventDef.Set = newSets

				for key, expression := range eventDef.Let {
					eventDef.Let[key] = strings.ReplaceAll(expression, "local.", prefix)
				}
			}

			stateDef.Events[eventName] = eventDef
		}
	}

	for i := range definition.Automatics {
		autoDef := &definition.Automatics[i]
		if autoDef.Target == "" && len(autoDef.Set) == 0 {
			return fmt.Errorf("automatic transition must have either a target or set")
		}

		if autoDef.Once {
			err := expandOnce(&autoDef.TransitionDefinition, fmt.Sprintf("%sauto_%d", ONCE_PREFIX, i), &definition.Memory)
			if err != nil {
				return fmt.Errorf("automatic transition %d: %w", i, err)
			}
		}
	}

	for eventName, eventDef := range definition.Shared {
		if eventDef.Once {
			err := expandOnce(&eventDef.TransitionDefinition, ONCE_PREFIX+SHARED_PREFIX+"_"+eventName, &definition.Memory)
			if err != nil {
				return fmt.Errorf("shared event %s: %w", eventName, err)
			}

			definition.Shared[eventName] = eventDef
		}
	}

	// This preserves the order of automatic transitions, ensuring that return-related automatic transitions are evaluated first.
	definition.Automatics = append(returnDefs, definition.Automatics...)

	return nil
}

// This is a pre-processing step for procedure definitions, replacing parameter placeholders with the appropriate procedure-specific prefixes.
// Returns a stateDefinition with all parameter placeholders replaced by procedure-specific prefixes.
func expandProcedure(name string, proc procDefinition) (stateDefinition, error) {
	prefix := PROC_PREFIX + name + "_"

	for eventName, event := range proc.Events {
		event.Guard = strings.ReplaceAll(event.Guard, "param.", prefix)

		newSets := make(map[string]string, len(event.Set))
		for oldKey, oldAction := range event.Set {
			key := strings.ReplaceAll(oldKey, "param.", prefix)
			action := strings.ReplaceAll(oldAction, "param.", prefix)
			newSets[key] = action
		}
		event.Set = newSets

		for key, expression := range event.Let {
			event.Let[key] = strings.ReplaceAll(expression, "param.", prefix)
		}

		proc.Events[eventName] = event
	}

	// Replace all occurrences of "{param.blah}" within the narrative text with the appropriate procedure prefix
	proc.Title = replaceInPlaceholders(proc.Title, "param.", prefix)
	proc.Text = replaceInPlaceholders(proc.Text, "param.", prefix)

	for name, event := range proc.Events {
		event.Description = replaceInPlaceholders(event.Description, "param.", prefix)
		event.Text = replaceInPlaceholders(event.Text, "param.", prefix)
		event.Result = replaceInPlaceholders(event.Result, "param.", prefix)

		proc.Events[name] = event
	}

	return stateDefinition{
		Title:  proc.Title,
		Text:   proc.Text,
		Events: proc.Events,
	}, nil
}

// Converts a procedure call within an event into a standard FSM target with appropriately prefixed parameter assignments.
func convertProcCall(eventDef *eventDefinition, procDefs map[string]procDefinition, parentStateName string) error {
	if eventDef.Target != "" {
		return fmt.Errorf("event cannot have both a target and a call to procedure %q", eventDef.Call.Proc)
	}

	procName := eventDef.Call.Proc
	prefix := PROC_PREFIX + procName + "_"

	// Convert the call to a regular target by using the prefixed procedure name
	eventDef.Target = PROC_PREFIX + procName

	// Might be nil if no parameters are set yet
	if eventDef.Set == nil {
		eventDef.Set = make(map[string]string)
	}

	proc, ok := procDefs[procName]
	if !ok {
		return fmt.Errorf("unknown procedure %q", procName)
	}

	// Reset all parameters to their declared defaults
	for k, v := range proc.Params.Integers {
		eventDef.Set[prefix+k] = fmt.Sprintf("%d", *v.Initial)
	}
	for k, v := range proc.Params.Strings {
		eventDef.Set[prefix+k] = fmt.Sprintf("%q", *v.Initial)
	}

	// Our per call overrides for procedure parameters
	for k, v := range eventDef.Call.With {
		eventDef.Set[prefix+k] = v
	}

	if eventDef.Set == nil {
		eventDef.Set = make(map[string]string)
	}
	eventDef.Set[RETURN_PREFIX+procName] = fmt.Sprintf("%q", parentStateName)

	return nil
}

// Expands a transition to include a "once" guard, ensuring it only occurs once.
func expandOnce(transition *fsm.TransitionDefinition, guardKey string, memory *memoryDefinition) error {
	if _, exists := memory.Integers[guardKey]; exists {
		return fmt.Errorf("memory key %q already exists", guardKey)
	}

	if transition.Guard == "" {
		transition.Guard = guardKey + " == 0"
	} else {
		transition.Guard = "(" + transition.Guard + ") && (" + guardKey + " == 0)"
	}

	// add the guard key to memory to track that this event has occurred
	if memory.Integers == nil {
		memory.Integers = make(map[string]integerDefinition)
	}

	memory.Integers[guardKey] = integerDefinition{
		Initial: new(yamlInt(0)),
		Min:     new(yamlInt(0)),
		Max:     new(yamlInt(1)),
	}

	if transition.Set == nil {
		transition.Set = make(map[string]string)
	}
	transition.Set[guardKey] = "1"

	return nil
}

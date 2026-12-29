package adventure

import (
	"fmt"
	"fsm-quest/pkg/fsm"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

type AdventureDefinition struct {
	Initial    string                     `yaml:"initial"`
	Title      string                     `yaml:"title"`
	States     map[string]stateDefinition `yaml:"states"`
	Memory     memoryDefinition           `yaml:"memory"`
	Automatics []automaticDefinition      `yaml:"automatics"`
	Shared     map[string]eventDefinition `yaml:"shared"`
	Procs      map[string]procDefinition  `yaml:"procs"`
}

type memoryDefinition struct {
	Strings  map[string]stringDefinition  `yaml:"strings"`
	Integers map[string]integerDefinition `yaml:"integers"`
	Labels   map[string]map[string]string `yaml:"labels"`
}

type integerDefinition struct {
	Initial *yamlInt `yaml:"initial"`
	Min     *yamlInt `yaml:"min"`
	Max     *yamlInt `yaml:"max"`
}

type stringDefinition struct {
	Initial *string  `yaml:"initial"`
	Values  []string `yaml:"values"`
}

type yamlInt int

func (i *yamlInt) UnmarshalYAML(node *yaml.Node) error {
	// The YAML decoder otherwise truncates floating-point values when decoding into int.
	if node.ShortTag() != "!!int" {
		return fmt.Errorf("line %d: expected an integer, got %q", node.Line, node.Value)
	}
	return node.Decode((*int)(i))
}

type stateDefinition struct {
	Title  string                     `yaml:"title"`
	Text   string                     `yaml:"text"`
	Events map[string]eventDefinition `yaml:"events"`

	// Preprocessing locals for the state
	Locals localsDefinition `yaml:"locals"`
}

type eventDefinition struct {
	// FSM-specific transition definition fields
	fsm.TransitionDefinition `yaml:",inline"`

	// Human-readable narrative fields for the event
	Text        string `yaml:"text"`
	Result      string `yaml:"result"`
	Description string `yaml:"description"`

	// These are pre-processing related fields for the event
	Once bool           `yaml:"once"`
	Call callDefinition `yaml:"call"`
}

type localsDefinition struct {
	Strings  map[string]stringDefinition  `yaml:"strings"`
	Integers map[string]integerDefinition `yaml:"integers"`
}

type automaticDefinition struct {
	fsm.TransitionDefinition `yaml:",inline"`
	Once                     bool   `yaml:"once"`
	Result                   string `yaml:"result"`
}

type callDefinition struct {
	Proc string            `yaml:"proc"`
	With map[string]string `yaml:"with"`
}

type procDefinition struct {
	stateDefinition `yaml:",inline"`
	Params          memoryDefinition `yaml:"params"`
	ReturnGuard     string           `yaml:"return_guard"`
}

func ParseYAML(filename string) (*AdventureDefinition, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}

	defer file.Close()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	var def *AdventureDefinition
	if err := decoder.Decode(&def); err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}

	if def == nil {
		return nil, fmt.Errorf("%s: expected an adventure definition", filename)
	}

	for key, value := range def.Memory.Integers {
		if value.Initial == nil || value.Min == nil || value.Max == nil {
			return nil, fmt.Errorf("%s: memory.integers.%s requires initial, min and max", filename, key)
		}
	}

	for _, proc := range def.Procs {
		for key, value := range proc.Params.Integers {
			if value.Initial == nil || value.Min == nil || value.Max == nil {
				return nil, fmt.Errorf("%s: procedure %s memory.integers.%s requires initial, min and max", filename, proc.Title, key)
			}
		}
	}

	for _, state := range def.States {
		for key, value := range state.Locals.Integers {
			if value.Initial == nil || value.Min == nil || value.Max == nil {
				return nil, fmt.Errorf("%s: state %s locals.integers.%s requires initial, min and max", filename, state.Title, key)
			}
		}
	}

	if err := decoder.Decode(new(yaml.Node)); err != io.EOF {
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}

		return nil, fmt.Errorf("%s: expected a single YAML document", filename)
	}

	return def, nil
}

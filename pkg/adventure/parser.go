package adventure

import (
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

type AdventureDefinition struct {
	Initial   string                     `yaml:"initial"`
	Title     string                     `yaml:"title"`
	States    map[string]stateDefinition `yaml:"states"`
	Memory    memoryDefinition           `yaml:"memory"`
	Automatic []automaticDefinition      `yaml:"automatic"`
}

type memoryDefinition struct {
	Strings map[string]struct {
		Initial *string  `yaml:"initial"`
		Values  []string `yaml:"values"`
	} `yaml:"strings"`

	Integers map[string]struct {
		Initial *yamlInt `yaml:"initial"`
		Min     *yamlInt `yaml:"min"`
		Max     *yamlInt `yaml:"max"`
	} `yaml:"integers"`

	Labels map[string]map[string]string `yaml:"labels"`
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
}

type eventDefinition struct {
	Text        string            `yaml:"text"`
	Result      string            `yaml:"result"`
	Description string            `yaml:"description"`
	Target      string            `yaml:"target"`
	Set         map[string]string `yaml:"set"`
	Let         map[string]string `yaml:"let"`
	GuardExpr   string            `yaml:"guard_expr"`
	Once        bool              `yaml:"once"`
}

type automaticDefinition struct {
	Target    string            `yaml:"target"`
	Set       map[string]string `yaml:"set"`
	GuardExpr string            `yaml:"guard_expr"`
	Once      bool              `yaml:"once"`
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

	if err := decoder.Decode(new(yaml.Node)); err != io.EOF {
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}

		return nil, fmt.Errorf("%s: expected a single YAML document", filename)
	}

	return def, nil
}

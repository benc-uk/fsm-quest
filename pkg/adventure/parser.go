package adventure

import (
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

type AdventureDefinition struct {
	Initial string                     `yaml:"initial"`
	Title   string                     `yaml:"title"`
	States  map[string]stateDefinition `yaml:"states"`
	Memory  map[string]string          `yaml:"memory"`
}

type stateDefinition struct {
	Title  string                     `yaml:"title"`
	Text   string                     `yaml:"text"`
	Events map[string]eventDefinition `yaml:"events"`
}

type eventDefinition struct {
	Text        string              `yaml:"text"`
	Result      string              `yaml:"result"`
	Description string              `yaml:"description"`
	Target      string              `yaml:"target"`
	Set         map[string]string   `yaml:"set"`
	Guard       map[string][]string `yaml:"guard"`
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
	if err := decoder.Decode(new(yaml.Node)); err != io.EOF {
		if err != nil {
			return nil, fmt.Errorf("%s: %w", filename, err)
		}
		return nil, fmt.Errorf("%s: expected a single YAML document", filename)
	}

	return def, nil
}

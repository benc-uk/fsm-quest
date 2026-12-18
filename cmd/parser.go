package main

import (
	"fmt"
	"io"
	"os"

	"go.yaml.in/yaml/v3"
)

type adventureDefinition struct {
	Initial string                     `yaml:"initial"`
	Title   string                     `yaml:"title"`
	States  map[string]stateDefinition `yaml:"states"`
}

type stateDefinition struct {
	Title  string                     `yaml:"title"`
	Text   string                     `yaml:"text"`
	Events map[string]eventDefinition `yaml:"events"`
}

type eventDefinition struct {
	Text   string `yaml:"text"`
	Target string `yaml:"target"`
}

func parseYAML(filename string) (*adventureDefinition, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)
	var def *adventureDefinition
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

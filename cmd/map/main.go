package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"html/template"
	"os"
)

//go:embed index.html
var page string

func main() {
	output := flag.String("o", "map.html", "output HTML file")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: map [-o map.html] <adventure.yaml>")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := writeMap(flag.Arg(0), *output); err != nil {
		fmt.Fprintln(os.Stderr, "Error generating map:", err)
		os.Exit(1)
	}
	fmt.Println("Wrote", *output)
}

func writeMap(input, output string) error {
	w, err := loadWorld(input)
	if err != nil {
		return err
	}
	if dest, err := os.Stat(output); err == nil {
		src, err := os.Stat(input)
		if err != nil {
			return err
		}
		if os.SameFile(src, dest) {
			return fmt.Errorf("output must not overwrite the adventure file %q", input)
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	tmpl, err := template.New("index.html").Parse(page)
	if err != nil {
		return fmt.Errorf("parsing map template: %w", err)
	}

	var html bytes.Buffer
	if err := tmpl.Execute(&html, w); err != nil {
		return fmt.Errorf("rendering map: %w", err)
	}

	return os.WriteFile(output, html.Bytes(), 0644)
}

package main

import "text/template"

const ClearScreen = "\033[H\033[2J"

var ansiFuncs = template.FuncMap{
	"red":        colour("\033[31m"),
	"green":      colour("\033[32m"),
	"yellow":     colour("\033[33m"),
	"blue":       colour("\033[34m"),
	"magenta":    colour("\033[35m"),
	"cyan":       colour("\033[36m"),
	"orange":     colour("\033[38;5;208m"),
	"bold":       colour("\033[1m"),
	"light_grey": colour("\033[38;5;245m"),
	"dark_grey":  colour("\033[90m"),
}

func colour(code string) func(string) string {
	return func(text string) string {
		return code + text + "\033[0m"
	}
}

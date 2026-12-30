// Package oopsie has what the comments of our bot on GitHub have in common.
package oopsie

import (
	_ "embed"
	"regexp"
	"strings"
)

// Name is the first line of each comment, with the logo. GitHub doesn't show the picture of the bot
// on a phone. The scripts next to this folder read it from name.md.
//
//go:embed name.md
var Name string

// Discord is where people can ask us.
const Discord = "[Discord](https://discord.gg/KgAMnmDbje)"

var ticks = regexp.MustCompile("`+")

// Fence shows text from a stranger as it is: in there, no @name gets a message and no link works.
func Fence(text string) string {
	mark := "```"
	for _, run := range ticks.FindAllString(text, -1) {
		if len(run) >= len(mark) {
			mark = run + "`"
		}
	}
	return mark + "text\n" + text + "\n" + mark
}

// Shorten cuts a long line.
func Shorten(line string) string {
	const long = 300
	if r := []rune(line); len(r) > long {
		return string(r[:long]) + "…"
	}
	return strings.TrimRight(line, " \t\r")
}

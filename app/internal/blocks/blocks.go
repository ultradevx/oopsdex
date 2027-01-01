// Package blocks reads the small Markdown of the handbook for the pages: steps, lists and code.
package blocks

import (
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Block is a part of a text. The page makes no HTML of a text, so Go reads the Markdown of the handbook.
type Block struct {
	Kind   string `json:"kind"`   // one of the words below
	Text   string `json:"text"`   // can have `code` in it, except for Code
	Number string `json:"number"` // of a step
	In     bool   `json:"in"`     // it belongs to the step before
}

const (
	Step  = "step"
	Text  = "text"
	Item  = "item" // of a list
	Code  = "code"
	Label = "label" // whether this ran on a real app
)

var (
	stepLine = regexp.MustCompile(`^(\d+)\. +(.*)`)
	itemLine = regexp.MustCompile(`^\s*[-*] +(.*)`)
)

// Of reads a text of the handbook.
func Of(text string) []Block {
	blocks := []Block{}
	open := false // the next line goes on with the last block
	steps, code, indent := false, false, ""
	add := func(b Block) {
		b.In = b.In && steps
		blocks, open = append(blocks, b), true
	}
	for line := range strings.Lines(text) {
		line = strings.TrimRight(line, " \r\n")
		text := strings.TrimSpace(line)
		in := strings.HasPrefix(line, " ")
		last := len(blocks) - 1
		switch {
		case strings.HasPrefix(text, "```"):
			if code = !code; code {
				indent = line[:strings.Index(line, "`")]
				add(Block{Kind: Code, In: in})
			}
			open = false
		case code:
			if blocks[last].Text != "" {
				blocks[last].Text += "\n"
			}
			blocks[last].Text += strings.TrimPrefix(line, indent)
		case text == "":
			open = false
		case stepLine.MatchString(line):
			m := stepLine.FindStringSubmatch(line)
			steps = true
			add(Block{Kind: Step, Number: m[1], Text: m[2]})
		case itemLine.MatchString(line):
			add(Block{Kind: Item, Text: itemLine.FindStringSubmatch(line)[1], In: in})
		case strings.HasPrefix(text, handbook.Ran), strings.HasPrefix(text, handbook.NotRan), strings.HasPrefix(text, handbook.Fails):
			add(Block{Kind: Label, Text: text, In: in})
			open = false
		case open:
			blocks[last].Text += " " + text
		default:
			steps = steps && in
			add(Block{Kind: Text, Text: text, In: in})
		}
	}
	return blocks
}

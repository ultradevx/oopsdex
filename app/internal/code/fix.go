package code

import (
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Block is a part of a fix. The page makes no HTML of a text, so Go reads the Markdown of the handbook.
type Block struct {
	Kind   string `json:"kind"`   // one of the words below
	Text   string `json:"text"`   // can have `code` in it, except for BlockCode
	Number string `json:"number"` // of a step
	In     bool   `json:"in"`     // it belongs to the step before
}

const (
	BlockStep  = "step"
	BlockText  = "text"
	BlockItem  = "item" // of a list
	BlockCode  = "code"
	BlockLabel = "label" // whether this ran on a real app
)

var (
	stepLine = regexp.MustCompile(`^(\d+)\. +(.*)`)
	itemLine = regexp.MustCompile(`^\s*[-*] +(.*)`)
)

// blocksOf reads how to fix a problem, with what the handbook says about its tests.
func blocksOf(c *handbook.Check) []Block {
	blocks := []Block{}
	open := false // the next line goes on with the last block
	steps, code, indent := false, false, ""
	add := func(b Block) {
		b.In = b.In && steps
		blocks, open = append(blocks, b), true
	}
	for line := range strings.Lines(handbook.WithLabels(c.Fix, c.Tests)) {
		line = strings.TrimRight(line, " \r\n")
		text := strings.TrimSpace(line)
		in := strings.HasPrefix(line, " ")
		last := len(blocks) - 1
		switch {
		case strings.HasPrefix(text, "```"):
			if code = !code; code {
				indent = line[:strings.Index(line, "`")]
				add(Block{Kind: BlockCode, In: in})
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
			add(Block{Kind: BlockStep, Number: m[1], Text: m[2]})
		case itemLine.MatchString(line):
			add(Block{Kind: BlockItem, Text: itemLine.FindStringSubmatch(line)[1], In: in})
		case strings.HasPrefix(text, handbook.Ran), strings.HasPrefix(text, handbook.NotRan), strings.HasPrefix(text, handbook.Fails):
			add(Block{Kind: BlockLabel, Text: text, In: in})
			open = false
		case open:
			blocks[last].Text += " " + text
		default:
			steps = steps && in
			add(Block{Kind: BlockText, Text: text, In: in})
		}
	}
	return blocks
}

const mostFine = 3

// fineOf are some lines of the handbook without the problem. The ones for passwords and keys only show what looks like
// one, so they don't help anybody.
func fineOf(c *handbook.Check) []string {
	fine := []string{}
	if c.IsSecret() {
		return fine
	}
	for _, one := range c.Safe[:min(len(c.Safe), mostFine)] {
		fine = append(fine, strings.TrimSpace(one))
	}
	return fine
}

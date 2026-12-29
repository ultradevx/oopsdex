package yaml

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// Rule finds values in a file by their place, like "spec.containers[].image: :latest$".
//
//	jobs.*.steps[]   any key of jobs, and each item of the list steps
//	**.containers[]  the key containers, however deep it is
//	on[]: ^push$     the value must match the regular expression after ": "
//	on.push          the key is there, with any value or none
type Rule struct {
	text  string
	steps []string // a key, "*", "**" or "[]"
	value *regexp.Regexp
}

func (r Rule) String() string { return r.text }

var pathKey = regexp.MustCompile(`^(?:\*\*?|[A-Za-z_][\w/-]*)$`)

// ParseRule reads a rule of the handbook.
func ParseRule(text string) (Rule, error) {
	r := Rule{text: text}
	place, value, hasValue := strings.Cut(text, ": ")
	if hasValue {
		re, err := regexp.Compile(value)
		if err != nil {
			return Rule{}, fmt.Errorf("'%s' is not a valid regular expression: %w", value, err)
		}
		r.value = re
	}
	for _, part := range strings.Split(place, ".") {
		key := strings.TrimSuffix(part, "[]")
		if !pathKey.MatchString(key) || key == "**" && key != part {
			return Rule{}, fmt.Errorf("can't read %q in the path %q. Write it like jobs.*.steps[].run", part, place)
		}
		r.steps = append(r.steps, key)
		if key != part {
			r.steps = append(r.steps, "[]")
		}
	}
	if r.Word() == "" {
		return Rule{}, errors.New("a path needs at least one key with a name")
	}
	if r.steps[len(r.steps)-1] == "**" {
		return Rule{}, errors.New("a path can't end with **")
	}
	return r, nil
}

// Word is the last key with a name. A file without this word can't have what the rule looks
// for, so it doesn't have to be read.
func (r Rule) Word() string {
	for _, step := range slices.Backward(r.steps) {
		if step != "*" && step != "**" && step != "[]" {
			return step
		}
	}
	return ""
}

// Find returns the lines of the values that the rule is about, sorted and each one once. In a
// long text, like a script, it is the line in the text that matches.
func (r Rule) Find(documents []*Node) []int {
	var lines []int
	for _, d := range documents {
		r.walk(d, d.Line, r.steps, &lines)
	}
	slices.Sort(lines)
	return slices.Compact(lines)
}

// walk follows the steps from n. line is where n is written, which is the line of its key.
func (r Rule) walk(n *Node, line int, steps []string, lines *[]int) {
	if len(steps) == 0 {
		r.match(n, line, lines)
		return
	}
	switch step, rest := steps[0], steps[1:]; step {
	case "[]":
		if n.Kind == List {
			for _, item := range n.Items {
				r.walk(item, item.Line, rest, lines)
			}
		}
	case "**":
		r.walk(n, line, rest, lines)
		for _, p := range n.Pairs {
			r.walk(p.Value, p.Line, steps, lines)
		}
		for _, item := range n.Items {
			r.walk(item, item.Line, steps, lines)
		}
	default:
		for _, p := range n.Pairs {
			if step == "*" || step == p.Key {
				r.walk(p.Value, p.Line, rest, lines)
			}
		}
	}
}

func (r Rule) match(n *Node, line int, lines *[]int) {
	switch {
	case r.value == nil:
		*lines = append(*lines, line)
	case n.Kind != Scalar:
	case n.Lines == nil || n.First == 0:
		if r.value.MatchString(n.Text) {
			*lines = append(*lines, n.Line)
		}
	default:
		found := false
		for i, text := range n.Lines {
			if r.value.MatchString(text) {
				*lines = append(*lines, n.First+i)
				found = true
			}
		}
		if !found && r.value.MatchString(n.Text) {
			*lines = append(*lines, n.Line)
		}
	}
}

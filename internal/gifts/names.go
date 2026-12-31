package gifts

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"unicode"
	"unicode/utf8"
)

const longest = 30 // letters of a name

// The rules for a name are the same as in bot/names.js, which explains them. testdata/names.json
// has examples for both.
var (
	allowed  = regexp.MustCompile(`^[\p{L}\p{N}][\p{L}\p{M}\p{N} .,'’&_!-]*$`)
	unwanted = regexp.MustCompile(`  | $|\p{M}{4}|\.(\p{N}|[\p{L}\p{M}]{2})`)
)

// fits says whether the list can show this name.
func fits(name string) bool {
	invisible := func(r rune) bool {
		return unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
	}
	return utf8.RuneCountInString(name) <= longest && allowed.MatchString(name) && !unwanted.MatchString(name) &&
		!slices.ContainsFunc([]rune(name), invisible)
}

// SetName writes the name of the person who sent a payment. An empty one takes the name away.
func (g *Gifts) SetName(id, name string) error {
	if name != "" && !fits(name) {
		return errors.New("the name isn't one that the list can show")
	}
	found := false
	for i := range g.List {
		if g.List[i].ID == id {
			g.List[i].Name, found = name, true
		}
	}
	if !found {
		return fmt.Errorf("no payment has the ID %.100q", id)
	}
	return nil
}

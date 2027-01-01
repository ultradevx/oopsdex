package gifts

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"time"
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

// SetName writes the name of the person who sent a payment. An empty one takes the name away. at is when
// somebody decided that: a later answer wins, also over a build that starts late.
func (g *Gifts) SetName(id, name string, at time.Time) error {
	if name != "" && !fits(name) {
		return errors.New("the name isn't one that the list can show")
	}
	found := false
	for i := range g.List {
		one := &g.List[i]
		if one.ID != id {
			continue
		}
		found = true
		if at.Unix() >= one.named() {
			one.Name, one.Named = name, at.UTC().Truncate(time.Second)
		}
	}
	if !found {
		return fmt.Errorf("no payment has the ID %.100q", id)
	}
	return nil
}

// named is when the name changed the last time, in seconds, or 0.
func (g Gift) named() int64 {
	if g.Named.IsZero() {
		return 0
	}
	return g.Named.Unix()
}

// Repair takes the names that our bot knows and this list doesn't. The networks still have every payment, but
// if gifts.json is lost, only the bot has the names (bot/queue.js). It also says which names somebody took
// away, so that an old copy of gifts.json doesn't bring them back.
func (g *Gifts) Repair(bot string) error {
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Second)
	defer stop()
	data, err := (&reader{address: bot, again: 3 * time.Second, most: 10 * time.Second, tries: 3}).get(ctx, "")
	if err != nil {
		return err
	}
	var answer struct {
		Names []struct {
			ID, Name string
			Time     int64
		}
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return err
	}
	if answer.Names == nil {
		return errors.New("the answer has no names")
	}
	var problems []error
	for i := range g.List {
		one := &g.List[i]
		for _, n := range answer.Names {
			missing := one.named() == 0 && one.Name == "" && n.Name != "" // the oldest names have no time
			if n.ID != one.ID || n.Time <= one.named() && !missing {
				continue
			}
			if n.Name != "" && !fits(n.Name) {
				problems = append(problems, fmt.Errorf("the name for %.100q isn't one that the list can show", n.ID))
				continue
			}
			one.Name = n.Name
			if n.Time > 0 {
				one.Named = time.Unix(n.Time, 0).UTC()
			}
		}
	}
	return errors.Join(problems...)
}

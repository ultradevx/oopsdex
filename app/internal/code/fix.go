package code

import (
	"strings"

	"github.com/ultradevx/oopsdex/app/internal/blocks"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// blocksOf reads how to fix a problem, with what the handbook says about its tests.
func blocksOf(c *handbook.Check) []blocks.Block {
	return blocks.Of(handbook.WithLabels(c.Fix, c.Tests))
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

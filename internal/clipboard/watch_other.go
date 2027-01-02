//go:build !windows

package clipboard

import (
	"context"
	"errors"
)

// CanWatch says whether this system tells a program that somebody copied something.
const CanWatch = false

var errNoWatch = errors.New("on this system, Oopsdex doesn't see what somebody copies")

// Watch is only for Windows.
func Watch(context.Context, func() bool, func(text string)) error { return errNoWatch }

// Empty is only for Windows.
func Empty(string) error { return errNoWatch }

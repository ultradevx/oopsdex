//go:build !windows && !linux

package guard

import "errors"

// WhoTurnsOff is only for Windows and Linux, see the files for them.
func WhoTurnsOff(Start) TurnsOff { return Nobody }

// TurnOff is only for these two as well.
func TurnOff(Start, bool) error { return errors.New("this system has no switch for this") }

//go:build !windows

package guard

import "errors"

// WhoTurnsOff is only for Windows, see starts_off_windows.go.
func WhoTurnsOff(Start) TurnsOff { return Nobody }

// TurnOff is only for Windows too.
func TurnOff(Start, bool) error { return errors.New("only Windows has a switch for this") }

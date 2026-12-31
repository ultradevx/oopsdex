//go:build !windows

package menu

import "errors"

// Has says whether this system has such a menu.
const Has = false

// On says whether the line is in the menu.
func On(program string) bool { return false }

// Set is only for Windows.
func Set(program string, on bool) error { return errors.New("only on Windows") }

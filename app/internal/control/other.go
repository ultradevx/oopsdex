//go:build !windows

package control

import "errors"

// macOS and Linux can follow: they need a System of their own, and a way to ask for the rights of an administrator.

// New gives this computer, or nil if Oopsdex can't change these things here.
func New(string) System { return nil }

func NewAsker(string) Asker { return Asker{} }

func NewPaths(string) Paths { return Paths{} }

func OpenWindows(string) error { return errors.New("not on this system") }

// Second is only for Windows.
func Second(string, string) (int, bool) { return 0, false }

// Hold isn't needed here.
func Hold(string) (release func()) { return func() {} }

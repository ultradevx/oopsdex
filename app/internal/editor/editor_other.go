//go:build !windows && !darwin && !linux

package editor

// places are none: Oopsdex doesn't know where the editors are on this system.
func places() []place { return nil }

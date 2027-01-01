//go:build !linux && !darwin && !windows

package guard

import "errors"

func runningOf(int) (Running, bool) { return Running{}, false }

func startedOf(int) (uint64, bool) { return 0, false }

func (r Running) stop(bool) error { return errors.New("Oopsdex can't stop a program on this system") }

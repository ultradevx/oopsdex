//go:build !linux && !darwin && !windows

package guard

const pauseWorks = false

func (r Running) setPaused(bool) error { return ErrNoPause }

func parentOf(int) int { return 0 }

// ActivityOf knows only Linux, macOS and Windows.
func ActivityOf(int) (Activity, bool) { return Activity{}, false }

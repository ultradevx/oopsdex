//go:build !linux && !darwin && !windows

package guard

func protectionLooks() ([]look, []string) { return nil, nil }

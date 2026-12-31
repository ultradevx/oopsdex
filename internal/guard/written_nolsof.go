//go:build !darwin

package guard

import "context"

func lsofWrites(context.Context, string) bool { return false }

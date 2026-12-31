package guard

import "context"

// isWrittenNow says whether a program writes to a file. If the disk doesn't answer, nobody knows it, and that counts as
// yes.
func isWrittenNow(ctx context.Context, file string) bool {
	written, err := patiently(ctx, headLimit, func() (bool, error) { return isWritten(file) || lsofWrites(ctx, file), nil })
	return err != nil || written
}

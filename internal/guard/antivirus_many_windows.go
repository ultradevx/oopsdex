package guard

import (
	"context"
	"time"
)

// scanMany asks Microsoft Defender about all files, with as few starts as possible.
func scanMany(ctx context.Context, q questions) {
	program := defender()
	d := defenderAsks{questions: q, one: scan}
	if program == "" {
		s := noDefender()
		d.off = &s
	}
	d.folder = func(ctx context.Context, folder string, limit time.Duration) ([]byte, int, error) {
		return askFor(ctx, limit, program, defenderOptions(folder)...)
	}
	d.run(ctx)
}

package guard

import (
	"context"
	"errors"
	"os"
	"time"
)

// scanMany asks Microsoft Defender about all files, with as few starts as possible.
func scanMany(ctx context.Context, q questions) {
	q, finish := withOthers(ctx, q)
	defer finish()
	program := defender()
	d := defenderAsks{questions: q, one: func(ctx context.Context, file string, _ int64) Scan { return scanDefender(ctx, file) }, probe: defenderWorks}
	if program == "" {
		s := noDefender()
		d.off = &s
	}
	d.folder = func(ctx context.Context, folder string, limit time.Duration) ([]byte, int, error) {
		return askFor(ctx, limit, program, defenderOptions(folder)...)
	}
	d.run(ctx)
}

// defenderWorks asks about a small text that Oopsdex writes itself.
func defenderWorks(ctx context.Context) bool {
	f, err := os.CreateTemp("", "oopsdex-*.txt")
	if err != nil {
		return false
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString("Oopsdex asks whether Microsoft Defender works.\n")
	if errors.Join(err, f.Close()) != nil {
		return false
	}
	s := scanDefender(ctx, f.Name())
	return !s.silent()
}

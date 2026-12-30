package logs

import (
	"bytes"
	"io"
	"testing"
	"testing/iotest"
	"unicode/utf8"
)

// read returns the lines of a log with their numbers.
func read(r io.Reader) (lines [][]byte, numbers []int, err error) {
	err = EachLine(r, func(number int, line []byte) {
		lines = append(lines, bytes.Clone(line))
		numbers = append(numbers, number)
	})
	return lines, numbers, err
}

// Whatever a file contains: line numbers only go up one at a time, no character that
// controls a terminal gets through, and the result doesn't depend on how the file
// arrives, in one piece or byte by byte. Blocks has the same lines.
func FuzzEachLine(f *testing.F) {
	f.Add([]byte("Error: one\r\nsecond\x1b[31m red\x1b[0m\n"))
	f.Add([]byte("\xff\xfeE\x00r\x00\n\x00\x3d\xd8"))
	f.Add([]byte("\xfe\xff\x00E\x00\n\xd8\x00"))
	f.Add([]byte("\x1f\x8b\x08\x00broken"))
	f.Add([]byte("\x1b["))
	f.Fuzz(func(t *testing.T, data []byte) {
		lines, numbers, err := read(bytes.NewReader(data))
		last := 0
		for i, line := range lines {
			if numbers[i] != last && numbers[i] != last+1 {
				t.Fatalf("line number %d comes after %d", numbers[i], last)
			}
			last = numbers[i]
			for j := 0; j < len(line); {
				r, size := utf8.DecodeRune(line[j:])
				if (r != utf8.RuneError || size > 1) && isControl(r) {
					t.Fatalf("control character %U is left in %q", r, line)
				}
				j += size
			}
		}
		again, againNumbers, againErr := read(iotest.OneByteReader(bytes.NewReader(data)))
		if (err == nil) != (againErr == nil) || len(again) != len(lines) {
			t.Fatalf("byte by byte: %d lines and %v, at once: %d lines and %v", len(again), againErr, len(lines), err)
		}
		for i := range lines {
			if !bytes.Equal(lines[i], again[i]) || numbers[i] != againNumbers[i] {
				t.Fatalf("byte by byte, line %d is %q instead of %q", i, again[i], lines[i])
			}
		}
		if err == nil {
			sameInBlocks(t, data, MaxPiece)
		}
	})
}

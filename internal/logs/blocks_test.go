package logs

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"math/rand/v2"
	"strings"
	"testing"
	"testing/iotest"
)

// sameInBlocks checks that Blocks and NextLine give the same lines as EachLine.
func sameInBlocks(t *testing.T, data []byte, size int) {
	t.Helper()
	lines, numbers, err := read(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	blocks, buffer := NewBlocks(bytes.NewReader(data)), make([]byte, size)
	i, number := 0, 1
	for err == nil {
		var text []byte
		text, err = blocks.Next(buffer)
		for len(text) > 0 {
			line, rest, ended := NextLine(text)
			if i == len(lines) || !bytes.Equal(line, lines[i]) || number != numbers[i] {
				t.Fatalf("blocks of %d: piece %d of %d, on line %d, is different: %.80q", size, i, len(lines), number, line)
			}
			if i++; ended {
				number++
			}
			text = rest
		}
	}
	if err != io.EOF || i != len(lines) {
		t.Fatalf("blocks of %d: %d of %d pieces, and %v", size, i, len(lines), err)
	}
}

func TestBlocks(t *testing.T) {
	x := strings.Repeat("x", MaxPiece)
	for _, text := range []string{
		"", "\n", "a", "a\r\n\r\nb", // small
		x, x + "\n", x + "\nb\n", x[1:] + "\nb", x[1:] + "\r\nb", x + "x\nb", x + x, x + x + "\n\n", // around the size of a piece
		"a\n" + x + "\n" + x + x[2:] + "\nb\n" + x,
		strings.Repeat("\n", 2*MaxPiece), strings.Repeat("line\n", MaxPiece/2),
	} {
		for _, size := range []int{MaxPiece, MaxPiece + 1, 2*MaxPiece + 7, 4 * MaxPiece} {
			sameInBlocks(t, []byte(text), size)
			sameInBlocks(t, toUTF16(text, binary.LittleEndian), size)
			sameInBlocks(t, compress(t, []byte(text)), size)
		}
	}
	r := rand.New(rand.NewPCG(1, 2))
	for range 20 {
		var log []byte
		for len(log) < 5*MaxPiece {
			log = append(log, x[:[]int{0, 1, 80, 300, MaxPiece - 1, r.IntN(MaxPiece)}[r.IntN(6)]]...)
			log = append(log, []string{"\n", "\n", "\r\n", "\r", ""}[r.IntN(5)]...)
		}
		sameInBlocks(t, log, MaxPiece+r.IntN(3*MaxPiece))
	}
}

func TestBlocksWithErrors(t *testing.T) {
	broken := errors.New("the disk is broken")
	blocks := NewBlocks(io.MultiReader(strings.NewReader("a\nb"), iotest.ErrReader(broken)))
	if text, err := blocks.Next(make([]byte, MaxPiece)); string(text) != "a\nb" || err != broken {
		t.Errorf("got %q, %v", text, err)
	}
	damaged := compress(t, bytes.Repeat([]byte("line\n"), 100))
	if _, err := NewBlocks(bytes.NewReader(damaged[:len(damaged)-9])).Next(make([]byte, MaxPiece)); !errors.Is(err, ErrDamaged) {
		t.Errorf("got %v", err)
	}
}

func TestHasControl(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	parts := []string{"a", "é", "\t", "\x1b", "\x7f", "\u0080", "\u009f", "\u00a0", "\xc2", "\x80", "\x9f", "\xe2", "🚧", "\xff", "\x00"}
	for range 20_000 {
		var line []byte
		for range r.IntN(5) {
			line = append(line, parts[r.IntN(len(parts))]...)
		}
		if got, want := hasControl(line), bytes.IndexFunc(line, isControl) >= 0; got != want {
			t.Fatalf("%q: got %v, want %v", line, got, want)
		}
	}
}

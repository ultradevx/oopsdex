package logs

import (
	"bytes"
	"io"
)

// Blocks reads a log in big blocks, so that several of them can be read through at the same
// time. Together with NextLine, it gives exactly the lines of EachLine. It waits until a block
// is full, so it isn't for a log that a program still writes to.
type Blocks struct {
	log  io.Reader
	rest []byte // the start of a line that isn't complete yet, shorter than MaxPiece
	err  error  // why there is nothing more to read
}

// NewBlocks starts to read a log. Its encoding can be any that EachLine knows.
func NewBlocks(r io.Reader) *Blocks { return &Blocks{log: decoded(r)} }

// Next fills the buffer and returns the part of it that has whole lines, or whole pieces of a
// very long line. The buffer must be at least twice as long as MaxPiece. After the last block, it
// returns io.EOF. That can be together with the last block.
func (b *Blocks) Next(buffer []byte) ([]byte, error) {
	n := copy(buffer, b.rest)
	b.rest = b.rest[:0]
	for n < len(buffer) && b.err == nil {
		var more int
		more, b.err = b.log.Read(buffer[n:])
		n += more
	}
	text := buffer[:n]
	if b.err != nil {
		return text, b.err // after the last line, no line end is missing
	}
	end := bytes.LastIndexByte(text, '\n') + 1
	end += (len(text) - end) / MaxPiece * MaxPiece
	b.rest = append(b.rest, text[end:]...)
	return text[:end], nil
}

// NextLine returns the first line of a block, like EachLine gives it to its function, and the
// block after it. If ended is false, the next line is another piece of the same one.
func NextLine(block []byte) (line, rest []byte, ended bool) {
	end := bytes.IndexByte(block[:min(len(block), MaxPiece)], '\n') + 1
	if ended = end > 0; !ended {
		end = min(len(block), MaxPiece)
	}
	return clean(bytes.TrimRight(block[:end], "\r\n")), block[end:], ended
}

package explain

import (
	"bytes"
	"io"
	"runtime"
	"unicode/utf8"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// A log is read in two steps. The slow one looks at each line alone, so several goroutines can
// do it for different parts of the log: that is the scanner. The fast one goes through the
// lines in their order, and does everything that depends on earlier lines: that is the collector.

const (
	// blockSize is how much of a log a goroutine gets at once. A log that fits into one block
	// needs no other goroutine.
	blockSize = 256 << 10
	// maxScanners is where more goroutines hardly help, because only one can read the log.
	maxScanners = 4
)

// seen is what a line has, without a look at the lines around it.
type seen struct {
	line  []byte
	known []known
	wrong bool   // it has a word like "error"
	shape *shape // nil if nobody looked yet
}

// known is a known error in a line. Each entry is there only once.
type known struct {
	entry  *handbook.Entry
	text   []byte // from where the error starts
	inJSON bool   // it is in a text of the line. Only the whole line has the name of a password, as in {"password":"..."}
}

// scanner looks for errors in lines.
type scanner struct {
	index    *handbook.Index
	possible []*handbook.Entry // only here to use its memory again
}

func newScanner(entries []handbook.Entry) scanner {
	return scanner{index: handbook.NewIndex(entries)}
}

func (s *scanner) line(line []byte) seen {
	found := seen{line: line, wrong: looksLikeError(line)}
	s.text(&found, line, false)
	if len(s.possible) == 0 && bytes.IndexByte(line, '\\') < 0 && utf8.Valid(line) {
		return found // without a backslash, the texts of JSON are parts of the line, so nothing is in them either
	}
	jsonTexts(line, func(text []byte) { s.text(&found, text, true) })
	return found
}

// text looks for every entry in a line, or in a text of it.
func (s *scanner) text(found *seen, text []byte, inJSON bool) {
	s.possible = s.index.Possible(text, s.possible[:0])
next:
	for _, e := range s.possible {
		for _, k := range found.known {
			if k.entry == e {
				continue next
			}
		}
		if start := e.Find(text); start >= 0 {
			found.known = append(found.known, known{entry: e, text: text[start:], inJSON: inJSON})
		}
	}
}

// block is a part of a log, and what a scanner saw in it.
type block struct {
	buffer []byte
	text   []byte // whole lines, in the buffer
	lines  int    // how many lines end in it
	seen   []place
	ready  chan struct{} // closed when the scanner is done
}

func (b *block) fill(from *logs.Blocks) (err error) {
	b.text, err = from.Next(b.buffer)
	return err
}

// place is a line that can change the report.
type place struct {
	seen
	number     int // 0 for the first line of the block
	start, end int // where it is in the block
}

// block looks at all lines of a block. It leaves out those that change nothing, which are nearly
// all lines of most logs.
func (s *scanner) block(b *block) {
	b.lines, b.seen = 0, b.seen[:0]
	start, sameLine := 0, true // the block before can end in the middle of a very long line
	for start < len(b.text) {
		line, rest, ended := logs.NextLine(b.text[start:])
		end := len(b.text) - len(rest)
		if found := s.line(line); sameLine || found.wrong || len(found.known) > 0 {
			found.shape = shapeOf(line)
			b.seen = append(b.seen, place{seen: found, number: b.lines, start: start, end: end})
		}
		if ended {
			b.lines++
		}
		start, sameLine = end, !ended
	}
}

// block adds the lines of a block to the report.
func (c *collector) block(b *block) {
	done := 0
	for _, p := range b.seen {
		c.quiet(b.text[done:p.start])
		c.add(c.next+p.number, p.seen)
		done = p.end
	}
	c.quiet(b.text[done:])
	c.next += b.lines
}

// quiet adds lines without any error. They only say where the message of an error ends.
func (c *collector) quiet(text []byte) {
	for len(text) > 0 && !c.others.idle() {
		var line []byte
		line, text, _ = logs.NextLine(text)
		c.others.line(0, seen{line: line}, false)
	}
}

// read adds all lines of a log.
func (c *collector) read(r io.Reader) error {
	return c.readBlocks(r, blockSize, min(runtime.GOMAXPROCS(0), maxScanners))
}

func (c *collector) readBlocks(r io.Reader, size, scanners int) error {
	from := logs.NewBlocks(r)
	b := &block{buffer: make([]byte, size)}
	err := b.fill(from)
	if err == nil && scanners > 1 {
		err = c.share(from, b, scanners)
	} else {
		for {
			c.scanner.block(b)
			c.block(b)
			if err != nil {
				break
			}
			err = b.fill(from)
		}
	}
	if err == io.EOF {
		return nil
	}
	return err
}

// share reads the rest of a log with several scanners. Each block goes to one of them and, in
// the order of the log, to the collector. The number of blocks is fixed, so the memory doesn't
// grow with the log. At the end of the log, it returns io.EOF.
func (c *collector) share(from *logs.Blocks, first *block, scanners int) (err error) {
	count := 2 * scanners
	free, scan, order := make(chan *block, count), make(chan *block, count), make(chan *block, count)
	for range count - 1 {
		free <- &block{buffer: make([]byte, len(first.buffer))}
	}
	for range scanners {
		go func() {
			s := scanner{index: c.scanner.index}
			for b := range scan {
				s.block(b)
				close(b.ready)
			}
		}()
	}
	give := func(b *block) {
		b.ready = make(chan struct{})
		scan <- b
		order <- b
	}
	go func() {
		give(first)
		for err == nil {
			b := <-free
			err = b.fill(from)
			give(b)
		}
		close(scan)
		close(order)
	}()
	for b := range order {
		<-b.ready
		c.block(b)
		free <- b
	}
	return err
}

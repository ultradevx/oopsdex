// Package office finds the macros in documents of Microsoft Office. It only reads their text, and never runs a line.
package office

import (
	"encoding/binary"
	"errors"
	"io"
	"unicode/utf16"
)

// The old format of Office is like a small disk with folders and files: [MS-CFB]. The new one is a ZIP file, but its macros
// are in one file of the old format. Everything in it comes from strangers, so each list ends after as many parts as the
// file can have, also if it leads back to its start.

var errBroken = errors.New("this file is damaged")

const (
	maxStream  = 32 << 20 // of one file in it
	maxEntries = 20000    // files and folders
)

const (
	typeFolder = 1
	typeFile   = 2
	typeRoot   = 5
	nothing    = 0xFFFFFFFF // no other entry
	lastSector = 0xFFFFFFFA // all numbers from here on have another meaning
)

// budget is how much work one document can make. A small file can say a thousand times that the same large part is in it.
type budget struct {
	bytes   int // to read and to unpack
	text    int // of macros
	folders int // with macros
}

func newBudget() *budget { return &budget{bytes: 256 << 20, text: 20 << 20, folders: 100} }

// spend says whether this much work is still fine.
func (b *budget) spend(bytes int) bool {
	b.bytes -= bytes
	return b.bytes >= 0
}

// disk is an opened file of the old format.
type disk struct {
	r       io.ReaderAt
	left    *budget
	shift   uint // the size of a sector is 1 << shift
	sectors uint32
	fat     []uint32 // the sector that comes after each sector
	mini    []uint32 // the same for the small ones
	small   []byte   // all files that are smaller than cutoff are in here
	cutoff  uint32
	entries []entry
}

type entry struct {
	name               string
	kind               byte
	left, right, child uint32
	start              uint32
	size               uint64
}

func openDisk(r io.ReaderAt, size int64, left *budget) (*disk, error) {
	head := make([]byte, 512)
	if _, err := r.ReadAt(head, 0); err != nil || string(head[:8]) != "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1" {
		return nil, errBroken
	}
	number := func(at int) uint32 { return binary.LittleEndian.Uint32(head[at:]) }
	d := &disk{r: r, left: left, shift: uint(binary.LittleEndian.Uint16(head[30:])), cutoff: number(56)}
	if d.shift != 9 && d.shift != 12 || head[32] != 6 || d.cutoff > 1<<16 {
		return nil, errBroken
	}
	if d.sectors = uint32(min(size>>d.shift, 1<<26)); d.sectors == 0 {
		return nil, errBroken
	}

	// Where the parts of the first list are: 109 in the head, and the rest in sectors of their own.
	var parts []uint32
	for at := 76; at < 512; at += 4 {
		parts = append(parts, number(at))
	}
	each := 1 << (d.shift - 2) // numbers in a sector
	most := int(d.sectors)/each + 1
	for next, n := number(68), 0; next < lastSector && n <= most/(each-1)+1; n++ {
		b, err := d.sector(next)
		if err != nil {
			return nil, err
		}
		list := numbers(b)
		parts, next = append(parts, list[:each-1]...), list[each-1]
	}
	for _, part := range parts {
		if part >= lastSector {
			continue
		}
		if len(d.fat) > most*each {
			break
		}
		b, err := d.sector(part)
		if err != nil {
			return nil, err
		}
		d.fat = append(d.fat, numbers(b)...)
	}

	list, err := d.chain(number(48), maxEntries*128)
	if err != nil {
		return nil, err
	}
	for ; len(list) >= 128; list = list[128:] {
		d.entries = append(d.entries, readEntry(list[:128], d.shift))
	}
	if len(d.entries) == 0 || d.entries[0].kind != typeRoot {
		return nil, errBroken
	}
	if number(60) < lastSector {
		b, err := d.chain(number(60), maxStream)
		if err != nil {
			return nil, err
		}
		d.mini = numbers(b)
		if d.small, err = d.chain(d.entries[0].start, int(min(d.entries[0].size, maxStream))); err != nil {
			return nil, err
		}
	}
	return d, nil
}

func readEntry(b []byte, shift uint) entry {
	e := entry{kind: b[66], left: binary.LittleEndian.Uint32(b[68:]), right: binary.LittleEndian.Uint32(b[72:]), child: binary.LittleEndian.Uint32(b[76:]),
		start: binary.LittleEndian.Uint32(b[116:]), size: binary.LittleEndian.Uint64(b[120:])}
	if shift == 9 {
		e.size &= 0xFFFFFFFF // the older version can have anything in the other half
	}
	long := min(int(binary.LittleEndian.Uint16(b[64:])), 64)
	letters := make([]uint16, 0, 32)
	for at := 0; at+1 < long; at += 2 {
		if l := binary.LittleEndian.Uint16(b[at:]); l != 0 {
			letters = append(letters, l)
		}
	}
	e.name = string(utf16.Decode(letters))
	return e
}

func numbers(b []byte) []uint32 {
	out := make([]uint32, len(b)/4)
	for i := range out {
		out[i] = binary.LittleEndian.Uint32(b[4*i:])
	}
	return out
}

func (d *disk) sector(n uint32) ([]byte, error) {
	if n >= d.sectors || !d.left.spend(1<<d.shift) {
		return nil, errBroken
	}
	b := make([]byte, 1<<d.shift)
	// The last one can be shorter than it should be.
	if got, err := d.r.ReadAt(b, (int64(n)+1)<<d.shift); got == 0 || err != nil && err != io.EOF {
		return nil, errBroken
	}
	return b, nil
}

// chain reads the sectors that follow each other, until the end or until this many bytes.
func (d *disk) chain(first uint32, most int) ([]byte, error) {
	var out []byte
	for n, steps := first, uint32(0); n < lastSector && len(out) < most; steps++ {
		if steps > d.sectors || int64(n) >= int64(len(d.fat)) {
			return nil, errBroken
		}
		b, err := d.sector(n)
		if err != nil {
			return nil, err
		}
		out, n = append(out, b...), d.fat[n]
	}
	return out[:min(len(out), most)], nil
}

// file reads the start of one file in it, at most this many bytes.
func (d *disk) file(e entry, most int) (b []byte, err error) {
	most = int(min(e.size, uint64(most)))
	if e.size >= uint64(d.cutoff) {
		return d.chain(e.start, most)
	}
	for n, steps := e.start, 0; n < lastSector && len(b) < most; steps++ {
		at := int64(n) << 6
		if steps > len(d.mini) || int64(n) >= int64(len(d.mini)) || at+64 > int64(len(d.small)) || !d.left.spend(64) {
			return nil, errBroken
		}
		b, n = append(b, d.small[at:at+64]...), d.mini[n]
	}
	return b[:min(len(b), most)], nil
}

// in gives what is in a folder. Its entries are a tree, and a broken one can lead back to its start.
func (d *disk) in(folder uint32) (list []uint32) {
	seen := map[uint32]bool{}
	next := []uint32{d.entries[folder].child}
	for len(next) > 0 {
		n := next[len(next)-1]
		next = next[:len(next)-1]
		if n == nothing || int64(n) >= int64(len(d.entries)) || seen[n] {
			continue
		}
		seen[n] = true
		e := d.entries[n]
		if e.kind == typeFolder || e.kind == typeFile {
			list = append(list, n)
		}
		next = append(next, e.right, e.left)
	}
	return list
}

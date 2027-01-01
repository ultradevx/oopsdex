package office

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"io"
	"path"
	"strings"
	"unicode/utf16"
)

// Macros is what a document has in it.
type Macros struct {
	Modules []Module
	Sheets  bool // an Excel file has macros in its cells. They are older than VBA, and nobody reads them here
	Locked  bool // the document has a password, so nobody can see everything
	Closed  bool // there are macros, or there can be, but nobody can read them
	OldShow bool // an old file of PowerPoint. It keeps its macros in another place
}

const (
	maxFiles = 500      // files in a document that can have macros
	maxOwn   = 64 << 20 // of one of them
)

// Read looks for the macros of a document. Without any, all of Macros is empty.
func Read(r io.ReaderAt, size int64) Macros {
	var m Macros
	left := newBudget()
	head := make([]byte, 4)
	if _, err := r.ReadAt(head, 0); err == nil && string(head) == "PK\x03\x04" {
		m.readZip(r, size, left)
	} else {
		m.readOld(r, size, left)
	}
	return m
}

// readZip is for the new format. The name of the file with the macros is normally vbaProject.bin, but Office goes by
// another file in there that says which one it is. So every file that begins like one counts.
func (m *Macros) readZip(r io.ReaderAt, size int64, left *budget) {
	z, err := zip.NewReader(r, size)
	if z == nil || err != nil && err != zip.ErrInsecurePath {
		m.Closed = true
		return
	}
	files := 0
	for _, f := range z.File {
		name := strings.ToLower(strings.ReplaceAll(f.Name, `\`, "/"))
		if strings.HasPrefix(name, "xl/macrosheets/") {
			m.Sheets = true
		}
		macros := path.Base(name) == "vbaproject.bin"
		if ending := path.Ext(name); ending == ".xml" || ending == ".rels" || f.UncompressedSize64 < 512 && !macros {
			continue
		}
		if files++; files > maxFiles {
			m.Closed = true
			return
		}
		data, old := readOwn(f, left)
		switch {
		case old && data != nil:
			m.readOld(bytes.NewReader(data), int64(len(data)), left)
		case old, macros: // too large, or nobody can unpack it
			m.Closed = true
		}
	}
}

// readOwn unpacks a file in a ZIP file, if it has the old format. data is nil if that isn't possible.
func readOwn(f *zip.File, left *budget) (data []byte, old bool) {
	in, err := f.Open()
	if err != nil {
		return nil, false
	}
	defer in.Close()
	head := make([]byte, 8)
	if _, err := io.ReadFull(in, head); err != nil || string(head) != "\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1" {
		return nil, false
	}
	rest, err := io.ReadAll(io.LimitReader(in, maxOwn+1))
	if err != nil || len(rest) > maxOwn || !left.spend(len(rest)) {
		return nil, true
	}
	return append(head, rest...), true
}

// readOld is for the old format, and for the file with the macros in the new one.
func (m *Macros) readOld(r io.ReaderAt, size int64, left *budget) {
	d, err := openDisk(r, size, left)
	if err != nil {
		m.Closed = true
		return
	}
	// Word and Excel have the macros in other folders, and a document in a document has its own. So all of them count.
	for i, e := range d.entries {
		switch name := strings.ToLower(e.name); {
		case e.kind == typeFolder && name == "vba":
			if left.folders--; left.folders < 0 {
				m.Closed = true
				return
			}
			if !d.has(uint32(i), "dir") {
				continue
			}
			list, ok := d.modules(uint32(i))
			m.Modules, m.Closed = append(m.Modules, list...), m.Closed || !ok
		case e.kind != typeFile:
		case name == "encryptedpackage": // a file of the new format with a password
			m.Locked = true
		case name == "powerpoint document":
			m.OldShow = true
		case name == "worddocument":
			const encrypted = 0x0100 // in the flags at its start, [MS-DOC] 2.5.2
			if b, err := d.file(e, 64); err == nil && len(b) >= 12 && binary.LittleEndian.Uint16(b[10:])&encrypted != 0 {
				m.Locked = true
			}
		case name == "workbook" || name == "book":
			if b, err := d.file(e, maxStream); err == nil {
				sheets, locked := readWorkbook(b)
				m.Sheets, m.Locked = m.Sheets || sheets, m.Locked || locked
			}
		}
	}
}

func (d *disk) has(folder uint32, name string) bool {
	for _, n := range d.in(folder) {
		if e := d.entries[n]; e.kind == typeFile && strings.EqualFold(e.name, name) {
			return true
		}
	}
	return false
}

// readWorkbook looks at the list of sheets at the start of an old Excel file: [MS-XLS] 2.4.28.
func readWorkbook(b []byte) (sheets, locked bool) {
	const end, password, sheet = 0x000A, 0x002F, 0x0085
	for len(b) >= 4 {
		id, long := binary.LittleEndian.Uint16(b), int(binary.LittleEndian.Uint16(b[2:]))
		if b = b[4:]; long > len(b) || id == end {
			break
		}
		switch {
		case id == password:
			return sheets, true // what comes now, nobody can read
		case id == sheet && long >= 6 && b[5] == 1:
			sheets = true
		}
		b = b[long:]
	}
	return sheets, false
}

// wide reads a text with two bytes for each letter.
func wide(b []byte) string {
	letters := make([]uint16, len(b)/2)
	for i := range letters {
		letters[i] = binary.LittleEndian.Uint16(b[2*i:])
	}
	return string(utf16.Decode(letters))
}

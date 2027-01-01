package office

import (
	"encoding/binary"
	"slices"
	"strings"
	"unicode/utf8"
)

// Module is one part of the macros of a document, like "ThisDocument".
type Module struct {
	Name   string
	Text   string // as somebody wrote it, without the lines that Office doesn't show
	Closed bool   // nobody can read its text. What Office compiled from it can still run
}

const (
	maxModules = 2000
	maxList    = 4 << 20 // the list of them
)

// unpack takes the compression of [MS-OVBA] 2.4.1 away: pieces of 4096 bytes, with letters and with places where the same
// letters were before.
func unpack(b []byte, most int) (out []byte, ok bool) {
	if len(b) == 0 || b[0] != 1 {
		return nil, false
	}
	b = b[1:]
	for len(b) >= 2 && len(out) < most {
		head := binary.LittleEndian.Uint16(b)
		if head>>12&7 != 3 {
			return out, false
		}
		end := min(int(head&0x0FFF)+3, len(b))
		piece := b[2:end]
		b = b[end:]
		if head>>15 == 0 { // it isn't compressed
			out = append(out, piece...)
			continue
		}
		start := len(out)
		for len(piece) > 0 {
			flags := piece[0]
			piece = piece[1:]
			for bit := 0; bit < 8 && len(piece) > 0; bit++ {
				if flags>>bit&1 == 0 {
					out, piece = append(out, piece[0]), piece[1:]
					continue
				}
				if len(piece) < 2 {
					return out, false
				}
				token := int(binary.LittleEndian.Uint16(piece))
				piece = piece[2:]
				// The farther from the start of the piece, the more of the token says where the letters were.
				far := uint(4)
				for 1<<far < len(out)-start {
					far++
				}
				long, back := token&(1<<(16-far)-1)+3, token>>(16-far)+1
				if back > len(out)-start {
					return out, false
				}
				for range long {
					out = append(out, out[len(out)-back])
				}
			}
			if len(out)-start > 4096 {
				return out, false
			}
		}
	}
	return out[:min(len(out), most)], true
}

// place says where the text of a module is.
type place struct {
	name, file string
	offset     uint32
	named      bool // it has an offset
}

// readList reads the list of all modules, the file "dir" of [MS-OVBA] 2.3.4.2. page is the number of the letters that are
// used, like 1252.
func readList(b []byte) (list []place, page uint16) {
	const (
		codePage, version            = 0x0003, 0x0009
		moduleName, moduleNameWide   = 0x0019, 0x0047
		moduleFile, moduleOffset     = 0x001A, 0x0031
		moduleFileWide, endOfModules = 0x0032, 0x0010
	)
	for len(b) >= 6 && len(list) < maxModules {
		id, long := binary.LittleEndian.Uint16(b), int(min(binary.LittleEndian.Uint32(b[2:]), 1<<30))
		if id == version {
			long = 6 // its length is wrong on purpose
		}
		b = b[6:]
		if long > len(b) {
			break
		}
		data := b[:long]
		b = b[long:]
		last := len(list) - 1
		switch {
		case id == codePage && long == 2:
			page = binary.LittleEndian.Uint16(data)
		case id == moduleName:
			list = append(list, place{name: string(data)})
		case id == endOfModules && last >= 0:
			return list, page
		case last < 0:
		case id == moduleNameWide && long > 0:
			list[last].name = wide(data)
		case id == moduleFile:
			list[last].file = letters(data, page)
		case id == moduleFileWide && long > 0:
			list[last].file = wide(data)
		case id == moduleOffset && long == 4:
			list[last].offset, list[last].named = binary.LittleEndian.Uint32(data), true
		}
	}
	return list, page
}

// letters makes a text of bytes. Only the letters of Western Europe are sure, all others that aren't simple become "?".
func letters(b []byte, page uint16) string {
	if page == 65001 && utf8.Valid(b) {
		return string(b)
	}
	var out strings.Builder
	for _, c := range b {
		switch {
		case c < 0x80, page == 1252 && c >= 0xA0:
			out.WriteRune(rune(c))
		default:
			out.WriteByte('?')
		}
	}
	return out.String()
}

// shown takes out the lines that Office writes itself and doesn't show, so that the numbers of the lines are the same.
func shown(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(strings.ReplaceAll(text, "\r", "\n"), "\n")
	return strings.Join(slices.DeleteFunc(lines, func(line string) bool { return strings.HasPrefix(line, "Attribute ") }), "\n")
}

// modules reads the macros in the folder "VBA". ok is false if its list can't be read.
func (d *disk) modules(folder uint32) (list []Module, ok bool) {
	files := map[string]entry{}
	for _, n := range d.in(folder) {
		if e := d.entries[n]; e.kind == typeFile {
			files[strings.ToLower(e.name)] = e
		}
	}
	packed, err := d.file(files["dir"], maxStream)
	if err != nil {
		return nil, false
	}
	names, ok := unpack(packed, maxList)
	if !d.left.spend(len(names)) || !ok {
		return nil, false
	}
	places, page := readList(names)
	for _, p := range places {
		m := Module{Name: p.name, Closed: true}
		e, there := files[strings.ToLower(p.file)]
		if there && p.named && d.left.text > 0 { // all others stay closed, and cost nothing
			most := d.left.text
			if data, err := d.file(e, maxStream); err == nil && int64(p.offset) < int64(len(data)) {
				text, ok := unpack(data[p.offset:], most)
				d.left.text -= len(text) // also if it is broken: it was work too
				if ok && len(text) > 0 && len(text) < most {
					m.Text, m.Closed = shown(letters(text, page)), false
				}
			}
		}
		list = append(list, m)
	}
	return list, true
}

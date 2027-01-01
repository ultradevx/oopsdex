// Package officetest makes documents with macros for tests. Nobody can open them in Office, and nothing in them runs.
package officetest

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"slices"
	"unicode/utf16"
)

const none = 0xFFFFFFFF // no other entry

// Node is a file, or a folder if it has others.
type Node struct {
	Name string
	Data []byte
	In   []*Node
}

// Pack is the simplest way to write the compression: it only has letters.
func Pack(text string) []byte {
	out := []byte{1}
	for piece := range slices.Chunk([]byte(text), 3600) {
		var p []byte
		for eight := range slices.Chunk(piece, 8) {
			p = append(append(p, 0), eight...)
		}
		out = append(binary.LittleEndian.AppendUint16(out, uint16(len(p)-1)|0xB000), p...)
	}
	return out
}

// Project gives the folder VBA with these modules. Each text is name, text, name, text.
func Project(modules ...string) *Node {
	record := func(b []byte, id uint16, data []byte) []byte {
		return append(binary.LittleEndian.AppendUint32(binary.LittleEndian.AppendUint16(b, id), uint32(len(data))), data...)
	}
	dir := record(nil, 1, []byte{3, 0, 0, 0})
	dir = record(dir, 3, []byte{0xE4, 4}) // 1252
	dir = append(dir, 9, 0, 4, 0, 0, 0, 1, 2, 3, 4, 5, 6)
	vba := &Node{Name: "VBA"}
	for i := 0; i < len(modules); i += 2 {
		const compiled = "what Office compiled from it"
		dir = record(dir, 0x19, []byte(modules[i]))
		dir = record(record(dir, 0x1A, []byte(modules[i])), 0x32, make([]byte, 0))
		dir = record(record(dir, 0x31, []byte{byte(len(compiled)), 0, 0, 0}), 0x2B, nil)
		vba.In = append(vba.In, &Node{Name: modules[i], Data: append([]byte(compiled), Pack("Attribute VB_Name = \""+modules[i]+"\"\r\n"+modules[i+1])...)})
	}
	vba.In = append(vba.In, &Node{Name: "dir", Data: Pack(string(record(dir, 0x10, nil)))})
	return vba
}

// Write makes a file of the old format. Its head says that even a small file is in the normal list, and not in the one
// for small ones. The real file in testdata has both.
func Write(root ...*Node) []byte {
	var entries, data []byte
	var fat []uint32
	add := func(b []byte) uint32 {
		if len(b) == 0 {
			return 0xFFFFFFFE
		}
		first := uint32(len(fat))
		for n := 0; n < len(b); n += 512 {
			next := uint32(len(fat) + 1)
			if n+512 >= len(b) {
				next = 0xFFFFFFFE
			}
			fat = append(fat, next)
			data = append(append(data, b[n:min(n+512, len(b))]...), make([]byte, 512-min(512, len(b)-n))...)
		}
		return first
	}
	type row struct {
		n           *Node
		kind        byte
		right, down uint32
		start       uint32
	}
	rows := []row{{n: &Node{Name: "Root Entry", In: root}, kind: 5, right: none, down: none, start: 0xFFFFFFFE}}
	for i := 0; i < len(rows); i++ {
		if len(rows[i].n.In) == 0 {
			continue
		}
		rows[i].down = uint32(len(rows))
		for j, n := range rows[i].n.In {
			r := row{n: n, kind: 2, right: uint32(len(rows) + 1), down: none}
			if j == len(rows[i].n.In)-1 {
				r.right = none
			}
			if n.In != nil {
				r.kind, r.start = 1, 0xFFFFFFFE
			} else {
				r.start = add(n.Data)
			}
			rows = append(rows, r)
		}
	}
	number := binary.LittleEndian.AppendUint32
	for _, r := range rows {
		name := make([]byte, 64)
		for i, l := range utf16.Encode([]rune(r.n.Name)) {
			binary.LittleEndian.PutUint16(name[2*i:], l)
		}
		e := append(binary.LittleEndian.AppendUint16(name, uint16(2*len(r.n.Name)+2)), r.kind, 1)
		e = append(number(number(number(e, none), r.right), r.down), make([]byte, 36)...)
		e = append(number(number(e, r.start), uint32(len(r.n.Data))), 0, 0, 0, 0)
		entries = append(entries, e...)
	}
	list := add(entries)
	where := uint32(len(fat))
	parts := uint32(len(fat)/127 + 1)
	for range parts {
		fat = append(fat, 0xFFFFFFFD)
	}
	head := append([]byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"), make([]byte, 16)...)
	head = append(head, 0x3E, 0, 3, 0, 0xFE, 0xFF, 9, 0, 6, 0, 0, 0, 0, 0, 0, 0)
	head = append(number(number(number(head, 0), parts), list), 0, 0, 0, 0)
	head = number(number(number(number(number(head, 0), 0xFFFFFFFE), 0), 0xFFFFFFFE), 0)
	for i := range uint32(109) {
		if i < parts {
			head = number(head, where+i)
		} else {
			head = number(head, none)
		}
	}
	out := append(head, data...)
	for len(fat) < int(parts)*128 {
		fat = append(fat, none)
	}
	for _, n := range fat {
		out = number(out, n)
	}
	return out
}

// Zip makes a file of the new format.
func Zip(files map[string][]byte) []byte {
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	for name, data := range files {
		f, _ := z.Create(name)
		f.Write(data)
	}
	z.Close()
	return b.Bytes()
}

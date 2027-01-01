package office

import (
	"bytes"
	"context"
	"encoding/binary"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/office/officetest"
)

func read(data []byte) Macros {
	return Read(context.Background(), bytes.NewReader(data), int64(len(data)))
}

// The file is from XlsxWriter by John McNamara, see testdata/README.md. It has one macro that only says hello.
func TestRealFile(t *testing.T) {
	data, err := os.ReadFile("testdata/vbaProject.bin")
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string][]byte{"alone": data, "in a new document": officetest.Zip(map[string][]byte{"xl/workbook.xml": nil, "xl/vbaProject.bin": data}), "with another name": officetest.Zip(map[string][]byte{"xl/picture.png": data})} {
		m := read(file)
		var names []string
		for _, one := range m.Modules {
			names = append(names, one.Name)
			if one.Closed || one.Name != "Module1" && strings.TrimSpace(one.Text) != "" {
				t.Errorf("%s: got %+v", name, one)
			}
			if one.Name == "Module1" && strings.TrimSpace(one.Text) != "Sub say_hello()\n    MsgBox (\"Hello from Python!\")\nEnd Sub" {
				t.Errorf("%s: got %q", name, one.Text)
			}
		}
		if !slices.Equal(names, []string{"ThisWorkbook", "Sheet1", "Module1", "ThisWorkbook1", "Sheet2"}) || m.Closed || m.Locked || m.Sheets || m.OldShow {
			t.Errorf("%s: got %q and %+v", name, names, m)
		}
	}
}

// The example from [MS-OVBA] 3.2.1 to 3.2.3.
func TestUnpack(t *testing.T) {
	for packed, want := range map[string]string{
		"\x01\x19\xB0\x00abcdefgh\x00ijklmnop\x00qrstuv.": "abcdefghijklmnopqrstuv.",
		"\x01\x2F\xB0\x00\x23\x61\x61\x61\x62\x63\x64\x65\x82\x66\x00\x70\x61\x67\x68\x69\x6A\x01\x38\x08\x61\x6B\x6C\x00\x30\x6D\x6E\x6F\x70\x06\x71\x02\x70\x04\x10\x72\x73\x74\x75\x76\x10\x77\x78\x79\x7A\x00\x3C": "#aaabcdefaaaaghijaaaaaklaaamnopqaaaaaaaaaaaarstuvwxyzaaa",
		"\x01\x03\xB0\x02\x61\x45\x00": "a" + strings.Repeat("a", 72),
	} {
		if got, ok := unpack([]byte(packed), 1<<20); !ok || string(got) != want {
			t.Errorf("got %q, %v, want %q", got, ok, want)
		}
	}
	for _, broken := range []string{"", "\x00", "\x01\x19\x00abc", "\x01\x03\xB0\x01\x00\x00", "\x01\x03\xB0\x02\x61\xFF\xFF"} {
		if got, ok := unpack([]byte(broken), 1<<20); ok {
			t.Errorf("%q: got %q", broken, got)
		}
	}
	// 30 KB can become 5 MB. It stops before that.
	bomb := []byte("\x01")
	for range 5000 {
		bomb = append(bomb, "\x03\xB0\x02\x61\xFC\x0F"...)
	}
	if got, _ := unpack(bomb, 100_000); len(got) > 100_000 {
		t.Errorf("got %d bytes", len(got))
	}
}

func TestOldFiles(t *testing.T) {
	hello := "Sub Hello()\r\n  MsgBox \"Gr\xfc\xdfe\"\r\nEnd Sub\r\n"
	word := func(flags byte) *officetest.Node {
		return &officetest.Node{Name: "WordDocument", Data: append(make([]byte, 11), append([]byte{flags}, make([]byte, 500)...)...)}
	}
	m := read(officetest.Write(word(0), &officetest.Node{Name: "Macros", In: []*officetest.Node{officetest.Project("ThisDocument", "", "Modul1", hello), {Name: "PROJECT", Data: []byte("x")}}}))
	if len(m.Modules) != 2 || m.Modules[1].Name != "Modul1" || m.Modules[1].Text != "Sub Hello()\n  MsgBox \"Grüße\"\nEnd Sub\n" || m.Closed || m.Locked {
		t.Errorf("Word: got %+v", m)
	}
	if m := read(officetest.Write(word(1))); !m.Locked || len(m.Modules) > 0 {
		t.Errorf("Word with a password: got %+v", m)
	}
	if m := read(officetest.Write(word(0))); !reflectEmpty(m) {
		t.Errorf("Word without a macro: got %+v", m)
	}
	if m := read(officetest.Write(&officetest.Node{Name: "EncryptedPackage", Data: []byte("x")})); !m.Locked {
		t.Errorf("a new file with a password: got %+v", m)
	}
	if m := read(officetest.Write(&officetest.Node{Name: "PowerPoint Document", Data: []byte("x")})); !m.OldShow {
		t.Errorf("PowerPoint: got %+v", m)
	}
	record := func(id uint16, data ...byte) []byte {
		return append(binary.LittleEndian.AppendUint16(binary.LittleEndian.AppendUint16(nil, id), uint16(len(data))), data...)
	}
	begin, normal, macros, end := record(0x809, 0, 6, 5, 0), record(0x85, 0, 0, 0, 0, 0, 0, 1, 0, 'a'), record(0x85, 0, 0, 0, 0, 2, 1, 1, 0, 'b'), record(0xA)
	for name, one := range map[string]struct {
		file           []byte
		sheets, locked bool
	}{
		"normal": {slices.Concat(begin, normal, end, macros), false, false}, "with macros in cells": {slices.Concat(begin, normal, macros, end), true, false},
		"with a password": {slices.Concat(begin, record(0x2F, 1, 0), macros, end), false, true}, "cut": {slices.Concat(begin, macros[:7]), false, false},
	} {
		if m := read(officetest.Write(&officetest.Node{Name: "Workbook", Data: one.file})); m.Sheets != one.sheets || m.Locked != one.locked {
			t.Errorf("Excel %s: got %+v", name, m)
		}
	}
	if m := read(officetest.Zip(map[string][]byte{"xl/workbook.xml": nil, "xl/macrosheets/sheet1.xml": []byte("x")})); !m.Sheets {
		t.Errorf("new Excel with macros in cells: got %+v", m)
	}
}

func reflectEmpty(m Macros) bool {
	return len(m.Modules) == 0 && !m.Sheets && !m.Locked && !m.Closed && !m.OldShow
}

// Somebody can take the text out of a macro, and what Office compiled from it still runs.
func TestMissingText(t *testing.T) {
	vba := officetest.Project("Modul1", "Sub A()\r\nEnd Sub", "Modul2", "Sub B()\r\nEnd Sub")
	clear(vba.In[0].Data[28:])
	m := read(officetest.Write(&officetest.Node{Name: "Macros", In: []*officetest.Node{vba}}))
	if len(m.Modules) != 2 || !m.Modules[0].Closed || m.Modules[1].Closed {
		t.Errorf("got %+v", m)
	}
	vba.In = vba.In[1:] // the file is gone, but the list still has it
	if m := read(officetest.Write(&officetest.Node{Name: "Macros", In: []*officetest.Node{vba}})); len(m.Modules) != 2 || !m.Modules[0].Closed {
		t.Errorf("got %+v", m)
	}
	vba.In[len(vba.In)-1].Data = []byte("broken")
	if m := read(officetest.Write(&officetest.Node{Name: "Macros", In: []*officetest.Node{vba}})); !m.Closed {
		t.Errorf("a broken list: got %+v", m)
	}
}

// Every list can lead back to its start.
func TestCircles(t *testing.T) {
	good := officetest.Write(&officetest.Node{Name: "Macros", In: []*officetest.Node{officetest.Project("Modul1", strings.Repeat("' long\r\n", 500))}})
	limit := time.Now().Add(20 * time.Second)
	for at := 0; at+4 <= len(good) && time.Now().Before(limit); at += 4 {
		for _, n := range []uint32{0, 1, 2, nothing} {
			bad := slices.Clone(good)
			binary.LittleEndian.PutUint32(bad[at:], n)
			read(bad)
		}
	}
	for cut := 0; cut < len(good); cut += 100 {
		read(good[:cut])
	}
}

// A file with 3 MB says a thousand times that its largest part is a macro. It must not take minutes.
func TestManyTimes(t *testing.T) {
	var modules []string
	for range 1000 {
		modules = append(modules, "M", "Sub A()")
	}
	vba := officetest.Project(modules...)
	vba.In = []*officetest.Node{{Name: "M", Data: append([]byte("what Office compiled from it"), officetest.Pack(strings.Repeat("' long\r\n", 300_000))...)}, vba.In[len(vba.In)-1]}
	var all []*officetest.Node
	for range 60 {
		all = append(all, vba)
	}
	start := time.Now()
	m := read(officetest.Write(all[0]))
	size := 0
	for _, one := range m.Modules {
		size += len(one.Text)
	}
	if took := time.Since(start); took > 20*time.Second || size > newBudget().text || len(m.Modules) != 1000 || !m.Modules[999].Closed {
		t.Errorf("it took %s for %d bytes in %d modules", took, size, len(m.Modules))
	}
	start = time.Now()
	read(officetest.Zip(map[string][]byte{"a": officetest.Write(all[:60]...)}))
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("it took %s", took)
	}
}

// The names of the macros all lead to one text that gets very large. Each look at it has to count.
func TestOneLargeText(t *testing.T) {
	var modules []string
	for range 2000 {
		modules = append(modules, "M", "x")
	}
	vba := officetest.Project(modules...)
	bomb := []byte("what Office compiled from it\x01")
	for range 6000 {
		bomb = append(bomb, "\x03\xB0\x02\x61\xFC\x0F"...) // 4096 letters in 6 bytes
	}
	vba.In = []*officetest.Node{{Name: "M", Data: bomb}, vba.In[len(vba.In)-1]}
	start := time.Now()
	m := read(officetest.Write(vba, vba, vba, vba))
	if took := time.Since(start); took > 15*time.Second || len(m.Modules) != 8000 {
		t.Errorf("it took %s for %d modules", took, len(m.Modules))
	}
}

// A list of files can say many times that the same large file is in there.
func TestManyLargeFiles(t *testing.T) {
	large := append([]byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"), make([]byte, maxOwn)...)
	one := officetest.Zip(map[string][]byte{"a": large})
	end := bytes.LastIndex(one, []byte("PK\x05\x06"))
	at := bytes.Index(one, []byte("PK\x01\x02"))
	entry := slices.Clone(one[at:end])
	data := slices.Clone(one[:at])
	const times = 400
	for range times {
		data = append(data, entry...)
	}
	tail := slices.Clone(one[end:])
	binary.LittleEndian.PutUint16(tail[8:], times)
	binary.LittleEndian.PutUint16(tail[10:], times)
	binary.LittleEndian.PutUint32(tail[12:], uint32(times*len(entry)))
	start := time.Now()
	m := read(append(data, tail...))
	if took := time.Since(start); took > 15*time.Second || !m.Closed {
		t.Errorf("it took %s, closed: %v", took, m.Closed)
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	start = time.Now()
	Read(ctx, bytes.NewReader(one), int64(len(one)))
	if took := time.Since(start); took > time.Second {
		t.Errorf("somebody stopped it, and it took %s", took)
	}
}

func FuzzMacros(f *testing.F) {
	real, err := os.ReadFile("testdata/vbaProject.bin")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(real)
	f.Add(officetest.Write(&officetest.Node{Name: "Macros", In: []*officetest.Node{officetest.Project("Modul1", "Sub A()\r\nEnd Sub")}}))
	f.Add(officetest.Zip(map[string][]byte{"word/document.xml": nil, "word/vbaProject.bin": real}))
	f.Fuzz(func(t *testing.T, data []byte) {
		start := time.Now()
		m := read(data)
		size := 0
		for _, one := range m.Modules {
			size += len(one.Text)
		}
		if size > 2*newBudget().text || len(m.Modules) > maxModules*newBudget().folders {
			t.Errorf("too much: %d bytes in %d modules", size, len(m.Modules))
		}
		if took := time.Since(start); took > 10*time.Second {
			t.Errorf("it took %s", took)
		}
	})
}

package guard

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"path"
	"slices"
	"strings"
)

// Kind says what a file is. It comes from its first bytes, because a name can lie. Only for scripts and some
// shortcuts, the name counts: they are text like any other, and the computer goes by their name too.
type Kind string

const (
	KindOther            Kind = "other"
	KindWindowsProgram   Kind = "windows-program"
	KindWindowsLibrary   Kind = "windows-library"   // .dll
	KindWindowsInstaller Kind = "windows-installer" // .msi or .msix
	KindMacProgram       Kind = "macos-program"
	KindMacApp           Kind = "macos-app"       // a folder that ends with .app
	KindMacImage         Kind = "macos-image"     // .dmg
	KindMacInstaller     Kind = "macos-installer" // .pkg
	KindLinuxProgram     Kind = "linux-program"
	KindAppImage         Kind = "appimage"
	KindLinuxPackage     Kind = "linux-package" // .deb or .rpm
	KindScript           Kind = "script"
	KindShortcut         Kind = "shortcut"
	KindJava             Kind = "java-program"
	KindAndroid          Kind = "android-app"
	KindArchive          Kind = "archive"
	KindDocument         Kind = "document"
)

var kindTexts = map[Kind]string{
	KindOther:            "a kind of file that Oopsdex doesn't know",
	KindWindowsProgram:   "a Windows program",
	KindWindowsLibrary:   "a part of a Windows program",
	KindWindowsInstaller: "an installer for Windows",
	KindMacProgram:       "a macOS program",
	KindMacApp:           "a macOS app",
	KindMacImage:         "a disk image for macOS",
	KindMacInstaller:     "an installer for macOS",
	KindLinuxProgram:     "a Linux program",
	KindAppImage:         "a Linux program",
	KindLinuxPackage:     "a package for Linux",
	KindScript:           "a script",
	KindShortcut:         "a shortcut, which starts something else",
	KindJava:             "a Java program",
	KindAndroid:          "an Android app",
	KindArchive:          "an archive with files in it",
	KindDocument:         "a document",
}

// starts says whether somebody can start this kind of file, on any system.
func (k Kind) starts() bool {
	return k != KindOther && k != KindWindowsLibrary && k != KindArchive && k != KindDocument
}

// magics are the first bytes of files.
var magics = []struct {
	start string
	kind  Kind
	of    string
}{
	{"\xfe\xed\xfa\xce", KindMacProgram, ""}, {"\xfe\xed\xfa\xcf", KindMacProgram, ""},
	{"\xce\xfa\xed\xfe", KindMacProgram, ""}, {"\xcf\xfa\xed\xfe", KindMacProgram, ""},
	{"xar!", KindMacInstaller, "PKG"},
	{"!<arch>\ndebian-binary", KindLinuxPackage, "DEB"}, {"\xed\xab\xee\xdb", KindLinuxPackage, "RPM"},
	{"L\x00\x00\x00\x01\x14\x02\x00", KindShortcut, "Windows"},
	{"FasdUAS", KindScript, "AppleScript"},
	{"Rar!\x1a\x07", KindArchive, "RAR"}, {"7z\xbc\xaf\x27\x1c", KindArchive, "7Z"},
	{"\x1f\x8b", KindArchive, "GZ"}, {"\xfd7zXZ\x00", KindArchive, "XZ"}, {"BZh", KindArchive, "BZ2"},
	{"\x28\xb5\x2f\xfd", KindArchive, "ZST"}, {"MSCF", KindArchive, "CAB"},
	{"%PDF-", KindDocument, "PDF"},
}

// contents is what a file really is.
type contents struct {
	kind Kind
	of   string // the exact type, like "PowerShell" or "ZIP"
	text bool   // it has lines that somebody can read

	empty bool

	// begins is what the first bytes say, if the name makes it a script anyway.
	begins *contents

	// Only for a ZIP file.
	names  []string
	locked bool // it has a password

	unread string // why Oopsdex couldn't look into it, in whole sentences
}

const (
	unreadArchive  = "Oopsdex can't look into this kind of archive. If it has a password, no antivirus program could look into it either."
	unreadList     = "Oopsdex couldn't read the list of files in this archive. Maybe it is damaged, or the download isn't finished."
	unreadBigList  = "This archive has too many files in it, so Oopsdex didn't look at their names."
	unreadShortcut = "Oopsdex can't see what this shortcut starts. Click on it with the right mouse button, and look at its properties."
	unreadScript   = "This script is saved in a form that people can't read, so Oopsdex couldn't look for signs in it."
	unreadKind     = "Oopsdex doesn't know this kind of file, so it couldn't look for signs in it."
)

// readContents finds out what a file is. Its first bytes say it, with one exception: a computer goes by the
// name when somebody opens a script or a shortcut, whatever its first bytes are. A link has two names.
func readContents(r io.ReaderAt, size int64, names ...string) contents {
	head := make([]byte, 64<<10)
	n, _ := r.ReadAt(head, 0)
	head = head[:n]
	if n == 0 {
		return contents{kind: KindOther, empty: true}
	}
	// A script can have anything after its first line, also a whole program. Many installers for Linux do.
	if line, ok := bytes.CutPrefix(bytes.TrimPrefix(head, []byte("\xef\xbb\xbf")), []byte("#!")); ok {
		return contents{kind: KindScript, of: interpreter(line), text: true}
	}
	c := firstBytes(r, size, head, names)
	for _, name := range names {
		last := ending(name)
		named := contents{kind: KindScript, of: scriptEndings[last], text: true, names: c.names, locked: c.locked}
		switch {
		case last == "desktop":
			named.kind, named.of = KindShortcut, "Linux"
		case last == "url":
			named.kind, named.of, named.unread = KindShortcut, "Windows", unreadShortcut
		case named.of == "", last == "run" && (c.kind == KindLinuxProgram || c.kind == KindAppImage):
			continue // Linux goes by the first bytes of a .run file
		}
		if c.kind != KindOther && c.kind != named.kind && c.kind != KindScript {
			named.begins = &c
		}
		return named
	}
	switch {
	case c.unread != "":
	case c.kind == KindArchive && c.of != "ZIP":
		c.unread = unreadArchive
	case c.kind == KindShortcut && c.of == "Windows":
		c.unread = unreadShortcut
	case c.kind == KindScript && !c.text:
		c.unread = unreadScript
	case c.kind == KindOther && !c.text:
		c.unread = unreadKind
	}
	return c
}

func firstBytes(r io.ReaderAt, size int64, head []byte, names []string) contents {
	at := func(place int64, text string) bool {
		b := make([]byte, len(text))
		_, err := r.ReadAt(b, place)
		return err == nil && string(b) == text
	}
	switch {
	case bytes.HasPrefix(head, []byte("MZ")):
		return windowsProgram(r, head)
	case bytes.HasPrefix(head, []byte("\x7fELF")):
		if len(head) > 10 && head[8] == 'A' && head[9] == 'I' && (head[10] == 1 || head[10] == 2) {
			return contents{kind: KindAppImage, of: "AppImage"}
		}
		return contents{kind: KindLinuxProgram}
	case bytes.HasPrefix(head, []byte("\xca\xfe\xba\xbe")) && len(head) >= 8:
		// A file of Java starts in the same way. After that, it has its version, from 45, and a
		// program for several processors has their number.
		if binary.BigEndian.Uint32(head[4:]) < 45 {
			return contents{kind: KindMacProgram}
		}
		return contents{kind: KindOther}
	case bytes.HasPrefix(head, []byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1")):
		return oldOffice(r, head)
	case bytes.HasPrefix(head, []byte("PK\x03\x04")), bytes.HasPrefix(head, []byte("PK\x05\x06")):
		return zipFile(r, size, names)
	case size > 512 && at(size-512, "koly"):
		return contents{kind: KindMacImage, of: "DMG"}
	case at(257, "ustar"):
		return contents{kind: KindArchive, of: "TAR"}
	case at(0x8001, "CD001"):
		return contents{kind: KindArchive, of: "ISO"}
	}
	for _, m := range magics {
		if bytes.HasPrefix(head, []byte(m.start)) {
			return contents{kind: m.kind, of: m.of}
		}
	}
	return textFile(head)
}

func windowsProgram(r io.ReaderAt, head []byte) contents {
	if len(head) < 64 {
		return contents{kind: KindOther}
	}
	b := make([]byte, 24)
	if _, err := r.ReadAt(b, int64(binary.LittleEndian.Uint32(head[60:]))); err != nil || string(b[:4]) != "PE\x00\x00" {
		return contents{kind: KindWindowsProgram, of: "DOS"}
	}
	const library = 0x2000
	if binary.LittleEndian.Uint16(b[22:])&library != 0 {
		return contents{kind: KindWindowsLibrary, of: "DLL"}
	}
	return contents{kind: KindWindowsProgram}
}

// oldOffice reads a file of the format that both .msi and the old .doc and .xls have. The type is in the
// first entry of its list of files.
func oldOffice(r io.ReaderAt, head []byte) contents {
	if len(head) >= 512 {
		shift, first := binary.LittleEndian.Uint16(head[30:]), binary.LittleEndian.Uint32(head[48:])
		id := make([]byte, 16)
		if shift == 9 || shift == 12 {
			if _, err := r.ReadAt(id, (int64(first)+1)<<shift+80); err == nil &&
				(id[0] == 0x84 || id[0] == 0x86) && bytes.Equal(id[1:], []byte("\x10\x0c\x00\x00\x00\x00\x00\xc0\x00\x00\x00\x00\x00\x00\x46")) {
				return contents{kind: KindWindowsInstaller, of: "MSI"}
			}
		}
	}
	return contents{kind: KindDocument, of: "Office"}
}

// maxList is how much of the list of files in a ZIP file is read. A list with millions of names would need
// more memory than many computers have.
const maxList = 20 << 20

// limited stops to read after some bytes.
type limited struct {
	io.ReaderAt
	left int64
}

var errTooMuch = errors.New("too much to read")

func (l *limited) ReadAt(b []byte, at int64) (int, error) {
	if l.left -= int64(len(b)); l.left < 0 {
		return 0, errTooMuch
	}
	return l.ReaderAt.ReadAt(b, at)
}

func zipFile(r io.ReaderAt, size int64, fileNames []string) contents {
	c := contents{kind: KindArchive, of: "ZIP"}
	list := &limited{r, maxList}
	z, err := zip.NewReader(list, size)
	switch {
	case list.left < 0:
		c.unread = unreadBigList
		return c
	case z == nil || err != nil && !errors.Is(err, zip.ErrInsecurePath):
		c.unread = unreadList
		return c
	}
	java, class, office, types := false, false, false, false
	for _, f := range z.File {
		c.names = append(c.names, f.Name)
		c.locked = c.locked || f.Flags&1 != 0
		switch f.Name {
		case "AndroidManifest.xml":
			c.kind, c.of = KindAndroid, "APK"
		case "AppxManifest.xml", "AppxMetadata/AppxBundleManifest.xml":
			c.kind, c.of = KindWindowsInstaller, "MSIX"
		case "word/document.xml", "xl/workbook.xml", "xl/workbook.bin", "ppt/presentation.xml": // .xlsb has the .bin
			office = true
		case "[Content_Types].xml":
			types = true
		case "META-INF/MANIFEST.MF":
			java = true
		}
		class = class || strings.HasSuffix(f.Name, ".class")
	}
	switch {
	case slices.ContainsFunc(fileNames, func(name string) bool { return ending(name) == "zip" }):
		// Whatever is in it, a computer opens it as an archive.
		c.kind, c.of = KindArchive, "ZIP"
	case c.kind != KindArchive:
	case java && class:
		c.kind, c.of = KindJava, "JAR"
	case office && types:
		c.kind, c.of = KindDocument, "Office"
	}
	return c
}

// scriptEndings are the names of scripts. Most of them have nothing special in their first bytes.
var scriptEndings = map[string]string{
	"ps1": "PowerShell", "psm1": "PowerShell", "bat": "Windows batch", "cmd": "Windows batch", "vbs": "VBScript", "vbe": "VBScript",
	"js": "JavaScript", "jse": "JavaScript", "mjs": "JavaScript", "cjs": "JavaScript", "wsf": "Windows Script", "hta": "HTML application",
	"sh": "Shell", "bash": "Shell", "zsh": "Shell", "command": "Shell", "run": "Shell", "py": "Python", "pyw": "Python",
	"rb": "Ruby", "pl": "Perl", "php": "PHP", "applescript": "AppleScript", "reg": "Windows registry",
}

// interpreters are the programs that a script names in its first line.
var interpreters = map[string]string{
	"sh": "Shell", "bash": "Shell", "zsh": "Shell", "dash": "Shell", "ksh": "Shell", "ash": "Shell", "fish": "Shell",
	"python": "Python", "node": "JavaScript", "nodejs": "JavaScript", "deno": "JavaScript", "bun": "JavaScript",
	"perl": "Perl", "ruby": "Ruby", "php": "PHP", "pwsh": "PowerShell", "osascript": "AppleScript",
}

// interpreter reads which language the first line of a script names, like in "#!/usr/bin/env -S LANG=C bash".
func interpreter(start []byte) string {
	line, _, _ := strings.Cut(string(start[:min(len(start), 200)]), "\n")
	parts := strings.Fields(line)
	for len(parts) > 1 && (path.Base(parts[0]) == "env" || strings.HasPrefix(parts[0], "-") || strings.Contains(parts[0], "=")) {
		parts = parts[1:]
	}
	if len(parts) == 0 {
		return ""
	}
	return interpreters[strings.TrimRight(path.Base(parts[0]), "0123456789.")]
}

func textFile(head []byte) contents {
	utf16 := bytes.HasPrefix(head, []byte("\xff\xfe")) || bytes.HasPrefix(head, []byte("\xfe\xff"))
	if !utf16 && bytes.IndexByte(head, 0) >= 0 {
		return contents{kind: KindOther}
	}
	for line := range bytes.Lines(bytes.TrimPrefix(head, []byte("\xef\xbb\xbf"))) {
		line = bytes.TrimSpace(line)
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		if bytes.HasPrefix(line, []byte("[Desktop Entry]")) {
			return contents{kind: KindShortcut, of: "Linux", text: true}
		}
		break
	}
	return contents{kind: KindOther, text: true}
}

// ending is the last part of a name, like "exe". Windows leaves out spaces and dots after it.
func ending(name string) string {
	name = strings.TrimRight(name, " .")
	i := strings.LastIndexByte(name, '.')
	if i < 0 {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(name[i+1:]))
}

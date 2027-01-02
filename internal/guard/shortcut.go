package guard

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/reveal"
)

// Shortcut is what a shortcut of Windows starts: a .lnk file. Microsoft describes its format in MS-SHLLINK.
type Shortcut struct {
	Programs  []string // each program that it names. More than one if its parts don't agree
	Arguments string   // what comes after the program, exactly as in the file
}

// Any says whether Oopsdex found something that it starts.
func (s Shortcut) Any() bool { return len(s.Programs) > 0 || s.Arguments != "" }

// Commands are the whole commands as people see them, one for each program. A long row of spaces becomes its
// number, like "[500 spaces]", so that nobody overlooks what comes after it.
func (s Shortcut) Commands() []string {
	args := strings.TrimLeftFunc(fewerSpaces(s.Arguments), unicode.IsSpace)
	programs := s.Programs
	if len(programs) == 0 {
		programs = []string{""}
	}
	var out []string
	for _, program := range programs {
		if strings.ContainsFunc(program, unicode.IsSpace) {
			program = `"` + program + `"`
		}
		if command := strings.TrimSpace(program + " " + args); command != "" {
			out = append(out, command)
		}
	}
	return out
}

const (
	// maxShortcut is how much of a shortcut Oopsdex reads. The parts that name a program are at the start, and the
	// longest ones are five texts with at most 65535 letters each.
	maxShortcut = 1 << 20
	// hidingSpaces is how many spaces in a row hide a command. The properties of a shortcut show only its start.
	hidingSpaces = 50
	// shownSpaces is how many spaces in a row Oopsdex shows as their number.
	shownSpaces = 10
)

const (
	lnkIDList    = 1 << 0 // the flags in the header
	lnkLinkInfo  = 1 << 1
	lnkName      = 1 << 2
	lnkRelative  = 1 << 3
	lnkWorkDir   = 1 << 4
	lnkArguments = 1 << 5
	lnkIcon      = 1 << 6
	lnkUnicode   = 1 << 7

	lnkEnvironment = 0xa0000001 // the block with the program in environment variables, like %windir%
	lnkVistaIDList = 0xa000000c // the block with another LinkTargetIDList, which Windows uses instead of the first one
)

// lnkStart is the size of the header and the class of a shortcut, which are at the start of each one.
var lnkStart = []byte("L\x00\x00\x00\x01\x14\x02\x00\x00\x00\x00\x00\xc0\x00\x00\x00\x00\x00\x00\x46")

const (
	unreadLnkLong    = "This shortcut is very long. Oopsdex only read its first 1 MB, and not all of its parts were in there."
	unreadLnkBroken  = "A part of this shortcut is damaged or ends too early, so Oopsdex couldn't read all of it."
	unreadLnkSpecial = "One part of this shortcut names its program through a special folder of Windows, which Oopsdex can't read. So it doesn't know whether that part names the same program."
	unreadLnkOnly    = "This shortcut starts something through a special folder of Windows, like the Control Panel or an app of the Microsoft Store. Oopsdex can't read that, so it doesn't know what it starts."
	unreadLnkNone    = "Oopsdex couldn't find out which program this shortcut starts."
)

// shortcutOf reads what a shortcut of Windows starts, and warns about it like about the lines of a script. ok is
// false if the file isn't a .lnk file.
func shortcutOf(r io.ReaderAt, size int64, signs []handbook.Sign) (out Shortcut, warnings []Warning, unread []string, ok bool) {
	b := make([]byte, min(max(size, 0), maxShortcut))
	n, _ := r.ReadAt(b, 0)
	l, ok := readLnk(b[:n], int64(n) < size)
	if !ok {
		return Shortcut{}, nil, nil, false
	}
	var kept []lnkTarget
	for _, p := range l.places {
		if p.path != "" && p.exact && !slices.ContainsFunc(kept, p.same) {
			kept = append(kept, p)
		}
	}
	if len(kept) == 0 { // only guesses: show the first one, but they prove nothing
		if i := slices.IndexFunc(l.places, func(p lnkTarget) bool { return p.path != "" }); i >= 0 {
			kept = l.places[i : i+1]
		}
	}
	for _, p := range kept {
		out.Programs = append(out.Programs, p.path)
	}
	if len(out.Programs) == 0 && l.relative != "" {
		out.Programs = []string{l.relative}
	}
	out.Arguments = l.arguments

	warnings = commandWarnings(out, signs)
	if len(out.Programs) > 1 {
		warnings = append(warnings, Warning{ID: "shortcut-programs", Title: "It names different programs",
			Why: "A shortcut names its program in up to four places, and here they don't agree. Its properties can show one program, and Windows can start another. Shortcuts that Windows makes don't do that."})
	}
	if spaces := mostSpaces(out.Arguments); spaces >= hidingSpaces {
		warnings = append(warnings, Warning{ID: "shortcut-spaces", Title: "It hides its command behind many spaces",
			Why: fmt.Sprintf("Its command has %d spaces in a row. The properties of a shortcut show only the start of a command, so nobody sees the rest there. Good shortcuts don't need that.", spaces)})
	}
	switch {
	case l.broken && l.cut:
		unread = append(unread, unreadLnkLong)
	case l.broken:
		unread = append(unread, unreadLnkBroken)
	}
	switch {
	case l.special && len(out.Programs) == 0:
		unread = append(unread, unreadLnkOnly)
	case l.special:
		unread = append(unread, unreadLnkSpecial)
	case len(out.Programs) == 0:
		unread = append(unread, unreadLnkNone)
	}
	return out, warnings, unread, true
}

// commandWarnings looks for the signs of the handbook in the command of each program, like in the lines of a script:
// the clearest sign of each command, and each sign once.
func commandWarnings(s Shortcut, signs []handbook.Sign) []Warning {
	args := strings.Join(strings.Fields(s.Arguments), " ") // spaces can't hide a sign
	var commands [][]string                                // each one in two forms, because a pattern can need the quotes or no quotes
	for _, p := range s.Programs {
		commands = append(commands, []string{strings.TrimSpace(p + " " + args), strings.TrimSpace(`"` + p + `" ` + args)})
	}
	if len(s.Programs) == 0 && args != "" {
		commands = append(commands, []string{args})
	}
	var out []Warning
	seen := map[string]bool{}
	for _, forms := range commands {
	signs:
		for i := range signs {
			sign := &signs[i]
			for _, form := range forms {
				if !sign.Finds(form) {
					continue
				}
				if !seen[sign.Title] {
					seen[sign.Title] = true
					out = append(out, Warning{ID: sign.ID, Title: sign.Title, Code: logs.Shorten([]byte(form), maxCode), Sign: sign,
						Why: "The command of this shortcut has a sign that malware often has. Good programs have it only sometimes."})
				}
				break signs // the clearest reason is enough
			}
		}
	}
	for _, forms := range commands {
		eachHidden(reveal.Command(forms[0]), signs, func(t reveal.Text, line string, sign *handbook.Sign) {
			if !seen[sign.Title] {
				seen[sign.Title] = true
				out = append(out, Warning{ID: sign.ID, Title: sign.Title, Code: logs.Shorten([]byte(strings.TrimSpace(line)), maxCode), Sign: sign, Hidden: hiddenHow(t),
					Why: "This was hidden in the command of this shortcut, " + hiddenHow(t) + ". Good programs rarely hide what they do."})
			}
		})
	}
	return out
}

// mostSpaces is the longest row of spaces in a text. Tabs and line breaks count too.
func mostSpaces(text string) int {
	most, now := 0, 0
	for _, r := range text {
		if unicode.IsSpace(r) {
			now++
			most = max(most, now)
		} else {
			now = 0
		}
	}
	return most
}

// fewerSpaces writes a long row of spaces as their number. Short rows stay as they are.
func fewerSpaces(text string) string {
	var out strings.Builder
	start, row := 0, 0
	end := func(i int) {
		switch {
		case row >= shownSpaces:
			fmt.Fprintf(&out, " [%d spaces] ", row)
		case row > 0:
			out.WriteString(text[start:i])
		}
		row = 0
	}
	for i, r := range text {
		if unicode.IsSpace(r) {
			if row == 0 {
				start = i
			}
			row++
			continue
		}
		end(i)
		out.WriteRune(r)
	}
	end(len(text))
	return out.String()
}

// lnkTarget is a program that one part of a shortcut names.
type lnkTarget struct {
	path  string
	also  []string // other paths of the same file, like `Z:\a.exe` for `\\server\share\a.exe`
	exact bool     // false if Oopsdex had to guess letters, or only had a short name like PROGRA~1
}

// same says whether two places name the same file.
func (p lnkTarget) same(q lnkTarget) bool {
	for _, a := range append([]string{p.path}, p.also...) {
		for _, b := range append([]string{q.path}, q.also...) {
			if samePlace(a, b) {
				return true
			}
		}
	}
	return false
}

// lnk is what the parts of a .lnk file say.
type lnk struct {
	places    []lnkTarget // in LinkInfo, LinkTargetIDList, VistaAndAboveIDListDataBlock and EnvironmentVariableDataBlock
	relative  string      // the program, from the folder of the shortcut
	arguments string
	special   bool // a LinkTargetIDList goes through a folder of Windows that Oopsdex can't read
	broken    bool // a part is damaged, or ends too early
	cut       bool // Oopsdex didn't read all of the file
}

// readLnk reads the parts of a .lnk file. cut says that b isn't all of the file. ok is false if it isn't one.
func readLnk(b []byte, cut bool) (l lnk, ok bool) {
	if len(b) < 0x4c || !bytes.HasPrefix(b, lnkStart) {
		return lnk{}, false
	}
	l.cut = cut
	flags := binary.LittleEndian.Uint32(b[20:])
	r := &lnkReader{b: b, at: 0x4c}
	var fromList, fromInfo, fromVista, fromEnv lnkTarget
	if flags&lnkIDList != 0 {
		if list := r.take(r.u16()); list != nil {
			fromList = l.idList(list)
		}
	}
	if flags&lnkLinkInfo != 0 {
		size := r.peek32()
		if size < 0x1c {
			r.short = true // nobody knows where the next part starts
		}
		if info := r.take(size); info != nil {
			var broken bool
			fromInfo, broken = linkInfoPlace(info)
			l.broken = l.broken || broken
		}
	}
	var texts []string
	for _, flag := range []uint32{lnkName, lnkRelative, lnkWorkDir, lnkArguments, lnkIcon} {
		text := ""
		if flags&flag != 0 {
			n := r.u16()
			if flags&lnkUnicode != 0 {
				text = utf16Text(r.take(2*n), false)
			} else {
				text = ansiText(r.take(n))
			}
		}
		texts = append(texts, text)
	}
	l.relative, l.arguments = texts[1], texts[3]
	for range 64 { // about 10 kinds of blocks exist
		if !r.short && r.at+4 > len(b) {
			l.broken = l.broken || cut // the file ends without the last block
			break
		}
		size := r.peek32()
		if r.short {
			l.broken = true
			break
		}
		if size < 4 {
			break // the last block
		}
		block := r.take(size)
		if block == nil || size < 8 {
			l.broken = true
			break
		}
		switch binary.LittleEndian.Uint32(block[4:]) {
		case lnkEnvironment:
			if size >= 0x314 {
				fromEnv = envPlace(block)
			}
		case lnkVistaIDList:
			fromVista = l.idList(block[8:])
		}
	}
	l.places = []lnkTarget{fromInfo, fromList, fromVista, fromEnv}
	return l, true
}

// idList reads a LinkTargetIDList, and remembers if it couldn't.
func (l *lnk) idList(list []byte) lnkTarget {
	p, special, broken := idListPlace(list)
	l.special = l.special || special
	l.broken = l.broken || broken
	return p
}

// lnkReader reads a .lnk file from its start, and remembers if a part ended too early.
type lnkReader struct {
	b     []byte
	at    int
	short bool
}

// take gives the next n bytes, or nil if there aren't so many.
func (r *lnkReader) take(n int) []byte {
	if r.short || n < 0 || n > len(r.b)-r.at {
		r.short = true
		return nil
	}
	r.at += n
	return r.b[r.at-n : r.at]
}

func (r *lnkReader) u16() int {
	if b := r.take(2); b != nil {
		return int(binary.LittleEndian.Uint16(b))
	}
	return 0
}

// peek32 gives the next 4 bytes as a number, without going on. It is never more than maxShortcut+1, also on a
// computer with 32 bits.
func (r *lnkReader) peek32() int {
	if r.short || r.at+4 > len(r.b) {
		r.short = true
		return 0
	}
	return int(min(binary.LittleEndian.Uint32(r.b[r.at:]), maxShortcut+1))
}

// The root of a LinkTargetIDList, by its class.
const (
	idThisPC    = "20D04FE0-3AEA-1069-A2D8-08002B30309D" // the drives follow
	idNetwork   = "208D2C60-3AEA-1069-A2D7-08002B30309D" // the computers in the network follow
	idNetwork2  = "F02C1A0D-BE21-4350-88B0-7367FC96EF3C" // the same, since Windows Vista
	idUserFiles = "59031A47-3F72-44A7-89C5-5595FE6B30EE" // the folder of the user
)

// idListPlace gives the file that a LinkTargetIDList leads to. Each of its parts is one folder. special is true if
// it goes through something else, like the Control Panel.
func idListPlace(list []byte) (p lnkTarget, special, broken bool) {
	if len(list) < 2 {
		return lnkTarget{}, false, true
	}
	var parts []string
	exact, network := true, false
	for first := true; len(list) >= 2; first = false {
		size := int(binary.LittleEndian.Uint16(list))
		if size == 0 {
			break // the end
		}
		if size < 3 || size > len(list) {
			return lnkTarget{}, false, true
		}
		item := list[:size]
		list = list[size:]
		kind := item[2]
		switch {
		case first && kind == 0x1f && size >= 20:
			switch guidText(item[4:20]) {
			case idThisPC:
			case idNetwork, idNetwork2:
				network = true
			case idUserFiles:
				parts = []string{"%USERPROFILE%"}
			default:
				return lnkTarget{}, true, false
			}
		case kind&0x70 == 0x20: // a drive, like "C:\"
			drive := strings.TrimSuffix(ansiText(cString(item[3:])), `\`)
			if !isDrive(drive) {
				return lnkTarget{}, true, false
			}
			parts = []string{drive}
		case kind&0x70 == 0x40: // the network, a computer in it, or a share, like `\\server\share`
			if size < 6 {
				return lnkTarget{}, true, false
			}
			raw := cString(item[5:])
			if !bytes.HasPrefix(raw, []byte(`\\`)) {
				if len(parts) == 0 {
					continue // a group of computers, like the network of Windows
				}
				return lnkTarget{}, true, false
			}
			parts, exact = []string{ansiText(raw)}, exact && isASCII(raw)
		case kind&0x70 == 0x30 || kind == 0x74: // a folder or a file, also in the folder of the user
			name, sure := fileItemName(item)
			if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `\/`) {
				return lnkTarget{}, true, false
			}
			switch {
			case first: // on the desktop, which can be in another folder on each computer
				parts, sure = []string{"%USERPROFILE%", "Desktop"}, false
			case len(parts) == 0:
				return lnkTarget{}, true, false
			}
			parts, exact = append(parts, name), exact && sure
		case network && len(parts) == 0:
			continue // a computer in the network. The share after it has its name too
		default:
			return lnkTarget{}, true, false
		}
	}
	if len(parts) == 0 {
		return lnkTarget{}, true, false
	}
	path := strings.Join(parts, `\`)
	if len(parts) == 1 && isDrive(path) {
		path += `\`
	}
	return lnkTarget{path: path, exact: exact}, false, false
}

// fileItemName is the name of a folder or a file in a LinkTargetIDList. The long name is in a block with the
// signature 0xbeef0004. Without it, there is only the short name, like PROGRA~1, so sure is false.
func fileItemName(item []byte) (name string, sure bool) {
	if len(item) > 14 {
		if at := bytes.Index(item[14:], []byte("\x04\x00\xef\xbe")); at >= 0 {
			block := item[at+10:] // its size and its version come before the signature
			size := int(binary.LittleEndian.Uint16(block))
			if size >= 20 && size <= len(block) {
				block = block[:size]
				offset := map[uint16]int{3: 20, 7: 38, 8: 42, 9: 46}[binary.LittleEndian.Uint16(block[2:])]
				if offset == 0 {
					offset = int(binary.LittleEndian.Uint16(block[16:])) // newer versions say it there, like the others
				}
				if offset >= 18 && offset < size {
					if name := utf16Text(block[offset:], true); name != "" {
						return name, true
					}
				}
			}
		}
	}
	if item[2]&0x70 != 0x30 || len(item) <= 14 {
		return "", false
	}
	if item[2]&0x04 != 0 { // the short name is in Unicode
		name = utf16Text(item[14:], true)
		return name, !strings.Contains(name, "~")
	}
	raw := cString(item[14:])
	return ansiText(raw), isASCII(raw) && !bytes.Contains(raw, []byte("~"))
}

// linkInfoPlace gives the file in LinkInfo: on a drive, or in the network.
func linkInfoPlace(info []byte) (p lnkTarget, broken bool) {
	if len(info) < 0x1c {
		return lnkTarget{}, true
	}
	at := func(i int) int { return int(min(binary.LittleEndian.Uint32(info[i:]), maxShortcut+1)) }
	headerSize, flags := at(4), at(8)
	local, network, suffix, localWide, suffixWide := at(16), at(20), at(24), 0, 0
	if headerSize >= 0x24 && len(info) >= 0x24 {
		localWide, suffixWide = at(28), at(32)
	}
	text := func(ansi, wide int) (lnkTarget, bool) {
		switch {
		case wide > 0 && wide < len(info):
			return lnkTarget{path: utf16Text(info[wide:], true), exact: true}, true
		case wide == 0 && ansi > 0 && ansi < len(info):
			return ansiPlace(cString(info[ansi:])), true
		}
		return lnkTarget{}, false
	}
	end, fine := text(suffix, suffixWide)
	if !fine && (suffix != 0 || suffixWide != 0) {
		return lnkTarget{}, true
	}
	var found []lnkTarget
	if flags&1 != 0 { // on a drive of this computer
		base, fine := text(local, localWide)
		if !fine {
			return lnkTarget{}, true
		}
		found = append(found, lnkTarget{path: base.path + end.path, exact: base.exact && end.exact})
	}
	if flags&2 != 0 { // in the network
		if network <= 0 || network >= len(info) {
			return lnkTarget{}, true
		}
		share, device, fine := networkShare(info[network:])
		if !fine {
			return lnkTarget{}, true
		}
		p := lnkTarget{path: joinPath(share.path, end.path), exact: share.exact && end.exact}
		if isDrive(device) {
			p.also = []string{joinPath(device, end.path)}
		}
		found = append(found, p)
	}
	switch len(found) {
	case 0:
		return lnkTarget{}, false
	case 1:
		return found[0], false
	}
	p = found[0] // the same file on a drive and in the network
	p.also = append(append(p.also, found[1].path), found[1].also...)
	return p, false
}

// networkShare gives the share in a CommonNetworkRelativeLink, like `\\server\share`, and its drive, like "Z:", if
// somebody connected one.
func networkShare(link []byte) (share lnkTarget, device string, ok bool) {
	if len(link) < 0x14 {
		return lnkTarget{}, "", false
	}
	size := int(min(binary.LittleEndian.Uint32(link), maxShortcut+1))
	if size < 0x14 || size > len(link) {
		return lnkTarget{}, "", false
	}
	link = link[:size]
	at := func(i int) int { return int(min(binary.LittleEndian.Uint32(link[i:]), maxShortcut+1)) }
	flags, name, dev, nameWide, devWide := at(4), at(8), at(12), 0, 0
	if name > 0x14 && size >= 0x1c {
		nameWide, devWide = at(0x14), at(0x18)
	}
	switch {
	case nameWide > 0 && nameWide < size:
		share = lnkTarget{path: utf16Text(link[nameWide:], true), exact: true}
	case nameWide == 0 && name > 0 && name < size:
		share = ansiPlace(cString(link[name:]))
	default:
		return lnkTarget{}, "", false
	}
	if flags&1 != 0 {
		switch {
		case devWide > 0 && devWide < size:
			device = utf16Text(link[devWide:], true)
		case devWide == 0 && dev > 0 && dev < size:
			device = ansiText(cString(link[dev:]))
		}
	}
	return share, device, true
}

// envPlace gives the program in an EnvironmentVariableDataBlock, with its variables, like %windir%\notepad.exe.
// Windows uses the text in Unicode, and the other one only if that is empty.
func envPlace(block []byte) lnkTarget {
	if wide := utf16Text(block[268:788], true); wide != "" {
		return lnkTarget{path: wide, exact: true}
	}
	return ansiPlace(cString(block[8:268]))
}

// ansiPlace is a path in the code page of the computer that made the shortcut. Oopsdex doesn't know which code
// page that was, so only the letters of ASCII are sure.
func ansiPlace(b []byte) lnkTarget {
	return lnkTarget{path: ansiText(b), exact: isASCII(b)}
}

func joinPath(a, b string) string {
	if b == "" || strings.HasSuffix(a, `\`) || strings.HasPrefix(b, `\`) {
		return a + b
	}
	return a + `\` + b
}

// isDrive says whether a text is a drive of Windows, like "C:".
func isDrive(text string) bool {
	return len(text) == 2 && text[1] == ':' && (text[0] >= 'A' && text[0] <= 'Z' || text[0] >= 'a' && text[0] <= 'z')
}

func isASCII(b []byte) bool {
	return !slices.ContainsFunc(b, func(c byte) bool { return c >= utf8.RuneSelf })
}

// cString is a text that ends with a 0, or at the end of b.
func cString(b []byte) []byte {
	if i := bytes.IndexByte(b, 0); i >= 0 {
		return b[:i]
	}
	return b
}

// ansiText reads a text in the code page of a computer. Oopsdex can't know which one it was, so it reads the
// letters of Western Europe, unless the text is UTF-8.
func ansiText(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	runes := make([]rune, len(b))
	for i, c := range b {
		runes[i] = rune(c)
	}
	return string(runes)
}

// utf16Text reads a text in UTF-16, little endian. If zero is true, it ends with a 0.
func utf16Text(b []byte, zero bool) string {
	units := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		u := binary.LittleEndian.Uint16(b[i:])
		if zero && u == 0 {
			break
		}
		units = append(units, u)
	}
	return string(utf16.Decode(units))
}

func guidText(b []byte) string {
	return fmt.Sprintf("%08X-%04X-%04X-%X-%X", binary.LittleEndian.Uint32(b), binary.LittleEndian.Uint16(b[4:]), binary.LittleEndian.Uint16(b[6:]), b[8:10], b[10:16])
}

// samePlace says whether two paths of Windows name the same file. Many good shortcuts have a path in two forms,
// like `%windir%\notepad.exe` and `C:\Windows\notepad.exe`. The drive of Windows and the name of the user are
// different on each computer, so any one counts for them.
func samePlace(a, b string) bool {
	x, y := placeParts(a), placeParts(b)
	if len(x) != len(y) {
		return false
	}
	for i := range x {
		if x[i] != y[i] && !fits(x[i], y[i]) && !fits(y[i], x[i]) {
			return false
		}
	}
	return true
}

// fits says whether a part of a path fits where the usual value of a variable has a pattern.
func fits(pattern, part string) bool {
	switch pattern {
	case "*": // the name of a user
		return part != "" && !strings.ContainsAny(part, "*<:")
	case "*:": // a drive
		return isDrive(part)
	case "<pf>": // %ProgramFiles% is another folder for programs with 32 bits
		return part == "program files" || part == "program files (x86)"
	}
	return false
}

// placeVariables are the usual values of the environment variables in shortcuts.
var placeVariables = strings.NewReplacer(
	"%systemroot%", `*:\windows`, "%windir%", `*:\windows`, "%systemdrive%", `*:`,
	"%programfiles(x86)%", `*:\program files (x86)`, "%programfiles%", `*:\<pf>`, "%programw6432%", `*:\program files`,
	"%commonprogramfiles(x86)%", `*:\program files (x86)\common files`, "%commonprogramfiles%", `*:\<pf>\common files`,
	"%commonprogramw6432%", `*:\program files\common files`, "%programdata%", `*:\programdata`, "%allusersprofile%", `*:\programdata`,
	"%public%", `*:\users\public`, "%userprofile%", `*:\users\*`, "%homedrive%", `*:`, "%homepath%", `\users\*`,
	"%onedrive%", `*:\users\*\onedrive`, "%appdata%", `*:\users\*\appdata\roaming`, "%localappdata%", `*:\users\*\appdata\local`,
	"%temp%", `*:\users\*\appdata\local\temp`, "%tmp%", `*:\users\*\appdata\local\temp`,
)

// placeParts splits a path of Windows into its folders, in small letters, with the usual values of its variables.
func placeParts(path string) []string {
	path = placeVariables.Replace(strings.ReplaceAll(strings.ToLower(path), "/", `\`))
	var parts []string
	if strings.HasPrefix(path, `\\`) {
		parts = []string{`\\`}
	}
	for _, part := range strings.Split(path, `\`) {
		if part != "" && part != "." {
			parts = append(parts, part)
		}
	}
	return parts
}

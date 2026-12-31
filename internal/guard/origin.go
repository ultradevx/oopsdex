package guard

import (
	"bytes"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/ultradevx/oopsdex/internal/logs"
)

// readZone reads what Windows writes next to a file from the internet: the stream Zone.Identifier.
func readZone(data []byte) Origin {
	o := Origin{Unclear: true}
	text, _ := io.ReadAll(logs.Text(bytes.NewReader(data))) // some programs write UTF-16
	for line := range strings.Lines(string(text)) {
		key, value, _ := strings.Cut(line, "=")
		value = strings.TrimSpace(value)
		switch strings.ToLower(strings.TrimSpace(key)) {
		case "zoneid":
			// Like Windows, it only reads the number at the start.
			number := value[:len(value)-len(strings.TrimLeft(value, "0123456789"))]
			if zone, err := strconv.Atoi(number); err == nil && o.Unclear { // the first one counts
				o.Internet, o.Unclear = zone == 3 || zone == 4, false // the internet, and pages that somebody blocked
			}
		case "hosturl":
			o.URL = webAddress(value)
		case "referrerurl":
			o.Page = webAddress(value)
		}
	}
	return o
}

// webAddress leaves out words like "about:internet", which some browsers write instead of the address.
func webAddress(text string) string {
	if start, _, ok := strings.Cut(text, "://"); !ok || strings.ContainsAny(start, " /") {
		return ""
	}
	return text
}

// readMacOrigin reads two attributes of a file on macOS: com.apple.quarantine, a text like
// "0083;5f3c1a2b;Safari;", and kMDItemWhereFroms, a list with the address of the file and of the page.
func readMacOrigin(quarantine, from []byte) Origin {
	o := Origin{Internet: len(quarantine) > 0}
	if parts := strings.Split(string(quarantine), ";"); len(parts) > 2 {
		o.App = strings.TrimSpace(parts[2])
	}
	for i, text := range plistTexts(from) {
		if address := webAddress(text); address != "" && i == 0 {
			o.URL = address
		} else if o.Page == "" {
			o.Page = address
		}
	}
	o.Internet = o.Internet || o.URL != ""
	return o
}

// plist is a binary property list: a list of objects, which name each other by their number.
type plist struct {
	data   []byte
	places []uint64 // where each object starts
	size   int      // how many bytes the number of an object has
	top    uint64
}

func bigNumber(b []byte) (n uint64) {
	for _, c := range b {
		n = n<<8 | uint64(c)
	}
	return n
}

func openPlist(data []byte) (p plist, ok bool) {
	const end = 32 // the size of the last part, which says where the others are
	if len(data) < 8+end || !bytes.HasPrefix(data, []byte("bplist00")) {
		return p, false
	}
	last, all := data[len(data)-end:], uint64(len(data))
	size, count, table := uint64(last[6]), bigNumber(last[8:16]), bigNumber(last[24:32])
	if size < 1 || size > 8 || count > all || table > all || table+count*size > all || last[7] < 1 || last[7] > 8 {
		return p, false
	}
	p = plist{data: data, size: int(last[7]), top: bigNumber(last[16:24])}
	for i := range count {
		place := bigNumber(data[table+i*size : table+(i+1)*size])
		if place >= all {
			return plist{}, false
		}
		p.places = append(p.places, place)
	}
	return p, true
}

// object gives the type of an object, its length and what comes after that.
func (p plist) object(i uint64) (kind byte, length uint64, content []byte) {
	if i >= uint64(len(p.places)) {
		return 0, 0, nil
	}
	b := p.data[p.places[i]:]
	kind, length, b = b[0]>>4, uint64(b[0]&15), b[1:]
	if length == 15 { // the length is a number of its own
		if len(b) == 0 || b[0]>>4 != 1 || b[0]&15 > 3 || len(b) < 1+1<<(b[0]&15) {
			return 0, 0, nil
		}
		bytes := 1 << (b[0] & 15)
		length, b = bigNumber(b[1:1+bytes]), b[1+bytes:]
	}
	return kind, length, b
}

// text gives an object that is a text. Other objects are "".
func (p plist) text(i uint64) string {
	kind, length, b := p.object(i)
	switch {
	case length > uint64(len(b)):
	case kind == 5: // ASCII
		return string(b[:length])
	case kind == 6 && 2*length <= uint64(len(b)):
		units := make([]uint16, length)
		for i := range units {
			units[i] = binary.BigEndian.Uint16(b[2*i:])
		}
		return string(utf16.Decode(units))
	}
	return ""
}

// plistTexts gives all texts in a binary property list, in their order.
func plistTexts(data []byte) (out []string) {
	p, _ := openPlist(data)
	for i := range p.places {
		if text := p.text(uint64(i)); text != "" {
			out = append(out, text)
		}
	}
	return out
}

// appProgram reads which program a macOS app starts from its Info.plist. "" if it isn't clear.
func appProgram(about []byte) string {
	const key = "CFBundleExecutable"
	p, ok := openPlist(about)
	if !ok {
		return xmlAppProgram(about, key)
	}
	kind, length, b := p.object(p.top)
	size := uint64(p.size)
	if kind != 13 || length > uint64(len(b)) || 2*length*size > uint64(len(b)) { // a list of keys, and then of their values
		return ""
	}
	name := ""
	for i := range length {
		if p.text(bigNumber(b[i*size:(i+1)*size])) != key {
			continue
		}
		if name != "" {
			return ""
		}
		name = p.text(bigNumber(b[(length+i)*size : (length+i+1)*size]))
	}
	return name
}

func xmlAppProgram(about []byte, want string) string {
	d := xml.NewDecoder(bytes.NewReader(about))
	depth, key, name := 0, "", ""
	for {
		token, err := d.Token()
		if errors.Is(err, io.EOF) {
			return name
		} else if err != nil {
			return ""
		}
		switch t := token.(type) {
		case xml.StartElement:
			depth++
			if depth != 3 { // <plist>, <dict> and what is in it
				continue
			}
			text := ""
			if t.Name.Local == "key" || t.Name.Local == "string" {
				if d.DecodeElement(&text, &t) != nil {
					return ""
				}
				depth--
			}
			if t.Name.Local == "key" {
				key = text
				continue
			}
			if key == want {
				if name != "" {
					return "" // two of them: nobody knows which one counts
				}
				name = text
			}
			key = ""
		case xml.EndElement:
			depth--
		}
	}
}

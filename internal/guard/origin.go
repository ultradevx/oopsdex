package guard

import (
	"encoding/binary"
	"strings"
)

// readZone reads what Windows writes next to a file from the internet: the stream Zone.Identifier.
func readZone(data []byte) Origin {
	var o Origin
	for line := range strings.Lines(string(data)) {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		switch strings.ToLower(key) {
		case "zoneid":
			o.Internet = value == "3" || value == "4" // the internet, and pages that somebody blocked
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

// plistTexts gives the texts in a binary property list, in their order. It knows only as much of the
// format as a list of addresses needs.
func plistTexts(data []byte) []string {
	const end = 32 // the size of the last part, which says where the others are
	if len(data) < 8+end || !strings.HasPrefix(string(data), "bplist00") {
		return nil
	}
	last := data[len(data)-end:]
	size, count, table := int(last[6]), binary.BigEndian.Uint64(last[8:]), binary.BigEndian.Uint64(last[24:])
	if size < 1 || size > 8 || count > 1000 || table > uint64(len(data)) || table+count*uint64(size) > uint64(len(data)) {
		return nil
	}
	number := func(b []byte) (n uint64) {
		for _, c := range b {
			n = n<<8 | uint64(c)
		}
		return n
	}
	var out []string
	for i := range int(count) {
		start := int(table) + i*size
		at := number(data[start : start+size])
		if at >= uint64(len(data)) {
			return nil
		}
		object := data[at:]
		kind, length := object[0]>>4, uint64(object[0]&15)
		object = object[1:]
		if length == 15 { // the length is a number of its own
			if len(object) == 0 || object[0]>>4 != 1 || len(object) < 1+1<<(object[0]&15) || object[0]&15 > 3 {
				continue
			}
			bytes := 1 << (object[0] & 15)
			length, object = number(object[1:1+bytes]), object[1+bytes:]
		}
		if kind == 5 && length <= uint64(len(object)) { // ASCII. An address has no other letters
			out = append(out, string(object[:length]))
		}
	}
	return out
}

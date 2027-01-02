package reveal

import (
	"bytes"
	"compress/bzip2"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"encoding/base64"
	"encoding/hex"
	"io"
	"unicode/utf16"
	"unicode/utf8"
)

// isBase64 are the signs of Base64, and of the form for addresses. The value is the sign that the decoder wants.
var isBase64 = func() (t [256]byte) {
	for _, r := range []string{"AZ", "az", "09"} {
		for c := r[0]; c <= r[1]; c++ {
			t[c] = c
		}
	}
	t['+'], t['/'], t['-'], t['_'] = '+', '/', '+', '/'
	return t
}()

// fromBase64 decodes a text, and ignores everything in it that isn't Base64, like most programs do.
func fromBase64(text []byte) ([]byte, bool) {
	clean := make([]byte, 0, len(text))
	for _, c := range text {
		if c == '=' {
			break
		}
		if c := isBase64[c]; c != 0 {
			clean = append(clean, c)
		}
	}
	if len(clean)%4 == 1 {
		clean = clean[:len(clean)-1]
	}
	out := make([]byte, base64.RawStdEncoding.DecodedLen(len(clean)))
	n, err := base64.RawStdEncoding.Decode(out, clean)
	return out[:n], err == nil && n > 0
}

func fromHex(text []byte) ([]byte, bool) {
	clean := make([]byte, 0, len(text))
	for _, c := range text {
		if isHex(c) {
			clean = append(clean, c)
		} else if c != ' ' && c != '\n' && c != '\r' && c != '\t' && c != ':' && c != '-' {
			return nil, false
		}
	}
	out := make([]byte, len(clean)/2)
	_, err := hex.Decode(out, clean[:len(out)*2])
	return out, err == nil && len(out) > 0
}

func isHex(c byte) bool { return c >= '0' && c <= '9' || c|0x20 >= 'a' && c|0x20 <= 'f' }

// unpack unpacks gzip, zlib and bzip2, which say what they are. If raw, it also tries deflate, which doesn't.
// Of a text that gets too big, it gives the start.
func (r *reader) unpack(data []byte, raw bool) ([]byte, bool) {
	var from io.Reader
	var err error
	switch {
	case bytes.HasPrefix(data, []byte{0x1f, 0x8b}):
		from, err = gzip.NewReader(bytes.NewReader(data))
	case isZlib(data):
		from, err = zlib.NewReader(bytes.NewReader(data))
	case bytes.HasPrefix(data, []byte("BZh")):
		from = bzip2.NewReader(bytes.NewReader(data))
	case raw:
		from = flate.NewReader(bytes.NewReader(data))
	default:
		return nil, false
	}
	if err != nil {
		return nil, false
	}
	most := min(maxText, maxAll-r.all)
	if most <= 0 {
		r.cut = true
		return nil, false
	}
	var out bytes.Buffer
	n, _ := io.Copy(&out, io.LimitReader(from, int64(most)+1)) // a damaged end still leaves the start
	if n > int64(most) {
		r.cut = true
		out.Truncate(most)
	}
	return out.Bytes(), out.Len() > 0 && r.spend(out.Len())
}

func isZlib(data []byte) bool {
	return len(data) > 6 && data[0] == 0x78 && (int(data[0])<<8|int(data[1]))%31 == 0
}

// fromUTF16 reads the text that Windows calls "Unicode".
func fromUTF16(data []byte) []byte {
	units := make([]uint16, len(data)/2)
	for i := range units {
		units[i] = uint16(data[2*i]) | uint16(data[2*i+1])<<8
	}
	return []byte(string(utf16.Decode(units)))
}

// isUTF16 says whether data looks like a text in UTF-16 with mostly normal letters.
func isUTF16(data []byte) bool {
	n, zeros := min(len(data)/2, 64), 0
	for i := range n {
		if data[2*i+1] == 0 && data[2*i] != 0 {
			zeros++
		}
	}
	return n >= 3 && zeros*10 >= n*9
}

// decoded makes a text of what was in Base64 or something like it. of is the language, if the text says it.
func (r *reader) decoded(data []byte) (text []byte, of string, how How, ok bool) {
	for range 3 {
		out, ok := r.unpack(data, false)
		if !ok {
			break
		}
		data, how = out, how|Gzip
	}
	if isUTF16(data) {
		return fromUTF16(data), "PowerShell", how, true
	}
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	return data, "", how, len(data) >= minText && readable(data)
}

// letter appends the letter with this number.
func letter(to []byte, n int64) []byte {
	if n < 0 || n > utf8.MaxRune {
		return to
	}
	return utf8.AppendRune(to, rune(n))
}

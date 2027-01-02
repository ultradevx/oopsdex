package requests

import (
	"crypto/rand"
	"regexp"
	"strconv"
	"strings"
)

const (
	// Most values of one request and its answer that Options.Values keeps, and how many letters together.
	mostValues     = 100
	mostValuesSize = 64 << 10
)

// Options are for a recorder that does more than the one of the dashboard in the terminal.
type Options struct {
	// Values keeps the hidden values too, so that somebody can ask for a single one with Value. They are only in the
	// memory, never in an Exchange, and they go with their request. Without it, no hidden value is kept anywhere.
	Values bool

	// During is called right before a request goes to the app, and the function that it gives once after the answer. So
	// somebody can find out what the app did in the meantime, like what it wrote into its log. id is the one of the Exchange,
	// or 0 for a script or a style that nobody sees in the list. known hides the secrets of this request in another text. If it
	// is nil, such a text can't be shown.
	During func() (ended func(id int, known func(string) string))
}

// Secret is a hidden value that Value knows. Others are hidden too, like one that comes back in the middle of a text, or
// one that was cut. Nobody can say for certain where they come from, so they stay hidden.
type Secret struct {
	ID     int
	Name   string // of the field, the header or the cookie
	Header int    // which of the Headers has it, or -1 for the body
	Nth    int    // which "[hidden]" it is in this header or in the body, from 0
}

// Value gives one hidden value of a request. ok is false if it isn't there any more, or if it was never kept.
func (r *Recorder) Value(exchange, id int) (value string, ok bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	values := r.values[exchange]
	if id < 0 || id >= len(values) {
		return "", false
	}
	return values[id], values[id] != ""
}

// keeper has the values of one request while it is made ready. Each one leaves a mark behind its "[hidden]", and take
// changes the marks into a Secret. So the texts are always the same, with this and without.
type keeper struct {
	random string // so that nobody can send a mark
	names  []string
	values []string
	size   int
}

func newKeeper() *keeper {
	var b strings.Builder
	for _, one := range rand.Text()[:16] {
		b.WriteRune(0xE100 + one)
	}
	return &keeper{random: b.String()}
}

// The marks have only signs for private use. A secret that Known looks for can't be a part of them.
var marks = regexp.MustCompile("\uE000([^\uE001]*)\uE001")

// secret replaces a value.
func (h *hider) secret(name, value string) string {
	k := h.keep
	if k == nil || value == "" || len(k.values) >= mostValues || k.size+len(value) > mostValuesSize {
		return hidden
	}
	k.names, k.values, k.size = append(k.names, name), append(k.values, value), k.size+len(value)
	var id strings.Builder
	for _, digit := range strconv.Itoa(len(k.values) - 1) {
		id.WriteRune(0xE010 + digit - '0')
	}
	return hidden + "\uE000" + k.random + id.String() + "\uE001"
}

// take takes the marks out of a text, and says where they were.
func (k *keeper) take(text string, header int) (string, []Secret) {
	if k == nil {
		return text, nil
	}
	var out strings.Builder
	var found []Secret
	at := 0
	for _, m := range marks.FindAllStringSubmatchIndex(text, -1) {
		digits, ours := strings.CutPrefix(text[m[2]:m[3]], k.random)
		id, err := strconv.Atoi(strings.Map(func(r rune) rune { return r - 0xE010 + '0' }, digits))
		if !ours || err != nil || id < 0 || id >= len(k.values) {
			continue // somebody really sent this
		}
		out.WriteString(text[at:m[0]])
		at = m[1]
		if before := out.String(); strings.HasSuffix(before, hidden) {
			found = append(found, Secret{ID: id, Name: k.names[id], Header: header, Nth: strings.Count(before, hidden) - 1})
		}
	}
	return out.String() + text[at:], found
}

// takeAll does that for a whole message.
func (k *keeper) takeAll(m *Message) {
	if k == nil {
		return
	}
	var found []Secret
	m.Body, found = k.take(m.Body, -1)
	m.Secrets = append(m.Secrets, found...)
	for i := range m.Headers {
		m.Headers[i], found = k.take(m.Headers[i], i)
		m.Secrets = append(m.Secrets, found...)
	}
	for i := range m.Fields {
		m.Fields[i].Value, _ = k.take(m.Fields[i].Value, -1)
	}
}

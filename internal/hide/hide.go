// Package hide hides secrets in text: passwords and keys with a name, keys with a known
// shape, and secrets in addresses. It remembers what it found, so the same secret is hidden
// everywhere. The dashboard uses it for requests, and "oopsdex redact" for logs.
package hide

import (
	"bytes"
	"encoding/json"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Hidden replaces a secret.
const Hidden = "[hidden]"

// secretNames are parts of names whose value is a secret. Names are compared in lower
// case and without signs, so "api_key" and "X-Api-Key" are the same.
var secretNames = []string{
	"password", "passwd", "passphrase", "passcode", "passwort", "contraseña", "motdepasse", "senha", "pwd",
	"secret", "token", "apikey", "accesskey", "privatekey", "encryptionkey", "credential", "authorization",
	"csrf", "xsrf", "jwt", "cookie", "sessionid", "sessid", "signature", "recoverycode", "otp",
	"cardnumber", "creditcard", "cvv", "cvc", "iban", "ssn",
}

// exactNames are too short to look for inside of other names.
var exactNames = []string{"pass", "pin", "auth", "session", "sid", "key", "sig"}

func IsSecret(name string) bool {
	name = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
	return slices.Contains(exactNames, name) || strings.HasSuffix(name, "session") ||
		slices.ContainsFunc(secretNames, func(part string) bool { return strings.Contains(name, part) })
}

// Hider hides the secrets of a text, like one request and its answer, or one log.
type Hider struct {
	found []string

	replacer *strings.Replacer // hides what is in found; made again when found grows
	madeFor  int               // len(found) when replacer was made
}

// Lines hides the secrets in lines of free text, like a log. It remembers each secret
// that it finds, so the same value is Hidden in later lines too, also where nothing
// names it.
type Lines struct{ h Hider }

// links are addresses in free text, also the path of a request in an access log, like
// "GET /reset/...". Their query and long random parts can hold secrets.
var links = regexp.MustCompile(`https?://[^\s"'<>]+|\b(?:GET|POST|PUT|PATCH|DELETE|HEAD|OPTIONS) /[^\s"'<>]*`)

// Hide returns the line with its secrets replaced by [Hidden].
func (l *Lines) Hide(line string) string {
	if MayHaveSecret(line) {
		line = l.h.Text(links.ReplaceAllStringFunc(line, l.h.URL))
	}
	return l.h.Known(line)
}

// hints are words that every line with a secret has, if it has no long random part. They
// only decide whether the slower search runs.
var hints = append(append([]string{"://", "eyj", "bearer", "basic", "begin", "value=", "content="}, secretNames...), exactNames...)

// MayHaveSecret is a quick test that most lines of a log fail: they have no word that names
// a secret, no address with a password, and no long random part like a key. Only the
// lines that pass need the slower search for secrets.
func MayHaveSecret(line string) bool {
	run := 0
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '_' || c == '-' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			if run++; run >= 16 {
				return true
			}
		} else {
			run = 0
		}
	}
	lower := strings.ToLower(line)
	return slices.ContainsFunc(hints, func(h string) bool { return strings.Contains(lower, h) })
}

// Remember keeps a secret, so it is Hidden in other places too.
func (h *Hider) Remember(secret string) {
	const most = 500
	// Hiding every "password" because that is somebody's password helps nobody.
	if len(secret) < 4 || secret == Hidden || len(h.found) >= most || slices.Contains(secretNames, strings.ToLower(secret)) {
		return
	}
	h.found = append(h.found, secret)
}

// RememberLong is for cookies and headers. Many of them hold a common word, like "dark".
func (h *Hider) RememberLong(secret string) {
	if len(secret) >= 16 {
		h.Remember(secret)
	}
}

// Known hides the secrets that were found before, also in the forms that they get in a
// link, a web page or JSON.
func (h *Hider) Known(text string) string {
	if len(h.found) == 0 || text == "" {
		return text
	}
	if h.replacer == nil || h.madeFor != len(h.found) {
		h.replacer, h.madeFor = h.makeReplacer(), len(h.found)
	}
	return h.replacer.Replace(text)
}

// makeReplacer hides every secret that was found, in each of its forms.
func (h *Hider) makeReplacer() *strings.Replacer {
	var forms []string
	for _, s := range h.found {
		quoted := Quote(s)
		forms = append(forms, s, url.QueryEscape(s), url.PathEscape(s), html.EscapeString(s), quoted[1:len(quoted)-1])
	}
	slices.SortFunc(forms, func(a, b string) int { return len(b) - len(a) }) // the longest first
	var pairs []string
	for _, f := range forms {
		pairs = append(pairs, f, Hidden)
	}
	return strings.NewReplacer(pairs...)
}

var uuid = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)

// URL hides secrets in a link, also if it isn't a correct one.
func (h *Hider) URL(link string) string {
	path, query, hasQuery := strings.Cut(link, "?")
	path = h.Text(path)
	segments := strings.Split(path, "/")
	for i, s := range segments {
		// Long random parts are often a secret, like in a link for a new password.
		if len(s) >= 32 && !uuid.MatchString(s) && strings.ContainsAny(s, "0123456789") && !strings.ContainsAny(s, ". %") {
			h.Remember(s)
			segments[i] = Hidden
		}
	}
	path = strings.Join(segments, "/")
	if !hasQuery {
		return path
	}
	query, fragment, hasFragment := strings.Cut(query, "#")
	pairs := strings.Split(query, "&")
	for i, pair := range pairs {
		pairs[i] = h.pair(pair)
	}
	out := path + "?" + strings.Join(pairs, "&")
	if hasFragment {
		parts := strings.Split(fragment, "&")
		for i, pair := range parts {
			parts[i] = h.pair(pair)
		}
		out += "#" + strings.Join(parts, "&")
	}
	return out
}

func (h *Hider) pair(pair string) string {
	name, value, _ := strings.Cut(pair, "=")
	plainName, plainValue := Unescape(name), Unescape(value)
	// "code" is what a login with Google or GitHub sends back.
	if value != "" && (IsSecret(plainName) || plainName == "code" && len(value) >= 12) {
		h.Remember(plainValue)
		return name + "=" + Hidden
	}
	if safe := h.Text(plainValue); safe != plainValue {
		return name + "=" + safe
	}
	return pair
}

// Unescape decodes a part of an address, like "a%40b". If that fails, it keeps the text.
func Unescape(text string) string {
	if plain, err := url.QueryUnescape(text); err == nil {
		return plain
	}
	return text
}

var (
	// shapes are secrets that can be recognized without a name.
	shapes = regexp.MustCompile(`eyJ[\w-]{8,}\.[\w-]*(?:\.[\w-]*)*` + // JWT
		`|\b(?:sk|pk|rk|whsec)_(?:live_|test_)?\w{16,}|\bsk-[\w-]{20,}` + // Stripe, AI services
		`|\bgh[pousr]_\w{20,}|\bgithub_pat_\w{20,}|\bglpat-[\w-]{16,}|\bxox[abeprs]-[\w-]{10,}` +
		`|\b(?:AKIA|ASIA)[0-9A-Z]{16}\b|\bAIza[\w-]{30,}` +
		`|(?s:-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(?:-----END [A-Z ]*PRIVATE KEY-----|$))`)
	bearer = regexp.MustCompile(`(?i)\b((?:bearer|basic) +)([\w.~+/=-]{12,})`)
	login  = regexp.MustCompile(`(://[^\s/:@"'<>]*:)([^\s/@"'<>]+)@`)

	// named is a name and its value, like in code, settings, or JSON inside of a web page.
	named = regexp.MustCompile(`(?i)([\pL\pN_.\[\]-]*(?:` + looseNames() + `)[\pL\pN_.\[\]-]*)` +
		`((?:\\*["']|&quot;|&#0?3[49];)?\s*(?:=>|[:=])\s*)` +
		// The value can start with another name, as in "password= DB_PASSWORD: x". Then what
		// comes after that name is part of it, or the secret would stay.
		`((?:` + anotherName() + `)*(?:\\+"(?s:.*?)(?:\\+"|$)|"(?:[^"\\]|\\.)*(?:"|$)|'(?:[^'\\]|\\.)*(?:'|$)|&quot;(?s:.*?)(?:&quot;|$)|&#0?34;(?s:.*?)(?:&#0?34;|$)|[^\s"'&,;<>(){}\[\]]+))`)

	nameFirst = regexp.MustCompile(`(?i)^(?:` + anotherName() + `)+`)

	tag       = regexp.MustCompile(`(?i)<(?:input|meta|button)\b(?:"[^"]*"|'[^']*'|[^>"'])*(?:>|$)`)
	attribute = regexp.MustCompile(`([\w:-]+)(\s*=\s*)("[^"]*(?:"|$)|'[^']*(?:'|$)|[^\s"'>]+)`)
	element   = regexp.MustCompile(`<([\w:.-]+)((?:\s[^<>]*)?>)([^<]+)`)
)

// anotherName matches a name of a secret with its ":" or "=" and the space after it.
func anotherName() string {
	return `[\pL\pN_.-]*(?:` + looseNames() + `)[\pL\pN_.-]*[:=][ \t]+`
}

// looseNames allows signs between the words of a name: "api_key" and "api-key".
func looseNames() string {
	var parts []string
	for _, n := range secretNames {
		n = regexp.MustCompile(`(api|access|private|encryption|card|recovery|session|credit)`).ReplaceAllString(n, `$1[_ -]?`)
		parts = append(parts, n)
	}
	return strings.Join(parts, "|")
}

// Text hides secrets in text of any kind.
func (h *Hider) Text(text string) string {
	text = shapes.ReplaceAllStringFunc(text, func(s string) string { h.Remember(s); return Hidden })
	text = replace(bearer, text, func(m []string) string { h.Remember(m[2]); return m[1] + Hidden })
	text = replace(login, text, func(m []string) string { h.Remember(m[2]); return m[1] + Hidden + "@" })
	text = tag.ReplaceAllStringFunc(text, h.tag)
	text = replace(element, text, func(m []string) string {
		if !IsSecret(m[1]) || strings.TrimSpace(m[3]) == "" {
			return m[0]
		}
		h.Remember(strings.TrimSpace(html.UnescapeString(m[3])))
		return "<" + m[1] + m[2] + Hidden
	})
	return replace(named, text, func(m []string) string {
		// "JsonWebTokenError: jwt malformed" is an error, and its message isn't a secret.
		if name := strings.ToLower(m[1]); strings.HasSuffix(name, "error") || strings.HasSuffix(name, "exception") || strings.HasSuffix(name, "warning") {
			return m[0]
		}
		value := strings.Trim(html.UnescapeString(strings.ReplaceAll(nameFirst.ReplaceAllString(m[3], ""), `\`, "")), `"'`)
		switch strings.ToLower(value) {
		case "", "null", "none", "true", "false", "yes", "no", "undefined", Hidden, "hidden":
			return m[0] // like MySQL's "(using password: YES)", which only says that there is one
		case "bearer", "basic", "token", "digest", "negotiate":
			// The kind of login in "Authorization: Bearer ...". bearer and shapes hide what
			// comes after it.
			return m[0]
		}
		h.RememberLong(value)
		return m[1] + m[2] + Hidden
	})
}

// tag hides what is in a form field for a secret, and tokens that a page keeps for its
// own scripts.
func (h *Hider) tag(tag string) string {
	secret := false
	for _, a := range attribute.FindAllStringSubmatch(tag, -1) {
		value := strings.Trim(a[3], `"'`)
		switch strings.ToLower(a[1]) {
		case "name", "id", "property":
			secret = secret || IsSecret(value)
		case "type":
			secret = secret || strings.EqualFold(value, "password")
		}
	}
	if !secret {
		return tag
	}
	return replace(attribute, tag, func(a []string) string {
		value := html.UnescapeString(strings.Trim(a[3], `"'`))
		if name := strings.ToLower(a[1]); name != "value" && name != "content" || value == "" {
			return a[0]
		}
		h.Remember(value)
		return a[1] + a[2] + `"` + Hidden + `"`
	})
}

// replace is ReplaceAllStringFunc with the groups of each match.
func replace(re *regexp.Regexp, text string, with func(groups []string) string) string {
	var b strings.Builder
	last := 0
	for _, at := range re.FindAllStringSubmatchIndex(text, -1) {
		groups := make([]string, len(at)/2)
		for i := range groups {
			if at[2*i] >= 0 {
				groups[i] = text[at[2*i]:at[2*i+1]]
			}
		}
		b.WriteString(text[last:at[0]])
		b.WriteString(with(groups))
		last = at[1]
	}
	return b.String() + text[last:]
}

// Quote writes text as a JSON string that people can read: "é" stays "é".
func Quote(text string) string {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.Encode(text) // can't fail for a string
	return strings.TrimSuffix(b.String(), "\n")
}

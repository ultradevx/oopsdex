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
	"unicode/utf8"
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
	name = plainName(name)
	return slices.Contains(exactNames, name) || strings.HasSuffix(name, "session") || hasSecretName(name)
}

// plainName is a name in lower case and without signs.
func plainName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}

func hasSecretName(plainName string) bool {
	return containsAny(plainName, secretNames)
}

func containsAny(text string, parts []string) bool {
	return slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(text, part) })
}

// nothing says whether a value only says that there is a secret, or that there is none, like
// MySQL's "(using password: YES)".
func nothing(value string) bool {
	switch strings.ToLower(value) {
	case "", "null", "none", "true", "false", "yes", "no", "undefined", Hidden, "hidden", "[card]", "[iban]":
		return true
	}
	return false
}

// Hider hides the secrets of a text, like one request and its answer, or one log.
type Hider struct {
	found []string

	replacer *strings.Replacer // hides what is in found; made again when found grows
	words    []string          // what of found is only hidden as a whole word
	madeFor  int               // len(found) when replacer and words were made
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
var hints = append([]string{"://", "eyj", "bearer", "basic", "begin", "value=", "content=",
	"mysql", "mariadb", "docker", "podman", "curl", "mongo", "redis-cli", " login",
	"; path=/", "; httponly", "; max-age=", "; expires=", "; samesite="}, nameHints...)

// nameHints are in every name of a secret. In "card_number" and "recovery_code" there can be
// a sign between the words.
var nameHints = append(append([]string{"card", "recovery"}, secretNames...), exactNames...)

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
	return containsAny(strings.ToLower(line), hints)
}

// Remember keeps a secret, so it is Hidden in other places too.
func (h *Hider) Remember(secret string) {
	const most = 500
	// Hiding every "password" because that is somebody's password helps nobody.
	if len(secret) < 4 || secret == Hidden || len(h.found) >= most || slices.Contains(secretNames, strings.ToLower(secret)) || slices.Contains(h.found, secret) {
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

// rememberNamed is for a value after a name in free text. It can be a common word too, as in
// "token: malformed", but not if it has letters and digits.
func (h *Hider) rememberNamed(secret string) {
	if len(secret) >= 16 || len(secret) >= 8 && hasBoth(secret) {
		h.Remember(secret)
	}
}

// commonPasswords are also names of programs and accounts. Without them in the log, nobody
// understands the error.
var commonPasswords = []string{"postgres", "postgresql", "mongodb", "rabbitmq", "database", "localhost", "username", "administrator"}

// rememberPassword is for what surely is a password. Short words like "root" or "guest"
// aren't remembered, and also not what stands next to it, like its user name.
func (h *Hider) rememberPassword(secret string, near ...string) {
	word := !strings.ContainsFunc(secret, func(r rune) bool { return !unicode.IsLetter(r) })
	number := !strings.ContainsFunc(secret, func(r rune) bool { return !unicode.IsDigit(r) })
	if word && len(secret) < 8 || number && len(secret) < 6 || slices.Contains(commonPasswords, strings.ToLower(secret)) || slices.Contains(near, secret) {
		return
	}
	h.Remember(secret)
}

// Known hides the secrets that were found before, also in the forms that they get in a
// link, a web page or JSON.
func (h *Hider) Known(text string) string {
	if len(h.found) == 0 || text == "" {
		return text
	}
	if h.replacer == nil || h.madeFor != len(h.found) {
		h.makeReplacer()
	}
	text = h.replacer.Replace(text)
	for _, w := range h.words {
		text = replaceWord(text, w)
	}
	return text
}

// makeReplacer hides every secret that was found, in each of its forms. What looks like a
// word is only hidden as a whole word, so that "root" doesn't change "chroot".
func (h *Hider) makeReplacer() {
	var forms []string
	h.words = nil
	for _, s := range h.found {
		quoted := Quote(s)
		all := []string{s, url.QueryEscape(s), url.PathEscape(s), html.EscapeString(s), quoted[1 : len(quoted)-1]}
		if len(s) >= 16 || len(s) >= 8 && hasBoth(s) {
			forms = append(forms, all...)
			continue
		}
		slices.Sort(all)
		h.words = append(h.words, slices.Compact(all)...)
	}
	longest := func(a, b string) int { return len(b) - len(a) }
	slices.SortFunc(forms, longest)
	slices.SortFunc(h.words, longest)
	var pairs []string
	for _, f := range forms {
		pairs = append(pairs, f, Hidden)
	}
	h.replacer, h.madeFor = strings.NewReplacer(pairs...), len(h.found)
}

// escaped is the end of a sign in a link, like %3D. A word can start right after it.
var escaped = regexp.MustCompile(`%[0-9A-Fa-f]{2}$`)

// replaceWord hides word where no letter or digit is directly before or after it.
func replaceWord(text, word string) string {
	if !strings.Contains(text, word) {
		return text
	}
	inWord := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	var b strings.Builder
	last := 0
	for from := 0; ; {
		i := strings.Index(text[from:], word)
		if i < 0 {
			break
		}
		start, end := from+i, from+i+len(word)
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		if inWord(before) && !escaped.MatchString(text[max(0, start-3):start]) || inWord(after) {
			from = start + 1
			continue
		}
		b.WriteString(text[last:start] + Hidden)
		last, from = end, end
	}
	return b.String() + text[last:]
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
	if !nothing(value) && (IsSecret(plainName) || plainName == "code" && len(value) >= 12) {
		if strings.Contains(strings.ToLower(plainName), "pass") {
			h.rememberPassword(plainValue)
		} else {
			h.rememberNamed(plainValue)
		}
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
		`|(?s:-----BEGIN [A-Z ]*PRIVATE KEY(?: BLOCK)?-----.*?(?:-----END [A-Z ]*PRIVATE KEY(?: BLOCK)?-----|$))`)
	// tokens are more shapes, from npm, PyPI, Hugging Face, DigitalOcean, SendGrid, Vault and
	// Twilio. Each has one of tokenHints, so most lines don't need this search.
	tokens = regexp.MustCompile(`\bnpm_[A-Za-z0-9]{30,}|\bpypi-[\w-]{40,}|\bhf_[A-Za-z0-9]{30,}|\bdo[opr]_v1_[0-9a-f]{40,}` +
		`|\bSG\.[\w-]{16,}\.[\w-]{16,}|\bhv[sbr]\.[\w-]{20,}|\bSK[0-9a-f]{32}\b`)
	tokenHints = []string{"npm_", "pypi-", "hf_", "_v1_", "SG.", "hvs.", "hvb.", "hvr.", "SK"}

	bearer = regexp.MustCompile(`(?i)\b((?:bearer|basic) +)([\w.~+/=-]{12,})`)
	login  = regexp.MustCompile(`([\w+.-]*)(://[^\s/:@"'<>]*:)([^\s/@"'<>]+)@`)

	// slack is the end of a link that lets everybody who has it write into a channel. It is
	// secret behind any host, like a proxy, or if a log shows only the path.
	slack = regexp.MustCompile(`(/(?:services|workflows|triggers)/)([TE][A-Z0-9]{6,}/[\w/-]{20,})`)

	// named is a name and its value, like in code, settings, or JSON inside of a web page.
	named = regexp.MustCompile(`(?i)([\pL\pN_.\[\]-]*(?:(?:` + looseNames() + `)[\pL\pN_.\[\]-]*|(?:` + strings.Join(exactNames, "|") + `)\]?))` +
		`((?:\\*["']|&quot;|&#0?3[49];)?\s*(?:=>|[:=])\s*)` +
		// The value can start with another name, as in "password= DB_PASSWORD: x". Then what
		// comes after that name is part of it, or the secret would stay. The same for what comes
		// after a card number that is hidden already.
		`((?:` + anotherName() + `)*(?:\\+"(?s:.*?)(?:\\+"|$)|"(?:[^"\\]|\\.)*(?:"|$)|'(?:[^'\\]|\\.|'')*(?:'|$)|&quot;(?s:.*?)(?:&quot;|$)|&#0?34;(?s:.*?)(?:&#0?34;|$)|(?:\[(?:card|iban)\]|[^\s"'&,;<>(){}\[\]])+))`)

	nameFirst = regexp.MustCompile(`(?i)^(?:` + anotherName() + `)+`)

	tag       = regexp.MustCompile(`(?i)<(?:input|meta|button)\b(?:"[^"]*"|'[^']*'|[^>"'])*(?:>|$)`)
	attribute = regexp.MustCompile(`([\w:-]+)(\s*=\s*)("[^"]*(?:"|$)|'[^']*(?:'|$)|[^\s"'>]+)`)
	element   = regexp.MustCompile(`<([\w:.-]+)((?:\s[^<>]*)?>)([^<]+)(</)?`)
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
	shape := func(s string) string { h.Remember(s); return Hidden }
	text = shapes.ReplaceAllStringFunc(text, shape)
	if containsAny(text, tokenHints) {
		text = tokens.ReplaceAllStringFunc(text, shape)
	}
	text = replace(bearer, text, func(m []string) string {
		if hasSecretName(plainName(m[2])) && lowercase.MatchString(strings.ToLower(m[2])) {
			return m[0] // "basic authorization: ...", where the secret comes later
		}
		h.Remember(m[2])
		return m[1] + Hidden
	})
	text = replace(login, text, func(m []string) string {
		h.rememberPassword(m[3], m[1], strings.Trim(m[2], ":/"))
		return m[1] + m[2] + Hidden + "@"
	})
	text = replace(slack, text, func(m []string) string { h.Remember(m[2]); return m[1] + Hidden })
	text = tag.ReplaceAllStringFunc(text, h.tag)
	text = replace(element, text, func(m []string) string {
		if !IsSecret(m[1]) || strings.TrimSpace(m[3]) == "" {
			return m[0]
		}
		// In "app --token <token> to log in", nothing is inside of an element.
		if m[4] == "" && strings.ContainsAny(m[3][:1], " \t\"'`,;:)]}") {
			return m[0]
		}
		h.Remember(strings.TrimSpace(html.UnescapeString(m[3])))
		return "<" + m[1] + m[2] + Hidden + m[4]
	})
	text = replace(sentCookie, text, func(m []string) string {
		if slices.Contains([]string{"path=", "domain=", "expires=", "max-age=", "samesite="}, strings.ToLower(m[1])) {
			return m[0]
		}
		h.RememberLong(m[2])
		return m[1] + Hidden + m[3]
	})
	text = h.commands(text)
	if !containsAny(strings.ToLower(text), nameHints) {
		return text // the patterns below are slow
	}
	text = replace(goHeader, text, func(m []string) string {
		value := header(m[1], m[2])
		safe, read := h.authorization(value)
		if name := strings.ToLower(m[1]); strings.Contains(name, "cookie") {
			safe, read = h.cookies(value, strings.HasPrefix(name, "set"))
		}
		return m[1] + safe + m[2][read:]
	})
	text = replaceFrom(upperName, text, func(at []int) (string, int) {
		name, start := text[at[4]:at[5]], at[8]
		end := valueEnd(text[:at[4]], text, start, true)
		return h.value(text, name, "=", at[4], start, end)
	})
	return replaceFrom(named, text, func(at []int) (string, int) {
		end := at[7]
		value := nameFirst.ReplaceAllString(text[at[6]:end], "")
		// In code like "token = sign(user, key)", only the first word is hidden.
		call := strings.HasPrefix(text[at[4]:at[5]], " ") && afterCall.MatchString(text[end:])
		if !call && !strings.ContainsAny(value, `"'&`) {
			end = valueEnd(text[:at[2]], text, end, false)
		}
		if name := plainName(text[at[2]:at[3]]); containsAny(name, []string{"card", "iban"}) {
			end += len(groups.FindString(text[end:]))
		}
		return h.value(text, text[at[2]:at[3]], text[at[4]:at[5]], at[2], at[6], end)
	})
}

// value returns what to write in place of text[start:end], the value of a name, and where
// that ends. If the value isn't a secret, the end is 0. sign is what stands between the name
// and the value, and nameAt is where the name starts.
func (h *Hider) value(text, name, sign string, nameAt, start, end int) (safe string, to int) {
	before, plain := text[:nameAt], plainName(name)
	value := strings.Trim(html.UnescapeString(strings.ReplaceAll(nameFirst.ReplaceAllString(text[start:end], ""), `\`, "")), `"'`)
	if nothing(strings.Trim(value, "=")) || onlyLooksNamed(name, sign, value) {
		return "", 0
	}
	if !hasSecretName(plain) {
		if !isSecretValue(name, sign, value, before) {
			return "", 0
		}
	} else if quoted := strings.ContainsAny(text[start:start+1], `"'&\`); !quoted {
		login := strings.HasSuffix(plain, "authorization")
		read := 0
		if login {
			safe, read = h.authorization(header(before, text[start:]))
		} else if strings.HasSuffix(plain, "cookie") {
			safe, read = h.cookies(header(before, text[start:]), strings.HasSuffix(plain, "setcookie"))
		}
		if read > 0 {
			return safe, start + read
		}
		if login && slices.Contains(loginKinds, strings.ToLower(value)) {
			return "", 0
		}
	}
	switch strings.ToLower(value) {
	case "bearer", "basic", "token", "digest", "negotiate":
		// The kind of login in "Authorization: Bearer ...".
		return "", 0
	}
	h.rememberNamed(value)
	return Hidden, end
}

var (
	// place is a line in a file, as in "token.js:12:5".
	place = regexp.MustCompile(`^\d+(?::\d+)*$`)
	// release is the version of a package, as in "PyJWT==2.7.0" or "jsonwebtoken": "^9.0.2".
	release = regexp.MustCompile(`^[=^~<>]*\d+(?:\.\d+){1,3}(?:-[a-z]+[.\d]*)?$`)
)

// onlyLooksNamed finds what has the form of a secret with its name, but is a part of an error
// or of code.
func onlyLooksNamed(name, sign, value string) bool {
	lower := strings.ToLower(name)
	for _, end := range []string{"error", "exception", "warning"} {
		// "JsonWebTokenError: jwt malformed" is an error, and its message isn't a secret.
		if strings.HasSuffix(lower, end) {
			return true
		}
	}
	if sign == ":" {
		dot := strings.LastIndexByte(name, '.')
		file := dot >= 0 && len(name)-dot <= 5 && !IsSecret(name[dot:])
		if file && place.MatchString(value) || strings.HasPrefix(value, ":") {
			return true // "token.js:12", "AccessToken::find()"
		}
	}
	return release.MatchString(value) ||
		strings.HasSuffix(lower, "publickeytoken") // in the full name of a .NET assembly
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

// replaceFrom replaces what with returns: the new text for the last group of a match, and
// where the old text ends. The end can be after the match. If it is 0, nothing changes, and
// the search goes on in that group, because it can have a secret with another name.
func replaceFrom(re *regexp.Regexp, text string, with func(at []int) (string, int)) string {
	var b strings.Builder
	last, from := 0, 0
	for from < len(text) {
		at := re.FindStringSubmatchIndex(text[from:])
		if at == nil {
			break
		}
		for i := range at {
			at[i] += from
		}
		start := at[len(at)-2]
		safe, end := with(at)
		if end == 0 {
			from = start
			continue
		}
		b.WriteString(text[last:start])
		b.WriteString(safe)
		last, from = end, end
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

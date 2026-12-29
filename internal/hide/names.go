package hide

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// openKeys come before "key" in the names of keys that aren't secret, like primary_key.
var openKeys = []string{"public", "publishable", "primary", "foreign", "unique", "composite", "cache", "partition", "sort",
	"object", "routing", "row", "idempotency", "index", "group", "message", "lookup", "dedup", "translation", "hot"}

var (
	// amount is what "pass" often counts in the results of tests: "pass: 12", "pass=98%".
	amount = regexp.MustCompile(`^[\d.,/]+(?:%|ms|s|m)?$`)
	digits = regexp.MustCompile(`^\d+$`)
	groups = regexp.MustCompile(`^(?: \d{2,6}\b){2,8}`) // the rest of "4111 1111 1111 1111"
	words  = regexp.MustCompile(`[\pL\pN]+`)
	base64 = regexp.MustCompile(`^[A-Za-z0-9+/_]+=*$`)
	path   = regexp.MustCompile(`^(?:~|\.\.?|[A-Za-z]:)?[/\\]|^arn:|://`)

	userBefore = regexp.MustCompile(`(?i)\b(?:user(?:[_-]?name)?|login|uid)["']?\s*[:=]`)
)

// isSecretValue says whether the value of a name that ends with one of exactNames is a
// secret. Those names are common in logs, like "auth: failed", "key: users_name_index" or
// "pass: 12", so the value must look like a secret too. sign is what stands between the name
// and the value, and before is the text before the name.
func isSecretValue(name, sign, value, before string) bool {
	name = strings.TrimRight(name, "]")
	lower := strings.ToLower(name)
	i := slices.IndexFunc(exactNames, func(n string) bool { return strings.HasSuffix(lower, n) })
	if i < 0 || len(lower) != len(name) {
		return false
	}
	// It must be a word of its own, like in DB_PASS, X-Auth-Key or accountKey, not in "monkey".
	if at := len(name) - len(exactNames[i]); at > 0 && !strings.ContainsAny(name[at-1:at], "_.-[") &&
		(name[at] == lower[at] || name[at-1:at] == strings.ToUpper(name[at-1:at]) && !isDigit(name[at-1])) {
		return false
	}
	first := strings.Trim(lower[:len(lower)-len(exactNames[i])], "_.-[")
	switch exactNames[i] {
	case "pass":
		switch {
		case digits.MatchString(value):
			return len(value) >= 6 || len(value) >= 4 && first != ""
		case amount.MatchString(value), slices.Contains([]string{"ok", "done", "passed", "failed", "skipped", "error"}, strings.ToLower(value)):
			return false
		}
		if first == "" && strings.Contains(sign, ":") && (name == "PASS" || strings.HasPrefix(strings.ToLower(value), "test")) {
			return false // "--- PASS: TestIPv4", the result of a test
		}
		return first != "" || hasBoth(value) && len(value) >= 6 || userBefore.MatchString(before[max(0, len(before)-200):])
	case "pin":
		return digits.MatchString(value) && len(value) >= 4 && len(value) <= 12
	case "auth":
		// REDIS_AUTH=hunter22, but SMTP_AUTH=login
		return looksRandom(value) || name == strings.ToUpper(name) && first != "" && len(value) >= 8 && hasBoth(value)
	case "key":
		if len(value) < 16 || !looksRandom(value) || uuid.MatchString(value) || path.MatchString(value) ||
			slices.ContainsFunc(openKeys, func(open string) bool { return strings.HasSuffix(first, open) }) {
			return false
		}
		// The name "key" alone is often the name of something in a cache or a queue.
		return first != "" || base64.MatchString(value)
	}
	return looksRandom(value)
}

// looksRandom finds values like "4f9a1c7e2b", but not words with numbers: "products_page_2",
// "id_ed25519" or "2026-12-27".
func looksRandom(value string) bool {
	return slices.ContainsFunc(words.FindAllString(value, -1), func(word string) bool {
		if len(word) < 8 || !hasBoth(word) {
			return false
		}
		changes := 0
		for i := 1; i < len(word); i++ {
			if isDigit(word[i]) != isDigit(word[i-1]) {
				changes++
			}
		}
		return changes >= 2 || len(word) >= 16
	})
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

// hasBoth says whether text has letters and digits.
func hasBoth(text string) bool {
	return strings.ContainsAny(text, "0123456789") && strings.ContainsFunc(text, unicode.IsLetter)
}

var (
	// upperName is a setting like in a .env file, with the first sign of its value. The value
	// goes to the next space, whatever signs are in it.
	upperName = regexp.MustCompile(`(?m)((?:^|[ \t])(?:\$env:)?)([A-Z][A-Z0-9_]*)(=)([^\s"'` + "`" + `])`)

	// These end a value, because something else starts after them.
	afterSemicolon = regexp.MustCompile(`^;(?:\s|$|[\w .-]+=)`)
	afterAnd       = regexp.MustCompile(`^&(?:(?:amp;|#0?38;)?[\w.\[\]%-]+=|(?:quot|apos|lt|gt|#0?3[49]);|\s|$)`)
	afterComma     = regexp.MustCompile(`^,(?:\s|$|["'{\[]|[\w.-]+["']?[:=])`)
	afterTag       = regexp.MustCompile(`^</?[A-Za-z][^\s<>]*(?:[\s>]|$)`)
	afterCall      = regexp.MustCompile(`^\([^()]*(?:\(|\)(?:[\s;,.:]|$))`)
	onlyClosing    = regexp.MustCompile(`^[)}\]>,;.:]{0,20}(?:\s|["']|$)`)
)

// valueEnd returns where a value without quotes ends. Strong passwords have signs like ",",
// ";" or ")", so those only end it where they really separate something. before is the text
// before the name of the value, i is where to go on looking, and setting is true for a line
// like DB_PASSWORD=..., where such a sign is always a part of the password.
func valueEnd(before, text string, i int, setting bool) int {
	// Enough to see whether a bracket or a quote is open, also in very long lines.
	before = before[max(0, len(before)-1000):]
	before = before[strings.LastIndexByte(before, '\n')+1:]
	opened := func(open, end string) bool { return strings.Count(before, open) > strings.Count(before, end) }
	inside := 0 // brackets that the value itself opened
	for ; i < len(text); i++ {
		rest := text[i:]
		switch c := text[i]; c {
		case ' ', '\t', '\r', '\n':
			return i
		case '"', '\'', '`':
			if strings.Count(before, string(c))%2 == 1 || !setting && onlyClosing.MatchString(rest[1:]) || i > 0 && text[i-1] == '\\' {
				return i
			}
		case ';':
			if !setting && afterSemicolon.MatchString(rest) {
				return i
			}
		case '&':
			if !setting && afterAnd.MatchString(rest) {
				return i
			}
		case ',':
			if !setting && afterComma.MatchString(rest) {
				return i
			}
		case '<':
			if !setting && afterTag.MatchString(rest) {
				return i
			}
		case '(', '{', '[':
			inside++
		case ')', '}', ']':
			open := map[byte]string{')': "(", '}': "{", ']': "["}[c]
			if inside > 0 {
				inside--
			} else if opened(open, string(c)) || !setting && onlyClosing.MatchString(rest) {
				return i
			}
		case '>':
			if opened("<", ">") || !setting && onlyClosing.MatchString(rest) {
				return i
			}
		}
	}
	return i
}

package hide

import (
	"regexp"
	"slices"
	"strings"
)

var (
	// loginKind is the first word of "Authorization: Bearer ...", which says how the login works.
	loginKind = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9-]*)(:?[ \t]+\\*["']?)`)

	// loginParts is a login of many parts: Digest username="ana", realm="shop", response="..."
	loginParts = regexp.MustCompile(`^[\w-]+=(?:\\*"[^"]*"|[^\s,"']+)(?:,[ \t]*[\w-]+=(?:\\*"[^"]*"|[^\s,"']+))*`)

	loginWord = regexp.MustCompile(`^[^\s"']+`)

	// notSet is in place of a login when the program forgot to fill it in. That is often the error.
	notSet = regexp.MustCompile(`^(?:\$\{?[A-Z_]+\}?|<.*|\[object|\.+|\*+)$`)

	lowercase = regexp.MustCompile(`^[a-z]+(?:[-'][a-z]+)*[.,:;]?$`)

	// goHeader is a header as Go prints it: map[Authorization:[Bearer ...] Cookie:[a=b; c=d]]
	// In JSON, it has quotes and spaces: "Authorization": ["Bearer ..."]
	goHeader = regexp.MustCompile(`(?i)\b((?:(?:proxy-)?authorization|(?:set-)?cookie)(?:\\*["'])?:[ \t]*\[[ \t]*(?:\\*["'])?)((?:\[hidden\]|[^\]\n])+)`)

	// sentCookie is a cookie from a server, known by what comes after it. Lists of them often
	// don't have the name of the header in the same line: 'sid=...; Path=/; HttpOnly',
	sentCookie = regexp.MustCompile(`(?i)([^\s=;,"'\[]+=)("[^"]*"|[^\s;"']+)` +
		`(;[ \t]*(?:path=/(?:[\s;,"'\]\\]|$)|httponly|max-age=-?\d|expires=\w{3},|samesite=))`)

	nextCookie = regexp.MustCompile(`^[ \t]*[^\s=;,"']+=`)

	// joinedCookie is what stands between two cookies, if a program wrote many Set-Cookie
	// headers as one: "a=b; Path=/, c=d; Path=/". What it matches is good to know, and stays.
	joinedCookie = regexp.MustCompile(`(?i)^(?:;[ \t]*(?:path|domain|expires|max-age|samesite|secure|httponly|priority|partitioned)` +
		`(?:=[^\s;,]*(?:, \d\d[ -]\w{3}[ -]\d+ [\d:]+ GMT)?)?)*,[ \t]*[^\s=;,"']+=`)
)

// loginKinds are the words that stay, because they help to find the error.
var loginKinds = []string{"bearer", "basic", "token", "digest", "negotiate", "ntlm", "apikey", "api-key", "key", "jwt",
	"oauth", "hawk", "signature", "bot", "aws4-hmac-sha256"}

// problems are said about a login: "Authorization: token expired" has no secret.
var problems = []string{"missing", "required", "expired", "invalid", "revoked", "malformed", "failed", "denied", "rejected",
	"auth", "authentication", "authorization", "token", "header"}

// authorization hides the login at the start of text, which is what comes after
// "Authorization: ". It returns how much of the text it read, or 0 if there is no login of a
// form that it knows.
func (h *Hider) authorization(text string) (safe string, read int) {
	m := loginKind.FindStringSubmatch(text)
	if m == nil {
		return "", 0
	}
	known := slices.Contains(loginKinds, strings.ToLower(m[1]))
	if !known && strings.TrimSpace(m[2]) != "" {
		return "", 0
	}
	rest := text[len(m[0]):]
	if strings.HasPrefix(rest, Hidden) {
		return "", 0
	}
	login := loginParts.FindString(rest)
	if login == "" {
		login = strings.TrimRight(loginWord.FindString(rest), ",;)]}")
		more := strings.TrimSpace(rest[len(login):]) != ""
		switch {
		case nothing(login), notSet.MatchString(login):
			return "", 0 // "Bearer undefined"
		case known && lowercase.MatchString(login) && (more && len(login) < 12 || slices.Contains(problems, strings.TrimRight(login, ".,:;"))):
			return "", 0 // "Bearer token is missing"
		case !known && (len(login) < 6 || lowercase.MatchString(login)):
			return "", 0
		}
	}
	h.RememberLong(login)
	if known {
		return m[0] + Hidden, len(m[0]) + len(login)
	}
	// The first word can be a part of the secret.
	return Hidden, len(m[0]) + len(login)
}

// cookies hides the values in text, which is what comes after "Cookie: " or "Set-Cookie: ".
// The names stay. It returns how much of the text it read, or 0 if there is no cookie.
func (h *Hider) cookies(text string, set bool) (safe string, read int) {
	var out strings.Builder
	name := nextCookie.FindString(text)
	if name == "" || strings.Trim(text[len(name):], "= ") == "" {
		return "", 0 // also the end of a secret in Base64, like "YWJj=="
	}
	for name != "" {
		out.WriteString(name)
		read += len(name)
		value := text[read:]
		end := strings.IndexByte(value, ';')
		// A space ends the header, but not if another cookie comes after it: "a=b c; d=e".
		if end < 0 || set || !nextCookie.MatchString(value[end+1:]) {
			end = strings.IndexAny(value, " \t;")
		}
		if end >= 0 {
			value = value[:end]
		}
		if set {
			value, _, _ = strings.Cut(value, ",")
		}
		if value != "" {
			h.RememberLong(value)
			out.WriteString(Hidden)
		}
		read += len(value)
		if rest := text[read:]; set {
			name = joinedCookie.FindString(rest)
		} else if name = ""; rest != "" && rest[0] == ';' {
			if next := nextCookie.FindString(rest[1:]); next != "" {
				name = ";" + next
			}
		}
	}
	return out.String(), read
}

// header cuts text at the end of the header that starts it. before is what comes before the
// name of the header: in 'curl -H "Cookie: a=b" -v', the quote there also ends the header.
func header(before, text string) string {
	end := min(len(text), 64<<10) // longer than any server reads
	for _, stop := range []string{"\n", "\r", `\r`, `\n`} {
		if i := strings.Index(text[:end], stop); i >= 0 {
			end = i
		}
	}
	if before = strings.TrimRight(before, `\`); before != "" && strings.ContainsAny(before[len(before)-1:], "\"'`") {
		if i := strings.IndexByte(text[:end], before[len(before)-1]); i >= 0 {
			end = i
		}
	}
	return strings.TrimRight(text[:end], `\`)
}

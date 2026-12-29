// Package redact hides secrets and personal data in a log, so that it can be shared. It
// changes nothing else, so the errors in it can still be explained.
package redact

import (
	"fmt"
	"net"
	"net/url"
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/hide"
)

// Hidden replaces a secret, like everywhere else in Oopsdex.
const Hidden = handbook.Hidden

// Counts says what was hidden.
type Counts struct {
	Secrets int
	Emails  int // different addresses
	IPs     int // different public IP addresses
	Users   int // user names in paths
	Cards   int // card numbers
	IBANs   int
}

// Keep says what personal data stays as it is. Passwords, keys and tokens are always
// hidden, so there is no field for them.
type Keep struct {
	IPs    bool // public IP addresses
	Emails bool // email addresses
	Users  bool // user names in paths
}

// Redactor hides what a log shouldn't show to others, line by line. The same email or IP
// address gets the same placeholder in every line, so you can still see that the same
// visitor came back, without seeing who it was.
type Redactor struct {
	secrets hide.Lines
	checks  []handbook.Check // only the checks for secrets: those find keys by their shape
	emails  map[string]string
	ips     map[string]string
	inKey   bool // between the lines BEGIN and END of a private key
	Keep    Keep
	Counts  Counts // only what was hidden, not what was kept
}

// New makes a Redactor. checks are all checks of the handbook. It uses those for secrets.
func New(checks []handbook.Check) *Redactor {
	r := &Redactor{emails: map[string]string{}, ips: map[string]string{}}
	for _, c := range checks {
		if strings.HasPrefix(c.ID, "security/secrets/") {
			r.checks = append(r.checks, c)
		}
	}
	return r
}

var (
	keyBegin = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----`)
	keyEnd   = regexp.MustCompile(`-----END [A-Z0-9 ]*PRIVATE KEY(?: BLOCK)?-----`)

	email = regexp.MustCompile(`[\pL\pN._%+-]+?(?:@|%40)[\pL\pN-]+(?:\.[\pL\pN-]+)*\.\pL{2,}`)
	ipv4  = regexp.MustCompile(`\b\d{1,3}(?:\.\d{1,3}){3}\b`)
	ipv6  = regexp.MustCompile(`(?i)[0-9a-f]{0,4}(?::[0-9a-f]{0,4}){2,7}`)

	// password matches the text before an "address" that is really the end of a login: after
	// a hidden password, like in "://ana:p@ssword@host.com", after "ana:", or inside of a
	// password with a slash, like in "://ana:pass/word@host.com".
	password = regexp.MustCompile(`(\[hidden\]@|(^|[\s"'=])[\pL\pN_.-]+:|://[^\s/:@"'<>]*:\d*[^\s\d/:@"'<>][^\s@"'<>]*)$`)

	// home are the folders of users on Linux, macOS and Windows. The name in them is often
	// the real name of a person. Backslashes can be doubled, like in JSON. On Windows and
	// macOS the name can have spaces. It then ends at the next slash, so that the words after
	// a path stay: "open /Users/ana failed".
	home = regexp.MustCompile(`(` + windowsHome + `)(` + homeName + `(?: ` + homeName + `){1,3})([\\/])` +
		`|(` + windowsHome + `|/(?i:Users)/)(` + homeName + `(?: \p{Lu}[^\\/\s"':*?<>|,;]*)+)([\\/"'>])` +
		`|(` + windowsHome + `|/(?i:home|Users)/)([^\\/\s"'` + "`" + `:*?<>|]+)`)

	number = regexp.MustCompile(`^\d+$`)

	// version is what stands before a number that looks like an IP address, but is a version:
	// "Version=13.0.0.0", "types-requests==2.31.0.6", "app-1.2.3.4.jar".
	version = regexp.MustCompile(`(?i)(?:\bv|\.|version["']?(?:\s*[:=(]\s*|\s+)["']?|[\w\])][=~<>!]=|[\w.]*\pL[\w.]*-|[^\W\d][\w.-]*/)$`)
	// packageEnd comes after the version of a Debian package: "2.3.3.4+dfsg-1", "0.9.9.9-9build3"
	packageEnd = regexp.MustCompile(`^(?:[+~][A-Za-z]|-\d+[a-z])`)
	// address stands before a real address, although version matches too: "ip-85.12.34.56",
	// "remote_addr==85.12.34.56"
	address = regexp.MustCompile(`(?i)(?:\b|_)(?:(?:ip|host|addr|address)(?:-|/|==)|(?:client|peer|server|node|user|visitor)-)$`)

	// notDomain are the ends of names that look like an email address, but are a unit of
	// systemd or a file: "postgresql@14-main.service", "icon@2x.png".
	notDomain = regexp.MustCompile(`\.(?:service|socket|timer|mount|automount|target|scope|slice|device|swap|png|webp|avif|jpe?g|gif|svg|ico|m?js|cjs|jsx|tsx?|css|json|html|map|lock|tgz|gz|jar|log|conf|ya?ml)$`)
	// aVersion is the start of what comes after the @ of a package: "react@18.2.0-rc.next"
	aVersion = regexp.MustCompile(`^v?\d+\.\d+[.-]`)

	// encodedSign is a sign in a link that can't be in an address, like the "=" in
	// "email%3Dana%40shop.io".
	encodedSign = regexp.MustCompile(`(?i)%(?:3D|26|3A|2F|22|3C|20|2C|3B)`)
)

const (
	windowsHome = `\b[A-Za-z]:(?:\\+|/)(?i:Users)(?:\\+|/)`
	homeName    = `[^\\/\s"'` + "`" + `:*?<>|,;]+`
)

// Line returns the line with its secrets and personal data replaced.
func (r *Redactor) Line(line string) string {
	// The lines of a private key look like any text, so they are hidden from BEGIN to END.
	if r.inKey {
		if end := keyEnd.FindStringIndex(line); end != nil {
			r.inKey = false
			return Hidden + r.Line(line[end[1]:])
		}
		return Hidden
	}
	if begin := keyBegin.FindStringIndex(line); begin != nil && !keyEnd.MatchString(line[begin[1]:]) {
		before := r.Line(line[:begin[0]])
		r.inKey = true
		r.Counts.Secrets++
		return before + Hidden
	}

	// Card numbers and IBANs are always hidden, like secrets. They come first, because a
	// name like "iban:" would else hide only the first group of a number with spaces.
	line = r.ibans(line)
	line = replaceEach(cardNumber, line, r.card)

	before := strings.Count(line, Hidden)
	maybe := hide.MayHaveSecret(line)
	line = r.secrets.Hide(line)
	for i := 0; maybe && i < len(r.checks); i++ {
		line = r.checks[i].Hide(line)
	}
	r.Counts.Secrets += max(strings.Count(line, Hidden)-before, 0)

	// Most lines don't have these, and the patterns are slower than a look at the text.
	if strings.Contains(line, "@") || strings.Contains(line, "%40") {
		line = replaceEach(email, line, r.email)
	}
	if !r.Keep.IPs {
		line = replaceEach(ipv4, line, r.ip)
		line = replaceEach(ipv6, line, r.ip)
	}
	if lower := strings.ToLower(line); r.Keep.Users || !strings.Contains(lower, "home") && !strings.Contains(lower, "users") {
		return line
	}
	return home.ReplaceAllStringFunc(line, r.user)
}

// email hides an address, but not the user of an SSH address like git@github.com, the
// examples of the documentation, or the user of a link like https://ana@host.com.
func (r *Redactor) email(found, before, after string) string {
	before = before[max(0, len(before)-4096):] // enough for the pattern, also in very long lines
	// What looks like an address can be a password and its server. That is hidden even if
	// emails are kept.
	if r.Keep.Emails && (strings.HasSuffix(before, "mailto:") || !password.MatchString(before)) {
		return found
	}
	link := ""
	if signs := encodedSign.FindAllStringIndex(found, -1); signs != nil {
		link = found[:signs[len(signs)-1][1]]
		found = found[len(link):]
	}
	plain := strings.ReplaceAll(found, "%40", "@") // in an address
	if p, err := url.PathUnescape(found); err == nil {
		plain = p
	}
	local, domain, _ := strings.Cut(plain, "@")
	domain = strings.ToLower(domain)
	if (notDomain.MatchString(domain) || aVersion.MatchString(domain)) && !password.MatchString(before) {
		return link + found
	}
	if local == "git" || strings.HasSuffix(before, "://") || domain == "example.com" || domain == "example.org" ||
		domain == "example.net" || strings.HasSuffix(domain, ".example") || strings.HasSuffix(domain, ".test") ||
		strings.HasSuffix(domain, ".invalid") || strings.HasSuffix(domain, ".localhost") {
		return link + found
	}
	return link + placeholder(r.emails, strings.ToLower(plain), "email", &r.Counts.Emails)
}

// ip hides a public IP address. Private and local ones stay, like 127.0.0.1, 10.0.0.5 or
// 192.168.1.20: they aren't personal, and they are often the clue, like in "Connection
// refused". A version like 1.2.3.4 after a name, as in "Chrome/1.2.3.4", stays too.
func (r *Redactor) ip(found, before, after string) string {
	if strings.HasPrefix(after, ".") && len(after) > 1 && isDigit(after[1]) {
		return found
	}
	ip := net.ParseIP(found)
	if ip == nil || !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return found
	}
	if v4 := ip.To4(); v4 != nil && v4[0] >= 240 {
		return found // the size of a network, like 255.255.255.0
	}
	// Code like std::fmt::Display or an address with a port like ::1:3306 can look like
	// IPv6. Public IPv6 addresses start with 2 or 3 (2000::/3), and stand on their own.
	if strings.Contains(found, ":") {
		if ip.To4() != nil || ip[0]&0xE0 != 0x20 || before != "" && isWordByte(before[len(before)-1]) || after != "" && isWordByte(after[0]) {
			return found
		}
	}
	before = before[max(0, len(before)-100):] // enough for both patterns, also in very long lines
	// Java writes an address as "name/1.2.3.4:80".
	java := strings.HasSuffix(before, "/") && strings.HasPrefix(after, ":") && len(after) > 1 && isDigit(after[1])
	if packageEnd.MatchString(after) || version.MatchString(before) && !address.MatchString(before) && !java {
		return found
	}
	return placeholder(r.ips, ip.String(), "ip", &r.Counts.IPs)
}

func isDigit(b byte) bool { return b >= '0' && b <= '9' }

func isWordByte(b byte) bool {
	return b == '_' || isDigit(b) || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func (r *Redactor) user(found string) string {
	m := home.FindStringSubmatch(found)
	folder, name, end := m[1]+m[4]+m[7], m[2]+m[5]+m[8], m[3]+m[6]
	switch strings.ToLower(name) {
	case "[user]", "public", "default", "default user", "shared", "all users":
		return found
	}
	if number.MatchString(name) {
		return found // an address of an app, like "GET /users/5"
	}
	r.Counts.Users++
	return folder + "[user]" + end
}

// placeholder gives the same value the same name, like [email-1], everywhere.
func placeholder(seen map[string]string, value, kind string, count *int) string {
	if name, ok := seen[value]; ok {
		return name
	}
	*count++
	name := fmt.Sprintf("[%s-%d]", kind, len(seen)+1)
	seen[value] = name
	return name
}

// replaceEach replaces each match, and tells with what text it comes before and after.
func replaceEach(re *regexp.Regexp, line string, with func(found, before, after string) string) string {
	var b strings.Builder
	last := 0
	for _, at := range re.FindAllStringIndex(line, -1) {
		b.WriteString(line[last:at[0]])
		b.WriteString(with(line[at[0]:at[1]], line[:at[0]], line[at[1]:]))
		last = at[1]
	}
	if last == 0 {
		return line
	}
	return b.String() + line[last:]
}

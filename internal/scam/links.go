package scam

import (
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// link is an address in the message, and where it is.
type link struct {
	Link
	from, to int
	host     string // in small letters, with real letters and not as xn--
	written  string // the host as it is in the message
	shows    string // the site that a link shows, if its text is an address too. Like in paypal.com <https://x.top>
	path     string
	who      string // in front of an @ in a web address
	ip       bool
}

var (
	mailAddress = regexp.MustCompile(`[\p{L}\p{N}._%+-]+@((?:[\p{L}\p{N}](?:[\p{L}\p{N}-]*[\p{L}\p{N}])?\.)+[\p{L}\p{N}-]{2,})`)
	webAddress  = regexp.MustCompile(`(?i)\b(?:https?|hxxps?):/{1,3}[^\s<>"]+`)
	bareAddress = regexp.MustCompile(`(?:[\p{L}\p{N}](?:[\p{L}\p{N}-]*[\p{L}\p{N}])?\.)+[\p{L}\p{N}-]{2,}(?::\d+)?(?:/[^\s<>"]*)?`)
	// What is between the text of a link and its address: "paypal.com <https://x.top>", [paypal.com](https://x.top),
	// or <a href="https://x.top">paypal.com</a>.
	shown = regexp.MustCompile(`(?i)^(?:\s*[<(]\s*|\]\()$`)
	tag   = regexp.MustCompile(`(?i)^"?[^<>]{0,300}>\s*$`)
)

// Endings of an address that somebody can write without https:// in front. A point without a space behind it is no
// address, so the ones that are words too, like "it", need a / behind them.
var (
	endings = strings.Fields("com net org info biz io co app dev site online top xyz icu cyou click cfd sbs rest bond shop store club vip buzz live life world today space website link page help support center cloud fun pro tk ml ga cf gq cc ws ru cn de uk fr nl es pl tr iq ir sa ae eg jo kw qa om ye sy lb ps br mx ar cl ca au nz jp kr id vn th ph pk za ng ke gh se dk fi cz sk hu ro bg gr pt ie ua by kz eu gov edu mil ly gd gl gg tv zip mov lol monster quest wang work email me")
	words   = strings.Fields("me it in is to so no at be am us as do my")
	// cheap are endings that cost nearly nothing. Most sites there are harmless, but criminals take them by the thousands.
	cheap = strings.Fields("top xyz icu cyou click cfd sbs rest bond buzz tk ml ga cf gq lol monster quest wang zip mov vip")
	// short are services that make a long address short, so nobody sees where it goes.
	short = strings.Fields("bit.ly tinyurl.com t.co is.gd v.gd cutt.ly rb.gy shorturl.at ow.ly goo.su tiny.cc rebrand.ly bl.ink s.id t.ly buff.ly shorturl.asia qrco.de soo.gd clck.ru lnkd.in tiny.one bitly.ws")
	// free are places where everybody can have a page in some minutes, without a name and without money.
	free     = strings.Fields("pages.dev workers.dev r2.dev vercel.app netlify.app web.app firebaseapp.com github.io gitlab.io glitch.me onrender.com herokuapp.com weebly.com weeblysite.com wixsite.com wixstudio.com blogspot.com wordpress.com webflow.io framer.website framer.app godaddysites.com square.site mystrikingly.com ngrok.io ngrok.app ngrok-free.app trycloudflare.com duckdns.org replit.app repl.co surge.sh webcindario.com 000webhostapp.com canva.site notion.site carrd.co typeform.com jotform.com")
	document = regexp.MustCompile(`(?i)(invoice|receipt|document|photo|image|picture|scan|statement|resume|_cv|order|\.(pdf|docx?|xlsx?|jpe?g|png))[^/]*$`)
	program  = regexp.MustCompile(`(?i)\.(exe|msi|scr|bat|cmd|ps1|vbs|js|jse|hta|lnk|iso|img|apk|dmg|pkg|jar|reg|msix|appx)$`)
)

const mostLinks = 100 // no message has more

func findLinks(text string) []link {
	var out []link
	free := func(from, to int) bool { return !insideLink(out, from, to) }
	for _, at := range webAddress.FindAllStringIndex(text, -1) {
		raw := strings.TrimRight(text[at[0]:at[1]], ".,;:!?)]}'*_")
		if l, ok := readLink(raw); ok {
			l.from, l.to = at[0], at[0]+len(raw)
			out = append(out, l)
		}
	}
	for _, at := range mailAddress.FindAllStringSubmatchIndex(text, -1) {
		if free(at[0], at[1]) {
			l, ok := readLink("https://" + text[at[2]:at[3]])
			if !ok || l.ip {
				continue
			}
			l.from, l.to, l.Mail, l.Before = at[0], at[1], true, text[at[0]:at[2]]+l.Before
			out = append(out, l)
		}
	}
	for _, at := range bareAddress.FindAllStringIndex(text, -1) {
		raw := strings.TrimRight(text[at[0]:at[1]], ".,;:!?)]}'*_")
		if !free(at[0], at[1]) || !known(raw) {
			continue
		}
		if l, ok := readLink("https://" + raw); ok && !l.ip {
			l.from, l.to = at[0], at[0]+len(raw)
			out = append(out, l)
		}
	}
	slices.SortFunc(out, func(a, b link) int { return a.from - b.from })
	out = out[:min(len(out), mostLinks)]
	// A link that shows another address than the one it goes to.
	for i := 1; i < len(out); i++ {
		a, b := &out[i-1], &out[i]
		switch between := text[a.to:b.from]; {
		case a.Mail || b.Mail || a.Site == b.Site:
		case shown.MatchString(between):
			b.shows = a.Site
		case tag.MatchString(between) && strings.HasSuffix(strings.ToLower(strings.TrimRight(text[max(0, a.from-12):a.from], `"'`)), "href="):
			a.shows = b.Site
		}
	}
	return out
}

// known says whether something with points is an address, and not the end of a sentence or the name of a file.
func known(raw string) bool {
	host, path, hasPath := strings.Cut(raw, "/")
	host, _, _ = strings.Cut(strings.ToLower(host), ":")
	ending := host[strings.LastIndexByte(host, '.')+1:]
	if strings.HasPrefix(host, "www.") || strings.HasPrefix(ending, "xn--") {
		return true
	}
	if slices.Contains(words, ending) {
		return hasPath && path != ""
	}
	return slices.Contains(endings, ending)
}

// readLink takes an address apart.
func readLink(raw string) (link, bool) {
	_, rest, ok := strings.Cut(raw, ":")
	if !ok {
		return link{}, false
	}
	rest = strings.TrimLeft(rest, "/\\")
	end := strings.IndexAny(rest, "/?#\\")
	if end < 0 {
		end = len(rest)
	}
	place, path := rest[:end], rest[end:]
	var l link
	if i := strings.LastIndexByte(place, '@'); i >= 0 { // everything in front of it is only a name
		l.who, place = place[:i], place[i+1:]
	}
	host, port := place, ""
	if i := strings.LastIndexByte(place, ':'); i >= 0 && !strings.HasSuffix(place, "]") {
		host, port = place[:i], place[i:]
	}
	if plain, err := url.PathUnescape(host); err == nil {
		host = plain
	}
	host = strings.TrimSuffix(host, ".")
	if host == "" || strings.ContainsAny(host, " %") {
		return link{}, false
	}
	l.written, l.path = host, path
	l.host = readable(strings.ToLower(host))
	if ip, err := netip.ParseAddr(strings.Trim(l.host, "[]")); err == nil {
		if ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
			return link{}, false // the router at home
		}
		l.ip = true
	} else if !strings.ContainsFunc(l.host, func(r rune) bool { return r != '.' && r != 'x' && !unicode.Is(unicode.ASCII_Hex_Digit, r) }) && strings.IndexFunc(l.host, unicode.IsDigit) == 0 && !strings.ContainsFunc(l.host[strings.LastIndexByte(l.host, '.')+1:], func(r rune) bool { return r >= 'a' && r <= 'w' && !strings.HasPrefix(l.host, "0x") }) {
		l.ip = true // a number in an unusual way, like 3405803800 or 0xcb.0x0.0x71.0x18
	} else if !strings.Contains(l.host, ".") {
		return link{}, false // a name in the own network
	}
	l.Site = l.host
	if !l.ip {
		l.Site = siteOf(l.host)
		l.Before = strings.TrimSuffix(l.host, l.Site)
	}
	if l.who != "" {
		l.Before = l.who + "@" + l.Before
	}
	l.After = cut(port+path, 60)
	l.Before = cutStart(l.Before, 60)
	return l, true
}

func cut(s string, most int) string {
	if r := []rune(s); len(r) > most {
		return string(r[:most]) + "…"
	}
	return s
}

func cutStart(s string, most int) string {
	if r := []rune(s); len(r) > most {
		return "…" + string(r[len(r)-most:])
	}
	return s
}

// second are the parts in front of a country that belong to the country, like in co.uk and com.tr.
var second = strings.Fields("co com org net gov edu ac mil or ne gob go info gen web nom sch k12 ltd plc")

// siteOf is the part of a host that somebody can buy: that is who gets the data.
func siteOf(host string) string {
	parts := strings.Split(host, ".")
	n := len(parts)
	take := 2
	if n > 2 && len(parts[n-1]) == 2 && slices.Contains(second, parts[n-2]) {
		take = 3
	}
	if n > 2 && slices.Contains(free, strings.Join(parts[n-2:], ".")) {
		take = 3 // everybody can have a page there, so the name in front says who it is
	}
	return strings.Join(parts[max(0, n-take):], ".")
}

// readable writes an address with its real letters. Browsers show аpple.com with a Russian а as xn--pple-43d.com.
func readable(host string) string {
	parts := strings.Split(host, ".")
	for i, part := range parts {
		if code, ok := strings.CutPrefix(part, "xn--"); ok {
			if plain, ok := punycode(code); ok {
				parts[i] = plain
			}
		}
	}
	return strings.Join(parts, ".")
}

// punycode reads the letters behind xn--, as RFC 3492 says.
func punycode(code string) (string, bool) {
	const base, tMin, tMax, skew, damp = 36, 1, 26, 38, 700
	n, i, bias := 128, 0, 72
	var out []rune
	if at := strings.LastIndexByte(code, '-'); at >= 0 {
		out, code = []rune(code[:at]), code[at+1:]
	}
	if len(code) > 63 {
		return "", false
	}
	for len(code) > 0 {
		before, weight := i, 1
		for k := base; ; k += base {
			if code == "" {
				return "", false
			}
			var digit int
			switch c := code[0]; {
			case c >= 'a' && c <= 'z':
				digit = int(c - 'a')
			case c >= '0' && c <= '9':
				digit = int(c-'0') + 26
			default:
				return "", false
			}
			code = code[1:]
			i += digit * weight
			t := min(max(k-bias, tMin), tMax)
			if digit < t {
				break
			}
			weight *= base - t
			if weight > 1<<30 || i > 1<<30 {
				return "", false
			}
		}
		length := len(out) + 1
		delta := (i - before) / 2
		if before == 0 {
			delta = i / damp
		}
		delta += delta / length
		k := 0
		for ; delta > (base-tMin)*tMax/2; k += base {
			delta /= base - tMin
		}
		bias = k + (base-tMin+1)*delta/(delta+skew)
		n += i / length
		i %= length
		if n > unicode.MaxRune || !utf8.ValidRune(rune(n)) {
			return "", false
		}
		out = slices.Insert(out, i, rune(n))
		i++
	}
	return string(out), true
}

// mixed says that a word in an address has letters of more than one alphabet.
func mixed(host string) bool {
	return slices.ContainsFunc(strings.FieldsFunc(host, func(r rune) bool { return r == '.' || r == '-' }), func(word string) bool {
		latin := strings.ContainsFunc(word, func(r rune) bool { return unicode.Is(unicode.Latin, r) })
		return latin && strings.ContainsFunc(word, func(r rune) bool { return unicode.In(r, unicode.Cyrillic, unicode.Greek, unicode.Armenian) })
	})
}

// bigI says that a host has a big i between small letters, where it looks like a small L: paypaI.com.
func bigI(written string) (string, bool) {
	if !strings.Contains(written, "I") || strings.ToUpper(written) == written {
		return "", false
	}
	return strings.ToLower(strings.ReplaceAll(written, "I", "l")), true
}

// linkMarks says what is strange about the links.
func linkMarks(text string, links []link) []mark {
	var out []mark
	claimed := says(text)
	for i := range links {
		l := &links[i]
		what := "link"
		if l.Mail {
			what = "address"
		}
		add := func(strong bool, title, why, check string) {
			l.Strange = true
			out = append(out, mark{l.from, l.to, Sign{title, why, strong}, check})
		}
		it := "The " + what + " belongs to " + l.Site + "."
		if l.ip {
			it = "Nobody can see who has it."
		}
		owner := slices.IndexFunc(names, func(n name) bool { return n.own(l.Site) })
		if l.shows != "" {
			add(true, "The link shows "+l.shows+", but goes somewhere else", "It goes to "+l.Site+". Nobody good hides this.", "")
		}
		if l.who != "" {
			add(true, "The link hides its real address", "Everything in front of the @ is only there to trick you. "+it, "")
		}
		if owner < 0 {
			for j := range names {
				n := &names[j]
				found, how := n.written(l.host)
				if looks, ok := bigI(l.written); ok && !found {
					if found, _ = n.written(looks); found {
						how = "letters"
					}
				}
				if found {
					l.Not = n.Name
					title, why := "The "+what+" looks like "+n.Name+", but is somebody else", it
					if how == "letters" {
						why = "Some letters are wrong, and only look right. " + it
					}
					add(true, title, why, visit(n))
					break
				}
			}
		}
		if l.Not == "" && owner < 0 {
			if c := slices.IndexFunc(claimed, func(c claim) bool { return c.from >= l.to || c.to <= l.from }); c >= 0 {
				c := claimed[c]
				l.Not, l.Strange = c.who.Name, true
				s := Sign{"It says " + c.who.Name + ", but the " + what + " is somebody else", it, true}
				out = append(out, mark{c.from, c.to, s, visit(c.who)}, mark{l.from, l.to, s, visit(c.who)})
			}
		}
		if mixed(l.host) && l.Not == "" {
			add(true, "The "+what+" mixes two alphabets", "Some letters only look like normal ones, so it is not the address that you read.", "")
		}
		if l.ip {
			add(true, "The link is only a number", "A real company has a name in its address. Here, nobody can see who it is.", "")
		}
		ending := l.Site[strings.LastIndexByte(l.Site, '.')+1:]
		switch host := strings.Join(lastTwo(l.host), "."); {
		case l.Mail || l.ip:
		case slices.Contains(short, l.Site):
			add(false, "The link hides where it goes", "It is a short address, and it can lead to every page. Ask for the real one.", "")
		case slices.Contains(free, host) && l.Not == "":
			add(false, "Everybody can make such a page for free", "It takes some minutes, and nobody checks who it is. A bank or a shop has its own address.", "")
		case slices.Contains(cheap, ending) && l.Not == "":
			add(false, "The link ends with ."+ending, "Such addresses cost nearly nothing, so criminals use many of them.", "")
		}
		path, _, _ := strings.Cut(l.path, "?")
		if !l.Mail && program.MatchString(path) {
			if document.MatchString(path) {
				add(true, "The link is a program that pretends to be a document", "No invoice and no photo ends like this. It can do everything on your computer if you open it.", "")
			} else {
				add(false, "The link is a program, and not a page", "It can do everything on your computer if you open it. Check the file first.", "")
			}
		}
	}
	return out
}

func lastTwo(host string) []string {
	parts := strings.Split(host, ".")
	return parts[max(0, len(parts)-2):]
}

func visit(n *name) string {
	return "Open " + n.Name + " yourself: write its address, or use its app. If something is wrong, you see it there."
}

// claim is a place where the message says who it is from.
type claim struct {
	who      *name
	from, to int
}

// says finds the companies that the message claims to be from, like "this is PayPal" or "your Netflix account". Only a
// name isn't enough: somebody can write about Amazon and send a link to a newspaper.
func says(text string) []claim {
	var out []claim
	for i := range names {
		for _, at := range claims[i].FindAllStringSubmatchIndex(text, 5) {
			for g := 2; g+1 < len(at); g += 2 {
				if at[g] >= 0 {
					out = append(out, claim{&names[i], at[g], at[g+1]})
				}
			}
		}
	}
	return out
}

var claims = func() []*regexp.Regexp {
	var out []*regexp.Regexp
	for i := range names {
		n := regexp.QuoteMeta(names[i].Name)
		out = append(out, regexp.MustCompile(`(?i)\b(?:this is|here is|from|by|your|dear|at)(?: the)? (`+n+`)(?:$|[^\pL\pN.])`+
			`|\b(`+n+`) (?:support|team|security|account|customer|service|help|alert|center|notice|delivery|parcel|package)\b`+
			`|(?:^|\n)\W{0,3}(`+n+`)(?: [\pL]+)?\s?[:!-]`))
	}
	return out
}()

package requests

import (
	"encoding/base64"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/hide"
)

// hidden replaces a secret.
const hidden = hide.Hidden

// isSecret says whether a name holds a secret, like "api_key" or "X-Api-Key".
func isSecret(name string) bool { return hide.IsSecret(name) }

func quote(text string) string { return hide.Quote(text) }

func unescape(text string) string { return hide.Unescape(text) }

// hider hides the secrets of one request and its answer. The part for text is in the package
// hide. Here are the parts for HTTP: headers, cookies and bodies.
type hider struct {
	hide.Hider
	keep *keeper // nil if no hidden value is kept
}

// headers returns the headers as lines.
func (h *hider) headers(header http.Header) []string {
	var lines []string
	for name, values := range header {
		for _, v := range values {
			lines = append(lines, name+": "+h.header(name, v))
		}
	}
	slices.Sort(lines)
	return lines
}

func (h *hider) header(name, value string) string {
	switch name {
	case "Cookie":
		cookies := strings.Split(value, ";")
		for i, c := range cookies {
			cookies[i] = h.cookie(strings.TrimSpace(c))
		}
		return strings.Join(cookies, "; ")
	case "Set-Cookie":
		// What comes after the value is about the cookie, and good to know.
		cookie, rest, more := strings.Cut(value, ";")
		if cookie = h.cookie(cookie); more {
			cookie += ";" + rest
		}
		return cookie
	case "Authorization", "Proxy-Authorization":
		scheme, secret, ok := strings.Cut(value, " ")
		if !ok {
			h.RememberLong(value)
			return h.secret(name, value)
		}
		h.RememberLong(secret)
		if login, err := base64.StdEncoding.DecodeString(secret); err == nil && strings.EqualFold(scheme, "basic") {
			_, password, _ := strings.Cut(string(login), ":")
			h.Remember(password)
		}
		return scheme + " " + h.secret(name, secret)
	case "Location", "Referer", "Content-Location":
		return h.URL(value)
	}
	if isSecret(name) && value != "" {
		h.RememberLong(value)
		return h.secret(name, value)
	}
	return h.Text(value)
}

func (h *hider) cookie(c string) string {
	name, value, ok := strings.Cut(c, "=")
	if !ok || value == "" {
		if !ok && c != "" {
			return hidden // a value without a name
		}
		return c
	}
	h.RememberLong(value)
	if plain, err := url.QueryUnescape(value); err == nil {
		h.RememberLong(plain) // Laravel's XSRF-TOKEN comes back like this in a header
	}
	return name + "=" + h.secret(name, value)
}

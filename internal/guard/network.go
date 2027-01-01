package guard

import (
	"net"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
)

// NetworkSetting is a proxy or a DNS server that this computer uses. Both decide where the internet leads.
type NetworkSetting struct {
	Kind    NetworkKind
	Address string // like "proxy.example.com:8080" or "192.168.1.1". Never with a password
	For     string // what uses it, like "Wi-Fi" or "https". "" for everything
	ByHand  bool   // somebody or a program set it. Only Windows says that about a DNS server

	// Program is the one on this computer that is the proxy, if there is one and the system says it.
	Program Listener
}

// NetworkKind says what a NetworkSetting is.
type NetworkKind string

const (
	NetworkProxy  NetworkKind = "proxy"
	NetworkScript NetworkKind = "script" // a file with rules that says which proxy is for which address
	NetworkDNS    NetworkKind = "dns"
)

// Network gives the proxies and the DNS servers of this computer. It only reads settings, and asks no server.
func Network() (list []NetworkSetting, unread []string) {
	list, unread = networkSettings()
	var waits []Listener
	for i, s := range list {
		at, err := netip.ParseAddrPort(s.Address)
		if host, port, e := net.SplitHostPort(s.Address); err != nil && e == nil && strings.EqualFold(host, "localhost") {
			at, err = netip.ParseAddrPort("127.0.0.1:" + port)
		}
		if s.Kind != NetworkProxy || err != nil || !at.Addr().IsLoopback() {
			continue
		}
		if waits == nil {
			waits, _ = Listeners()
		}
		if l, ok := listenerAt(waits, at); ok {
			list[i].Program = l
		}
	}
	return list, unread
}

// listenerAt finds the program that waits at an address of this computer.
func listenerAt(waits []Listener, at netip.AddrPort) (Listener, bool) {
	i := slices.IndexFunc(waits, func(l Listener) bool {
		return l.At.Port() == at.Port() && l.Name != "" && (l.At.Addr() == at.Addr() || l.At.Addr().IsUnspecified() || l.At.Addr().IsLoopback())
	})
	if i < 0 {
		return Listener{}, false
	}
	return waits[i], true
}

// Strange says whether a proxy is a program in a folder where installed programs normally aren't.
func (s NetworkSetting) Strange() bool {
	place := placeOf(s.Program.Program)
	return s.Program.Program != "" && (place == placeTemporary || place == placeDownloads)
}

// knownDNS are the addresses of large DNS servers that everybody can use. They come from the websites of their makers.
var knownDNS = map[string][]string{
	"Cloudflare": {"1.1.1.1", "1.0.0.1", "1.1.1.2", "1.0.0.2", "1.1.1.3", "1.0.0.3", "2606:4700:4700::1111", "2606:4700:4700::1001"},
	"Google":     {"8.8.8.8", "8.8.4.4", "2001:4860:4860::8888", "2001:4860:4860::8844"},
	"Quad9":      {"9.9.9.9", "149.112.112.112", "2620:fe::fe", "2620:fe::9"},
	"OpenDNS":    {"208.67.222.222", "208.67.220.220"},
	"AdGuard":    {"94.140.14.14", "94.140.15.15"},
}

// Maker gives who runs a DNS server, or "" if Oopsdex doesn't know it.
func (s NetworkSetting) Maker() string {
	if s.Kind == NetworkDNS {
		for name, addresses := range knownDNS {
			if slices.Contains(addresses, s.Address) {
				return name
			}
		}
	}
	return ""
}

// Near says whether the address is in one's own network, like the one of a router, or on this computer.
func (s NetworkSetting) Near() bool {
	text := s.Address
	if at, err := netip.ParseAddrPort(text); err == nil {
		text = at.Addr().String()
	}
	a, err := netip.ParseAddr(text)
	return err == nil && (a.IsPrivate() || a.IsLoopback() || a.IsLinkLocalUnicast())
}

// proxyAddress takes everything out of a proxy that isn't its address: a name with a password, and what comes after
// the port. It gives "" for what isn't an address.
func proxyAddress(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	if !strings.Contains(text, "://") {
		text = "http://" + text
	}
	u, err := url.Parse(text)
	if err != nil || hidesPassword(text, u) {
		return ""
	}
	return u.Host // never u.User
}

// hidesPassword is for an address like "http://sara:12#3@proxy". The "#" ends the address there, and "12" looks like a
// port.
func hidesPassword(text string, u *url.URL) bool { return strings.Contains(text, "@") && u.User == nil }

// scriptAddress is the same for the address of a file with rules. After a "?", there can be a key.
func scriptAddress(text string) string {
	u, err := url.Parse(strings.TrimSpace(text))
	if err != nil || u.Scheme == "" || hidesPassword(text, u) {
		return ""
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}).String()
}

// unreadProxy is for a proxy that is there, but that Oopsdex doesn't understand. The text isn't shown, because it can
// have a password.
const unreadProxy = "the proxy in "

// readWindowsProxy reads the value ProxyServer: one proxy for everything, or one for each kind like
// "http=a.example:80;https=b.example:81".
func readWindowsProxy(text string) (list []NetworkSetting, ok bool) {
	ok = true
	for part := range strings.SplitSeq(text, ";") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		what, address, parted := strings.Cut(part, "=")
		if !parted {
			what, address = "", part
		}
		if address = proxyAddress(address); address == "" {
			ok = false
			continue
		}
		list = append(list, NetworkSetting{Kind: NetworkProxy, Address: address, For: what, ByHand: true})
	}
	return list, ok
}

// readProxyVariables reads the variables that programs for the terminal use, like "https_proxy".
func readProxyVariables(get func(string) string) (list []NetworkSetting, unread []string) {
	for _, what := range []string{"http", "https", "all"} {
		name := what + "_proxy"
		value := get(name)
		if value == "" {
			name = strings.ToUpper(name)
			value = get(name)
		}
		if value == "" {
			continue
		}
		address := proxyAddress(value)
		if address == "" {
			unread = append(unread, unreadProxy+name)
			continue
		}
		if what == "all" {
			what = ""
		}
		list = append(list, NetworkSetting{Kind: NetworkProxy, Address: address, For: what, ByHand: true})
	}
	return list, unread
}

// readResolv reads the DNS servers of a file like /etc/resolv.conf.
func readResolv(text string) (list []NetworkSetting) {
	for line := range strings.Lines(text) {
		f := strings.Fields(line)
		if len(f) < 2 || f[0] != "nameserver" {
			continue
		}
		if a, err := netip.ParseAddr(f[1]); err == nil {
			list = appendSetting(list, NetworkSetting{Kind: NetworkDNS, Address: a.Unmap().WithZone("").String()})
		}
	}
	return list
}

// appendSetting leaves out what is there already.
func appendSetting(list []NetworkSetting, s NetworkSetting) []NetworkSetting {
	if slices.Contains(list, s) {
		return list
	}
	return append(list, s)
}

// readScutilProxy reads what "scutil --proxy" prints on macOS: lines like "  HTTPSProxy : proxy.example.com".
func readScutilProxy(text string) (list []NetworkSetting) {
	values := scutilValues(text)
	for _, kind := range []struct{ key, what string }{{"HTTP", "http"}, {"HTTPS", "https"}, {"SOCKS", "socks"}} {
		host := values[kind.key+"Proxy"]
		if values[kind.key+"Enable"] != "1" || host == "" {
			continue
		}
		if port := values[kind.key+"Port"]; port != "" {
			host = net.JoinHostPort(host, port)
		}
		list = append(list, NetworkSetting{Kind: NetworkProxy, Address: host, For: kind.what, ByHand: true})
	}
	if script := scriptAddress(values["ProxyAutoConfigURLString"]); values["ProxyAutoConfigEnable"] == "1" && script != "" {
		list = append(list, NetworkSetting{Kind: NetworkScript, Address: script, ByHand: true})
	}
	return list
}

func scutilValues(text string) map[string]string {
	values := map[string]string{}
	for line := range strings.Lines(text) {
		if key, value, ok := strings.Cut(line, " : "); ok {
			values[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	return values
}

// readScutilDNS reads what "scutil --dns" prints on macOS. The servers for the names of the own network, like the ones of
// other devices, have a domain and aren't for everything.
func readScutilDNS(text string) (list []NetworkSetting) {
	text, _, _ = strings.Cut(text, "DNS configuration (for scoped queries)")
	for part := range strings.SplitSeq(text, "resolver #") {
		domain := ""
		var servers []string
		for line := range strings.Lines(part) {
			key, value, ok := strings.Cut(line, ":")
			key = strings.TrimSpace(key)
			switch value = strings.TrimSpace(value); {
			case !ok:
			case key == "domain":
				domain = value
			case strings.HasPrefix(key, "nameserver["):
				servers = append(servers, value)
			}
		}
		if domain != "" {
			continue
		}
		for _, s := range servers {
			if a, err := netip.ParseAddr(s); err == nil {
				list = appendSetting(list, NetworkSetting{Kind: NetworkDNS, Address: a.Unmap().WithZone("").String()})
			}
		}
	}
	return list
}

// readGnomeProxy reads what "gsettings list-recursively org.gnome.system.proxy" prints, like
// "org.gnome.system.proxy.https port 8080".
func readGnomeProxy(text string) (list []NetworkSetting) {
	values := map[string]string{}
	for line := range strings.Lines(text) {
		f := strings.SplitN(strings.TrimSpace(line), " ", 3)
		if len(f) == 3 {
			values[strings.TrimPrefix(strings.TrimPrefix(f[0], "org.gnome.system.proxy"), ".")+" "+f[1]] = strings.Trim(strings.TrimSpace(f[2]), "'")
		}
	}
	switch values[" mode"] {
	case "manual":
		for _, what := range []string{"http", "https", "socks"} {
			host, port := values[what+" host"], values[what+" port"]
			if n, err := strconv.Atoi(port); host == "" || err != nil || n <= 0 {
				continue
			}
			list = append(list, NetworkSetting{Kind: NetworkProxy, Address: net.JoinHostPort(host, port), For: what, ByHand: true})
		}
	case "auto":
		if script := scriptAddress(values[" autoconfig-url"]); script != "" {
			list = append(list, NetworkSetting{Kind: NetworkScript, Address: script, ByHand: true})
		}
	}
	return list
}

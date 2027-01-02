package guard

import (
	"net"
	"net/netip"
	"net/url"
	"slices"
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
	NetworkAuto   NetworkKind = "auto"   // the computer asks the network whether there is a proxy
	NetworkDNS    NetworkKind = "dns"
)

// Network gives the proxies and the DNS servers of this computer. It only reads settings, and asks no server.
func Network() (list []NetworkSetting, unread []string) {
	list, unread = networkSettings()
	var waits []Listener
	for i, s := range list {
		at, ok := s.here()
		if !ok {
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

// here says whether a proxy or a DNS server is a program on this computer, and where it waits.
func (s NetworkSetting) here() (at netip.AddrPort, ok bool) {
	text := s.Address
	switch s.Kind {
	case NetworkDNS:
		text = net.JoinHostPort(text, "53")
	case NetworkProxy:
		if host, port, err := net.SplitHostPort(text); err == nil && strings.EqualFold(host, "localhost") {
			text = "127.0.0.1:" + port
		}
	default:
		return at, false
	}
	at, err := netip.ParseAddrPort(text)
	return at, err == nil && at.Addr().IsLoopback()
}

// Here says whether it is a program on this computer.
func (s NetworkSetting) Here() bool { _, ok := s.here(); return ok }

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

// Near says whether the address is in one's own network, like the one of a router.
func (s NetworkSetting) Near() bool {
	text := s.Address
	if at, err := netip.ParseAddrPort(text); err == nil {
		text = at.Addr().String()
	}
	a, err := netip.ParseAddr(text)
	return err == nil && (a.IsPrivate() || a.IsLinkLocalUnicast())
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
// port. With more than one "@", a part of the password can look like the computer.
func hidesPassword(text string, u *url.URL) bool {
	return strings.Contains(text, "@") && (u.User == nil || strings.Contains(u.Host+u.Path+u.RawQuery+u.Fragment, "@"))
}

// hostAddress is for a system that keeps the computer and its port apart. Somebody can type a whole address there, also
// with a password.
func hostAddress(host, port string) string {
	if _, err := netip.ParseAddr(host); err == nil {
		if port == "" {
			return host
		}
		return net.JoinHostPort(host, port)
	}
	if port != "" && port != "0" {
		host = strings.TrimRight(host, "/") + ":" + port
	}
	return proxyAddress(host)
}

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

// looksForProxy reads the 9th byte of this value of Windows: 8 means that the computer asks the network for a proxy.
func looksForProxy(data []byte) bool { return len(data) > 8 && data[8]&8 != 0 }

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
func readScutilProxy(text string) (list []NetworkSetting, unread []string) {
	values := scutilValues(text)
	const where = unreadProxy + "the settings of macOS"
	for _, kind := range []struct{ key, what string }{{"HTTP", "http"}, {"HTTPS", "https"}, {"SOCKS", "socks"}} {
		host := values[kind.key+"Proxy"]
		if values[kind.key+"Enable"] != "1" || host == "" {
			continue
		}
		if address := hostAddress(host, values[kind.key+"Port"]); address != "" {
			list = append(list, NetworkSetting{Kind: NetworkProxy, Address: address, For: kind.what, ByHand: true})
		} else {
			unread = append(unread, where)
		}
	}
	if values["ProxyAutoConfigEnable"] == "1" {
		if script := scriptAddress(values["ProxyAutoConfigURLString"]); script != "" {
			list = append(list, NetworkSetting{Kind: NetworkScript, Address: script, ByHand: true})
		} else { // without an address, or the rules are in the settings themselves
			unread = append(unread, where)
		}
	}
	if values["ProxyAutoDiscoveryEnable"] == "1" {
		list = append(list, NetworkSetting{Kind: NetworkAuto, ByHand: true})
	}
	return list, unread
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
func readGnomeProxy(text string) (list []NetworkSetting, unread []string) {
	values := map[string]string{}
	for line := range strings.Lines(text) {
		f := strings.SplitN(strings.TrimSpace(line), " ", 3)
		if len(f) == 3 {
			values[strings.TrimPrefix(strings.TrimPrefix(f[0], "org.gnome.system.proxy"), ".")+" "+f[1]] = strings.Trim(strings.TrimSpace(f[2]), "'")
		}
	}
	const where = unreadProxy + "the settings of GNOME"
	switch values[" mode"] {
	case "manual":
		for _, what := range []string{"http", "https", "socks"} {
			host, port := values[what+" host"], values[what+" port"]
			if host == "" || port == "" || port == "0" {
				continue
			}
			if address := hostAddress(host, port); address != "" {
				list = append(list, NetworkSetting{Kind: NetworkProxy, Address: address, For: what, ByHand: true})
			} else {
				unread = append(unread, where)
			}
		}
	case "auto":
		switch address := values[" autoconfig-url"]; {
		case address == "":
			list = append(list, NetworkSetting{Kind: NetworkAuto, ByHand: true})
		case scriptAddress(address) == "":
			unread = append(unread, where)
		default:
			list = append(list, NetworkSetting{Kind: NetworkScript, Address: scriptAddress(address), ByHand: true})
		}
	}
	return list, unread
}

// readKDEProxy reads the file kioslaverc of KDE. Its proxies are like "http://proxy.example.com 8080".
func readKDEProxy(text string) (list []NetworkSetting, unread []string) {
	values, in := map[string]string{}, false
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			in = line == "[Proxy Settings]"
			continue
		}
		if key, value, ok := strings.Cut(line, "="); in && ok {
			key, _, _ = strings.Cut(key, "[") // like "ProxyType[$e]"
			values[strings.TrimSpace(key)] = strings.TrimSpace(value)
		}
	}
	const where = unreadProxy + "the settings of KDE"
	switch values["ProxyType"] {
	case "1":
		for _, what := range []string{"http", "https", "socks"} {
			value := values[what+"Proxy"]
			if value == "" {
				continue
			}
			host, port := value, ""
			if i := strings.LastIndexByte(value, ' '); i > 0 {
				host, port = value[:i], value[i+1:]
			}
			if address := hostAddress(host, port); address != "" {
				list = append(list, NetworkSetting{Kind: NetworkProxy, Address: address, For: what, ByHand: true})
			} else {
				unread = append(unread, where)
			}
		}
	case "2":
		if script := scriptAddress(values["Proxy Config Script"]); script != "" {
			list = append(list, NetworkSetting{Kind: NetworkScript, Address: script, ByHand: true})
		} else {
			unread = append(unread, where)
		}
	case "3":
		list = append(list, NetworkSetting{Kind: NetworkAuto, ByHand: true})
	}
	return list, unread
}

package guard

import (
	"fmt"
	"net/netip"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func settingsText(list []NetworkSetting) string {
	var out []string
	for _, s := range list {
		hand := ""
		if s.ByHand {
			hand = " by hand"
		}
		out = append(out, fmt.Sprintf("%s %s for %q%s", s.Kind, s.Address, s.For, hand))
	}
	return strings.Join(out, "\n")
}

func TestReadWindowsProxy(t *testing.T) {
	for text, want := range map[string]string{
		"proxy.example.com:8080":                            `proxy proxy.example.com:8080 for "" by hand`,
		"http=127.0.0.1:8888;https=sara:geheim@b.example:1": "proxy 127.0.0.1:8888 for \"http\" by hand\nproxy b.example:1 for \"https\" by hand",
		" ; ": "",
	} {
		if list, ok := readWindowsProxy(text); !ok || settingsText(list) != want {
			t.Errorf("%s: got %s, %v", text, settingsText(list), ok)
		}
	}
	if list, ok := readWindowsProxy("http=://%zz;a.example:80"); ok || len(list) != 1 {
		t.Errorf("one is broken: got %v, %v", list, ok)
	}
}

// Somebody can have a password in the address of a proxy, and Oopsdex never shows it.
func TestProxyPassword(t *testing.T) {
	for _, text := range []string{
		"http://sara:geheim@proxy.example.com:8080", "sara:geheim@proxy.example.com:8080", "http://sara:12#geheim@proxy.example.com:8080", "sara:12/geheim@proxy.example.com:8080",
		"sara:12?geheim@proxy.example.com", "http://proxy.example.com:8080/?key=geheim", "http://sara:%geheim@proxy.example.com",
	} {
		list, unread := readProxyVariables(func(name string) string {
			if name == "HTTPS_PROXY" {
				return text
			}
			return ""
		})
		if got := fmt.Sprint(list, unread); strings.Contains(got, "geheim") || strings.Contains(got, "sara") || strings.Contains(got, "12") || len(list)+len(unread) != 1 {
			t.Errorf("%s: got %s", text, got)
		}
		if got := scriptAddress("http://" + strings.TrimPrefix(text, "http://")); strings.Contains(got, "geheim") || strings.Contains(got, "sara") {
			t.Errorf("%s: a script got %s", text, got)
		}
	}
	if got := scriptAddress("https://sara:x@wpad.example.com/proxy.pac?key=1"); got != "https://wpad.example.com/proxy.pac" {
		t.Errorf("got %s", got)
	}
}

func TestReadNetworkOfMac(t *testing.T) {
	const proxies = "<dictionary> {\n  ExceptionsList : <array> {\n    0 : *.local\n  }\n  HTTPEnable : 0\n  HTTPProxy : old.example.com\n  HTTPPort : 80\n  HTTPSEnable : 1\n  HTTPSPort : 8080\n  HTTPSProxy : proxy.example.com\n" +
		"  ProxyAutoConfigEnable : 1\n  ProxyAutoConfigURLString : https://wpad.example.com/a.pac\n}\n"
	if got, want := settingsText(readScutilProxy(proxies)), "proxy proxy.example.com:8080 for \"https\" by hand\nscript https://wpad.example.com/a.pac for \"\" by hand"; got != want {
		t.Errorf("got %s", got)
	}
	const dns = `DNS configuration

resolver #1
  search domain[0] : home
  nameserver[0] : 2001:db8::1
  nameserver[1] : 192.168.1.1
  if_index : 15 (en0)

resolver #2
  domain   : local
  options  : mdns
  nameserver[0] : 203.0.113.1

DNS configuration (for scoped queries)

resolver #1
  nameserver[0] : 203.0.113.2
`
	if got, want := settingsText(readScutilDNS(dns)), "dns 2001:db8::1 for \"\"\ndns 192.168.1.1 for \"\""; got != want {
		t.Errorf("got %s", got)
	}
}

func TestReadNetworkOfLinux(t *testing.T) {
	const resolv = "# made by a program\nnameserver 192.168.1.1\nnameserver fe80::1%eth0\nsearch home\nnameserver 192.168.1.1\nnameserver broken\n"
	if got, want := settingsText(readResolv(resolv)), "dns 192.168.1.1 for \"\"\ndns fe80::1 for \"\""; got != want {
		t.Errorf("got %s", got)
	}
	gnome := func(mode string) string {
		return "org.gnome.system.proxy autoconfig-url 'http://wpad.example.com/a.pac'\norg.gnome.system.proxy mode '" + mode + "'\norg.gnome.system.proxy.http host '127.0.0.1'\n" +
			"org.gnome.system.proxy.http port 8888\norg.gnome.system.proxy.https host ''\norg.gnome.system.proxy.https port 0\norg.gnome.system.proxy.http authentication-password 'geheim'\n"
	}
	for mode, want := range map[string]string{"none": "", "manual": `proxy 127.0.0.1:8888 for "http" by hand`, "auto": `script http://wpad.example.com/a.pac for "" by hand`} {
		if got := settingsText(readGnomeProxy(gnome(mode))); got != want {
			t.Errorf("%s: got %s", mode, got)
		}
	}
}

func TestListenerAt(t *testing.T) {
	waits := []Listener{{Name: "", At: to("127.0.0.1:8888")}, {Name: "other", At: to("127.0.0.1:1")}, {Name: "far", At: to("192.168.1.2:8888")}, {Name: "fiddler", At: to("0.0.0.0:8888")}}
	if l, ok := listenerAt(waits, to("127.0.0.1:8888")); !ok || l.Name != "fiddler" {
		t.Errorf("got %+v", l)
	}
	if _, ok := listenerAt(waits[:3], to("127.0.0.1:8888")); ok {
		t.Error("nobody knows this one")
	}
}

func TestNetworkSetting(t *testing.T) {
	dns := func(a string) NetworkSetting { return NetworkSetting{Kind: NetworkDNS, Address: a} }
	if dns("8.8.8.8").Maker() != "Google" || dns("203.0.113.1").Maker() != "" || (NetworkSetting{Kind: NetworkProxy, Address: "8.8.8.8"}).Maker() != "" {
		t.Error("the wrong maker")
	}
	for address, want := range map[string]bool{"192.168.1.1": true, "127.0.0.1:8888": true, "fe80::1": true, "9.9.9.9": false, "proxy.example.com:80": false} {
		if got := dns(address).Near(); got != want {
			t.Errorf("%s: got %v", address, got)
		}
	}
	for maker, addresses := range knownDNS {
		for _, a := range addresses {
			if ip, err := netip.ParseAddr(a); err != nil || ip.String() != a {
				t.Errorf("%s: %s isn't written like the system does", maker, a)
			}
		}
	}
	proxy := NetworkSetting{Kind: NetworkProxy, Program: Listener{Program: filepath.Join(t.TempDir(), "proxy")}}
	if !proxy.Strange() || (NetworkSetting{Kind: NetworkProxy}).Strange() {
		t.Error("a proxy from a folder for temporary files is strange, and one without a program isn't")
	}
}

// What this computer has is different on each one, so only its form is sure.
func TestNetwork(t *testing.T) {
	list, unread := Network()
	t.Logf("found %+v, unread %q", list, unread)
	for _, s := range list {
		if s.Address == "" || s.Kind == NetworkDNS && !netip.MustParseAddr(s.Address).IsValid() {
			t.Errorf("got %+v", s)
		}
	}
	again, _ := Network()
	if !reflect.DeepEqual(list, again) {
		t.Errorf("another answer a moment later: %+v", again)
	}
}

package guard

import (
	"errors"
	"net/netip"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

func networkSettings() (list []NetworkSetting, unread []string) {
	list, unread = windowsProxies()
	servers, err := windowsDNS()
	if err != nil {
		unread = append(unread, "the DNS servers: "+err.Error())
	}
	return append(list, servers...), unread
}

// windowsProxies reads what somebody can set in the settings of Windows, under "Proxy".
func windowsProxies() (list []NetworkSetting, unread []string) {
	const settings = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
	root := registry.Key(registry.CURRENT_USER)
	// A company can have one proxy for all users. Then the one of the user doesn't count.
	if policy, err := registry.OpenKey(registry.LOCAL_MACHINE, `Software\Policies\Microsoft\Windows\CurrentVersion\Internet Settings`, registry.QUERY_VALUE); err == nil {
		if own, _, err := policy.GetIntegerValue("ProxySettingsPerUser"); err == nil && own == 0 {
			root = registry.LOCAL_MACHINE
		}
		policy.Close()
	}
	key, err := registry.OpenKey(root, settings, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, []string{unreadProxy + "the settings of Windows"}
	}
	defer key.Close()
	if on, _, err := key.GetIntegerValue("ProxyEnable"); err == nil && on != 0 {
		text, _, err := key.GetStringValue("ProxyServer")
		found, ok := readWindowsProxy(text)
		if list = found; err != nil || !ok {
			unread = append(unread, unreadProxy+"the settings of Windows")
		}
	}
	if text, _, err := key.GetStringValue("AutoConfigURL"); err == nil && text != "" {
		if script := scriptAddress(text); script != "" {
			list = append(list, NetworkSetting{Kind: NetworkScript, Address: script, ByHand: true})
		} else {
			unread = append(unread, unreadProxy+"the settings of Windows")
		}
	}
	// Windows has the switch "Automatically detect settings" only in here, as one bit. Microsoft doesn't describe this value.
	if more, err := registry.OpenKey(root, settings+`\Connections`, registry.QUERY_VALUE); err == nil {
		defer more.Close()
		if data, _, err := more.GetBinaryValue("DefaultConnectionSettings"); err == nil && looksForProxy(data) {
			list = append(list, NetworkSetting{Kind: NetworkAuto})
		}
	}
	return list, unread
}

// windowsDNS asks for the DNS servers of each network that is connected right now.
func windowsDNS() (list []NetworkSetting, err error) {
	const flags = windows.GAA_FLAG_SKIP_ANYCAST | windows.GAA_FLAG_SKIP_MULTICAST | windows.GAA_FLAG_SKIP_UNICAST
	size := uint32(16 << 10)
	var first *windows.IpAdapterAddresses
	for range 10 { // a new network can make the list larger between two calls
		buffer := make([]uint64, size/8+1) // a list of numbers, so that Windows finds its places
		first = (*windows.IpAdapterAddresses)(unsafe.Pointer(&buffer[0]))
		if err = windows.GetAdaptersAddresses(windows.AF_UNSPEC, flags, 0, first, &size); err != windows.ERROR_BUFFER_OVERFLOW {
			break
		}
	}
	if err == windows.ERROR_NO_DATA {
		return nil, nil // no network at all
	} else if err != nil {
		return nil, err
	}
	for a := first; a != nil; a = a.Next {
		if a.OperStatus != windows.IfOperStatusUp || a.IfType == windows.IF_TYPE_SOFTWARE_LOOPBACK {
			continue
		}
		hand := dnsByHand(windows.BytePtrToString(a.AdapterName))
		for server := a.FirstDnsServerAddress; server != nil; server = server.Next {
			address, ok := netip.AddrFromSlice(server.Address.IP())
			ip := address.Unmap().String()
			if !ok || strings.HasPrefix(ip, "fec0:0:0:ffff::") { // Windows itself adds these three if there is none
				continue
			}
			list = appendSetting(list, NetworkSetting{Kind: NetworkDNS, Address: ip, For: windows.UTF16PtrToString(a.FriendlyName), ByHand: strings.Contains(hand, " "+ip+" ")})
		}
	}
	return list, nil
}

// dnsByHand gives the servers that somebody or a program wrote into the settings of a network, with a space around each.
// The ones that the network gave are in another value.
func dnsByHand(adapter string) string {
	out := " "
	for _, tcp := range []string{"Tcpip", "Tcpip6"} {
		key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\`+tcp+`\Parameters\Interfaces\`+adapter, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		if servers, _, err := key.GetStringValue("NameServer"); err == nil {
			out += strings.Join(strings.FieldsFunc(servers, func(r rune) bool { return r == ',' || r == ' ' }), " ") + " "
		}
		key.Close()
	}
	return out
}

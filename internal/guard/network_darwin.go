package guard

func networkSettings() (list []NetworkSetting, unread []string) {
	if out, err := output(nil, "/usr/sbin/scutil", "--proxy"); err == nil {
		list, unread = readScutilProxy(string(out))
	} else {
		unread = append(unread, "the proxy")
	}
	if out, err := output(nil, "/usr/sbin/scutil", "--dns"); err == nil {
		list = append(list, readScutilDNS(string(out))...)
	} else {
		unread = append(unread, "the DNS servers")
	}
	return list, unread
}

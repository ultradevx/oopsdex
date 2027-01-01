//go:build !linux && !darwin && !windows

package guard

func networkSettings() (list []NetworkSetting, unread []string) {
	return nil, []string{"the proxy and the DNS servers of this system"}
}

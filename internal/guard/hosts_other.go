//go:build !windows

package guard

// hostsFile says where the hosts file is.
func hostsFile() (string, error) { return "/etc/hosts", nil }

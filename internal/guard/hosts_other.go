//go:build !windows

package guard

// Settings looks at the settings that decide where the internet leads: for now, the hosts file.
func Settings() (found []Finding, unread []string) { return hostsFindings("/etc/hosts") }

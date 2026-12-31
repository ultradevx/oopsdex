package guard

import (
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Settings looks at the settings that decide where the internet leads: for now, the hosts file.
func Settings() (found []Finding, unread []string) {
	var folder string
	// The registry can move the folder of the file.
	if key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\Tcpip\Parameters`, registry.QUERY_VALUE); err == nil {
		defer key.Close()
		if value, _, err := key.GetStringValue("DataBasePath"); err == nil {
			folder, _ = registry.ExpandString(value)
		}
	}
	if folder == "" {
		system, err := windows.GetSystemDirectory()
		if err != nil {
			return nil, []string{"the hosts file"}
		}
		folder = filepath.Join(system, `drivers\etc`)
	}
	return hostsFindings(filepath.Join(folder, "hosts"))
}

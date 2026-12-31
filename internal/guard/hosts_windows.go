package guard

import (
	"path/filepath"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// hostsFile says where the hosts file is.
func hostsFile() (string, error) {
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
			return "", err
		}
		folder = filepath.Join(system, `drivers\etc`)
	}
	return filepath.Join(folder, "hosts"), nil
}

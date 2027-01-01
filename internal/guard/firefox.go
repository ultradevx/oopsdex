package guard

import (
	"encoding/json"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// firefoxFolders are the folders with the profiles of Firefox in the home folder. On Linux, each way to install it has its
// own one, and new profiles are in .config since Firefox 147.
func firefoxFolders(home, system string) []string {
	switch system {
	case "windows":
		out := []string{"AppData/Roaming/Mozilla/Firefox/Profiles"}
		// The one from the Microsoft Store has a folder of its own, with letters at its end that are the same everywhere.
		const packages = "AppData/Local/Packages"
		folders, _ := os.ReadDir(filepath.Join(home, filepath.FromSlash(packages)))
		for _, f := range folders {
			if strings.HasPrefix(f.Name(), "Mozilla.Firefox") {
				out = append(out, packages+"/"+f.Name()+"/LocalCache/Roaming/Mozilla/Firefox/Profiles")
			}
		}
		return out
	case "darwin":
		return []string{"Library/Application Support/Firefox/Profiles"}
	}
	return []string{".mozilla/firefox", ".config/mozilla/firefox", "snap/firefox/common/.mozilla/firefox", ".var/app/org.mozilla.firefox/.mozilla/firefox", ".var/app/org.mozilla.firefox/config/mozilla/firefox"}
}

// firefoxFile is the only file of a profile that Oopsdex reads. The cookies, the passwords and the history are next to it.
const firefoxFile = "extensions.json"

// firefoxExtensions reads the extensions of Firefox in all its profiles, like BrowserExtensions.
func firefoxExtensions(home, system string) (list []BrowserExtension, unread []string) {
	for _, folder := range firefoxFolders(home, system) {
		folder = filepath.Join(home, filepath.FromSlash(folder))
		profiles, err := os.ReadDir(folder)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				unread = append(unread, folder)
			}
			continue // it isn't there
		}
		for _, p := range profiles {
			if !p.IsDir() {
				continue
			}
			file := filepath.Join(folder, p.Name(), firefoxFile)
			data, err := readBrowserFile(file)
			if errors.Is(err, fs.ErrNotExist) {
				continue // no profile, or a new one
			}
			var found []BrowserExtension
			ok := false
			if err == nil {
				found, ok = readFirefox(data, p.Name())
			}
			list = append(list, found...)
			if !ok {
				unread = append(unread, file) // never with the error, which could quote the file
			}
		}
	}
	return list, unread
}

// firefoxAddon is one entry of extensions.json. Nobody describes this file, so the fields are from the code of Firefox:
// XPIDatabase.sys.mjs, XPIInstall.sys.mjs and PoliciesHelpers.sys.mjs.
type firefoxAddon struct {
	ID       string `json:"id"`
	Version  string `json:"version"`
	Type     string `json:"type"`
	Location string `json:"location"`
	Path     string `json:"path"`
	Source   string `json:"sourceURI"`
	Foreign  bool   `json:"foreignInstall"` // it didn't come through Firefox
	Signed   *int   `json:"signedState"`
	Locale   struct {
		Name string `json:"name"`
	} `json:"defaultLocale"`
	Permissions struct {
		Origins []string `json:"origins"`
	} `json:"userPermissions"`
	Install struct {
		Source string `json:"source"`
	} `json:"installTelemetryInfo"`
}

// readFirefox gives the ones that didn't come from the store or that a policy installed. ok is false if one of them, or
// all, can't be read.
func readFirefox(data []byte, profile string) (list []BrowserExtension, ok bool) {
	var file struct {
		Addons *[]json.RawMessage `json:"addons"`
	}
	if json.Unmarshal(data, &file) != nil || file.Addons == nil {
		return nil, false
	}
	ok = true
	for _, raw := range *file.Addons {
		var a firefoxAddon
		if json.Unmarshal(raw, &a) != nil {
			ok = false
			continue
		}
		how := a.how()
		if a.Type != "extension" || how == "" { // the others are themes, languages and dictionaries
			continue
		}
		name := a.Locale.Name
		if name == "" {
			name = a.ID
		}
		list = append(list, BrowserExtension{ID: a.ID, Name: name, Version: a.Version, Browser: "Firefox", Profile: profile, Folder: filepath.FromSlash(a.Path), How: how,
			AllWebsites: slices.ContainsFunc(a.Permissions.Origins, isAllWebsites)})
	}
	return list, ok
}

// how gives "" for the parts of Firefox and for the ones from the store.
func (a firefoxAddon) how() string {
	const system, privileged = 3, 4 // only Mozilla signs these
	switch {
	case slices.Contains([]string{"app-builtin", "app-builtin-addons", "app-system-addons", "app-system-profile"}, a.Location), a.Signed != nil && (*a.Signed == system || *a.Signed == privileged):
		return ""
	case a.Install.Source == "enterprise-policy":
		return ByPolicy // also if the policy took it from the store
	case a.Foreign:
		return NotFromStore
	}
	if u, err := url.Parse(a.Source); err == nil && u.Scheme == "https" && u.Hostname() == "addons.mozilla.org" {
		return ""
	}
	return NotFromStore
}

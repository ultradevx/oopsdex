package guard

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/project"
)

// BrowserExtension is an extension that didn't come from the store of its browser, or that a policy
// installed.
type BrowserExtension struct {
	ID          string // of the browser, like "aapbdbdomjkkjkaonfhkkikfgjllcleb"
	Name        string // like "Quick PDF"
	Version     string
	Browser     string // like "Chrome"
	Profile     string // the folder of the profile, like "Default"
	Folder      string // where its files are
	How         string // one of the values below
	AllWebsites bool   // it may read and change every website
}

// How an extension got into the browser.
const (
	FromFolder   = "folder"         // somebody loaded it from a folder
	ByPolicy     = "policy"         // a policy installed it, as on computers from work
	ByOption     = "option"         // the browser was started with it
	NotFromStore = "not_from_store" // another program put it there
)

const maxPreferences = 50 << 20

// readBrowserFile reads one of the few files that are allowed. The same folders have the cookies and
// the passwords, so tests watch which names are asked for here.
var readBrowserFile = func(name string) ([]byte, error) { return project.ReadFile(name, maxPreferences) }

// chromium are the browsers that are made from Chromium, with their folders in the home folder.
var chromium = []struct{ name, windows, darwin, linux string }{
	{"Chrome", "AppData/Local/Google/Chrome/User Data", "Library/Application Support/Google/Chrome", ".config/google-chrome"},
	{"Edge", "AppData/Local/Microsoft/Edge/User Data", "Library/Application Support/Microsoft Edge", ".config/microsoft-edge"},
	{"Brave", "AppData/Local/BraveSoftware/Brave-Browser/User Data", "Library/Application Support/BraveSoftware/Brave-Browser", ".config/BraveSoftware/Brave-Browser"},
}

// BrowserExtensions reads the extensions of Chrome, Edge, Brave and Firefox that didn't come from the store or
// that a policy installed, in all profiles. Of each profile, it only reads the files with the
// settings, and only the part about extensions. unread has the files that couldn't be read.
func BrowserExtensions(home, system string) (list []BrowserExtension, unread []string) {
	for _, b := range chromium {
		folder := b.linux
		switch system {
		case "windows":
			folder = b.windows
		case "darwin":
			folder = b.darwin
		}
		data := filepath.Join(home, filepath.FromSlash(folder))
		profiles, err := os.ReadDir(data)
		if err != nil {
			if !errors.Is(err, fs.ErrNotExist) {
				unread = append(unread, data)
			}
			continue // the browser isn't there
		}
		for _, p := range profiles {
			if p.IsDir() && isProfile(filepath.Join(data, p.Name())) {
				found, bad := profileExtensions(b.name, filepath.Join(data, p.Name()))
				list, unread = append(list, found...), append(unread, bad...)
			}
		}
	}
	found, bad := firefoxExtensions(home, system)
	return append(list, found...), append(unread, bad...)
}

// isProfile says whether a folder of a browser is a profile. Its name can be anything, because
// --profile-directory takes every name.
func isProfile(folder string) bool {
	name := filepath.Base(folder)
	return name == "Default" || strings.HasPrefix(name, "Profile ") ||
		isNormalFile(filepath.Join(folder, "Preferences")) || isNormalFile(filepath.Join(folder, "Secure Preferences"))
}

func isNormalFile(file string) bool {
	info, err := os.Stat(file)
	return err == nil && info.Mode().IsRegular()
}

type chromiumExtension struct {
	FromStore *bool              `json:"from_webstore"`
	Location  int                `json:"location"`
	Path      string             `json:"path"`
	Active    hostPermissions    `json:"active_permissions"`
	Manifest  *extensionManifest `json:"manifest"`
}

type hostPermissions struct {
	Explicit   []string `json:"explicit_host"`
	Scriptable []string `json:"scriptable_host"`
	API        []any    `json:"api"`
}

type extensionManifest struct {
	Name          string `json:"name"`
	Version       string `json:"version"`
	Locale        string `json:"default_locale"`
	UpdateURL     string `json:"update_url"`
	Permissions   []any  `json:"permissions"`
	Hosts         []any  `json:"host_permissions"`
	ContentScript []struct {
		Matches []string `json:"matches"`
	} `json:"content_scripts"`
}

// edgeStore is where the extensions of the store of Edge get their updates.
const edgeStore = "https://edge.microsoft.com/extensionwebstorebase/"

func profileExtensions(browser, profile string) (list []BrowserExtension, unread []string) {
	all := map[string]chromiumExtension{}
	// On Windows, most are in the second one. Each can have a part of what is known.
	for _, name := range []string{"Preferences", "Secure Preferences"} {
		file := filepath.Join(profile, name)
		data, err := readBrowserFile(file)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		// Only this part is decoded. The rest of the file has private things.
		var settings struct {
			Extensions struct {
				Settings map[string]json.RawMessage `json:"settings"`
			} `json:"extensions"`
		}
		if err != nil || json.Unmarshal(data, &settings) != nil {
			unread = append(unread, file) // never with the error, which could quote the file
			continue
		}
		for id, raw := range settings.Extensions.Settings {
			e := all[id]
			if json.Unmarshal(raw, &e) == nil {
				all[id] = e
			} else if !slices.Contains(unread, file) {
				unread = append(unread, file) // one is missing in the list, and nobody would know
			}
		}
	}
	ids := make([]string, 0, len(all))
	for id := range all {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	for _, id := range ids {
		e := all[id]
		if e.Path == "" && e.Manifest == nil {
			continue // only a rest of one that was removed
		}
		folder := filepath.FromSlash(e.Path)
		files := folder // where the name can be read
		switch {
		case onNetwork(folder, runtime.GOOS == "windows") || networkDrive(folder):
			files = "" // Windows would connect to the other computer, so the ID and the folder have to be enough
		case folder != "" && !filepath.IsAbs(folder):
			folder = filepath.Join(profile, "Extensions", folder)
			files = folder
		}
		manifest := e.Manifest
		if (manifest == nil || manifest.Name == "" || strings.HasPrefix(manifest.Name, "__MSG_")) && files != "" {
			if data, err := readBrowserFile(filepath.Join(files, "manifest.json")); err == nil {
				var read extensionManifest
				if json.Unmarshal(data, &read) == nil {
					if manifest != nil && manifest.UpdateURL != "" {
						read.UpdateURL = manifest.UpdateURL
					}
					manifest = &read
				}
			}
		}
		if manifest == nil {
			manifest = &extensionManifest{}
		}
		how := howInstalled(browser, e, manifest.UpdateURL)
		if how == "" {
			continue
		}
		name := localName(files, manifest)
		if name == "" {
			name = id
		}
		list = append(list, BrowserExtension{ID: id, Name: name, Version: manifest.Version, Browser: browser, Profile: filepath.Base(profile),
			Folder: folder, How: how, AllWebsites: readsAllWebsites(e.Active, manifest)})
	}
	return list, unread
}

// howInstalled gives "" for the parts of the browser and for the ones from the store that nobody forced.
func howInstalled(browser string, e chromiumExtension, updates string) string {
	switch e.Location { // the numbers of Chromium
	case 5, 10:
		return "" // a part of the browser
	case 4:
		return FromFolder
	case 7, 9:
		return ByPolicy
	case 8:
		return ByOption
	}
	if e.FromStore != nil && *e.FromStore || browser == "Edge" && strings.HasPrefix(updates, edgeStore) {
		return ""
	}
	return NotFromStore
}

// localName gives the name of an extension, also if the manifest only has the key of a translation.
func localName(folder string, m *extensionManifest) string {
	key, ok := strings.CutPrefix(m.Name, "__MSG_")
	if !ok {
		return m.Name
	}
	key = strings.TrimSuffix(key, "__")
	for _, locale := range []string{m.Locale, "en", "en_US"} {
		if folder == "" || locale == "" || strings.ContainsFunc(locale, func(r rune) bool {
			return !(r == '_' || r == '-' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9')
		}) {
			continue
		}
		data, err := readBrowserFile(filepath.Join(folder, "_locales", locale, "messages.json"))
		var messages map[string]struct{ Message string }
		if err != nil || json.Unmarshal(data, &messages) != nil {
			continue
		}
		for name, message := range messages {
			if strings.EqualFold(name, key) && message.Message != "" {
				return message.Message
			}
		}
	}
	return ""
}

func isAllWebsites(pattern string) bool {
	switch pattern {
	case "<all_urls>", "*://*/*", "https://*/*", "http://*/*":
		return true
	}
	return false
}

func readsAllWebsites(active hostPermissions, m *extensionManifest) bool {
	all := isAllWebsites
	for _, list := range [][]any{active.API, m.Permissions, m.Hosts} {
		for _, p := range list {
			if text, ok := p.(string); ok && all(text) {
				return true
			}
		}
	}
	for _, script := range m.ContentScript {
		if slices.ContainsFunc(script.Matches, all) {
			return true
		}
	}
	return slices.ContainsFunc(active.Explicit, all) || slices.ContainsFunc(active.Scriptable, all)
}

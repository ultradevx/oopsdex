package cli

import (
	"fmt"
	"io"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// jsonBrowser is a browser extension in --json.
type jsonBrowser struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Version     string `json:"version"`
	Browser     string `json:"browser"`
	Profile     string `json:"profile"`
	Folder      string `json:"folder"`
	How         string `json:"how"` // "folder", "policy", "option" or "not_from_store"
	AllWebsites bool   `json:"may_read_all_websites"`
}

// printBrowserExtensions asks whether somebody knows these extensions. It is a question and no warning.
func printBrowserExtensions(w io.Writer, list []guard.BrowserExtension, notRead []string) {
	if len(list) > 0 {
		fmt.Fprintln(w)
		dashboard.Title(w, dashboard.Calm, "These browser extensions didn't come from the store, or a policy installed them. Do you know them?")
	}
	for _, e := range list {
		may := ""
		if e.AllWebsites {
			may = ", may read all websites"
		}
		dashboard.Quote(w, "  ", fmt.Sprintf("%s %s (%s, profile %s)%s", printable(e.Name), printable(e.Version), e.Browser, printable(e.Profile), may))
		how := "it didn't come from the store"
		switch e.How {
		case guard.ByPolicy:
			how = "installed by a policy. This is normal on a computer from work"
		case guard.ByOption:
			how = "the browser was started with it"
		case guard.FromFolder:
			how = "from the folder " + printable(e.Folder)
		}
		dashboard.Quote(w, "    ", how)
	}
	if len(notRead) > 0 {
		fmt.Fprintln(w)
		dashboard.Title(w, dashboard.Calm, "It couldn't read these files of browser extensions:")
		for _, f := range notRead {
			dashboard.Quote(w, "  ", printable(f))
		}
	}
}

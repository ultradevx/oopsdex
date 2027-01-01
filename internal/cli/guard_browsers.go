package cli

import (
	"fmt"
	"io"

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
		fmt.Fprintln(w, "\nThese browser extensions didn't come from the store, or a policy installed them. Do you know them?")
	}
	for _, e := range list {
		may := ""
		if e.AllWebsites {
			may = ", may read all websites"
		}
		fmt.Fprintf(w, "   %s %s (%s, profile %s)%s\n", printable(e.Name), printable(e.Version), e.Browser, printable(e.Profile), may)
		switch e.How {
		case guard.ByPolicy:
			fmt.Fprintln(w, "      installed by a policy. This is normal on a computer from work")
		case guard.ByOption:
			fmt.Fprintln(w, "      the browser was started with it")
		case guard.FromFolder:
			fmt.Fprintf(w, "      from the folder %s\n", printable(e.Folder))
		default:
			fmt.Fprintln(w, "      it didn't come from the store")
		}
	}
	if len(notRead) > 0 {
		fmt.Fprintln(w, "\nIt couldn't read these files of browser extensions:")
		for _, f := range notRead {
			fmt.Fprintf(w, "   %s\n", printable(f))
		}
	}
}

package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/watch"
)

// newServiceURL explains how to add a service to the handbook.
const newServiceURL = "https://github.com/ultradevx/oopsdex/blob/main/CONTRIBUTING.md#adding-a-service"

func printWatch(w io.Writer, r watch.Report) {
	dashboard.Dim(w, plural(r.Files, "file")+" · "+count(len(r.Addresses), "outside address", "outside addresses")+" · left out: tests, documentation, packages, links to click")

	printGroups(w, r.Addresses, func(a watch.Address) { printPlaces(w, a.Places) })

	fmt.Fprintln(w)
	if len(r.Unread) > 0 {
		dashboard.Title(w, dashboard.Careful, fmt.Sprintf("Couldn't read %s, for example %s.", plural(len(r.Unread), "file or folder"), printable(r.Unread[0])))
	}
	if len(r.Built) > 0 {
		dashboard.Title(w, dashboard.Careful, count(len(r.Built), "address is", "addresses are")+" put together while the app runs, so Oopsdex can't show them")
		dashboard.Place(w, fmt.Sprintf("%s:%d", printable(r.Built[0].File), r.Built[0].Line))
	}
	if len(r.Unread)+len(r.Built) > 0 {
		fmt.Fprintln(w)
	}
	dashboard.Dim(w, "\"Known\" says who runs the service, not that the request is fine. Oopsdex reads only your own code, and it can miss an address that somebody hides on purpose.")
	if slices.ContainsFunc(r.Addresses, func(a watch.Address) bool { return a.Service == nil }) {
		fmt.Fprintln(w)
		dashboard.Next(w, dashboard.Step{Does: "See what your app really contacts, like", Command: "oopsdex watch -- npm run dev"},
			dashboard.Step{Does: "Is one of them a public service? Add it for everybody", Command: newServiceURL})
	}
}

var groups = []struct {
	group       watch.Group
	dot         dashboard.Dot
	icon, title string
}{
	{watch.Suspect, dashboard.Bad, "!", "Look at these"},
	{watch.Unknown, dashboard.Careful, "?", "Do you know these?"},
	{watch.Known, dashboard.Good, "✓", "Known"},
}

// printGroups prints the addresses under a title for each group. details prints what
// comes after the name and the reason.
func printGroups(w io.Writer, addresses []watch.Address, details func(watch.Address)) {
	for _, g := range groups {
		first := true
		for _, a := range addresses {
			if a.Group != g.group {
				continue
			}
			fmt.Fprintln(w)
			if first {
				dashboard.Title(w, g.dot, g.title)
				fmt.Fprintln(w)
				first = false
			}
			dashboard.Quote(w, "  ", printable(a.Name)+serviceOf(a))
			if a.Reason != "" {
				dashboard.Quote(w, "  ", a.Reason)
			} else if a.Service != nil && a.Service.Shared {
				dashboard.Quote(w, "  ", "Anybody can get an address or an account there. Check that this one is yours.")
			}
			details(a)
		}
	}
}

func serviceOf(a watch.Address) string {
	if a.Service == nil {
		return ""
	}
	return fmt.Sprintf("  (%s: %s)", a.Service.Title, a.Service.About)
}

func printPlaces(w io.Writer, places []watch.Place) {
	const most = 3 // --json has all
	for i, p := range places {
		if i == most {
			dashboard.Note(w, "… and "+plural(len(places)-i, "more place"))
			break
		}
		dashboard.Place(w, fmt.Sprintf("%s:%d", printable(p.File), p.Line))
	}
}

// printContact tells about a new address while the app runs.
func printContact(w io.Writer, a watch.Address) {
	for _, g := range groups {
		if a.Group == g.group {
			fmt.Fprintf(w, "oopsdex: %s %s%s\n", g.icon, printable(a.Name), serviceOf(a))
		}
	}
}

func printLive(w io.Writer, live watch.Live) {
	fmt.Fprintln(w)
	dashboard.Dim(w, "oopsdex: the app contacted "+count(len(live.Addresses), "outside address", "outside addresses")+".")
	printGroups(w, live.Addresses, func(a watch.Address) {
		times := plural(a.Connections, "connection")
		if !a.Reached {
			times += ", but it couldn't be reached"
		}
		dashboard.Note(w, times)
		if len(a.Places) > 0 {
			printPlaces(w, a.Places)
		} else if live.CodeRead {
			dashboard.Note(w, "Not found in your code. An installed package or a tool can be the reason.")
		}
	})
	fmt.Fprintln(w)
	dashboard.Dim(w, "Oopsdex sees only requests that use the proxy settings it gives to the app. Some tools ignore them, and harmful code can avoid them. So this list can be incomplete.")
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return thousands(n) + " " + many
}

func printService(w io.Writer, s *handbook.Service) {
	dashboard.Title(w, dashboard.Calm, s.Title)
	dashboard.Note(w, s.ID)
	fmt.Fprintln(w)
	dashboard.Facts(w, []dashboard.Fact{{Name: "For", Text: s.About}, {Name: "Addresses", Text: strings.Join(s.Hosts, ", ")}})
	if s.Warning != "" {
		fmt.Fprintln(w)
		dashboard.Part(w, "Risk", s.Warning)
	}
	if s.Shared {
		fmt.Fprintln(w)
		dashboard.Note(w, "Anybody can get an address or an account there.")
	}
	fmt.Fprintln(w)
	dashboard.LinkPart(w, "More", s.Links)
}

// jsonAddress is the --json format of watch. Other tools depend on it: add
// fields freely, but don't rename or remove any.
type jsonAddress struct {
	Address string      `json:"address"`
	Group   string      `json:"group"` // "look", "unknown" or "known"
	Reason  string      `json:"reason,omitempty"`
	ID      string      `json:"id,omitempty"` // of the service
	Service string      `json:"service,omitempty"`
	Shared  bool        `json:"shared,omitempty"`
	Places  []jsonPlace `json:"places"`
}

type jsonPlace struct {
	File string `json:"file"`
	Line int    `json:"line"`
}

func printWatchJSON(w io.Writer, r watch.Report) error {
	list := []jsonAddress{} // so that nothing found prints [], not null
	for _, a := range r.Addresses {
		j := jsonAddress{Address: a.Name, Group: string(a.Group), Reason: a.Reason}
		if a.Service != nil {
			j.ID, j.Service, j.Shared = a.Service.ID, a.Service.Title, a.Service.Shared
		}
		for _, p := range a.Places {
			j.Places = append(j.Places, jsonPlace(p))
		}
		list = append(list, j)
	}
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(list)
}

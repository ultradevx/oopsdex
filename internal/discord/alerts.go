package discord

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

const (
	alertDays  = 7 // older problems aren't told any more
	mostAlerts = 5 // at once. The others wait for the next time
	mostTitles = 3 // in a message
	// Most products publish their problems within an hour or two, so we wait for all of them.
	quiet = 45 * time.Minute
)

const newsPage = "https://ultradevx.github.io/oopsdex/news/"

// alert is a message about a product, and the notes for state.Told after it is posted.
type alert struct {
	message
	about []string
}

// alerts are the critical problems that nobody has seen yet. It is careful, because nobody
// likes a loud channel: one message for each product and day, and never the same twice. All
// others are only on the board.
func (s *state) alerts(n *news.News, now time.Time) (out []alert) {
	today := now.Format(time.DateOnly)
	first := s.Told == nil
	if first {
		s.Told = map[string]string{}
	}
	seen := map[string]time.Time{}
	for _, p := range n.Problems {
		id := p.ID + " " + p.Product
		seen[id] = now
		if before, ok := s.Seen[id]; ok {
			seen[id] = before
		}
	}
	s.Seen = seen
	groups := s.untold(n, now)
	if first {
		// At the start, everything would be new. The board shows it.
		for _, g := range groups {
			s.tell(g.about, today)
		}
		return nil
	}
	for _, g := range groups[:min(len(groups), mostAlerts)] {
		out = append(out, alert{note("Alert", alertText(g.Group, g.fixed)), g.about})
	}
	return out
}

// tell remembers what we told.
func (s *state) tell(about []string, today string) {
	for _, a := range about {
		s.Told[a] = today
	}
	for a, day := range s.Told {
		if t, err := time.Parse(time.DateOnly, today); err == nil && day < t.AddDate(0, 0, -120).Format(time.DateOnly) {
			delete(s.Told, a) // too old to come again
		}
	}
}

type group struct {
	news.Group
	about    []string
	critical bool
	fixed    bool      // we told about these before, and now there is a fix
	since    string    // the day of the oldest one
	last     time.Time // when we saw the newest one
}

// untold returns the products that we should tell about now, the worst first.
func (s *state) untold(n *news.News, now time.Time) (out []group) {
	today, oldest := now.Format(time.DateOnly), now.AddDate(0, 0, -alertDays).Format(time.DateOnly)
	fresh, fixed := map[string]*group{}, map[string]*group{}
	for _, p := range n.Problems {
		advice, ok := n.Advise(p, today)
		id := p.ID + " " + p.Product
		if !ok {
			continue
		}
		into, about := fresh, []string{id}
		if len(advice.Open) == 0 {
			about = append(about, "fix "+id)
		}
		if s.Told[id] != "" {
			if p.Severity != "critical" || s.Told["fix "+id] != "" || len(advice.Open) > 0 || len(advice.Update) == 0 {
				continue
			}
			into = fixed
		} else if p.Day < oldest {
			continue
		}
		g := into[p.Product]
		if g == nil {
			g = &group{since: p.Day, fixed: s.Told[id] != ""}
			into[p.Product] = g
		}
		g.Add(p, advice)
		g.about = append(g.about, about...)
		g.critical = g.critical || p.Severity == "critical"
		g.since = min(g.since, p.Day)
		if s.Seen[id].After(g.last) {
			g.last = s.Seen[id]
		}
	}
	for _, p := range news.Products {
		if s.Told["alert "+p.Name] == today {
			continue // the rest comes tomorrow
		}
		g := fresh[p.Name]
		if g == nil || !g.critical {
			g = fixed[p.Name]
		} else if g.since == today && (now.Sub(g.last) < quiet || len(g.Advice.Open) > 0) {
			continue // a fixed version is often out some hours before we know about it
		}
		if g != nil {
			g.about = append(g.about, "alert "+p.Name)
			out = append(out, *g)
		}
	}
	slices.SortStableFunc(out, func(a, b group) int { return news.Worse(a.Group, b.Group) })
	return out
}

func alertText(g news.Group, fixed bool) string {
	icon, do := "🔴", g.Do()
	if fixed {
		icon, do = "🟢", "The fix is out. "+do
	}
	critical := 0
	for _, p := range g.Problems {
		if p.Severity == "critical" {
			critical++
		}
	}
	count := "It is critical."
	if len(g.Problems) > 1 && critical == 1 {
		count = "1 of them is critical."
	} else if critical > 1 {
		count = fmt.Sprintf("%d of them are critical.", critical)
	}
	out := fmt.Sprintf("%s **%s**\n%s", icon, plain(g.Title()), count)
	if do != "" {
		out += " **" + plain(do) + "**"
	}
	out += "\n\n"
	for i, p := range g.Problems {
		if i == mostTitles {
			out += fmt.Sprintf("• … and %d more\n", len(g.Problems)-i)
			break
		}
		out += "• " + link(cmp.Or(p.Title, p.ID), p.Link()) + "\n"
	}
	return strings.TrimSpace(out + "\n" + link("All news and versions", newsPage))
}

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
	alertDays  = 7  // older news aren't told any more
	endDays    = 30 // how long before the end of the support we tell about it
	mostAlerts = 5  // at once. The others wait for the next time
	mostTitles = 3  // in a message
	// Most products publish their problems within an hour or two, so we wait for all of them.
	quiet = 45 * time.Minute
)

const newsPage = "https://ultradevx.github.io/oopsdex/news/"

// alert is a message about a product, and the notes for state.Told after it is posted.
type alert struct {
	message
	about []string
}

// alerts are the serious problems and new versions that nobody has seen yet. The board shows
// them too, but nobody gets a notification when it changes. It is careful, because nobody likes
// a loud channel: one message for each product and day, and never the same twice.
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
	for _, g := range s.untold(n, now) {
		out = append(out, alert{note("Alert", alertText(g.Group, g.fixed)), g.about})
	}
	out = append(out, s.versions(n, now)...)
	if first {
		// At the start, everything would be new. The board shows it.
		for _, a := range out {
			s.tell(a.about, today)
		}
		return nil
	}
	return out[:min(len(out), mostAlerts)]
}

// versions tells about new ones, like PHP 8.6 but not 8.6.1, and once about support that ends.
func (s *state) versions(n *news.News, now time.Time) (out []alert) {
	day := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	today := day(0)
	var ends, about []string
	for _, p := range news.Products {
		for _, l := range n.Versions[p.Name] {
			name := p.Name + " " + l.Name
			if l.Started >= day(-alertDays) && l.Started <= today && s.Told["new "+name] == "" {
				out = append(out, alert{note("Alert", fmt.Sprintf("🆕 **%s is out**\n%s", plain(name), link("All news and versions", newsPage))), []string{"new " + name}})
			}
			if l.Supported(today) && l.Ends != "" && l.Ends <= day(endDays) && s.Told["end "+name] == "" {
				ends = append(ends, fmt.Sprintf("• **%s** %s", plain(name), date(l.Ends, now)))
				about = append(about, "end "+name)
			}
		}
	}
	if ends != nil {
		out = append(out, alert{note("Alert", "⏳ **Support ends soon**\nAfter that day, there are no more fixes for security problems.\n\n"+
			rows(ends, 10)+"\n\n"+link("All news and versions", newsPage)), about})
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
	about   []string
	serious bool
	fixed   bool      // we told about these before, and now there is a fix
	since   string    // the day of the oldest one
	last    time.Time // when we saw the newest one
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
			if !p.Serious() || s.Told["fix "+id] != "" || len(advice.Open) > 0 || len(advice.Update) == 0 {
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
		g.serious = g.serious || p.Serious()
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
		if g == nil || !g.serious {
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
	icon, do := "🟡", g.Do()
	if g.Severity == "critical" {
		icon = "🔴"
	}
	if fixed {
		icon, do = "🟢", "The fix is out. "+do
	}
	worst := 0
	for _, p := range g.Problems {
		if p.Severity == g.Severity {
			worst++
		}
	}
	count := "The severity is " + g.Severity + "."
	if len(g.Problems) > 1 && worst == 1 {
		count = "1 of them is " + g.Severity + "."
	} else if worst > 1 {
		count = fmt.Sprintf("%d of them are %s.", worst, g.Severity)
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

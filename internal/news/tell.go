package news

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	tellDays   = 7  // older news aren't told any more
	endDays    = 30 // how long before the end of the support we tell about it
	mostTold   = 8  // messages at once. The others wait for the next time
	mostTitles = 3  // in a message
)

// Without the < and >, Discord shows a big preview.
const allNews = "[All news and versions](<https://ultradevx.github.io/oopsdex/news/>)"

// tell returns the messages for our Discord server that nobody has seen yet, and remembers
// them in n.Told. known are the problems that were already there an hour ago.
//
// It is careful, because nobody likes a loud channel: only serious problems, one message
// for each product and day, and never the same twice.
func (n *News) tell(known map[string]bool, now time.Time) (messages []string) {
	today := now.Format(time.DateOnly)
	day := func(days int) string { return now.AddDate(0, 0, days).Format(time.DateOnly) }
	oldest := day(-tellDays)
	if n.Told == nil {
		n.Told = map[string]string{}
	}
	add := func(message string, about ...string) {
		if len(messages) == mostTold {
			return
		}
		messages = append(messages, message)
		for _, a := range about {
			n.Told[a] = today
		}
	}

	groups, about := n.untold(known, oldest, today)
	for _, g := range groups {
		add(securityMessage(g, n.Told[about[g.Name][0]] != ""), append(about[g.Name], "security "+g.Name)...)
	}

	var ends, endsAbout []string
	for _, p := range Products {
		for _, l := range n.Versions[p.Name] {
			name := p.Name + " " + l.Name
			if l.Started >= oldest && l.Started <= today && n.Told["new "+name] == "" {
				add(newMessage(name, n.Versions[p.Name], today), "new "+name)
			}
			if l.Supported(today) && l.Ends != "" && l.Ends <= day(endDays) && n.Told["end "+name] == "" {
				ends = append(ends, fmt.Sprintf("• **%s** on %s", plain(name), written(l.Ends)))
				endsAbout = append(endsAbout, "end "+name)
			}
		}
	}
	if ends != nil {
		add("⏳ **Support ends soon**\n\n"+strings.Join(ends, "\n")+
			"\n\nAfter that day, there are no more fixes for security problems. "+allNews, endsAbout...)
	}

	for a, told := range n.Told {
		if told < day(-120) {
			delete(n.Told, a) // too old to come again
		}
	}
	return messages
}

// untold returns the products with serious problems that we should tell about now, and for
// each one the notes for n.Told.
func (n *News) untold(known map[string]bool, oldest, today string) ([]Group, map[string][]string) {
	type news struct {
		Group
		about        []string
		serious, new bool   // new: something came in the last hour
		since        string // the day of the oldest one
	}
	fresh, fixed := map[string]*news{}, map[string]*news{}
	for _, p := range n.Problems {
		advice, ok := n.Advise(p, today)
		id := p.ID + " " + p.Product
		into, about := fresh, []string{id}
		if len(advice.Open) == 0 {
			about = append(about, "fix "+id)
		}
		if n.Told[id] != "" {
			// We told about this one. If there was no fix, there may be one now.
			if n.Told["fix "+id] != "" || len(advice.Open) > 0 || len(advice.Update) == 0 || !p.Serious() {
				continue
			}
			into = fixed
		} else if p.Day < oldest {
			continue
		}
		if !ok {
			continue
		}
		g := into[p.Product]
		if g == nil {
			g = &news{since: p.Day}
			into[p.Product] = g
		}
		g.Add(p, advice)
		g.about = append(g.about, about...)
		g.serious = g.serious || p.Serious()
		g.new = g.new || !known[id]
		g.since = min(g.since, p.Day)
	}

	var groups []Group
	about := map[string][]string{}
	for _, p := range Products {
		if n.Told["security "+p.Name] == today {
			continue // the rest comes tomorrow
		}
		g := fresh[p.Name]
		if g == nil || !g.serious {
			g = fixed[p.Name]
		} else if g.since == today && (g.new || len(g.Advice.Open) > 0) {
			// Most products publish their problems within an hour or two, so we wait for all of
			// them. And a fixed version is often out some hours before we know about it.
			continue
		}
		if g != nil {
			groups = append(groups, g.Group)
			about[p.Name] = g.about
		}
	}
	slices.SortStableFunc(groups, Worse)
	return groups, about
}

func securityMessage(g Group, fixed bool) string {
	icon, intro := "🟡", ""
	if g.Severity == "critical" {
		icon = "🔴"
	}
	if fixed {
		icon, intro = "🟢", "The fix is out. "
	}
	var count []string
	for _, severity := range severities[:2] {
		several := 0
		for _, p := range g.Problems {
			if p.Severity == severity {
				several++
			}
		}
		switch {
		case len(g.Problems) == 1 && several == 1:
			count = append(count, "The severity is "+severity)
		case several == 1:
			count = append(count, "1 is "+severity)
		case several > 1:
			count = append(count, fmt.Sprintf("%d are %s", several, severity))
		}
	}
	text := fmt.Sprintf("%s **%s**\n%s. **%s**\n\n", icon, plain(g.Title()), list(count, "and"), plain(intro+g.Do()))
	text = strings.Replace(text, " ****", "", 1) // we don't always know what to do
	for i, p := range g.Problems {
		if i == mostTitles {
			text += fmt.Sprintf("• … and %d more\n", len(g.Problems)-i)
			break
		}
		text += fmt.Sprintf("• [%s](<%s>)\n", plain(cmp.Or(p.Title, p.ID)), p.Link())
	}
	return text + "\n" + allNews
}

func newMessage(name string, lines []Line, today string) string {
	var others []string
	for _, l := range lines {
		// Without a known end, we only guess that a line still gets fixes.
		if l.Supported(today) && l.Ends != "" && !strings.HasSuffix(name, " "+l.Name) {
			others = append(others, l.Name)
		}
	}
	text := fmt.Sprintf("🆕 **%s is out**\n", plain(name))
	if others != nil {
		get := "get"
		if len(others) == 1 {
			get = "gets"
		}
		text += fmt.Sprintf("You don't have to update at once: %s still %s fixes. ", plain(list(others, "and")), get)
	}
	return text + allNews
}

func written(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}
	return t.Format("2 January 2006")
}

// plain makes a text from somebody else safe for Discord: it can't format anything.
func plain(text string) string {
	var out strings.Builder
	for _, r := range text {
		if strings.ContainsRune("\\[]*_~`|<>#", r) {
			out.WriteByte('\\')
		}
		out.WriteRune(r)
	}
	return out.String()
}

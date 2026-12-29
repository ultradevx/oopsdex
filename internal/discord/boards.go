package discord

import (
	"fmt"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

const (
	red    = 0xff4a36
	yellow = 0xffcf33
)

// versionBoard shows what to update now, what is new and whose support ends soon.
func versionBoard(n *news.News, now time.Time) (message, error) {
	sum, err := n.Sum(now.Format(time.DateOnly))
	if err != nil {
		return message{}, err
	}
	const most = 10
	update := []string{}
	for _, g := range sum.Urgent {
		icon := "🟡"
		if g.Severity == "critical" {
			icon = "🔴"
		}
		do := "look at the details"
		switch open, fixed := len(g.Advice.Open) > 0, len(g.Advice.Update) > 0; {
		case fixed && open:
			do = strings.Join(g.Advice.Update, ", ") + ", but some problems have no fix yet"
		case fixed:
			do = strings.Join(g.Advice.Update, ", ")
		case open:
			do = "no fix yet"
		}
		update = append(update, fmt.Sprintf("%s **%s** %s", icon, plain(g.Name), plain(do)))
	}
	if len(update) == 0 {
		update = append(update, "✅ No critical or high security problems in the last two weeks.")
	}
	versions := func(list []news.Version, day func(news.Line) string) (out []string) {
		for _, v := range list[:min(len(list), 6)] {
			out = append(out, fmt.Sprintf("**%s** %s", plain(v.Name+" "+v.Line.Name), date(day(v.Line), now)))
		}
		return out
	}
	parts := []part{text("## Update now\nThese versions fix critical 🔴 and high 🟡 security problems.\n\n" + rows(update, most))}
	if list := versions(sum.New, func(l news.Line) string { return l.Started }); list != nil {
		parts = append(parts, line(), text("### New versions\n"+strings.Join(list, "\n")))
	}
	if list := versions(sum.Ending, func(l news.Line) string { return l.Ends }); list != nil {
		parts = append(parts, line(), text("### Support ends soon\n"+strings.Join(list, "\n")))
	}
	parts = append(parts, text(fmt.Sprintf("-# Last checked <t:%d:R>. This message updates itself every hour.\n-# Want a notification for news? Choose it in "+rolesChannel+".", n.Checked.Unix())))
	return board("Alert", red, parts, button("See all versions and details", newsPage)), nil
}

// rows shows most of them at most, and how many are left.
func rows(list []string, most int) string {
	if left := len(list) - most; left > 0 {
		list = append(list[:most:most], fmt.Sprintf("… and %d more", left))
	}
	return strings.Join(list, "\n")
}

// date writes 2026-12-17 as "17 December", and with the year if it isn't the current one.
func date(day string, now time.Time) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return plain(day)
	}
	if t.Year() == now.Year() {
		return t.Format("2 January")
	}
	return t.Format("2 January 2006")
}

const (
	helpChannel  = "<#1585292855315013747>"
	rolesChannel = "<#1585996401102299260>"
)

// taskBoard shows the open beginner tasks, with some others every day.
func taskBoard(tasks []task, now time.Time) message {
	count, fresh := len(tasks), 0
	kinds := []struct {
		start, title string
		tasks        []task
	}{
		{"Add error: ", "Explain an error", nil},
		{"Add security check: ", "Find a security problem", nil},
		{"Add service: ", "Describe a service", nil},
		{"", "Other", nil},
	}
	for _, t := range tasks {
		if now.Sub(t.Created) < 7*24*time.Hour {
			fresh++
		}
		if t.Comments > 0 {
			continue // somebody may work on it already
		}
		for i := range kinds {
			if title, ok := strings.CutPrefix(t.Title, kinds[i].start); ok {
				t.Title = title
				kinds[i].tasks = append(kinds[i].tasks, t)
				break
			}
		}
	}
	intro := fmt.Sprintf("**%d small tasks are open**", count)
	switch count {
	case 0:
		intro = "**All tasks are taken.** New ones come soon"
	case 1:
		intro = "**1 small task is open**"
	}
	if fresh > 0 && fresh < count {
		intro += fmt.Sprintf(", %d of them are new this week", fresh)
	}
	parts := []part{text("## Your first pull request\n" + intro + ". Each one is a single text file. You don't need Go, and you can do it in the browser.")}
	for _, k := range kinds {
		if len(k.tasks) == 0 {
			continue
		}
		const most = 3
		// The next ones each day, so that everybody finds something new here.
		start := int(now.Unix()/(24*60*60)) * most
		var list []string
		for i := range min(len(k.tasks), most) {
			t := k.tasks[(start+i)%len(k.tasks)]
			list = append(list, "• "+link(t.Title, t.URL))
		}
		parts = append(parts, line(), text("### "+k.title+"\n"+strings.Join(list, "\n")))
	}
	parts = append(parts, line(), text("**Want one?** Write `/take` in a comment on the task, and it is yours. Stuck? Ask in "+helpChannel+
		fmt.Sprintf(".\n-# Updated <t:%d:R>. You see other tasks here every day.\n-# Want a notification for new ones? Choose it in "+rolesChannel+".", now.Unix())))
	return board("Buddy", yellow, parts,
		button("All open tasks", repository+"/issues?q=is%3Aopen+label%3A%22good+first+issue%22"),
		button("How it works", repository+"/blob/main/CONTRIBUTING.md"))
}

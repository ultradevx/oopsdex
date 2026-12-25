package discord

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// thanks is the message for everybody whose pull request was merged on one day. If more are
// merged, a longer one takes its place, so there is only one a day.
type thanks struct {
	Day   string `json:"day"`
	ID    string `json:"id"`
	Pulls []pull `json:"pulls"`
}

// add returns the message with these too. It is a new one if the last one is from another day.
func (t thanks) add(pulls []pull, now time.Time) thanks {
	if today := now.Format(time.DateOnly); t.Day != today {
		t = thanks{Day: today}
	}
	t.Pulls = slices.Clone(t.Pulls)
	for _, p := range pulls {
		if !slices.ContainsFunc(t.Pulls, func(old pull) bool { return old.Number == p.Number }) {
			t.Pulls = append(t.Pulls, p)
		}
	}
	return t
}

func (t thanks) message() message {
	var list, first []string
	for _, p := range t.Pulls {
		list = append(list, fmt.Sprintf("• **%s**: %s", plain(p.Author), link(p.Title, fmt.Sprintf("%s/pull/%d", repository, p.Number))))
		if name := "**" + plain(p.Author) + "**"; p.First && !slices.Contains(first, name) {
			first = append(first, name)
		}
	}
	out := "💛 **Thank you! Your pull requests are merged**\n\n"
	if len(list) == 1 {
		out = "💛 **Thank you! Your pull request is merged**\n\n"
	}
	out += rows(list, 7)
	if left := len(first) - 4; left > 0 {
		first = append(first[:4:4], fmt.Sprintf("%d more", left))
	}
	if first != nil {
		out += "\n\nThe first one from " + strings.Join(first, ", ") + ". Welcome! Write a message in this channel to get the **Contributor** role."
	}
	return note("Buddy", out)
}

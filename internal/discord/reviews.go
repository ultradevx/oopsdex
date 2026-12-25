package discord

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"time"
)

// request is a pull request that somebody opened.
type request struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	State  string `json:"state"` // open or closed
	Draft  bool   `json:"draft"`
	Author string `json:"author_association"`
	User   struct {
		Login string `json:"login"`
	} `json:"user"`
	Head struct {
		SHA string `json:"sha"`
	} `json:"head"`
	Created time.Time  `json:"created_at"`
	Merged  *time.Time `json:"merged_at"`
	next    string     // what has to happen: waitsReview, waitsAuthor or waitsMerge
}

const (
	waitsReview = "review"
	waitsAuthor = "author"
	waitsMerge  = "merge"
)

func (r request) link() string {
	return fmt.Sprintf("%s by %s", link(r.Title, fmt.Sprintf("%s/pull/%d", repository, r.Number)), plain(r.User.Login))
}

// requests are all open pull requests, the oldest first, and what they wait for.
func (g GitHub) requests() (out []request, err error) {
	for page := 1; ; page++ {
		var list []request
		if err := g.ask(fmt.Sprintf("/repos/%s/pulls?state=open&sort=created&direction=asc&per_page=%d&page=%d", g.Repo, pageSize, page), &list); err != nil {
			return nil, err
		}
		for _, r := range list {
			if r.Draft {
				continue
			}
			if r.next, err = g.next(r); err != nil {
				return nil, err
			}
			out = append(out, r)
		}
		if len(list) < pageSize {
			return out, nil
		}
	}
}

// next looks at the last review of each person in the team. After a new commit, an old one
// doesn't count: somebody has to look again.
func (g GitHub) next(r request) (string, error) {
	var reviews []struct {
		State  string `json:"state"`
		Commit string `json:"commit_id"`
		Author string `json:"author_association"`
		User   struct {
			Login string `json:"login"`
		} `json:"user"`
	}
	if err := g.ask(fmt.Sprintf("/repos/%s/pulls/%d/reviews?per_page=%d", g.Repo, r.Number, pageSize), &reviews); err != nil {
		return "", err
	}
	last := map[string]string{}
	for _, v := range reviews {
		if slices.Contains(team, v.Author) && v.Commit == r.Head.SHA && (v.State == "APPROVED" || v.State == "CHANGES_REQUESTED") {
			last[v.User.Login] = v.State
		}
	}
	next := waitsReview
	for _, state := range last {
		if state == "CHANGES_REQUESTED" {
			return waitsAuthor, nil
		}
		next = waitsMerge
	}
	return next, nil
}

// requestBoard shows what the open pull requests wait for.
func requestBoard(list []request, now time.Time) message {
	rowsOf := map[string][]string{}
	for _, r := range list {
		rowsOf[r.next] = append(rowsOf[r.next], fmt.Sprintf("• %s, <t:%d:R>", r.link(), r.Created.Unix()))
	}
	review := "✅ Nothing waits for a review. Thank you!"
	if n := len(rowsOf[waitsReview]); n > 0 {
		wait := "wait"
		if n == 1 {
			wait = "waits"
		}
		review = fmt.Sprintf("👀 **%d %s for a review.** The oldest first:\n\n%s", n, wait, rows(rowsOf[waitsReview], 8))
	}
	parts := []part{text("## Open pull requests\n" + review)}
	if ready := rowsOf[waitsMerge]; ready != nil {
		parts = append(parts, line(), text("### Approved, ready to merge\n"+rows(ready, 4)))
	}
	if author := rowsOf[waitsAuthor]; author != nil {
		parts = append(parts, line(), text("### Wait for a change by the author\n"+rows(author, 4)))
	}
	parts = append(parts, text(fmt.Sprintf("-# Updated <t:%d:R>. This message updates itself after each merge and every hour.", now.Unix())))
	return board("Builder", 0xaab4cc, parts, button("All open pull requests", repository+"/pulls"))
}

// message is about one pull request, which changes when that is merged.
func (r request) message() message {
	switch {
	case r.Merged != nil:
		return note("Builder", "✅ **Merged** "+r.link())
	case r.State == "closed":
		return note("Builder", "⚪ **Closed without a merge** "+r.link())
	}
	out := "👀 **New pull request** " + r.link()
	if slices.Contains([]string{"NONE", "FIRST_TIMER", "FIRST_TIME_CONTRIBUTOR"}, r.Author) {
		out += "\n\nIt's their first one here! The tests only start when you press **Approve workflows to run** on that page."
	}
	return note("Builder", out)
}

func (g GitHub) request(number int) (r request, err error) {
	return r, g.ask(fmt.Sprintf("/repos/%s/pulls/%d", g.Repo, number), &r)
}

// AskForReview tells the reviewers about a pull request. It returns the name that review.yml
// gives to an artifact, so that posted finds the message later.
func AskForReview(g GitHub, w Webhook, role string, number int) (string, error) {
	if !w.Valid() && !allowAnyAddress {
		return "", errAddress("#github-updates")
	}
	r, err := g.request(number)
	if err != nil {
		return "", err
	}
	id, err := w.put("", r.message().mention(role))
	return fmt.Sprintf("review-%d-%s", number, id), err
}

var artifact = regexp.MustCompile(`^review-(\d+)-(\d+)$`)

// run is one run of a workflow.
type run struct {
	ID     int64  `json:"id"`
	Event  string `json:"event"`
	Status string `json:"status"`
}

// posted finds the messages that review.yml has posted after this run. It returns them by the
// number of the pull request, and the last run that is complete.
func (g GitHub) posted(after int64) (messages map[string]string, last int64, err error) {
	var answer struct {
		Runs []run `json:"workflow_runs"`
	}
	if err := g.ask(fmt.Sprintf("/repos/%s/actions/workflows/review.yml/runs?per_page=%d", g.Repo, pageSize), &answer); err != nil {
		return nil, after, err
	}
	slices.SortFunc(answer.Runs, func(a, b run) int { return cmp.Compare(a.ID, b.ID) })
	messages, last = map[string]string{}, after
	for _, r := range answer.Runs {
		if r.ID <= after {
			continue
		}
		if r.Status != "completed" {
			break // the next time
		}
		// Only these two run our own version of review.yml. A pull request could bring another
		// one that runs with "pull_request" and says something wrong.
		if after != 0 && (r.Event == "pull_request_target" || r.Event == "workflow_dispatch") {
			var files struct {
				Artifacts []struct {
					Name string `json:"name"`
				} `json:"artifacts"`
			}
			if err := g.ask(fmt.Sprintf("/repos/%s/actions/runs/%d/artifacts", g.Repo, r.ID), &files); err != nil {
				return messages, last, err
			}
			for _, f := range files.Artifacts {
				if m := artifact.FindStringSubmatch(f.Name); m != nil {
					messages[m[1]] = m[2]
				}
			}
		}
		last = r.ID
	}
	return messages, last, nil
}

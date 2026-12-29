package discord

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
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

func (r request) link() string { return r.titleLink() + " by " + plain(r.User.Login) }

func (r request) titleLink() string {
	return link(r.Title, fmt.Sprintf("%s/pull/%d", repository, r.Number))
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
	if r.first() {
		out += "\n\nIt's their first one here! The tests only start when you press **Approve workflows to run** on that page."
	}
	return note("Builder", out)
}

func (r request) first() bool {
	return slices.Contains([]string{"NONE", "FIRST_TIMER", "FIRST_TIME_CONTRIBUTOR"}, r.Author)
}

const boxSize = 4096 // the most letters that Discord allows

// together is one message about pull requests that were opened around the same time. It changes
// when one of them is merged.
func together(list []request) message {
	if len(list) == 1 {
		return list[0].message()
	}
	var names, fresh []string
	var open, done []request
	merged := 0
	for _, r := range list {
		if name := plain(r.User.Login); !slices.Contains(names, name) {
			names = append(names, name)
			if r.first() {
				fresh = append(fresh, name)
			}
		}
		if r.State != "closed" {
			open = append(open, r)
			continue
		}
		done = append(done, r)
		if r.Merged != nil {
			merged++
		}
	}
	by := " by " + people(names)
	out := fmt.Sprintf("👀 **%d new pull requests**%s", len(list), by)
	if len(open) == 0 {
		out = fmt.Sprintf("✅ **%d pull requests**%s are done", len(list), by)
	}
	if len(done) > 0 {
		out += fmt.Sprintf("\n%d merged, %d closed without a merge, %d open", merged, len(done)-merged, len(open))
	}
	if fresh != nil && len(open) > 0 {
		out += "\n\nNew here: " + people(fresh) + "! The tests only start when you press **Approve workflows to run** on their page."
	}
	var text string
	for i, r := range append(open, done...) {
		row := "• "
		if r.Merged != nil {
			row = "✅ "
		} else if r.State == "closed" {
			row = "⚪ "
		}
		if len(names) > 1 {
			row += r.link() + "\n"
		} else {
			row += r.titleLink() + "\n"
		}
		const last = 100 // room for the last line
		if len([]rune(text+row)) > boxSize-last {
			text += fmt.Sprintf("… and %d more. %s", len(list)-i, link("All open pull requests", repository+"/pulls"))
			break
		}
		text += row
	}
	m := note("Builder", out)
	m.Flags = 0 // the one of a note also hides the box
	m.Boxes = []box{{0xaab4cc, strings.TrimSpace(text)}}
	return m
}

// people writes "ana, ben and 3 more".
func people(names []string) string {
	const most = 3
	if left := len(names) - most; left > 0 {
		return fmt.Sprintf("%s and %d more", strings.Join(names[:most], ", "), left)
	}
	if last := len(names) - 1; last > 0 {
		return strings.Join(names[:last], ", ") + " and " + names[last]
	}
	return names[0]
}

func (g GitHub) request(number int) (r request, err error) {
	return r, g.ask(fmt.Sprintf("/repos/%s/pulls/%d", g.Repo, number), &r)
}

// run is one run of a workflow.
type run struct {
	ID         int64  `json:"id"`
	Event      string `json:"event"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	Title      string `json:"display_title"`
}

// ours says whether it ran our own version of review.yml. A pull request could bring another
// one that runs with "pull_request" and says something wrong.
func (r run) ours() bool { return r.Event == "pull_request_target" || r.Event == "workflow_dispatch" }

// asks finds the runs of review.yml, the newest first.
func (g GitHub) asks(page int) ([]run, error) {
	var answer struct {
		Runs []run `json:"workflow_runs"`
	}
	err := g.ask(fmt.Sprintf("/repos/%s/actions/workflows/review.yml/runs?per_page=%d&page=%d", g.Repo, pageSize, page), &answer)
	slices.SortFunc(answer.Runs, func(a, b run) int { return cmp.Compare(b.ID, a.ID) })
	return answer.Runs, err
}

// runTitle is the run-name in review.yml.
var runTitle = regexp.MustCompile(`^Ask for a review of #(\d+)$`)

// waiting are the pull requests that nobody was told about yet. Each one started a run of
// review.yml, and a newer one stopped it. So these are the ones since the last run that
// worked, up to this one.
func (g GitHub) waiting(this int64) (list []request, err error) {
	owner, _, _ := strings.Cut(g.Repo, "/")
	seen := map[int]bool{}
	for page := 1; ; page++ {
		runs, err := g.asks(page)
		if err != nil {
			return nil, err
		}
		for _, r := range runs {
			if r.ID > this || !r.ours() {
				continue
			}
			if r.Conclusion == "success" {
				return list, nil
			}
			m := runTitle.FindStringSubmatch(r.Title)
			if m == nil {
				continue
			}
			number, err := strconv.Atoi(m[1])
			if err != nil || seen[number] {
				continue
			}
			seen[number] = true
			p, err := g.request(number)
			if err == errNotFound {
				continue
			}
			if err != nil {
				return nil, err
			}
			// The owner is a reviewer already. Somebody who starts it by hand wants to see it.
			if p.State == "closed" || r.Event != "workflow_dispatch" && (p.Draft || p.User.Login == owner) {
				continue
			}
			list = append([]request{p}, list...)
		}
		if len(runs) < pageSize {
			return list, nil
		}
	}
}

// AskForReview tells the reviewers about all new pull requests, with one message. this is the
// run of review.yml. It returns the name that review.yml gives to an artifact, and the numbers
// of the pull requests to write in it, so that posted finds the message later. Without a new
// pull request, the name is empty.
func AskForReview(g GitHub, w Webhook, role string, this int64) (name string, numbers []int, err error) {
	if !w.Valid() && !allowAnyAddress {
		return "", nil, errAddress("#github-updates")
	}
	list, err := g.waiting(this)
	if err != nil || len(list) == 0 {
		return "", nil, err
	}
	id, err := w.put("", together(list).mention(role))
	if err != nil {
		return "", nil, err
	}
	for _, r := range list {
		numbers = append(numbers, r.Number)
	}
	if len(numbers) > 1 {
		return "reviews-" + id, numbers, nil
	}
	return fmt.Sprintf("review-%d-%s", numbers[0], id), numbers, nil
}

// An artifact is about one pull request, or it has a file with the numbers of several.
var artifact = regexp.MustCompile(`^review(?:-(\d+)|s)-(\d+)$`)

// posted finds the messages that review.yml has posted after this run. It returns the pull
// requests in each one, and the last run that is complete.
func (g GitHub) posted(after int64) (messages map[string][]int, last int64, err error) {
	runs, err := g.asks(1)
	if err != nil {
		return nil, after, err
	}
	slices.Reverse(runs)
	messages, last = map[string][]int{}, after
	for _, r := range runs {
		if r.ID <= after {
			continue
		}
		if r.Status != "completed" {
			break // the next time
		}
		if after != 0 && r.ours() && r.Conclusion != "cancelled" {
			var files struct {
				Artifacts []struct {
					ID   int64  `json:"id"`
					Name string `json:"name"`
				} `json:"artifacts"`
			}
			if err := g.ask(fmt.Sprintf("/repos/%s/actions/runs/%d/artifacts", g.Repo, r.ID), &files); err != nil {
				return messages, last, err
			}
			for _, f := range files.Artifacts {
				m := artifact.FindStringSubmatch(f.Name)
				if m == nil {
					continue
				}
				numbers := []int{}
				if m[1] == "" {
					if numbers, err = g.numbers(f.ID); err != nil {
						return messages, last, err
					}
				} else if n, err := strconv.Atoi(m[1]); err == nil {
					numbers = append(numbers, n)
				}
				messages[m[2]] = numbers
			}
		}
		last = r.ID
	}
	return messages, last, nil
}

// numbers reads the file in an artifact.
func (g GitHub) numbers(id int64) (out []int, err error) {
	body, err := g.get(fmt.Sprintf("/repos/%s/actions/artifacts/%d/zip", g.Repo, id))
	if err != nil {
		return nil, err
	}
	defer body.Close()
	const most = 1 << 20
	data, err := io.ReadAll(io.LimitReader(body, most))
	if err != nil {
		return nil, err
	}
	files, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, err
	}
	f, err := files.Open("numbers.json")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return out, json.NewDecoder(io.LimitReader(f, most)).Decode(&out)
}

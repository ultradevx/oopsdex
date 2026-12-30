package discord

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

const repository = "https://github.com/ultradevx/oopsdex"

// GitHub is where the tasks and the merged pull requests come from.
type GitHub struct {
	API   string // like https://api.github.com
	Repo  string // like ultradevx/oopsdex
	Token string
}

var errNotFound = errors.New("GitHub doesn't know it")

func (g GitHub) ask(path string, answer any) error {
	body, err := g.get(path)
	if err != nil {
		return err
	}
	defer body.Close()
	return json.NewDecoder(body).Decode(answer)
}

func (g GitHub) get(path string) (io.ReadCloser, error) {
	req, err := http.NewRequest(http.MethodGet, g.API+path, nil)
	if err != nil {
		return nil, err
	}
	if g.Token != "" {
		req.Header.Set("Authorization", "Bearer "+g.Token)
	}
	client := http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	switch res.StatusCode {
	case http.StatusOK:
		return res.Body, nil
	case http.StatusNotFound:
		err = errNotFound
	default:
		err = fmt.Errorf("GitHub says %s to %s", res.Status, path)
	}
	res.Body.Close()
	return nil, err
}

const pageSize = 100 // the most that GitHub allows

var team = []string{"OWNER", "MEMBER", "COLLABORATOR"}

// task is an issue for beginners.
type task struct {
	Title    string    `json:"title"`
	URL      string    `json:"html_url"`
	Created  time.Time `json:"created_at"`
	Comments int       `json:"comments"`
	Author   string    `json:"author_association"`
	Assigned []any     `json:"assignees"`
	Pull     any       `json:"pull_request"`
}

// tasks are the ones that nobody has yet, the newest first.
func (g GitHub) tasks() ([]task, error) {
	var out []task
	for page := 1; ; page++ {
		var list []task
		if err := g.ask(fmt.Sprintf("/repos/%s/issues?labels=good%%20first%%20issue&state=open&per_page=%d&page=%d", g.Repo, pageSize, page), &list); err != nil {
			return nil, err
		}
		for _, t := range list {
			// Everybody can open an issue, so only the ones of the team count.
			if t.Pull == nil && len(t.Assigned) == 0 && slices.Contains(team, t.Author) {
				out = append(out, t)
			}
		}
		if len(list) < pageSize {
			return out, nil
		}
	}
}

// pull is a merged pull request.
type pull struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Author string `json:"author"`
	First  bool   `json:"first"` // the first one of this person
}

// merged are the pull requests between two commits, without those of the owner and of bots. An
// empty from means that we don't know where to start: then there are none. next is the commit
// to start with the next time.
func (g GitHub) merged(from, to string) (pulls []pull, next string, err error) {
	if from == "" || from == to {
		return nil, to, nil
	}
	for page := 1; ; page++ {
		var answer struct {
			Status  string `json:"status"`
			Commits []struct {
				SHA string `json:"sha"`
			} `json:"commits"`
		}
		err := g.ask(fmt.Sprintf("/repos/%s/compare/%s...%s?per_page=%d&page=%d", g.Repo, from, to, pageSize, page), &answer)
		if err == errNotFound {
			return nil, to, nil // somebody changed the history
		}
		if err != nil {
			return nil, from, err
		}
		if answer.Status != "ahead" {
			return nil, from, nil // an older run that started again
		}
		for _, c := range answer.Commits {
			p, err := g.pullOf(c.SHA)
			if err != nil {
				return nil, from, err
			}
			if p != nil && !slices.ContainsFunc(pulls, func(old pull) bool { return old.Number == p.Number }) {
				pulls = append(pulls, *p)
			}
		}
		if len(answer.Commits) < pageSize {
			return pulls, to, nil
		}
	}
}

// pullOf returns the pull request that brought a commit, or nil.
func (g GitHub) pullOf(commit string) (*pull, error) {
	var list []struct {
		Number int        `json:"number"`
		Title  string     `json:"title"`
		Merged *time.Time `json:"merged_at"`
		User   struct {
			Login string `json:"login"`
			Type  string `json:"type"`
		} `json:"user"`
	}
	if err := g.ask(fmt.Sprintf("/repos/%s/commits/%s/pulls", g.Repo, commit), &list); err != nil {
		return nil, err
	}
	owner, _, _ := strings.Cut(g.Repo, "/")
	for _, p := range list {
		if p.Merged == nil {
			continue
		}
		if p.User.Login == owner || p.User.Type == "Bot" {
			return nil, nil
		}
		var count struct {
			Total int `json:"total_count"`
		}
		question := url.QueryEscape(fmt.Sprintf("repo:%s is:pr is:merged author:%s", g.Repo, p.User.Login))
		if err := g.ask("/search/issues?q="+question, &count); err != nil {
			count.Total = 2 // better no welcome than a wrong one
		}
		// GitHub's search can be a little late, so it finds 0 or 1 for the first one.
		return &pull{p.Number, p.Title, p.User.Login, count.Total <= 1}, nil
	}
	return nil, nil
}

package discord

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

// state is what we remember for the next time. website.yml keeps it.
type state struct {
	Boards  map[string]string    `json:"boards"` // the id of each message that updates itself
	Told    map[string]string    `json:"told"`   // what we told about, and on which day
	Seen    map[string]time.Time `json:"seen"`   // when we saw each problem for the first time
	Commit  string               `json:"commit"` // we thanked for everything until this one
	Thanks  thanks               `json:"thanks"`
	New     map[string]arrivals  `json:"new"`     // of each shelf
	Reviews map[string]string    `json:"reviews"` // the message about each open pull request, from before Asked
	Asked   map[string][]request `json:"asked"`   // the pull requests in each message, until all are closed
	Run     int64                `json:"run"`     // the last one of review.yml that we looked at
}

// Job is one update of all channels.
type Job struct {
	News              *news.News
	GitHub            GitHub
	Commit            string // the newest one on main
	Entries           []Entry
	Versions, General Webhook
	Errors, Security  Webhook
	Updates           Webhook // #github-updates
	Role              string  // the id of the role that wants a notification for new versions and problems
	Say               func(string)
}

// Run brings the channels up to date, and remembers in the file what it did. If one part
// fails, the others still run, and the failed one is tried again the next time.
func (j Job) Run(file string, now time.Time) error {
	now = now.UTC()
	s := state{}
	data, err := os.ReadFile(file)
	if err == nil {
		err = json.Unmarshal(data, &s)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s: %w", file, err)
	}
	if s.Boards == nil {
		s.Boards = map[string]string{}
	}
	if s.New == nil {
		s.New = map[string]arrivals{}
	}
	if s.Asked == nil {
		s.Asked = map[string][]request{}
	}
	err = errors.Join(
		j.channel("#version-news", j.Versions, func() error { return errors.Join(j.alerts(&s, now), j.versions(&s, now)) }),
		j.channel("#general", j.General, func() error { return errors.Join(j.thank(&s, now), j.tasks(&s, now)) }),
		j.channel("#errors", j.Errors, func() error { return j.shelf(&s, errorShelf, j.Errors, now) }),
		j.channel("#security-checks", j.Security, func() error { return j.shelf(&s, securityShelf, j.Security, now) }),
		j.channel("#github-updates", j.Updates, func() error { return j.requests(&s, now) }),
	)
	data, wrong := json.Marshal(s)
	if wrong == nil {
		wrong = os.WriteFile(file, data, 0o600)
	}
	return errors.Join(err, wrong)
}

func (j Job) channel(name string, w Webhook, work func() error) error {
	if w == "" {
		j.Say("::notice::There is no webhook for " + name + ", so nothing was posted there.")
		return nil
	}
	if !w.Valid() && !allowAnyAddress {
		return errAddress(name)
	}
	if err := work(); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

var allowAnyAddress = false // the tests use their own server

// board shows a message that updates itself.
func (j Job) board(s *state, name string, w Webhook, m message) error {
	id, err := w.put(s.Boards[name], m)
	if err != nil {
		return err
	}
	if id != s.Boards[name] {
		j.Say("::warning::There is a new message for " + name + ". Please pin it on Discord.")
	}
	s.Boards[name] = id
	return nil
}

func (j Job) versions(s *state, now time.Time) error {
	m, err := versionBoard(j.News, now)
	if err != nil {
		return err
	}
	return j.board(s, "versions", j.Versions, m)
}

func (j Job) tasks(s *state, now time.Time) error {
	tasks, err := j.GitHub.tasks()
	if err != nil {
		return err
	}
	return j.board(s, "tasks", j.General, taskBoard(tasks, now))
}

func (j Job) alerts(s *state, now time.Time) error {
	list := s.alerts(j.News, now)
	for i, a := range list {
		if i == 0 { // once is enough
			a.message = a.mention(j.Role)
		}
		if _, err := j.Versions.put("", a.message); err != nil {
			return err
		}
		s.tell(a.about, now.Format(time.DateOnly))
		j.Say(fmt.Sprintf("Posted alert %d of %d.", i+1, len(list)))
	}
	return nil
}

func (j Job) thank(s *state, now time.Time) error {
	pulls, next, err := j.GitHub.merged(s.Commit, j.Commit)
	if err != nil {
		return err
	}
	if len(pulls) > 0 {
		t := s.Thanks.add(pulls, now)
		if t.ID, err = j.General.replace(t.ID, t.message(), j.Say); err != nil {
			return err
		}
		s.Thanks = t
		j.Say(fmt.Sprintf("Thanked for %d pull requests.", len(pulls)))
	}
	s.Commit = next
	return nil
}

// shelf updates a channel about a part of the handbook.
func (j Job) shelf(s *state, about shelf, w Webhook, now time.Time) error {
	a, some := s.New[about.name].add(about.of(j.Entries), now)
	if some {
		var err error
		if a.ID, err = w.replace(a.ID, a.message(about), j.Say); err != nil {
			return err
		}
		j.Say(fmt.Sprintf("Told about the %s of today: %d.", about.name, len(a.List)))
	}
	s.New[about.name] = a
	return j.board(s, about.name, w, about.board(j.Entries, now))
}

func (j Job) requests(s *state, now time.Time) error {
	list, err := j.GitHub.requests()
	if err != nil {
		return err
	}
	return errors.Join(j.reviews(s, list), j.board(s, "requests", j.Updates, requestBoard(list, now)))
}

// reviews changes the messages about pull requests that are merged or closed now.
func (j Job) reviews(s *state, open []request) error {
	found, last, err := j.GitHub.posted(s.Run)
	for id, numbers := range found {
		s.Asked[id] = nil
		for _, n := range numbers {
			s.Asked[id] = append(s.Asked[id], request{Number: n})
		}
	}
	s.Run = last
	for number, id := range s.Reviews {
		if n, err := strconv.Atoi(number); err == nil {
			s.Asked[id] = append(s.Asked[id], request{Number: n})
		}
	}
	s.Reviews = nil
	if err != nil {
		return err
	}
	for id, list := range s.Asked {
		if err := j.review(s, id, list, open); err != nil {
			return err
		}
	}
	return nil
}

// review changes one message, if something is new.
func (j Job) review(s *state, id string, list, open []request) error {
	list, changed, left := slices.Clone(list), false, 0
	for i, r := range list {
		if r.State == "closed" {
			continue // we know that already
		}
		at := slices.IndexFunc(open, func(o request) bool { return o.Number == r.Number })
		if at >= 0 {
			list[i], left = open[at], left+1
			continue
		}
		now, err := j.GitHub.request(r.Number)
		if err == errNotFound {
			// GitHub deleted the pull request, like the ones of an account that it removed.
			if len(list) == 1 {
				delete(s.Asked, id)
				return j.Updates.change(id, note("Builder", fmt.Sprintf("⚪ **Deleted on GitHub:** pull request #%d", r.Number)))
			}
			now, err = r, nil
			now.State = "closed"
			now.Title = cmp.Or(r.Title, fmt.Sprintf("Pull request %d", r.Number)) + " (deleted on GitHub)"
			now.User.Login = cmp.Or(r.User.Login, "somebody")
		}
		if err != nil {
			return err
		}
		list[i] = now
		if now.State == "closed" {
			changed = true
		} else {
			left++ // a draft
		}
	}
	if changed {
		if err := j.Updates.change(id, together(list)); err != nil {
			return err
		}
	}
	s.Asked[id] = list
	if left == 0 {
		delete(s.Asked, id)
	}
	return nil
}

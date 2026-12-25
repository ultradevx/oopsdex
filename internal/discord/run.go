package discord

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"

	"github.com/ultradevx/oopsdex/internal/news"
)

// state is what we remember for the next time. website.yml keeps it.
type state struct {
	Boards map[string]string    `json:"boards"` // the id of each message that updates itself
	Told   map[string]string    `json:"told"`   // what we told about, and on which day
	Seen   map[string]time.Time `json:"seen"`   // when we saw each problem for the first time
	Commit string               `json:"commit"` // we thanked for everything until this one
	Thanks thanks               `json:"thanks"`
}

// Job is one update of all channels.
type Job struct {
	News              *news.News
	GitHub            GitHub
	Commit            string // the newest one on main
	Versions, General Webhook
	Role              string // the id of the role that wants a notification for new versions and problems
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
	err = errors.Join(
		j.channel("#version-news", j.Versions, func() error { return errors.Join(j.alerts(&s, now), j.versions(&s, now)) }),
		j.channel("#general", j.General, func() error { return errors.Join(j.thank(&s, now), j.tasks(&s, now)) }),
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
		return errors.New("the secret for " + name + " is not the address of a Discord webhook")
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
		old := t.ID
		if t.ID, err = j.General.put("", t.message()); err != nil {
			return err
		}
		s.Thanks = t
		// A change of the old one would be silent, so the new one takes its place.
		if old != "" {
			if err := j.General.remove(old); err != nil {
				j.Say("::warning::The thank-you from before is still there: " + err.Error())
			}
		}
		j.Say(fmt.Sprintf("Thanked for %d pull requests.", len(pulls)))
	}
	s.Commit = next
	return nil
}

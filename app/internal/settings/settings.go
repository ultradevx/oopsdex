// Package settings remembers what somebody answered to the app. It is a small file next to the one
// of "oopsdex guard".
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// Settings is the content of the file.
type Settings struct {
	Asked   bool   `json:"asked"`             // the first start is over: somebody finished or skipped its steps
	Startup string `json:"startup,omitempty"` // the file that starts with the computer, if it is on
	Tea     bool   `json:"tea,omitempty"`     // the question for a tea was there. It comes only once
	Told    bool   `json:"told"`              // somebody knows that the closed window is only hidden

	Extensions []string  `json:"extensions,omitempty"` // extensions from a file that somebody knows
	Files      []File    `json:"files,omitempty"`      // files with a warning that somebody knows
	Browsers   []Browser `json:"browsers,omitempty"`   // extensions of browsers that somebody knows
	Zoom       float64   `json:"zoom,omitempty"`       // how large the text is, or 0 if nobody changed it

	OnlyWarnings bool   `json:"onlyWarnings,omitempty"` // no notices about new things that are normal
	NoDownloads  bool   `json:"noDownloads,omitempty"`  // no look at new downloads
	NoDisks      bool   `json:"noDisks,omitempty"`      // no question about a new USB stick
	Copied       string `json:"copied,omitempty"`       // On or Off for the look at copied commands, or "" if nobody has read about it
	Look         string `json:"look,omitempty"`         // Light or Dark, or "" for the same as the computer

	Weekly   bool      `json:"weekly,omitempty"`  // a notice with a summary, once a week
	WeekFrom time.Time `json:"weekFrom,omitzero"` // when the last one was, or when somebody turned it on

	ScanWeekly bool      `json:"scanWeekly,omitempty"` // a scan once a week, by itself
	ScanFrom   time.Time `json:"scanFrom,omitzero"`    // when the last one began, or when somebody turned it on

	Logs []LogFolder `json:"logs,omitempty"` // for the page Requests, the newest last

	Updates Updates `json:"updates,omitzero"`
	Hacked  Hacked  `json:"hacked,omitzero"`

	file string
}

// LogFolder is the project of a web app, where its log is. Another app at the same port is another one.
type LogFolder struct {
	Port   int    `json:"port"`
	App    string `json:"app"`
	Folder string `json:"folder"`
}

// Hacked is where somebody is in the steps after something bad happened. See package hacked.
type Hacked struct {
	What string `json:"what,omitempty"` // what they chose
	Step int    `json:"step,omitempty"` // the step that comes now, from 0
	Left []int  `json:"left,omitempty"` // the steps that they couldn't do
}

// Updates is what is known about new versions of the app.
type Updates struct {
	Off    bool      `json:"off,omitempty"`    // nobody asks GitHub
	Looked time.Time `json:"looked,omitzero"`  // when GitHub answered the last time
	Newest string    `json:"newest,omitempty"` // the newest version then, like v0.28.0
	Told   string    `json:"told,omitempty"`   // the last version with a notification
}

// File is a file by its content. With another content, it is another file, so a new version of it is new.
type File struct {
	SHA256 string `json:"sha256"`
	Name   string `json:"name"`
}

// Browser is an extension of a browser. If one of these is different, it is another extension.
type Browser struct {
	Browser string `json:"browser"`
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version string `json:"version"`
	How     string `json:"how"`
	Folder  string `json:"folder,omitempty"`
}

// The answers about copied commands.
const (
	On  = "on"
	Off = "off"
)

// What somebody can choose for the look.
const (
	Light = "light"
	Dark  = "dark"
)

// Open reads the file. If it isn't there or is broken, it is the first start again. That only shows
// its steps a second time.
func Open(file string) *Settings {
	s := &Settings{}
	if data, err := os.ReadFile(file); err == nil && json.Unmarshal(data, s) != nil {
		s = &Settings{}
	}
	if s.Look != Light && s.Look != Dark {
		s.Look = ""
	}
	s.file = file
	return s
}

// Save writes the file.
func (s *Settings) Save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.file), 0o700); err != nil {
		return err
	}
	return os.WriteFile(s.file, append(data, '\n'), 0o600)
}

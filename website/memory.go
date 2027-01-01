package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"time"
)

// savedGitHub has the last answers of GitHub. website.yml keeps it for the next build.
const savedGitHub = "github.json"

// longest is how old such an answer may be. After that, something is broken, and somebody has to look at it.
const longest = 3 * 24 * time.Hour

// memory has the last good answer to each question. GitHub only answers so many of them in an hour. When it
// refuses one, a page with the list from an hour ago is better than no new page at all.
type memory map[string]answer

type answer struct {
	Time time.Time       `json:"time"`
	Data json.RawMessage `json:"data"`
}

// readMemory starts with nothing if the file isn't there, or if nobody can read it.
func readMemory(file string) memory {
	m := memory{}
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return m
	}
	if err == nil {
		err = json.Unmarshal(data, &m)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Warning: %s: %v\n", file, err)
		return memory{}
	}
	return m
}

func (m memory) save(file string) error {
	data, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}

// orLast asks, and takes the last answer if that doesn't work.
func orLast[T any](m memory, name string, now time.Time, ask func() (T, error)) (T, error) {
	got, err := ask()
	if err == nil {
		data, err := json.Marshal(got)
		if err != nil {
			return got, err
		}
		m[name] = answer{now, data}
		return got, nil
	}
	last, ok := m[name]
	if !ok || now.Sub(last.Time) > longest {
		return got, err
	}
	var old T
	if wrong := json.Unmarshal(last.Data, &old); wrong != nil {
		return got, errors.Join(err, wrong)
	}
	// GitHub shows a line that starts like this at the top of the run.
	fmt.Fprintf(os.Stderr, "::warning::%s is from %s, because of this: %v\n", name, last.Time.UTC().Format("2 January 15:04 UTC"), err)
	return old, nil
}

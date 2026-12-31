package scan

import (
	"context"
	"errors"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// Arrivals notices new files in the folder for downloads, like guard.Downloads.
type Arrivals interface {
	Look(context.Context) ([]string, error)
}

const download kind = "download" // a new file that Oopsdex looked at by itself. It only reads it

const (
	lookPause  = 5 * time.Second
	errorPause = time.Minute // after an error, because a broken disk doesn't get better in five seconds
)

// downloadWatch is what Oopsdex knows about the look at new downloads.
type downloadWatch struct {
	stop    context.CancelFunc
	done    chan struct{}
	now     string // the file that it looks at
	unknown bool   // nobody knows the folder
	err     error  // why it can't look
}

// WatchDownloads looks at each new program and archive, until End. What is there at the start isn't new.
func (s *Scan) WatchDownloads() {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	s.mu.Lock()
	if s.ended {
		s.mu.Unlock()
		return
	}
	done := make(chan struct{})
	s.downloads.stop, s.downloads.done = stop, done
	s.mu.Unlock()
	defer close(done)

	var arrivals Arrivals
	for {
		pause := s.pause
		switch {
		case !s.o.Downloads():
			arrivals = nil // what comes while it is off isn't new when it is on again
		case s.o.Paused():
			// after the pause, it finds what came in the meantime
		default:
			if arrivals == nil {
				arrivals = s.o.Engine.Arrivals()
			}
			var files []string
			var err error
			if arrivals != nil {
				files, err = arrivals.Look(ctx)
			}
			if ctx.Err() != nil {
				return
			}
			for _, file := range files {
				if s.lookAtNew(ctx, file); ctx.Err() != nil {
					return
				}
			}
			if s.setDownloads(arrivals == nil, err); err != nil {
				pause = max(pause, errorPause)
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(pause):
		}
	}
}

func (s *Scan) setDownloads(unknown bool, err error) {
	s.mu.Lock()
	d := &s.downloads
	same := d.unknown == unknown && (d.err == nil) == (err == nil)
	d.unknown, d.err = unknown, err
	s.mu.Unlock()
	if !same {
		s.o.Changed()
	}
}

// lookAtNew looks at one file. Two scans at once would need much memory, so it waits for the one that somebody started,
// except if that one can take hours.
func (s *Scan) lookAtNew(ctx context.Context, file string) {
	s.mu.Lock()
	r := s.running
	s.mu.Unlock()
	if r != nil && r.kind != all {
		select {
		case <-ctx.Done():
			return
		case <-r.done:
		}
	}
	s.setNow(filepath.Base(file))
	defer s.setNow("")
	report, err := s.o.Engine.Place(ctx, file, s.options(nil))
	switch {
	case ctx.Err() != nil, errors.Is(err, fs.ErrNotExist), err == nil && !there(file):
		return // the browser only gave it another name, or somebody deleted it
	case err != nil:
		report = s.failed(ctx, file, s.now(), err)
	}
	for i := range report.Parts {
		report.Parts[i].ID = guard.PartDownloads
	}
	for i := range report.Findings {
		report.Findings[i].Parts = []guard.PartID{guard.PartDownloads}
	}
	s.leaveOut(&report)
	s.mu.Lock()
	fresh := report
	fresh.Findings = nil
	for _, f := range report.Findings {
		same := func(old *finding) bool {
			return f.Program != nil && old.kept == nil && old.file() == f.Program.File && old.Name() == f.Name()
		}
		if slices.ContainsFunc(s.found, func(old *finding) bool { return same(old) && old.current }) {
			continue // the scan before found it already, and somebody can be busy with it
		}
		s.found = append(slices.DeleteFunc(s.found, same), &finding{id: s.nextID, from: download, at: s.now(), current: true, Found: f})
		s.nextID++
		fresh.Findings = append(fresh.Findings, f)
	}
	s.mu.Unlock()
	s.tellFound(fresh)
	record := report.Record()
	record.What = guard.WhatDownload
	s.remember(record)
}

func (s *Scan) setNow(name string) {
	s.mu.Lock()
	s.downloads.now = name
	s.mu.Unlock()
	s.o.Changed()
}

// downloadsView is the line of the page Home about new downloads. The caller holds mu.
func (s *Scan) downloadsView() watch.Line {
	d := s.downloads
	on, known := s.o.Antivirus()
	switch {
	case !s.o.Downloads():
		return watch.Line{Mark: "wait", Text: "Off. Oopsdex doesn't look at new ones"}
	case s.o.Paused():
		return watch.Line{Mark: "ask", Text: "Oopsdex doesn't look at new ones until it watches again"}
	case d.now != "":
		return watch.Line{Mark: "now", Text: "Looking at " + s.o.Clean.Name(d.now)}
	case d.unknown:
		return watch.Line{Mark: "ask", Text: "Oopsdex doesn't know where your downloads are, so it can't look at new ones"}
	case d.err != nil:
		return watch.Line{Mark: "ask", Text: strings.TrimSuffix(s.line(sentence(d.err)), ".")}
	case known && !on:
		return watch.Line{Mark: "ask", Text: "Oopsdex looks at each new program, but no antivirus program does"}
	}
	return watch.Line{Mark: "ok", Text: "Each new program and archive is checked"}
}

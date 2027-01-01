package guard

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// History is what Oopsdex did on this computer: the scans, and each file that somebody moved. It is a file with one
// line for each, so a crash can only damage the last one.
type History struct {
	folder string
	most   int64 // how large the file gets before the old lines go away
}

// Record is one line of the history.
type Record struct {
	What What      `json:"what"`
	Time time.Time `json:"time"`

	// For a scan.
	Place     string        `json:"place,omitempty"` // the file or folder that somebody chose. "" for a quick scan
	Took      time.Duration `json:"took,omitempty"`
	Result    Result        `json:"result,omitempty"`
	About     string        `json:"about,omitempty"` // Report.About
	Antivirus string        `json:"antivirus,omitempty"`
	Stopped   bool          `json:"stopped,omitempty"`
	Total     int           `json:"total,omitempty"`       // how many files there were
	Open      int           `json:"not_scanned,omitempty"` // how many of them nobody knows anything about
	Parts     []RecordPart  `json:"parts,omitempty"`
	Findings  int           `json:"findings,omitempty"` // how many there were
	Found     []RecordFound `json:"found,omitempty"`    // the first ones, the worst first

	// For a file that somebody moved, brought back or deleted.
	File string `json:"file,omitempty"`
	ID   string `json:"id,omitempty"`  // of the quarantine
	Why  string `json:"why,omitempty"` // in one sentence
}

// What says what a Record is about.
type What string

const (
	WhatScan     What = "scan"
	WhatMoved    What = "moved"    // into the quarantine
	WhatRestored What = "restored" // back to its place
	WhatDeleted  What = "deleted"  // for good
	WhatDownload What = "download" // the app looked at a new file in the downloads. It has the same fields as a scan
	WhatCode     What = "code"     // the app checked the code of a project. Place is its folder, File its name, and Findings are possible problems
	WhatKnown    What = "known"    // somebody knows a program now, so nobody has to look at it again. File is its name
)

// RecordPart is what a part of a scan said, like "14 programs, nothing found".
type RecordPart struct {
	ID    PartID `json:"id"`
	Title string `json:"title"`
	Text  string `json:"text"`
}

// RecordFound is something that a scan found.
type RecordFound struct {
	Title  string `json:"title"`
	Result Result `json:"result"`
	File   string `json:"file,omitempty"`
}

const (
	// mostRecords is how many lines the history keeps.
	mostRecords = 500
	// mostHistory is how large its file gets.
	mostHistory = 2 << 20
	// mostFound is how many findings of one scan are in it.
	mostFound = 20
)

// OpenHistory opens the history in a folder like the one of DataFolder.
func OpenHistory(folder string) *History { return &History{folder: folder, most: mostHistory} }

func (h *History) file() string { return filepath.Join(h.folder, "history.jsonl") }

// Record makes a line for the history.
func (r Report) Record() Record {
	total, open := r.Count()
	out := Record{What: WhatScan, Time: r.Ended.Round(0), Place: r.Place, Took: r.Ended.Sub(r.Started).Round(time.Millisecond), Result: r.Result(), About: r.About(),
		Antivirus: r.Antivirus, Stopped: r.Stopped, Total: total, Open: open, Findings: len(r.Findings)}
	for _, p := range r.Parts {
		out.Parts = append(out.Parts, RecordPart{p.ID, p.Title, p.Text()})
	}
	for _, f := range r.Findings[:min(len(r.Findings), mostFound)] {
		line := RecordFound{Title: f.Title(), Result: f.Result()}
		if f.Program != nil {
			line.File = f.Program.File
		}
		out.Found = append(out.Found, line)
	}
	return out
}

// Record makes a line for the history. what is WhatMoved, WhatRestored or WhatDeleted.
func (k Kept) Record(what What) Record {
	return Record{What: what, Time: time.Now().Round(0), File: k.File, ID: k.ID, Why: k.Why}
}

// Add writes one more line.
func (h *History) Add(r Record) error {
	line, err := json.Marshal(r)
	if err != nil {
		return err
	}
	if err := ownFolder(h.folder); err != nil {
		return err
	}
	unlock, err := lock(context.Background(), h.folder, lockWait)
	if err != nil {
		return err
	}
	defer unlock()
	if info, err := os.Lstat(h.file()); err == nil && !info.Mode().IsRegular() {
		return errors.New(h.file() + " is no normal file, so Oopsdex doesn't write to it")
	}
	f, err := os.OpenFile(h.file(), os.O_CREATE|os.O_RDWR|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err == nil && info.Size() > 0 { // after a crash, the last line has no end
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, info.Size()-1); err == nil && last[0] != '\n' {
			line = append([]byte("\n"), line...)
		}
	}
	if err == nil {
		_, err = f.Write(append(line, '\n'))
	}
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err != nil {
		return simpler(err)
	}
	if info.Size()+int64(len(line))+1 > h.most { // and the end of the line
		return simpler(h.shorten())
	}
	return nil
}

// shorten keeps only the newest lines. They get a new file, so a crash can't take the old one away.
func (h *History) shorten() error {
	records, err := h.read()
	if err != nil {
		return err
	}
	var lines [][]byte
	size := int64(0)
	for _, r := range slices.Backward(records[max(0, len(records)-mostRecords):]) {
		line, err := json.Marshal(r)
		if err != nil {
			return err
		}
		if size += int64(len(line)) + 1; size > h.most/2 && len(lines) > 0 {
			break
		}
		lines = append(lines, line)
	}
	slices.Reverse(lines)
	f, err := os.CreateTemp(h.folder, "history-*.part")
	if err != nil {
		return err
	}
	_, err = f.Write(append(bytes.Join(lines, []byte("\n")), '\n'))
	if err == nil {
		err = f.Sync()
	}
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Rename(f.Name(), h.file())
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

// read gives all lines, the oldest first. It leaves out what nobody can read.
func (h *History) read() ([]Record, error) {
	f, err := os.Open(h.file())
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	const most = 8 * mostHistory
	if info.Size() > most { // the newest lines are at the end
		if _, err := f.Seek(-most, io.SeekEnd); err != nil {
			return nil, err
		}
	}
	data, err := io.ReadAll(io.LimitReader(f, most))
	if err != nil {
		return nil, err
	}
	var out []Record
	for line := range bytes.SplitSeq(data, []byte("\n")) {
		var r Record
		if json.Unmarshal(line, &r) == nil && r.What != "" && !r.Time.IsZero() {
			out = append(out, r)
		}
	}
	return out, nil
}

// List gives the newest lines first.
func (h *History) List() ([]Record, error) {
	if unlock, err := lock(context.Background(), h.folder, time.Second); err == nil {
		defer unlock()
	} // without the lock, the last line is maybe only half there, and List leaves it out
	records, err := h.read()
	slices.Reverse(records)
	return records[:min(len(records), mostRecords)], err
}

// Clear deletes the history. The files in the quarantine stay.
func (h *History) Clear() error {
	unlock, err := lock(context.Background(), h.folder, lockWait)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	defer unlock()
	if err := os.Remove(h.file()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

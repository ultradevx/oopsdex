package scan

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/guard"
)

// HistoryView is what the page History shows, as JSON.
type HistoryView struct {
	Week     string   `json:"week"` // the last seven days in some sentences
	Said     string   `json:"said"` // what the last click did, if the lists don't show it
	Kept     []Kept   `json:"kept"` // the quarantine
	Broken   []string `json:"broken"`
	Days     []Day    `json:"days"`
	More     int      `json:"more"` // how many lines aren't in Days
	Problems []string `json:"problems"`
}

// Kept is a file in the quarantine.
type Kept struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Why   string `json:"why"`
	Where string `json:"where"` // where it was
	When  string `json:"when"`
	Time  string `json:"time"` // the same for a table
	Ask   bool   `json:"ask"`  // the antivirus program warns about it, so the page asks before it comes back
}

// Day has the lines of one day.
type Day struct {
	Name string `json:"name"`
	Rows []Row  `json:"rows"`
}

// Row is one line of the history.
type Row struct {
	Time   string   `json:"time"`
	Mark   string   `json:"mark"` // see mark in page.js
	Name   string   `json:"name"`
	Where  string   `json:"where"` // or what happened with it
	Result string   `json:"result"`
	Text   string   `json:"text"` // all of it in one sentence
	More   []string `json:"more"` // what a scan found
}

// History gives the newest lines, at most this many.
func (s *Scan) History(most int) HistoryView {
	v := HistoryView{Kept: []Kept{}, Broken: []string{}, Days: []Day{}, Problems: []string{}}
	kept, broken, err := s.quarantine()
	if err != nil {
		v.Problems = append(v.Problems, "Oopsdex couldn't read the quarantine. "+s.line(sentence(err)))
	}
	for _, k := range kept {
		v.Kept = append(v.Kept, Kept{ID: k.ID, Name: s.o.Clean.Name(k.Name()), Why: s.line(k.Why), Where: s.o.Clean.Text(k.File), When: "Moved " + s.when(k.Moved) + ".", Time: s.clock(k.Moved), Ask: k.Result.Warned()})
	}
	for _, name := range broken {
		v.Broken = append(v.Broken, s.o.Clean.Text(name))
	}
	records, err := guard.OpenHistory(s.o.Data).List()
	if err != nil {
		v.Problems = append(v.Problems, "Oopsdex couldn't read its history. "+s.line(sentence(err)))
	}
	v.Week, _ = s.week(records, len(kept))
	v.More = max(0, len(records)-most)
	for n, r := range records[:len(records)-v.More] {
		day := s.day(r.Time)
		if days := len(v.Days); days == 0 || v.Days[days-1].Name != day {
			v.Days = append(v.Days, Day{Name: day})
		}
		last := &v.Days[len(v.Days)-1]
		row := s.row(r)
		if r.What == guard.WhatCode {
			s.codeRow(&row, r, records[n+1:])
		}
		last.Rows = append(last.Rows, row)
	}
	s.mu.Lock()
	v.Said = s.said
	s.mu.Unlock()
	return v
}

func (s *Scan) quarantine() (list []guard.Kept, broken []string, err error) {
	s.files.Lock()
	defer s.files.Unlock()
	q, err := guard.OpenQuarantine(s.o.Data)
	if err != nil {
		return nil, nil, err
	}
	return q.List()
}

func (s *Scan) day(t time.Time) string {
	now := s.now()
	t = t.In(now.Location())
	date := func(t time.Time) string { return t.Format(time.DateOnly) }
	switch date(t) {
	case date(now):
		return "Today"
	case date(now.AddDate(0, 0, -1)):
		return "Yesterday"
	}
	if t.Year() == now.Year() {
		return t.Format("Monday, 2 January")
	}
	return t.Format("Monday, 2 January 2006")
}

// isScan is also for the look at a new download.
func isScan(r guard.Record) bool { return r.What == guard.WhatScan || r.What == guard.WhatDownload }

// weekPause is between two looks whether it is time for the summary. The first one is also that late, so the summary
// never comes together with the start of the computer.
const weekPause = 10 * time.Minute

// WatchWeek shows the summary of the page History as a notice, once a week, if somebody wants it. It waits while a scan
// runs or while somebody has the window open.
func (s *Scan) WatchWeek() {
	for {
		time.Sleep(weekPause)
		s.mu.Lock()
		ended, busy := s.ended, s.running != nil
		s.mu.Unlock()
		if ended {
			return
		}
		if busy || s.o.Visible() || !s.o.WeekIsOver() {
			continue
		}
		records, err := guard.OpenHistory(s.o.Data).List()
		if err != nil {
			continue // the page History says that it can't read it
		}
		kept, _, _ := s.quarantine()
		text, looked := s.week(records, len(kept))
		if !looked {
			text = ""
		}
		s.o.SayWeek(text)
	}
}

// week counts what really happened. It never says that everything is fine. looked is false if there was no scan.
func (s *Scan) week(records []guard.Record, kept int) (text string, looked bool) {
	var quicks, chosen, downloads, found, tests, open, partly int
	from := s.now().AddDate(0, 0, -7)
	for _, r := range records {
		if !isScan(r) || r.Time.Before(from) {
			continue
		}
		switch {
		case r.What == guard.WhatDownload:
			downloads++
		case r.Place == "":
			quicks++
		default:
			chosen++
		}
		if r.Result == guard.TestFile {
			tests++
		} else {
			found += r.Findings
		}
		open += r.Open
		if r.Open == 0 && (r.Stopped || r.Result == guard.NotScanned) {
			partly++
		}
	}
	var places []string
	if quicks > 0 {
		places = append(places, "at this computer "+counted(quicks, "time", "times"))
	}
	if chosen > 0 {
		places = append(places, "at "+counted(chosen, "place that you chose", "places that you chose"))
	}
	if downloads > 0 {
		places = append(places, "at "+counted(downloads, "new download", "new downloads"))
	}
	var says []string
	say := func(format string, args ...any) { says = append(says, fmt.Sprintf(format, args...)) }
	switch n := len(places); {
	case n == 0:
		say("There was no scan in the last seven days.")
	case n == 1:
		say("In the last seven days, Oopsdex looked %s.", places[0])
	default:
		say("In the last seven days, Oopsdex looked %s and %s.", strings.Join(places[:n-1], ", "), places[n-1])
	}
	switch {
	case len(places) == 0:
	case found > 0:
		say("It found %s to look at.", counted(found, "thing", "things"))
	case tests > 0:
		say("It only found a harmless test file.")
	case open+partly == 0:
		say("It found nothing. New malware is often unknown for some days.")
	default:
		say("In what it could look at, it found nothing.")
	}
	if open > 0 {
		say("Nobody could look at %s.", counted(open, "file", "files"))
	}
	if partly > 0 {
		say("%s didn't look at everything.", counted(partly, "scan", "scans"))
	}
	if kept > 0 {
		say("%s in the quarantine.", counted(kept, "file is", "files are"))
	}
	return strings.Join(says, " "), len(places) > 0
}

func (s *Scan) row(r guard.Record) Row {
	row := Row{Time: r.Time.In(s.now().Location()).Format("15:04"), Mark: "wait", More: []string{}}
	name := s.o.Clean.Name(base(r.File))
	switch r.What {
	case guard.WhatScan, guard.WhatDownload:
		what := "Scan of this computer"
		row.Name, row.Where = "This computer", "Scan"
		if r.Place != "" {
			row.Name = s.o.Clean.Name(base(r.Place))
			what = "Scan of " + row.Name
		}
		if r.What == guard.WhatDownload {
			row.Where, what = "New download", "New download "+row.Name
		}
		outcome := ""
		row.Mark, outcome = outcomeOf(r)
		row.Text, row.Result = what+": "+outcome, upper(outcome)
		if r.Findings > 0 && r.What == guard.WhatScan && r.Result != guard.TestFile {
			row.Result = fmt.Sprintf("%d to look at", r.Findings)
		}
		for _, f := range r.Found {
			line := s.o.Clean.Cut(f.Title, mostTitle)
			if f.File != "" {
				line += ": " + s.o.Clean.Text(f.File)
			}
			row.More = append(row.More, line)
		}
		if n := r.Findings - len(r.Found); n > 0 && len(r.Found) > 0 {
			row.More = append(row.More, fmt.Sprintf("and %d more", n))
		}
	case guard.WhatMoved:
		row.Name, row.Where, row.Result = name, "Quarantine", "Moved into it"
		row.Text = name + " went into the quarantine"
	case guard.WhatRestored:
		row.Name, row.Where, row.Result = name, "Quarantine", "Back at its place"
		row.Text = name + " came back to its place"
	case guard.WhatDeleted:
		row.Name, row.Where, row.Result = name, "Quarantine", "Deleted for good"
		row.Text = name + " was deleted for good"
	case guard.WhatKnown:
		row.Name, row.Where, row.Result = name, "What you know", "You know it"
		row.Text = "You know " + name + " now, so Oopsdex doesn't show it again"
	default: // from a newer version
		row.Name, row.Result = name, s.line(string(r.What))
		row.Text = s.line(string(r.What) + " " + name)
	}
	return row
}

// codeRow is for a check of somebody's code. older are the lines before it, the newest first: they say whether the project
// has fewer problems now.
func (s *Scan) codeRow(row *Row, r guard.Record, older []guard.Record) {
	row.Name, row.Where = s.o.Clean.Name(base(r.Place)), "Your code"
	outcome := ""
	switch {
	case r.Findings > 0:
		row.Mark, outcome = "bad", counted(r.Findings, "possible problem", "possible problems")
	case r.Stopped:
	case r.Result == guard.NothingToScan:
		row.Mark, outcome = "wait", "there was no code that Oopsdex can read"
	case r.Result == guard.NotScanned:
		row.Mark, outcome = "ask", "nobody could read its code"
	case r.Open > 0:
		row.Mark, outcome = "ask", "no known problem in what Oopsdex could read"
	default:
		row.Mark, outcome = "ok", "no known problem"
	}
	if r.Stopped { // then nobody can compare it
		if outcome != "" {
			outcome += ", "
		} else {
			row.Mark = "ask"
		}
		outcome += "stopped before the end"
	}
	row.Result, row.Text = upper(outcome), "Check of "+row.Name+": "+outcome
	// Only two checks that really read the code can be compared. If this one could read less, fewer problems mean nothing.
	whole := func(c guard.Record) bool {
		return !c.Stopped && (c.Result == guard.Look || c.Result == guard.NothingFound)
	}
	before := slices.IndexFunc(older, func(o guard.Record) bool { return o.What == guard.WhatCode && o.Place == r.Place && whole(o) })
	if !whole(r) || before < 0 || r.Open > older[before].Open {
		return
	}
	switch more := r.Findings - older[before].Findings; {
	case more > 0:
		row.Text += fmt.Sprintf(", %d more than the last time", more)
	case more < 0:
		row.Text += fmt.Sprintf(", %d fewer than the last time", -more)
	case r.Findings > 0:
		row.Text += ", as many as the last time"
	}
}

func upper(text string) string {
	if text == "" {
		return ""
	}
	return strings.ToUpper(text[:1]) + text[1:]
}

// outcomeOf has other words and another mark for each result, like the page Scan.
func outcomeOf(r guard.Record) (mark, text string) {
	switch {
	case r.Result == guard.TestFile:
		return "wait", "it found a harmless test file"
	case r.Findings > 0 && r.What == guard.WhatDownload:
		return "bad", "look at it"
	case r.Findings > 0:
		return "bad", "it found " + counted(r.Findings, "thing", "things") + " to look at"
	case r.Stopped:
		return "ask", "stopped before the end"
	case r.Result == guard.NothingFound:
		return "ok", "nothing found"
	case r.Result == guard.NothingToScan:
		return "wait", "there was nothing to scan"
	case r.Antivirus == "":
		return "ask", "no antivirus program looked at it"
	case r.Open > 0:
		return "ask", "nobody could look at " + counted(r.Open, "file", "files")
	}
	return "ask", "nobody looked at everything"
}

// base is the name of a file for a path from any system.
func base(file string) string { return path.Base(strings.ReplaceAll(file, `\`, "/")) }

// inQuarantine finds a file by its ID. sure is the answer to the question of the page.
func (s *Scan) inQuarantine(id string) (guard.Kept, error) {
	list, _, err := s.quarantine()
	if err != nil {
		return guard.Kept{}, problemOf("Oopsdex couldn't read the quarantine.", err)
	}
	i := slices.IndexFunc(list, func(k guard.Kept) bool { return k.ID == id })
	if i < 0 {
		return guard.Kept{}, &watch.Problem{Says: "This file isn't in the quarantine any more."}
	}
	return list[i], nil
}

var errNotSure = &watch.Problem{Says: "Oopsdex needs a clear yes for this."}

// BringBack puts a file of the quarantine back to its place. If the antivirus program warns about it, somebody must be
// sure.
func (s *Scan) BringBack(id string, sure bool) error {
	k, err := s.inQuarantine(id)
	if err != nil {
		return err
	}
	if k.Result.Warned() && !sure {
		return errNotSure
	}
	defer s.o.Changed()
	back, err := s.restore(id)
	if err != nil {
		return err
	}
	s.say(strings.TrimSpace(s.o.Clean.Name(back.Name()) + " is back at its place. " + s.line(back.Note)))
	return nil
}

// Delete removes a file of the quarantine for good.
func (s *Scan) Delete(id string, sure bool) error {
	k, err := s.inQuarantine(id)
	if err != nil {
		return err
	}
	if !sure {
		return errNotSure
	}
	defer s.o.Changed()
	s.files.Lock()
	q, err := guard.OpenQuarantine(s.o.Data)
	if err == nil {
		err = q.Delete(context.Background(), id)
	}
	s.files.Unlock()
	if err != nil {
		return problemOf("Oopsdex couldn't delete the file.", err)
	}
	s.mu.Lock()
	s.found = slices.DeleteFunc(s.found, func(f *finding) bool { return f.kept != nil && f.kept.ID == id })
	s.mu.Unlock()
	s.say(s.o.Clean.Name(k.Name()) + " is deleted for good.")
	s.remember(k.Record(guard.WhatDeleted))
	return nil
}

// ClearHistory deletes all lines. The files in the quarantine stay.
func (s *Scan) ClearHistory(sure bool) error {
	if !sure {
		return errNotSure
	}
	defer s.o.Changed()
	s.files.Lock()
	err := guard.OpenHistory(s.o.Data).Clear()
	s.files.Unlock()
	if err != nil {
		return problemOf("Oopsdex couldn't delete its history.", err)
	}
	s.readLast()
	s.say("The history is deleted.")
	return nil
}

// Remember writes a line of another page into the history.
func (s *Scan) Remember(r guard.Record) { s.remember(r) }

// Knows writes into the history that somebody knows a program.
func (s *Scan) Knows(name string) {
	s.remember(guard.Record{What: guard.WhatKnown, Time: s.now().Round(0), File: name})
}

// say is a sentence for the page History, until the next one.
func (s *Scan) say(text string) {
	s.mu.Lock()
	s.said = text
	s.mu.Unlock()
}

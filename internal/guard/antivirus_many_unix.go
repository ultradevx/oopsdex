//go:build !windows

package guard

import (
	"bufio"
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const (
	clamUnread  = "ClamAV couldn't read this file."
	clamEnded   = "ClamAV ended before it was finished with this file."
	clamOne     = "ClamAV gave no answer about this file. Scan it alone."
	clamStopped = "ClamAV ended again and again, so Oopsdex didn't ask it about the rest. Scan these files alone."
	clamNoName  = "The name of this file is too long for ClamAV, or has a line break in it. Give it another name, and scan it again."

	// clamLongest is the longest path that ClamAV reads from a list. It cuts a longer one into two paths.
	clamLongest = 1000
	// clamAlone is how many files it is asked about one by one. Each time, it needs up to a minute to start.
	clamAlone = 10
)

// scanMany asks ClamAV about all files with one start. It gets their names as a list, and answers with a line for
// each of them. If it can choose, it takes clamscan, because only that can say that nothing was found.
func scanMany(ctx context.Context, q questions) {
	service, program := installed("clamdscan"), installed("clamscan")
	if service == "" && program == "" {
		for _, it := range q.items {
			if ctx.Err() == nil {
				q.answer(it, noClam())
			}
		}
		return
	}
	c := &clamList{ctx: ctx, q: q, left: map[*item]int{}, sum: map[*item]Scan{}}
	defer c.links.remove()
	var list []clamFile
	for _, it := range q.items {
		files, missed := it.listFiles()
		if len(files) == 0 {
			q.answer(it, missed)
			continue
		}
		c.left[it] = len(files)
		if missed.Problem != "" {
			c.sum[it] = missed
		}
		for _, file := range files {
			name, ok := c.links.name(file)
			if !ok {
				c.finish(clamFile{of: it}, Scan{By: clamName, Problem: clamNoName})
				continue
			}
			list = append(list, clamFile{name, file, it})
		}
	}
	if program != "" {
		list = c.ask(program, slices.Concat(clamLimits, []string{"--no-summary"}), list, false)
	}
	if service != "" {
		// Its word about malware counts, also if clamscan doesn't work here.
		list = c.ask(service, []string{"--fdpass", "--no-summary"}, list, true)
	}
	alone := 0
	for _, f := range list {
		switch {
		case ctx.Err() != nil:
			return
		case c.silent():
			c.finish(f, Scan{By: clamName, Problem: clamSilent, NoAntivirus: true})
		case f.of.app || alone == clamAlone:
			c.finish(f, Scan{By: clamName, Problem: clamOne})
		default:
			alone++
			q.now(f.shown)
			s := scan(ctx, f.name, f.of.info.Size())
			if s.silent() && s.NoAntivirus {
				s = Scan{By: clamName, Problem: clamOne} // it works, because it said something about others
			}
			c.finish(f, s)
		}
	}
}

// clamFile is one line in the list for ClamAV. An app has many files.
type clamFile struct {
	name  string // in the list
	shown string
	of    *item
}

// listFiles gives the files of an item for the list. missed has a Problem if some of them can't be on it.
func (it *item) listFiles() (files []string, missed Scan) {
	miss := func(problem string) { missed = Scan{By: clamName, Problem: problem} }
	if !it.app {
		if it.info.Size() > clamMost {
			miss(clamBig)
			return nil, missed
		}
		return []string{it.path()}, missed
	}
	err := filepath.WalkDir(it.file, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			miss("Oopsdex couldn't read everything in this app, so nobody looked at all of it.")
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if info, err := d.Info(); err == nil && info.Size() > clamMost {
			miss("A file in this app is too big for ClamAV.")
			return nil
		}
		files = append(files, name)
		return nil
	})
	if err == nil && len(files) == 0 && missed.Problem == "" {
		miss("There is no file in this app that ClamAV can look at.")
	}
	return files, missed
}

type clamList struct {
	ctx    context.Context
	q      questions
	left   map[*item]int  // how many files of an item have no answer yet
	sum    map[*item]Scan // the answers about the others
	links  clamLinks
	worked bool // it gave an answer about at least one file
	failed bool // it gave none, not even about a file that is surely fine
}

// silent says whether ClamAV works at all. To be sure, it gets one more file, which can't be the reason.
func (c *clamList) silent() bool { return c.failed && !c.worked }

func (c *clamList) probe(program string, options []string) {
	if c.worked || c.ctx.Err() != nil {
		return
	}
	c.failed = true
	f, err := os.CreateTemp("", "oopsdex-*.txt")
	if err != nil {
		return
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString("Oopsdex asks whether ClamAV works.\n")
	if errors.Join(err, f.Close()) != nil {
		return
	}
	out, code, err := askFor(c.ctx, c.q.limit, program, append(slices.Clone(options), f.Name())...)
	c.worked = err == nil && code == 0 || strings.Contains(string(out), f.Name()+": OK")
}

func (c *clamList) finish(f clamFile, s Scan) {
	if before, ok := c.sum[f.of]; ok {
		s = before.and(s)
	}
	c.worked = c.worked || !s.silent()
	if c.left[f.of]--; c.left[f.of] > 0 {
		c.sum[f.of] = s
		return
	}
	delete(c.sum, f.of)
	c.q.answer(f.of, s)
}

const (
	// mostUseless is how often ClamAV may end without an answer one time after another, even if it works for other files.
	mostUseless = 20
	// mostSlow is the same if it needs too long.
	mostSlow = 5
)

// ask gives a list to ClamAV, and gives back the files that got no answer. If ClamAV ends in the middle, or needs
// too long, the file that it looked at is the reason: it goes on with the ones after that.
func (c *clamList) ask(program string, options []string, list []clamFile, service bool) (unanswered []clamFile) {
	useless, slow := 0, 0 // how often it ended without one answer
	for len(list) > 0 && c.ctx.Err() == nil {
		c.q.starts(clamName, list[0].of.file)
		r := clamReader{list: list, at: map[string]int{}, next: -1, open: -1, service: service, clam: c}
		var names strings.Builder
		for i, f := range list {
			r.at[f.name] = i
			names.WriteString(f.name + "\n")
		}
		_, err := askLines(c.ctx, c.q.limit, program, append(slices.Clone(options), "--file-list=/dev/stdin"), names.String(), r.line)
		found := r.open >= 0 // it wrote about this file already, so no other one is the reason
		r.close()
		if c.ctx.Err() != nil {
			return nil
		}
		if err == nil {
			if r.next < 0 {
				c.probe(program, options)
			}
			return append(unanswered, r.unanswered(len(list))...)
		}
		if r.next < 0 {
			useless++
		} else {
			useless, slow = 0, 0
		}
		if errors.Is(err, errTooLong) { // these need minutes
			slow++
		}
		if useless == 3 || useless == 2 && slow == 2 {
			if c.probe(program, options); c.silent() {
				return append(unanswered, list...)
			}
		}
		if useless == mostUseless || slow == mostSlow {
			for _, f := range list {
				c.finish(f, Scan{By: clamName, Problem: clamStopped})
			}
			return unanswered
		}
		at := r.next + 1
		unanswered = append(unanswered, r.unanswered(at)...)
		if at < len(list) && !found {
			s := Scan{By: clamName, Problem: clamEnded}
			if errors.Is(err, errTooLong) {
				s = notLooked(clamName, err)
			}
			c.finish(list[at], s)
			at++
		}
		list = list[min(at, len(list)):]
	}
	return unanswered
}

// clamReader reads the lines of ClamAV, like "/home/sara/setup.exe: OK". A name in the list has no line break, so
// it can't look like a line about another file.
type clamReader struct {
	list    []clamFile
	at      map[string]int
	next    int // the last one with an answer
	open    int // the one that it writes about now. A file can have several lines
	said    Scan
	left    bool // it left out a part of this file
	done    map[int]bool
	service bool
	clam    *clamList
}

func (r *clamReader) line(text string) {
	i := strings.LastIndex(text, ": ")
	if i < 0 {
		return
	}
	n, ok := r.at[text[:i]]
	if !ok || r.done[n] {
		return
	}
	if n != r.open {
		r.close()
		r.open, r.said, r.left = n, Scan{By: clamName}, false
	}
	said := text[i+2:]
	if name, found := strings.CutSuffix(said, " FOUND"); found {
		r.left = r.said.clam(name) || r.left
	} else if said == "OK" || said == "Empty file" {
		r.said.Looked = true
		r.close()
	} // everything else is an error. After a limit, it also writes one
}

// close ends the file that ClamAV wrote about.
func (r *clamReader) close() {
	if r.open < 0 {
		return
	}
	s := r.said
	switch {
	case len(s.Threats) > 0:
		s.Looked, s.Found = true, true
	case r.left:
		s.Looked, s.Partly, s.Problem = false, true, clamLeft
	case r.service && (s.Looked || s.Locked):
		s.Looked, s.Partly, s.Problem = false, true, clamService
	case s.Locked:
		s.Looked = true
	case !s.Looked:
		s.Problem = clamUnread
	}
	if r.done == nil {
		r.done = map[int]bool{}
	}
	n := r.open
	r.done[n], r.next, r.open = true, max(r.next, n), -1
	r.clam.finish(r.list[n], s)
	if n+1 < len(r.list) {
		r.clam.q.now(r.list[n+1].shown)
	}
}

func (r *clamReader) unanswered(end int) (out []clamFile) {
	for i, f := range r.list[:min(end, len(r.list))] {
		if !r.done[i] {
			out = append(out, f)
		}
	}
	return out
}

var errEnded = errors.New("ended in the middle")

// askLines runs a program and gives each line at once, while the program still works. limit is for the time
// between two lines. Without a shell, like ask.
func askLines(ctx context.Context, limit time.Duration, program string, args []string, input string, line func(string)) (code int, err error) {
	limited, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	cmd := exec.CommandContext(limited, program, args...)
	cmd.Stdin = strings.NewReader(input)
	cmd.WaitDelay = 5 * time.Second
	out, err := cmd.StdoutPipe()
	if err != nil {
		return 0, err
	}
	if err := cmd.Start(); err != nil {
		return 0, err
	}
	lines := make(chan string)
	go func() {
		defer close(lines)
		for r := bufio.NewReader(out); ; {
			text, err := r.ReadString('\n')
			if text != "" {
				select {
				case lines <- strings.TrimRight(text, "\r\n"):
				case <-limited.Done():
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	for open := true; open; {
		select {
		case text, ok := <-lines:
			if open = ok; ok {
				line(text)
				timer.Reset(limit) // the time that line needed doesn't count
			}
		case <-timer.C:
			cancel(errTooLong)
			open = false
		case <-limited.Done():
			open = false
		}
	}
	err = cmd.Wait()
	if limited.Err() != nil {
		return 0, context.Cause(limited)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		if exit.ExitCode() < 0 {
			return 0, errEnded
		}
		return exit.ExitCode(), nil
	}
	return 0, err
}

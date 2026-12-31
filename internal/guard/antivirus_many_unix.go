//go:build !windows

package guard

import (
	"bufio"
	"context"
	"errors"
	"io/fs"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
)

const (
	clamUnread = "ClamAV couldn't read this file."
	clamEnded  = "ClamAV ended before it was finished with this file."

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
	var list []clamFile
	var alone []*item
	for _, it := range q.items {
		files, ok := listFiles(it)
		switch {
		case !it.app && it.info.Size() > clamMost:
			q.answer(it, Scan{By: clamName, Problem: clamBig})
		case !ok:
			alone = append(alone, it)
		default:
			c.left[it] = len(files)
			for _, f := range files {
				list = append(list, clamFile{f, it})
			}
		}
	}
	if program != "" {
		list = c.ask(program, slices.Concat(clamLimits, []string{"--no-summary"}), list, false)
	}
	if service != "" {
		// Its word about malware counts, also if clamscan doesn't work here.
		list = c.ask(service, []string{"--fdpass", "--no-summary"}, list, true)
	}
	for _, f := range list {
		if len(alone) == 0 || alone[len(alone)-1] != f.of {
			alone = append(alone, f.of)
		}
	}
	for i, it := range alone {
		switch {
		case ctx.Err() != nil:
			return
		case i >= clamAlone || c.silent:
			q.answer(it, Scan{By: clamName, Problem: clamSilent, NoAntivirus: true})
		default:
			q.now(it.file)
			q.answer(it, scan(ctx, it.file, it.info.Size()))
		}
	}
}

// clamFile is one line in the list for ClamAV. An app has many files.
type clamFile struct {
	name string
	of   *item
}

// listFiles gives the files of an item for the list. ok is false if ClamAV would read their names in another way.
func listFiles(it *item) (files []string, ok bool) {
	fine := func(name string) bool {
		return len(name) < clamLongest && !strings.ContainsFunc(name, unicode.IsControl)
	}
	if !it.app {
		return []string{it.file}, fine(it.file)
	}
	ok = true
	filepath.WalkDir(it.file, func(name string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			files = append(files, name)
			ok = ok && fine(name)
		}
		return nil // it only leaves out what it can't read
	})
	return files, ok && len(files) > 0
}

type clamList struct {
	ctx    context.Context
	q      questions
	left   map[*item]int  // how many files of an item have no answer yet
	sum    map[*item]Scan // the answers about the others
	silent bool           // it answered nothing at all
}

func (c *clamList) finish(f clamFile, s Scan) {
	if before, ok := c.sum[f.of]; ok {
		s = before.and(s)
	}
	if c.left[f.of]--; c.left[f.of] > 0 {
		c.sum[f.of] = s
		return
	}
	delete(c.sum, f.of)
	c.q.answer(f.of, s)
}

// ask gives a list to ClamAV, and gives back the files that got no answer. If ClamAV ends in the middle, or needs
// too long, the file that it looked at is the reason: it goes on with the ones after that.
func (c *clamList) ask(program string, options []string, list []clamFile, service bool) (unanswered []clamFile) {
	for useless := 0; len(list) > 0 && c.ctx.Err() == nil; {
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
		silent := r.next < 0
		if err == nil {
			c.silent = silent
			return append(unanswered, r.unanswered(len(list))...)
		}
		if silent {
			useless++
		} else {
			useless = 0
		}
		if useless == 3 || useless == 2 && errors.Is(err, errTooLong) { // these need minutes
			c.silent = true
			return append(unanswered, list...)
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
		r.clam.q.now(r.list[n+1].name)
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

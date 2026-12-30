package check

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"runtime"
	"slices"
	"sync"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/project"
)

// History looks for passwords and keys in every version of every file in the commits of a project,
// and says which commit brought them in. Each password or key comes once for each check, however
// many commits and files have it. All other checks only matter for the code of today.
//
// It also reads files that Git ignores now. If they are in a commit, other people have them.
func History(root string, exclude project.Exclude, checks []handbook.Check) (Report, error) {
	uses := map[string][]int{} // the name of a file → the checks that read it
	use := func(name string) []int {
		list, ok := uses[name]
		if !ok {
			for i := range checks {
				if checks[i].IsSecret() && checks[i].Reads(name) {
					list = append(list, i)
				}
			}
			uses[name] = list
		}
		return list
	}
	history, err := project.ReadHistory(root, exclude, func(name string) bool { return len(use(name)) > 0 })
	if err != nil {
		return Report{}, err
	}

	// Many versions have the same content, for example after a folder got another name. It is only
	// read again if other checks look at it.
	type source struct{ id, use string }
	sources := map[source]int{}
	var ids []string
	var readers [][]int
	of := make([]int, len(history.Versions)) // a version → its content
	files := map[string]bool{}
	for i, v := range history.Versions {
		s := source{v.ID, fmt.Sprint(use(v.Name))}
		n, ok := sources[s]
		if !ok {
			n = len(ids)
			sources[s] = n
			ids, readers = append(ids, v.ID), append(readers, use(v.Name))
		}
		of[i] = n
		files[v.Name] = true
	}
	names := make([]string, len(ids)) // the first one, to know what a comment is
	for i, v := range slices.Backward(history.Versions) {
		names[of[i]] = v.Name
	}

	type job struct {
		i    int
		text []byte
	}
	jobs := make(chan job, runtime.GOMAXPROCS(0))
	found := make([][]secret, len(ids))
	var workers sync.WaitGroup
	for range cap(jobs) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for j := range jobs {
				found[j.i] = secretsIn(names[j.i], j.text, readers[j.i], checks)
			}
		}()
	}
	missing, err := history.Read(ids, func(i int, text []byte) { jobs <- job{i, text} })
	close(jobs)
	workers.Wait()
	if err != nil {
		return Report{}, err
	}

	report := Report{Commits: history.Commits, Versions: len(history.Versions), Shallow: history.Shallow, Others: len(files)}
	lost := map[int]bool{}
	for _, i := range missing {
		lost[i] = true
	}
	// Nobody can change an old commit. So the mark "oopsdex:ignore" in one version of a file also
	// counts for the others. In another file, the same password can still be a real one.
	type place struct {
		check int
		file  string
		value value
	}
	fine := map[place]bool{}
	for i, v := range history.Versions {
		if lost[of[i]] && !slices.Contains(report.Unread, v.Name) {
			report.Unread = append(report.Unread, v.Name)
		}
		for _, s := range found[of[i]] {
			for _, value := range s.values {
				if s.ignored {
					fine[place{s.Check, v.Name, value}] = true
				}
			}
		}
	}
	places := make([][]Place, len(checks))
	known := map[place]bool{}
	for i, v := range history.Versions {
		for _, s := range found[of[i]] {
			isNew := false
			for _, value := range s.values {
				if s.ignored || fine[place{s.Check, v.Name, value}] || known[place{check: s.Check, value: value}] {
					continue
				}
				known[place{check: s.Check, value: value}] = true
				isNew = true
			}
			if isNew {
				places[s.Check] = append(places[s.Check], Place{File: v.Name, Line: s.Line, Text: s.Text, Commit: v.Commit, Date: v.Date, OrOlder: v.OrOlder})
			}
		}
	}
	for i := range checks {
		if len(places[i]) > 0 {
			report.Findings = append(report.Findings, Finding{Check: &checks[i], Places: places[i]})
		}
	}
	return report, nil
}

// value stands for a password or key, so that the real ones aren't kept.
type value [sha256.Size]byte

// secret is a line with passwords or keys.
type secret struct {
	hit
	values  []value
	ignored bool // somebody wrote that it is fine
}

// secretsIn finds the lines with a password or key in a file. use are the checks that read it.
func secretsIn(name string, content []byte, use []int, checks []handbook.Check) []secret {
	if bytes.IndexByte(content, 0) < 0 { // a text in UTF-16 has zeros, and other bytes than the words
		var may []int
		for _, i := range use {
			if checks[i].MayFind(content) {
				may = append(may, i)
			}
		}
		if use = may; len(use) == 0 {
			return nil
		}
	}
	var list []secret
	look := func(line project.Line, ignored bool) {
		for _, i := range use {
			if !checks[i].Finds(line.Text) {
				continue
			}
			s := secret{hit: hit{Check: i, Line: line.Number}, ignored: ignored}
			if !ignored {
				s.Text = logs.Excerpt([]byte(hideSecrets(string(bytes.TrimSpace(line.Text)), checks)))
			}
			texts := privateKeys(line)
			if len(texts) == 0 {
				texts = checks[i].Secrets(string(line.Text))
			}
			if len(texts) == 0 {
				texts = []string{string(line.Text)} // twice in the report is better than never
			}
			for _, text := range texts {
				s.values = append(s.values, sha256.Sum256([]byte(text)))
			}
			list = append(list, s)
		}
	}
	project.LinesWithIgnored(name, content, func(l project.Line) { look(l, false) }, func(l project.Line) { look(l, true) })
	return list
}

// privateKeys returns the private keys that start in this line, each one up to its last line. All
// first lines are the same, so only the rest says which key it is.
func privateKeys(line project.Line) []string {
	var keys []string
	_, rest, found := bytes.Cut(line.Text, []byte("-----BEGIN "))
	for ; found; _, rest, found = bytes.Cut(rest, []byte("-----BEGIN ")) {
		key, _, ends := bytes.Cut(rest, []byte("-----END"))
		if !ends {
			below := line.Whole
			for range line.Number {
				_, below, _ = bytes.Cut(below, []byte("\n"))
			}
			below, _, _ = bytes.Cut(below, []byte("-----END"))
			key = slices.Concat(key, below[:min(len(below), 1<<14)])
		}
		keys = append(keys, string(key))
	}
	return keys
}

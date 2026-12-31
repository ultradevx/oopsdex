package guard

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Microsoft Defender takes one file or one folder at a time. For each start, it needs a second or more, so for
// many files, it is faster to ask about their folder. But a folder can also have large files that nobody asked
// about. These numbers only have to be roughly right: one start takes as long as to look at 100 more files or at
// 300 MB more.
const (
	costOfFile = 0.01
	costOfByte = 1.0 / (300 << 20)

	// defenderTogether is how many files are asked about at the same time.
	defenderTogether = 3
	// defenderAlone is how many files of a folder are asked about one by one if the answer about the folder
	// wasn't enough.
	defenderAlone = 300
)

const defenderUnclear = "Microsoft Defender found something in this folder, but didn't say in which file. Scan this file alone."

// question is one start of Microsoft Defender: for a folder with several items, or for one item.
type question struct {
	folder *tree // nil for one item
	items  []*item
}

// plan says how to ask about the items of a folder. cost is the cheapest way.
func (t *tree) plan() (out []question, cost float64) {
	out, cost, _, _, _ = t.planned()
	return out, cost
}

func (t *tree) planned() (out []question, cost float64, files int, bytes int64, apart bool) {
	files, bytes, apart = t.files, t.bytes, t.apart
	var items []*item
	for _, it := range t.items {
		if it.left || it.done {
			continue
		}
		items = append(items, it)
		out = append(out, question{items: []*item{it}})
		cost += 1 + float64(it.info.Size())*costOfByte
	}
	for _, f := range t.folders {
		inside, more, n, size, other := f.planned()
		for _, q := range inside {
			items = append(items, q.items...)
		}
		out, cost, files, bytes, apart = append(out, inside...), cost+more, files+n, bytes+size, apart || other
	}
	if whole := 1 + float64(files)*costOfFile + float64(bytes)*costOfByte; !apart && len(items) > 1 && whole < cost {
		return []question{{t, items}}, whole, files, bytes, apart
	}
	return out, cost, files, bytes, apart
}

// defenderAsks asks Microsoft Defender about many files. It is separate from Windows, so the tests run everywhere.
type defenderAsks struct {
	questions
	one    func(ctx context.Context, file string, size int64) Scan
	folder func(ctx context.Context, folder string, limit time.Duration) (out []byte, code int, err error)

	worked bool // it gave an answer about at least one file
	failed int
	off    *Scan // it gives no answers, so nobody has to ask again
}

func (d *defenderAsks) run(ctx context.Context) {
	inTree := map[*item]bool{}
	var plans []question
	for _, t := range d.trees {
		plan, _ := t.plan()
		for _, q := range plan {
			for _, it := range q.items {
				inTree[it] = true
			}
		}
		plans = append(plans, plan...)
	}
	var alone []*item
	for _, it := range d.items {
		if !inTree[it] {
			alone = append(alone, it)
		}
	}
	d.each(ctx, alone)
	for len(plans) > 0 && ctx.Err() == nil {
		if q := plans[0]; q.folder != nil {
			d.whole(ctx, q)
			plans = plans[1:]
			continue
		}
		n := slices.IndexFunc(plans, func(q question) bool { return q.folder != nil })
		if n < 0 {
			n = len(plans)
		}
		var single []*item
		for _, q := range plans[:n] {
			single = append(single, q.items...)
		}
		d.each(ctx, single)
		plans = plans[n:]
	}
}

// each asks about files one by one, some at the same time. It gives back how many had malware.
func (d *defenderAsks) each(ctx context.Context, items []*item) (found int) {
	type result struct {
		it *item
		s  Scan
	}
	var again []*item
	take := func(r result, last bool) {
		switch {
		case !r.s.silent():
			d.worked, d.failed = true, 0
			if r.s.Found {
				found++
			}
		case last:
		case d.worked: // maybe it only didn't like several questions at the same time
			again = append(again, r.it)
			return
		default:
			if d.failed++; d.failed >= defenderTogether && d.off == nil {
				d.off = &r.s
			}
		}
		d.answer(r.it, r.s)
	}
	results := make(chan result)
	var busy sync.WaitGroup
	running := 0
	for _, it := range items {
		if ctx.Err() != nil {
			break
		}
		if d.off != nil {
			d.answer(it, *d.off)
			continue
		}
		if running == defenderTogether {
			take(<-results, false)
			running--
		}
		d.now(it.file)
		running++
		busy.Go(func() { results <- result{it, d.one(ctx, it.file, it.info.Size())} })
	}
	for ; running > 0; running-- {
		if r := <-results; ctx.Err() == nil {
			take(r, false)
		}
	}
	busy.Wait()
	for _, it := range again {
		if ctx.Err() != nil {
			break
		}
		take(result{it, d.one(ctx, it.file, it.info.Size())}, true)
	}
	return found
}

// whole asks about a folder. If the answer has a name of a file in it, it asks about this file alone: only then,
// the answer is surely about it. A name in an archive could look like one of another file.
func (d *defenderAsks) whole(ctx context.Context, q question) {
	if d.off != nil {
		d.each(ctx, q.items)
		return
	}
	var bytes int64
	for _, it := range q.items {
		bytes += it.info.Size()
	}
	limit := scanLimit + time.Duration(len(q.items))*100*time.Millisecond + time.Duration(bytes/(10<<20))*time.Second
	d.starts(defenderName, q.folder.folder)
	out, code, err := d.folder(ctx, q.folder.folder, limit)
	if ctx.Err() != nil {
		return
	}
	s := readDefender(out, code, q.folder.folder)
	switch {
	case err != nil || s.silent():
		d.parts(ctx, q)
		return
	case !s.Found:
		d.worked = true
		for _, it := range q.items {
			d.answer(it, Scan{By: defenderName, Looked: true})
		}
		return
	}
	d.worked = true
	names, sure := readDefenderFiles(out, q.folder.folder)
	at := map[string]*item{}
	for _, it := range q.items {
		at[strings.ToLower(it.file)] = it
	}
	var named, odd, rest []*item
	unknown := 0 // names that belong to no file
	for _, name := range names {
		it := at[strings.ToLower(name)]
		if it == nil {
			it = q.app(name)
		}
		if it == nil {
			it = d.extra(name)
		}
		if it == nil {
			unknown++
		} else if !slices.Contains(named, it) {
			named = append(named, it)
		}
	}
	for _, it := range q.items {
		switch {
		case slices.Contains(named, it):
		case strings.ContainsFunc(it.file[len(q.folder.folder):], func(r rune) bool { return r > unicode.MaxASCII }):
			odd = append(odd, it) // it can't print such a name, or prints it in another way
		default:
			rest = append(rest, it)
		}
	}
	d.each(ctx, named)
	if len(odd) > defenderAlone {
		odd, rest, sure = odd[:defenderAlone], append(odd[defenderAlone:], rest...), false
	}
	hidden := d.each(ctx, odd)
	if sure && hidden >= unknown || len(names) == 0 && hidden > 0 {
		for _, it := range rest {
			if ctx.Err() == nil {
				d.answer(it, Scan{By: defenderName, Looked: true})
			}
		}
		return
	}
	d.some(ctx, rest, Scan{By: defenderName, Problem: defenderUnclear})
}

// app gives the app that a file is in.
func (q question) app(name string) *item {
	for _, it := range q.items {
		if n := len(it.file); it.app && len(name) > n && strings.EqualFold(name[:n], it.file) && os.IsPathSeparator(name[n]) {
			return it
		}
	}
	return nil
}

// parts asks about smaller parts of a folder, after there was no answer about all of it. Then one file is slow or
// strange, and the others don't have to wait for it.
func (d *defenderAsks) parts(ctx context.Context, q question) {
	var direct []*item
	inside := map[*item]bool{}
	for _, f := range q.folder.folders {
		plan, _ := f.plan()
		for _, p := range plan {
			for _, it := range p.items {
				inside[it] = true
			}
			if p.folder != nil && d.off == nil && ctx.Err() == nil {
				d.whole(ctx, p)
			} else {
				direct = append(direct, p.items...)
			}
		}
	}
	for _, it := range q.items {
		if !inside[it] {
			direct = append(direct, it)
		}
	}
	d.some(ctx, direct, Scan{By: defenderName, Problem: "Microsoft Defender gave no answer about this folder, and it has too many files to ask about each of them."})
}

// some asks about files one by one, but not about too many. The others get the answer other.
func (d *defenderAsks) some(ctx context.Context, items []*item, other Scan) {
	n := min(len(items), defenderAlone)
	d.each(ctx, items[:n])
	for _, it := range items[n:] {
		if ctx.Err() == nil {
			d.answer(it, other)
		}
	}
}

// readDefenderFiles reads which files Microsoft Defender names in its answer about a folder:
//
//	Threat                  : Virus:DOS/EICAR_Test_File
//	Resources               : 2 total
//	    file                : C:\Users\Sara\Downloads\archive.zip->inside.com
//	    containerfile       : C:\Users\Sara\Downloads\archive.zip
//
// sure is false if it found something that it doesn't name.
func readDefenderFiles(out []byte, folder string) (files []string, sure bool) {
	sure = true
	count, threats, named := 0, 0, true
	folder = strings.TrimRight(folder, `\/`)
	for line := range strings.Lines(strings.ReplaceAll(string(out), "\x00", "")) {
		line = strings.TrimRight(line, "\r\n")
		words := strings.Fields(line)
		if len(words) < 2 {
			continue
		}
		if line[0] != ' ' {
			if before, after, ok := strings.Cut(line, folder); ok && count == 0 {
				count, _ = strconv.Atoi(defenderCount.FindString(before + after))
			} else if !strings.Contains(line, `\`) && defenderThreat.MatchString(words[len(words)-1]) {
				sure = sure && named // the one before had no file
				threats, named = threats+1, false
			}
			continue
		}
		_, path, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		path, _, _ = strings.Cut(path, "->")
		if len(path) <= len(folder) || !strings.EqualFold(path[:len(folder)], folder) || !os.IsPathSeparator(path[len(folder)]) {
			continue
		}
		named = true
		if path = filepath.Clean(path); !slices.Contains(files, path) {
			files = append(files, path)
		}
	}
	return files, sure && named && threats > 0 && threats >= count
}

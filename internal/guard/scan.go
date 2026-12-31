package guard

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// ScanOptions is what a scan needs to know.
type ScanOptions struct {
	Families []handbook.Family
	Signs    []handbook.Sign
	Known    *Known         // what somebody knows already. nil if nothing
	Home     string         // the folder of the user, with the extensions of the editors
	Progress func(Progress) // nil if nobody wants to know
}

// Progress is where a scan is. A scan tells it about ten times a second, and each time a part begins or ends.
type Progress struct {
	Parts   []Part // all parts of the scan, also the ones that come later
	Now     int    // the part that Oopsdex looks at, as a place in Parts
	File    string // the file or folder that it looks at. "" if it still looks for files
	Waiting string // the antivirus program that Oopsdex waits for, like "Microsoft Defender". This can take minutes
}

// QuickScan looks at the places where malware mostly is: the programs that start by themselves and the ones that
// run, the programs and archives in the downloads and on the desktop, and the extensions of the editors. It asks
// the antivirus program of this computer about the files. It only reads.
//
// The scan ends soon after somebody stops ctx. Then the report has everything until there.
func QuickScan(ctx context.Context, o ScanOptions) Report {
	return thisScanner().quick(ctx, o)
}

// ScanPlace looks at a file or a folder with everything in it. An error is only for a place that isn't there or
// that nobody can read.
func ScanPlace(ctx context.Context, place string, o ScanOptions) (Report, error) {
	return thisScanner().place(ctx, place, o)
}

// scanner is what only this computer can answer. Tests have their own one.
type scanner struct {
	system
	many    func(ctx context.Context, q questions)
	starts  func() (list []Start, unread []string)
	running func() (list []process, unread []string)
	folders func() (downloads, desktop string)
	disks   func() disks
}

func thisScanner() scanner {
	return scanner{system: thisSystem(), many: scanMany, starts: Starts, running: running, folders: userFolders, disks: disksNow}
}

const (
	// ownLimit is how long Oopsdex itself looks at one file.
	ownLimit = 2 * time.Minute
	// afterStop is how long a scan waits for a disk after somebody stopped it.
	afterStop = time.Second
	// progressPause is the time between two reports of the progress.
	progressPause = 100 * time.Millisecond
)

// job is one scan while it works.
type job struct {
	scanner
	ctx    context.Context
	o      ScanOptions
	report Report
	where  disks

	items    []*item
	at       map[string]*item
	trees    []*tree
	startsOf map[*item][]Start   // which starts have this file
	strange  map[*item][]Finding // why they are strange
	single   bool                // somebody chose one file. Then every warning counts, like in Examine

	noAntivirus bool // for one file or more

	now  int
	last time.Time
}

func (s scanner) job(ctx context.Context, o ScanOptions, parts ...PartID) *job {
	j := &job{scanner: s, ctx: ctx, o: o, where: s.disks(), at: map[string]*item{}, startsOf: map[*item][]Start{}, strange: map[*item][]Finding{}}
	j.report.Started = time.Now()
	for _, id := range parts {
		j.report.Parts = append(j.report.Parts, Part{ID: id, Title: partTexts[id].title})
	}
	return j
}

func (s scanner) quick(ctx context.Context, o ScanOptions) Report {
	j := s.job(ctx, o, PartStarts, PartRunning, PartDownloads, PartDesktop, PartExtensions)
	j.findStarts(0)
	j.findRunning(1)
	downloads, desktop := s.folders()
	j.findFiles(2, downloads)
	if desktop != downloads {
		j.findFiles(3, desktop)
	}
	j.findExtensions(4)
	return j.finish()
}

func (s scanner) place(ctx context.Context, place string, o ScanOptions) (Report, error) {
	place, err := filepath.Abs(place)
	if err != nil {
		return Report{}, err
	}
	root, err := realFile(place)
	if err != nil {
		return Report{}, err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return Report{}, err
	}
	j := s.job(ctx, o, PartChosen)
	j.report.Place = place
	part := &j.report.Parts[0]
	part.Folders = []string{root}
	alone := func(why Reason, text string) {
		part.Total, part.Done = 1, 1
		part.miss(why, text, root)
	}
	switch why := j.where.of(root); {
	case why == ReasonSpecial:
		alone(why, "")
	case cloudOnly(info):
		alone(ReasonCloud, "")
	case info.IsDir() && !isApp(root):
		// Somebody chose this folder, so it may be on another computer. But no other one in it.
		if dir, err := os.Open(root); err != nil {
			return Report{}, err
		} else {
			dir.Close()
		}
		j.walk(0, root, info, nil, mostFiles)
	case !info.IsDir() && !normalFile(info):
		alone(ReasonSpecial, "")
	case info.Size() == 0 && !info.IsDir():
		alone(ReasonUnreadable, emptyFile)
	default:
		j.single = true
		j.add(0, &item{file: root, named: place, info: info, app: info.IsDir()})
	}
	return j.finish(), nil
}

// tell gives the progress. Without now, it leaves out some, because nobody can read that fast.
func (j *job) tell(file, waiting string, now bool) {
	if j.o.Progress == nil || !now && time.Since(j.last) < progressPause {
		return
	}
	j.last = time.Now()
	j.o.Progress(Progress{Parts: copyParts(j.report.Parts), Now: j.now, File: file, Waiting: waiting})
}

// copyParts lets the receiver keep the parts while the scan goes on.
func copyParts(parts []Part) []Part {
	parts = slices.Clone(parts)
	for i := range parts {
		parts[i].Missed = slices.Clone(parts[i].Missed)
	}
	return parts
}

// add puts a file on the list. If it is there already, it only counts in one more part.
func (j *job) add(part int, it *item) *item {
	if known := j.at[it.file]; known != nil {
		it.left = true // nobody has to ask about the same file twice
		it = known
	} else {
		j.at[it.file] = it
		j.items = append(j.items, it)
	}
	if !slices.Contains(it.in, part) {
		it.in = append(it.in, part)
		j.report.Parts[part].Total++
	}
	return it
}

// addProgram puts the file of a program on the list, if it is on this computer. It says why not.
func (j *job) addProgram(part int, file string) (*item, Reason) {
	if why := j.where.of(file); why != "" {
		return nil, why
	}
	type answer struct {
		file string
		info fs.FileInfo
	}
	a, err := patiently(j.ctx, ownLimit, func() (answer, error) {
		real, err := realFile(file)
		if err != nil {
			return answer{}, err
		}
		if why := j.where.of(real); why != "" {
			return answer{}, reasonError(why)
		}
		info, err := os.Lstat(real)
		return answer{real, info}, err
	})
	var why reasonError
	switch {
	case errors.As(err, &why):
		return nil, Reason(why)
	case errors.Is(err, fs.ErrNotExist):
		return nil, ReasonNoFile
	case err != nil:
		return nil, reasonOf(err)
	case !normalFile(a.info):
		return nil, ReasonSpecial
	case cloudOnly(a.info):
		return nil, ReasonCloud
	case a.info.Size() == 0:
		return nil, ReasonNoFile
	}
	return j.add(part, &item{file: a.file, info: a.info}), ""
}

// reasonError carries a reason as an error.
type reasonError Reason

func (r reasonError) Error() string { return string(r) }

// reasonOf says why nobody could look at a file.
func reasonOf(err error) Reason {
	switch {
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return ReasonStopped
	case errors.Is(err, errTooLong):
		return ReasonSlow
	case errors.Is(err, fs.ErrPermission):
		return ReasonPermission
	case errors.Is(err, fs.ErrNotExist):
		return ReasonGone
	case errors.Is(err, errChanged):
		return ReasonChanged
	}
	return ReasonUnreadable
}

func (j *job) begin(part int) *Part {
	j.now = part
	j.tell("", "", true)
	return &j.report.Parts[part]
}

// findStarts looks at the commands that start by themselves, and puts their files on the list.
func (j *job) findStarts(n int) {
	part := j.begin(n)
	type answer struct {
		list   []Start
		unread []string
	}
	a, err := patiently(j.ctx, ownLimit, func() (answer, error) {
		list, unread := j.scanner.starts()
		return answer{list, unread}, nil
	})
	if err != nil {
		part.miss(reasonOf(err), "", "")
		return
	}
	part.Unread = a.unread
	for _, s := range a.list {
		var strange []Finding
		for _, f := range s.Judge(j.o.Signs) {
			if j.o.Known != nil && j.o.Known.Has(f) {
				j.report.Known++
			} else {
				strange = append(strange, f)
			}
		}
		var it *item
		for i, file := range commandFiles(s) {
			added, why := j.addProgram(n, file)
			switch {
			case added != nil:
				if it == nil {
					it = added
				}
				j.startsOf[added] = append(j.startsOf[added], s)
			case i == 0: // the others are only words that look like a file
				part.Total++
				part.Done++
				part.miss(why, "", file)
			}
		}
		switch {
		case len(strange) == 0:
		case it != nil:
			j.strange[it] = append(j.strange[it], strange...)
		default:
			part.Look++
			j.report.Findings = append(j.report.Findings, Found{Parts: []PartID{PartStarts}, Starts: []Start{s}, Reasons: strange})
		}
	}
}

// commandFiles gives the program of a command, and the files that it gets: for "python3 /home/sara/a.py", the
// script is more interesting than Python.
func commandFiles(s Start) (files []string) {
	if s.Program != "" {
		program := s.Program
		if !filepath.IsAbs(program) && !strings.ContainsAny(program, `/\`) {
			if found, err := exec.LookPath(program); err == nil && filepath.IsAbs(found) {
				program = found
			}
		}
		files = append(files, program)
	}
	parts := words(s.Command)
	if runtime.GOOS == "windows" {
		parts = windowsWords(s.Command)
	}
	for _, w := range parts {
		if filepath.IsAbs(w) && !slices.Contains(files, w) && startsByName(w) {
			files = append(files, w)
		}
	}
	return files
}

// findRunning puts the files of the running programs on the list.
func (j *job) findRunning(n int) {
	part := j.begin(n)
	type answer struct {
		list   []process
		unread []string
	}
	a, err := patiently(j.ctx, ownLimit, func() (answer, error) {
		list, unread := j.scanner.running()
		return answer{list, unread}, nil
	})
	if err != nil {
		part.miss(reasonOf(err), "", "")
		return
	}
	part.Unread = a.unread
	seen := map[string]bool{}
	for _, p := range a.list {
		if seen[p.file] {
			continue
		}
		seen[p.file] = true
		if p.why == "" {
			_, p.why = j.addProgram(n, p.file)
		}
		if p.why != "" {
			part.Total++
			part.Done++
			part.miss(p.why, "", p.file)
		}
	}
}

// findFiles puts the programs and archives of a folder on the list.
func (j *job) findFiles(n int, folder string) {
	part := j.begin(n)
	if folder == "" {
		return
	}
	part.Folders = []string{folder}
	if why := j.where.of(folder); why != "" {
		part.miss(why, "", folder)
		return
	}
	type answer struct {
		root string
		info fs.FileInfo
	}
	a, err := patiently(j.ctx, ownLimit, func() (answer, error) {
		root, err := realFile(folder)
		if err != nil {
			return answer{}, err
		}
		info, err := os.Lstat(root)
		return answer{root, info}, err
	})
	switch {
	case errors.Is(err, fs.ErrNotExist): // not everybody has a desktop
	case err != nil:
		part.miss(reasonOf(err), "", folder)
	case j.where.of(a.root) != "":
		part.miss(j.where.of(a.root), "", folder)
	case a.info.IsDir():
		part.Folders = []string{a.root}
		j.walk(n, a.root, a.info, (*walker).canStart, mostQuick)
	}
}

// walk looks for files in a folder while it tells how many it found.
func (j *job) walk(n int, root string, info fs.FileInfo, wants func(*walker, string) bool, most int) {
	part := j.begin(n)
	w := &walker{ctx: j.ctx, disks: j.where, open: j.system.open, depth: map[*item]int{}}
	if wants != nil {
		w.wants = func(file string) bool { return wants(w, file) }
	}
	done := make(chan *tree, 1)
	go func() {
		t := w.folder(root, info, 0)
		w.limit(most)
		done <- t
	}()
	before := part.Total
	beat := time.NewTicker(progressPause)
	defer beat.Stop()
	stopped := j.ctx.Done()
	var late <-chan time.Time
	for {
		select {
		case t := <-done:
			part.Total = before
			part.Missed = append(part.Missed, w.part.Missed...)
			for _, it := range w.all {
				j.add(n, it)
			}
			j.trees = append(j.trees, t)
			return
		case <-beat.C:
			part.Total = before + int(w.count.Load())
			j.tell("", "", true)
		case <-stopped:
			stopped, late = nil, time.After(afterStop)
		case <-late: // the disk doesn't answer. Nobody touches what the walker has any more
			part.Total = before
			part.miss(ReasonStopped, "", root)
			return
		}
	}
}

// findExtensions looks at the extensions of the editors.
func (j *job) findExtensions(n int) {
	part := j.begin(n)
	if j.o.Home == "" {
		return
	}
	list := Extensions(j.o.Home)
	part.Total, part.Done = len(list), len(list)
	for _, e := range list {
		if e.FromFile {
			part.Look++
			j.report.Extensions = append(j.report.Extensions, e)
		}
	}
}

// finish asks the antivirus program about all files on the list, looks at each one, and ends the report.
func (j *job) finish() Report {
	for i := range j.report.Parts {
		p := &j.report.Parts[i]
		p.Ready = p.Done == p.Total
	}
	if len(j.items) > 0 && j.ctx.Err() == nil {
		j.now = j.items[0].in[0]
		j.tell("", "", true)
		j.many(j.ctx, questions{items: j.items, trees: j.trees, limit: scanLimit, starts: j.waits, now: j.looksAt, answer: j.answer, extra: j.extra})
	}
	j.report.Stopped = j.ctx.Err() != nil
	j.report.NoAntivirus = j.noAntivirus && j.report.Antivirus == ""
	for _, it := range j.items {
		if it.done {
			continue
		}
		for _, n := range it.in {
			if part := &j.report.Parts[n]; j.report.Stopped {
				part.miss(ReasonStopped, "", it.file)
			} else {
				part.miss(ReasonAntivirus, "The antivirus program gave no answer.", it.file)
			}
		}
	}
	for i := range j.report.Parts {
		j.report.Parts[i].Ready = true
	}
	sortFindings(j.report.Findings)
	j.report.Ended = time.Now()
	j.tell("", "", true)
	return j.report
}

func (j *job) waits(by, what string) {
	j.goTo(what)
	j.tell(what, by, true)
}

func (j *job) looksAt(file string) {
	j.goTo(file)
	j.tell(file, "", false)
}

// goTo changes to the part that has a file or a folder.
func (j *job) goTo(file string) {
	if it := j.at[file]; it != nil {
		j.now = it.in[0]
	} else if n := j.partOf(file); n >= 0 {
		j.now = n
	}
}

// partOf gives the part that looks into the folder of a file, or -1.
func (j *job) partOf(file string) int {
	return slices.IndexFunc(j.report.Parts, func(p Part) bool {
		return slices.ContainsFunc(p.Folders, func(f string) bool {
			return file == f || strings.HasPrefix(file, strings.TrimRight(f, `\/`)+string(filepath.Separator))
		})
	})
}

// extra puts a file on the list that the scan had left out, but the antivirus program knows as malware.
func (j *job) extra(file string) *item {
	info, err := os.Lstat(file)
	n := j.partOf(file)
	if err != nil || n < 0 || !normalFile(info) || cloudOnly(info) {
		return nil
	}
	return j.add(n, &item{file: file, info: info})
}

// answer gets what the antivirus program says about a file, and adds what Oopsdex sees itself.
func (j *job) answer(it *item, s Scan) {
	if it.done || j.ctx.Err() != nil {
		return
	}
	j.looksAt(it.file)
	if !s.silent() {
		j.report.Antivirus = s.By
	}
	j.noAntivirus = j.noAntivirus || s.NoAntivirus
	p, err := j.look(it, s)
	if err != nil && j.ctx.Err() != nil {
		return // it isn't finished
	}
	it.done = true
	reasons := j.strange[it]
	finding := err == nil && (p.Result() == Malware || p.Result() == Look) || len(reasons) > 0
	if finding {
		f := Found{Starts: j.startsOf[it], Reasons: reasons}
		if err == nil {
			f.Program = &p
			f.Weak = len(reasons) == 0 && p.Result() == Look && len(p.Warnings) == 1 && p.Warnings[0].ID == unsignedDownload
		}
		for _, n := range it.in {
			f.Parts = append(f.Parts, j.report.Parts[n].ID)
		}
		j.report.Findings = append(j.report.Findings, f)
	}
	ready := false
	for _, n := range it.in {
		part := &j.report.Parts[n]
		part.Done++
		switch {
		case err != nil:
			part.miss(reasonOf(err), "", it.file)
		case p.Gone && !p.Scan.Found:
			part.miss(ReasonGone, p.Scan.Problem, it.file)
		case p.Scan.Looked:
			part.Scanned++
		case p.Scan.Partly:
			part.miss(ReasonPartly, p.Scan.Problem, it.file)
		case p.Scan.Problem == clamBig:
			part.miss(ReasonBig, "", it.file)
		default:
			part.miss(ReasonAntivirus, p.Scan.Problem, it.file)
		}
		if err == nil && slices.ContainsFunc(p.Unread, func(u string) bool { return u == unreadArchive || u == unreadList || u == unreadBigList }) {
			part.miss(ReasonClosed, "", it.file)
		}
		switch {
		case !finding:
		case err == nil && p.Result() == Malware:
			part.Malware++
		default:
			part.Look++
		}
		if part.Done == part.Total {
			part.Ready, ready = true, true
		}
	}
	if ready {
		j.tell(it.file, "", true)
	}
}

// look is Examine with the answer that the antivirus program gave already. At first, it doesn't read the whole
// file: only if there is something to show, somebody needs its SHA-256.
func (j *job) look(it *item, s Scan) (Program, error) {
	name := it.file
	if it.named != "" {
		name = it.named
	}
	examine := func(light bool) (Program, error) {
		sys := j.system
		sys.light = light
		sys.scan = func(context.Context, string, int64) Scan {
			own := s
			own.Threats = slices.Clone(s.Threats)
			return own
		}
		if open := sys.open; !it.app {
			sys.open = func(file string) (*os.File, error) { return openSame(open, file, it.info) }
		}
		return patiently(j.ctx, ownLimit, func() (Program, error) {
			return sys.examine(j.ctx, name, j.o.Families, j.o.Signs)
		})
	}
	if j.single {
		return examine(false)
	}
	p, err := examine(true)
	if err == nil && (p.Result() == Malware || p.Result() == Look || len(j.strange[it]) > 0) {
		if whole, err := examine(false); err == nil {
			return whole, nil
		}
	}
	if err != nil && s.Found && j.ctx.Err() == nil {
		// Oopsdex can't read it, but the antivirus program knows it. That is more important.
		for i := range s.Threats {
			s.Threats[i].Family = handbook.FamilyFor(j.o.Families, s.Threats[i].Name)
		}
		p = Program{File: it.file, Name: filepath.Base(it.file), Size: it.info.Size(), Kind: KindOther, Scan: s, Gone: errors.Is(err, fs.ErrNotExist),
			Unread: []string{"Oopsdex couldn't read this file itself, so there is no SHA-256."}}
		return p, nil
	}
	return p, err
}

// openSame opens a file only if it is still the one that the scan found. Somebody could have put a link in its place.
func openSame(open func(string) (*os.File, error), file string, was fs.FileInfo) (*os.File, error) {
	f, err := open(file)
	if err != nil {
		return nil, err
	}
	now, err := f.Stat()
	if err == nil && (!os.SameFile(was, now) || was.Size() != now.Size() || !was.ModTime().Equal(now.ModTime())) {
		err = errChanged
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// patiently waits for f, but not longer than limit, and not much longer than until somebody stops the scan. A disk
// that doesn't answer can keep f for ever: then it goes on alone, and nobody gets its answer.
func patiently[T any](ctx context.Context, limit time.Duration, f func() (T, error)) (T, error) {
	type answer struct {
		value T
		err   error
	}
	done := make(chan answer, 1)
	go func() {
		value, err := f()
		done <- answer{value, err}
	}()
	var nothing T
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case a := <-done:
		return a.value, a.err
	case <-timer.C:
		return nothing, errTooLong
	case <-ctx.Done():
	}
	select {
	case a := <-done:
		return a.value, a.err
	case <-time.After(afterStop):
		return nothing, ctx.Err()
	}
}

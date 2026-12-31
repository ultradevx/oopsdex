package guard

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Downloads notices when a new program or archive has arrived in a folder. It only looks at what is directly in
// the folder, and it reads a file only once, to see what it is.
type Downloads struct {
	folder string
	files  map[string]*arrival // nil until the first look
	parts  map[string]*arrival // what browsers still write, like "a.exe.part"
	open   func(file string) (*os.File, error)
	// written says whether a program writes to a file.
	written func(file string) bool

	changed time.Time // when the folder changed before the last list of it
	listed  time.Time
	waits   bool      // something is there that maybe isn't complete
	missing time.Time // the first look, if the folder wasn't there. What is older than that isn't new
}

// arrival is one version of a file.
type arrival struct {
	size   int64
	time   time.Time // when somebody changed it for the last time
	since  time.Time // when Oopsdex saw this version for the first time
	inside int64     // how large an app is, which is a folder
	told   bool
	gone   time.Time // when it wasn't there any more. Zero while it is there
}

const (
	// restPause is how long a download must not grow. Then it is complete.
	restPause = time.Second
	// listPause is the longest time between two lists of the folder. A file can change without a change of its folder.
	listPause = time.Minute
	// mostWait is how long a file can be in use before Oopsdex gives it anyway.
	mostWait = time.Hour
	// goneFor is how long Oopsdex remembers a file that isn't there any more. If the same one comes back, for example
	// from the quarantine, it isn't a new download.
	goneFor = 7 * 24 * time.Hour
	// partPause is how long a part of a download counts after its last change. A stopped download can leave it there for ever.
	partPause = time.Minute
	// lookLimit is how long the disk may need for one answer.
	lookLimit = 30 * time.Second
)

// ErrFarDownloads says that the downloads are on another computer. Oopsdex doesn't look there all day, because
// that would send something over the network again and again.
var ErrFarDownloads = errors.New("the folder for downloads is on another computer in the network, so Oopsdex doesn't watch it")

// ErrSlowDownloads says that the disk with the downloads doesn't answer, like a broken one.
var ErrSlowDownloads = errors.New("the disk with the folder for downloads doesn't answer, so Oopsdex can't watch it")

// partEndings are what browsers and other programs add to the name of a file until it is complete.
var partEndings = strings.Fields("crdownload part partial download downloading tmp temp opdownload aria2 !ut bc! filepart unconfirmed dltmp")

// DownloadsFolder is where the browsers of this user put their downloads. "" if nobody knows it.
func DownloadsFolder() string {
	downloads, _ := userFolders()
	return downloads
}

// NewDownloads watches a folder. What is there at the first look isn't new.
func NewDownloads(folder string) *Downloads {
	return &Downloads{folder: folder, open: os.Open, written: isWritten}
}

// Watch looks again and again, and gives each new file once. Every few seconds is often enough, and a look
// at a folder where nothing changed costs almost nothing. It ends when somebody stops ctx, or when nobody can read
// the folder any more: the error says why, see Look. After that, another Watch goes on where this one ended.
func (d *Downloads) Watch(ctx context.Context, every time.Duration, found func(file string)) error {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		files, err := d.Look(ctx)
		for _, file := range files {
			found(file)
		}
		if err != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

// Look gives the programs and archives that are new and complete. A file is only complete when it was the same in two
// looks, so it needs at least two calls. The errors that somebody can do something about are ErrFarDownloads,
// ErrSlowDownloads and ErrMacPrivacy.
func (d *Downloads) Look(ctx context.Context) ([]string, error) {
	return d.look(ctx, time.Now(), disksNow)
}

// download is a file directly in the folder, or a macOS app.
type download struct {
	name string
	info fs.FileInfo
	app  bool
}

func (d *Downloads) look(ctx context.Context, now time.Time, disks func() disks) ([]string, error) {
	type place struct {
		root    string
		changed time.Time
	}
	at, err := patiently(ctx, lookLimit, func() (place, error) {
		root, err := disks().follow(d.folder) // each time, because the folder can become a link to another place
		if err != nil {
			return place{}, err
		}
		info, err := os.Stat(root)
		if err != nil {
			return place{}, err
		}
		return place{root, info.ModTime()}, nil
	})
	if errors.Is(err, fs.ErrNotExist) { // some browsers make it for the first download
		if d.files == nil {
			// The clock of a disk is a few milliseconds late, so a file that comes right now gets an earlier time.
			d.files, d.missing = map[string]*arrival{}, now.Add(-15*time.Millisecond)
		}
		return nil, nil
	} else if err != nil {
		return nil, watchError(err)
	}
	if d.files != nil && !d.waits && at.changed.Equal(d.changed) && now.Sub(d.listed) < listPause {
		return nil, nil
	}
	list, err := patiently(ctx, lookLimit, func() ([]download, error) { return listDownloads(at.root) })
	if err != nil {
		return nil, watchError(err)
	}
	d.changed, d.listed = at.changed, now
	if now.Sub(at.changed) < 3*time.Second {
		d.changed = time.Time{} // some disks only count whole seconds, so there could be more in the same one
	}
	if d.files == nil {
		d.start(list, now, time.Time{})
		return nil, nil
	}
	if !d.missing.IsZero() { // the folder is there now, maybe with old files from another disk
		d.start(list, now, d.missing)
		d.missing = time.Time{}
	}
	return d.compare(ctx, list, now)
}

func watchError(err error) error {
	switch why := reasonOf(err); {
	case why == ReasonNetwork:
		return ErrFarDownloads
	case why == ReasonSlow:
		return ErrSlowDownloads
	case macPrivacy(runtime.GOOS, err):
		return ErrMacPrivacy
	}
	return err
}

func listDownloads(folder string) (out []download, err error) {
	entries, err := os.ReadDir(folder)
	for _, e := range entries {
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, download{e.Name(), info, info.IsDir() && isApp(filepath.Join(folder, e.Name()))})
	}
	return out, err
}

// start remembers what is there already, if it is older than until. All of it, if until is zero.
func (d *Downloads) start(list []download, now, until time.Time) {
	if d.files == nil {
		d.files = map[string]*arrival{}
	}
	for _, l := range list {
		if d.complete(l, now) && (until.IsZero() || arrived(l.info).Before(until) && l.info.ModTime().Before(until)) {
			d.files[l.name] = &arrival{size: l.info.Size(), time: l.info.ModTime(), since: now, told: true}
		}
	}
}

func (d *Downloads) compare(ctx context.Context, list []download, now time.Time) (out []string, err error) {
	names := map[string]bool{}
	parts := map[string]*arrival{}
	for _, l := range list {
		names[l.name] = true
		if slices.Contains(partEndings, ending(l.name)) {
			a := d.parts[l.name]
			if a == nil || a.size != l.info.Size() || !a.time.Equal(l.info.ModTime()) {
				a = &arrival{size: l.info.Size(), time: l.info.ModTime(), since: now}
			}
			parts[l.name] = a
		}
	}
	d.parts = parts
	d.waits = false
	for _, l := range list {
		if !d.complete(l, now) {
			continue
		}
		file, a := filepath.Join(d.folder, l.name), d.files[l.name]
		if a == nil || !a.time.Equal(l.info.ModTime()) || !l.app && a.size != l.info.Size() {
			a = &arrival{size: l.info.Size(), time: l.info.ModTime(), since: now, inside: -1}
			d.files[l.name] = a
		}
		a.gone = time.Time{}
		if a.told {
			continue
		}
		if !d.rests(ctx, file, l, a, now) {
			d.waits = true
			continue
		}
		if err := ctx.Err(); err != nil {
			d.waits = true
			return out, err
		}
		a.told = true
		if l.app || (&walker{ctx: ctx, open: d.open}).canStart(file) {
			out = append(out, file)
		}
	}
	for name, a := range d.files {
		switch {
		case names[name]:
		case a.gone.IsZero():
			a.gone = now
		case now.Sub(a.gone) > goneFor:
			delete(d.files, name)
		}
	}
	slices.Sort(out)
	return out, nil
}

// complete gives false for what is no download, or surely not a whole one.
func (d *Downloads) complete(l download, now time.Time) bool {
	switch {
	case slices.Contains(partEndings, ending(l.name)), cloudOnly(l.info), l.info.IsDir() && !l.app, !l.info.IsDir() && !normalFile(l.info):
		return false
	case !l.app && l.info.Size() == 0: // many downloads begin like this, and what comes then doesn't change the folder
		d.waits = d.waits || now.Sub(l.info.ModTime()) < mostWait
		return false
	}
	return true
}

// hasPart says whether a browser still writes next to a file: Firefox makes "a.exe" and "a.exe.part".
func (d *Downloads) hasPart(name string, now time.Time) bool {
	return slices.ContainsFunc(partEndings, func(end string) bool {
		part := d.parts[name+"."+end]
		return part != nil && now.Sub(part.since) < partPause
	})
}

// rests says whether a file is the same for a while, and no program writes to it.
func (d *Downloads) rests(ctx context.Context, file string, l download, a *arrival, now time.Time) bool {
	if l.app {
		inside, stop := context.WithTimeout(ctx, 5*time.Second)
		defer stop()
		size, err := patiently(inside, lookLimit, func() (int64, error) { return sizeOf(inside, file) })
		if err == nil && size != a.inside {
			a.inside, a.since = size, now
		}
	}
	switch rested := now.Sub(a.since); {
	case rested < 0: // somebody changed the clock
		a.since = now
		return false
	case rested < restPause:
		return false
	case rested > mostWait:
		return true
	case d.hasPart(l.name, now):
		return false
	}
	if l.app {
		return true
	}
	written, err := patiently(ctx, headLimit, func() (bool, error) { return d.written(file), nil })
	return err == nil && !written
}

package guard

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Downloads notices when a new program or archive has arrived in a folder. It only looks at what is directly in
// the folder, and it reads a file only once, to see what it is.
type Downloads struct {
	folder string
	files  map[string]*arrival // nil until the first look
	open   func(file string) (*os.File, error)

	changed time.Time // when the folder changed before the last list of it
	listed  time.Time
	waits   bool // something is there that maybe isn't complete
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
)

// ErrFarDownloads says that the downloads are on another computer. Oopsdex doesn't look there all day, because
// that would send something over the network again and again.
var ErrFarDownloads = errors.New("the folder for downloads is on another computer in the network, so Oopsdex doesn't watch it")

// partEndings are what browsers and other programs add to the name of a file until it is complete.
var partEndings = strings.Fields("crdownload part partial download downloading tmp temp opdownload aria2 !ut bc! filepart unconfirmed dltmp")

// DownloadsFolder is where the browsers of this user put their downloads. "" if nobody knows it.
func DownloadsFolder() string {
	downloads, _ := userFolders()
	return downloads
}

// NewDownloads watches a folder. What is there at the first look isn't new.
func NewDownloads(folder string) *Downloads {
	return &Downloads{folder: folder, open: os.Open}
}

// Watch looks again and again, and gives each new file once. Every few seconds is often enough, and a look
// at a folder where nothing changed costs almost nothing. It ends when somebody stops ctx, or when nobody can read
// the folder any more. After that, another Watch goes on where this one ended.
func (d *Downloads) Watch(ctx context.Context, every time.Duration, found func(file string)) error {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		files, err := d.Look()
		if err != nil {
			return err
		}
		for _, file := range files {
			found(file)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-tick.C:
		}
	}
}

// Look gives the programs and archives that are new and complete. A file is only complete when it was the same in two
// looks, so it needs at least two calls.
func (d *Downloads) Look() ([]string, error) {
	return d.look(time.Now(), disksNow)
}

func (d *Downloads) look(now time.Time, disks func() disks) ([]string, error) {
	if d.files == nil && disks().of(d.folder) != "" {
		return nil, ErrFarDownloads
	}
	info, err := os.Stat(d.folder)
	if errors.Is(err, fs.ErrNotExist) { // some browsers make it for the first download
		d.start(nil, now)
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	changed := info.ModTime()
	if d.files != nil && !d.waits && changed.Equal(d.changed) && now.Sub(d.listed) < listPause {
		return nil, nil
	}
	entries, err := os.ReadDir(d.folder)
	if err != nil {
		return nil, err
	}
	d.changed, d.listed = changed, now
	if now.Sub(changed) < 3*time.Second {
		d.changed = time.Time{} // some disks only count whole seconds, so there could be more in the same one
	}
	if d.files == nil {
		d.start(entries, now)
		return nil, nil
	}
	return d.compare(entries, now), nil
}

// start remembers what is there already.
func (d *Downloads) start(entries []fs.DirEntry, now time.Time) {
	if d.files != nil {
		return
	}
	d.files = map[string]*arrival{}
	for _, e := range entries {
		if info := d.complete(e, now); info != nil {
			d.files[e.Name()] = &arrival{size: info.Size(), time: info.ModTime(), since: now, told: true}
		}
	}
}

func (d *Downloads) compare(entries []fs.DirEntry, now time.Time) (out []string) {
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name()] = true
	}
	d.waits = false
	for _, e := range entries {
		info := d.complete(e, now)
		if info == nil {
			continue
		}
		file, a := filepath.Join(d.folder, e.Name()), d.files[e.Name()]
		if a == nil || !a.time.Equal(info.ModTime()) || !info.IsDir() && a.size != info.Size() {
			a = &arrival{size: info.Size(), time: info.ModTime(), since: now, inside: -1}
			d.files[e.Name()] = a
		}
		a.gone = time.Time{}
		if a.told {
			continue
		}
		if !d.rests(file, info, a, now) || hasPart(e.Name(), names) {
			d.waits = true
			continue
		}
		a.told = true
		if info.IsDir() || (&walker{open: d.open}).canStart(file) {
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
	return out
}

// complete gives nil for what is no download, or not a whole one.
func (d *Downloads) complete(e fs.DirEntry, now time.Time) fs.FileInfo {
	if slices.Contains(partEndings, ending(e.Name())) {
		return nil
	}
	info, err := e.Info()
	switch {
	case err != nil || cloudOnly(info):
		return nil
	case info.IsDir():
		if !isApp(filepath.Join(d.folder, e.Name())) {
			return nil
		}
	case !normalFile(info):
		return nil
	case info.Size() == 0: // many downloads begin like this, and what comes then doesn't change the folder
		d.waits = d.waits || now.Sub(info.ModTime()) < mostWait
		return nil
	}
	return info
}

// hasPart says whether a browser still writes next to a file: Firefox makes "a.exe" and "a.exe.part".
func hasPart(name string, names map[string]bool) bool {
	return slices.ContainsFunc(partEndings, func(end string) bool { return names[name+"."+end] })
}

// rests says whether a file is the same for a while, and no program writes to it.
func (d *Downloads) rests(file string, info fs.FileInfo, a *arrival, now time.Time) bool {
	if info.IsDir() {
		ctx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		if size, err := sizeOf(ctx, file); err == nil && size != a.inside {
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
	}
	return info.IsDir() || !isWritten(file)
}

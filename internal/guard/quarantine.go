package guard

import (
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

// Quarantine is a folder for files that somebody moved away. A file can't start there, and it can come back.
// Nothing gets there by itself: each file needs its own call of Move.
type Quarantine struct {
	folder string
	step   func(name string) // for the tests, which look at what a crash would leave behind
}

// Kept is a file in the quarantine.
type Kept struct {
	ID       string      `json:"id"`
	File     string      `json:"file"` // where it was, as a whole path
	Size     int64       `json:"size"`
	SHA256   string      `json:"sha256"`
	Moved    time.Time   `json:"moved"`
	Modified time.Time   `json:"modified"` // when somebody changed the file for the last time
	Mode     fs.FileMode `json:"mode"`     // its rights
	Origin   Origin      `json:"origin"`

	Result  Result   `json:"result"` // what Examine said
	Why     string   `json:"why"`    // in one sentence
	Threats []string `json:"threats,omitempty"`
	Family  string   `json:"family,omitempty"` // the ID in the handbook, like "malware/stealer/lumma-stealer"

	// Running is only set by Move. The program can't start again, but it still runs until somebody ends it.
	Running bool `json:"-"`
}

// Name is the name that the file had.
func (k Kept) Name() string { return filepath.Base(k.File) }

// Do says what to do after the file was moved away, as a numbered list.
func (k Kept) Do() string {
	var steps []string
	if k.Running {
		steps = append(steps, "It still runs. Save your work, and start the computer again. After that, it can't start any more.")
	}
	if k.Result == Malware {
		steps = append(steps, doOpened, doScanAll, "An antivirus program can be wrong too. If you think so, ask the maker of the program before you bring the file back.")
	} else {
		steps = append(steps, "If you need the file and know where it came from, you can bring it back. Otherwise, leave it there: nothing can start there.")
	}
	return numbered(steps)
}

// These are the errors that somebody can do something about.
var (
	ErrFileChanged = errors.New("the file isn't the same any more as when Oopsdex looked at it, so it stays where it is. Look at it again first")
	ErrFileInUse   = errors.New("a program is using the file right now, so Windows doesn't let anybody move it. End the program, or start the computer again, and try once more")
	ErrSystemFile  = errors.New("this file belongs to the system. Without it, the computer maybe doesn't start any more, so Oopsdex doesn't move it. Your antivirus program can repair it")
	ErrOwnFile     = errors.New("this file belongs to Oopsdex itself")
	ErrIsApp       = errors.New("an app is a folder with many files, and Oopsdex can only move one file. Put the app in the trash yourself")
	ErrNoSpace     = errors.New("the disk is full. Nothing was moved or changed")
	ErrNoRight     = errors.New("your account has no right to move this file. An administrator can do it")
	ErrPlaceTaken  = errors.New("there is another file with this name at the old place now. Oopsdex never overwrites a file, so give that one another name first")
	ErrNotKept     = errors.New("there is no such file in the quarantine")
	ErrUnread      = errors.New("nobody could read this file, so Oopsdex can't move it safely. Your antivirus program already stops it")
)

// OpenQuarantine opens the quarantine in a folder like the one of DataFolder. If something went wrong in the middle
// of a move before, like a power cut, it puts that in order: the file is then either at its place or in the quarantine.
func OpenQuarantine(folder string) (*Quarantine, error) {
	q := &Quarantine{folder: filepath.Join(folder, "quarantine"), step: func(string) {}}
	if err := ownFolder(folder); err != nil {
		return nil, err
	}
	if err := ownFolder(q.folder); err != nil {
		return nil, err
	}
	unlock, err := lock(context.Background(), q.folder, 0)
	if err != nil {
		return q, nil // another Oopsdex works there, and puts it in order itself
	}
	defer unlock()
	q.repair()
	return q, nil
}

// The name of a file in the quarantine is its ID, and an ending that says how far it is.
const (
	endPart = ".part" // Oopsdex still writes it. The real file is at its place
	endCopy = ".copy" // it is complete, but the real file is maybe still at its place
	endKept = ".kept" // it is only here
	endBack = ".back" // it is on its way back, and maybe there already
)

func (q *Quarantine) path(id, end string) string { return filepath.Join(q.folder, id+end) }

// CanMove says why the quarantine would never take this file, or nil. It only goes by what Examine said, and touches
// nothing. Move can still fail, like on a full disk.
func (p Program) CanMove() error {
	switch {
	case p.Main != "":
		return ErrIsApp
	case p.Gone:
		return fmt.Errorf("%s: %w", p.File, fs.ErrNotExist)
	case p.SHA256 == "":
		return ErrUnread
	case !filepath.IsAbs(p.File):
		return fmt.Errorf("%s isn't a whole path", p.File)
	case isSystemFile(runtime.GOOS, p.File, os.Getenv("SYSTEMROOT")):
		return ErrSystemFile
	}
	return nil
}

// Move takes one file away. It needs what Examine said about it: if the file has changed since then, it stays.
func (q *Quarantine) Move(ctx context.Context, p Program) (Kept, error) {
	if err := p.CanMove(); err != nil {
		return Kept{}, err
	}
	if isOwnFile(p.File, filepath.Dir(q.folder)) {
		return Kept{}, ErrOwnFile
	}
	unlock, err := lock(ctx, q.folder, lockWait)
	if err != nil {
		return Kept{}, err
	}
	defer unlock()
	q.repair()

	folder, name := filepath.Split(p.File)
	place, err := openPlace(folder)
	if err != nil {
		return Kept{}, simpler(err)
	}
	defer place.Close()
	info, err := place.Lstat(name)
	if err != nil {
		return Kept{}, simpler(err)
	}
	if !normalFile(info) {
		return Kept{}, ErrFileChanged // a link is here now
	}
	k := keptFile{Kept: about(p, info), Marks: readMarks(p.File)}
	if k.ID, err = q.newID(); err != nil {
		return Kept{}, err
	}
	was, err := q.copyIn(ctx, place, name, k)
	if err == nil {
		err = os.Rename(q.path(k.ID, endPart), q.path(k.ID, endCopy))
	}
	if err != nil {
		os.Remove(q.path(k.ID, endPart))
		return Kept{}, simpler(err)
	}
	syncFolder(q.folder)
	q.step("copied")

	k.Running = runsNow(p.File)
	now, err := place.Lstat(name)
	if err == nil && !sameFile(was, now) {
		err = ErrFileChanged
	}
	if err == nil {
		err = place.Remove(name)
	}
	if k.Running && runtime.GOOS == "windows" && errors.Is(err, fs.ErrPermission) {
		err = ErrFileInUse // Windows says it like this about a program that runs
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) { // if it is gone, this is the only copy
		os.Remove(q.path(k.ID, endCopy)) // the file is still at its place
		return Kept{}, simpler(err)
	}
	syncFolder(folder)
	q.step("removed")
	os.Rename(q.path(k.ID, endCopy), q.path(k.ID, endKept)) // if this fails, repair does it
	syncFolder(q.folder)
	return k.Kept, nil
}

// copyIn writes the file into the quarantine, and reads the copy again to be sure.
func (q *Quarantine) copyIn(ctx context.Context, place *os.Root, name string, k keptFile) (was fs.FileInfo, err error) {
	f, err := place.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if was, err = f.Stat(); err != nil {
		return nil, err
	}
	if !normalFile(was) {
		return nil, ErrFileChanged
	}
	q.step("start")
	sum, err := writeKept(ctx, q.path(k.ID, endPart), k, f)
	if err != nil {
		return nil, err
	}
	if sum != k.SHA256 {
		return nil, ErrFileChanged
	}
	return was, checkKept(ctx, q.path(k.ID, endPart), sum)
}

// openPlace opens the folder of a file. The path has no links in it when Examine gives it. If it has one now,
// somebody changed it, and it leads to another folder.
func openPlace(folder string) (*os.Root, error) {
	folder = filepath.Clean(folder)
	real, err := realFile(folder)
	if err != nil {
		return nil, err
	}
	if real != folder && !(runtime.GOOS != "linux" && strings.EqualFold(real, folder)) {
		return nil, ErrFileChanged
	}
	return os.OpenRoot(folder)
}

func sameFile(a, b fs.FileInfo) bool {
	return os.SameFile(a, b) && a.Size() == b.Size() && a.ModTime().Equal(b.ModTime())
}

// about writes down what somebody wants to know later.
func about(p Program, info fs.FileInfo) Kept {
	k := Kept{File: p.File, Size: info.Size(), SHA256: p.SHA256, Moved: time.Now().Round(0), Modified: info.ModTime().Round(0), Mode: info.Mode().Perm(), Origin: p.Origin,
		Result: p.Result(), Why: "You moved it away yourself. Oopsdex saw no sign in it."}
	for _, t := range p.Scan.Threats {
		k.Threats = append(k.Threats, t.Name)
		if k.Family == "" && t.Family != nil {
			k.Family = t.Family.ID
		}
	}
	switch {
	case len(k.Threats) > 0:
		k.Why = fmt.Sprintf("%s calls it %s.", p.Scan.By, k.Threats[0])
	case p.Scan.Found:
		k.Why = p.Scan.By + " warned about it."
	case len(p.Warnings) > 0:
		k.Why = p.Warnings[0].Title + "."
	case !p.Scan.Looked:
		k.Why = "You moved it away yourself. No antivirus program looked at all of it."
	}
	return k
}

func (q *Quarantine) newID() (string, error) {
	for range 100 {
		b := make([]byte, 4)
		rand.Read(b)
		id := hex.EncodeToString(b)
		if found, err := filepath.Glob(q.path(id, ".*")); err == nil && len(found) == 0 {
			return id, nil
		}
	}
	return "", errors.New("the quarantine is full")
}

// runsNow says whether a program is running from this file.
func runsNow(file string) bool {
	list, _ := running()
	return slices.ContainsFunc(list, func(p process) bool {
		return p.file == file || runtime.GOOS != "linux" && strings.EqualFold(p.file, file)
	})
}

// simpler gives the errors of the system in words that say what to do.
func simpler(err error) error {
	const sharing, locked, windowsFull = syscall.Errno(32), syscall.Errno(33), syscall.Errno(112)
	onWindows := runtime.GOOS == "windows"
	switch {
	case errors.Is(err, syscall.ENOSPC), errors.Is(err, syscall.EDQUOT), onWindows && errors.Is(err, windowsFull):
		return ErrNoSpace
	case onWindows && (errors.Is(err, sharing) || errors.Is(err, locked)):
		return ErrFileInUse
	case errors.Is(err, fs.ErrPermission):
		return ErrNoRight
	}
	return err
}

// List gives the files in the quarantine, the newest first. broken has the names of files there that nobody can
// read any more.
func (q *Quarantine) List() (list []Kept, broken []string, err error) {
	entries, err := os.ReadDir(q.folder)
	if err != nil {
		return nil, nil, err
	}
	seen := map[string]bool{} // while it is renamed, it can be there twice
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), endKept)
		if !ok {
			id, ok = strings.CutSuffix(e.Name(), endBack)
		}
		if !ok || seen[id] {
			continue
		}
		k, _, close, err := openKept(filepath.Join(q.folder, e.Name()))
		switch {
		case errors.Is(err, fs.ErrNotExist):
			continue
		case err != nil:
			broken = append(broken, filepath.Join(q.folder, e.Name()))
			continue
		}
		close()
		seen[id] = true
		k.ID = id // the name counts, because all other functions go by it
		list = append(list, k.Kept)
	}
	slices.SortFunc(list, func(a, b Kept) int { return cmp.Or(b.Moved.Compare(a.Moved), cmp.Compare(a.ID, b.ID)) })
	return list, broken, nil
}

var keptID = regexp.MustCompile(`^[0-9a-f]{8}$`)

// find opens the quarantine for a change of one file.
func (q *Quarantine) find(ctx context.Context, id string) (unlock func(), err error) {
	if !keptID.MatchString(id) {
		return nil, ErrNotKept
	}
	unlock, err = lock(ctx, q.folder, lockWait)
	if err != nil {
		return nil, err
	}
	q.repair()
	if !isFile(q.path(id, endKept)) {
		unlock()
		return nil, ErrNotKept
	}
	return unlock, nil
}

// Delete removes a file from the quarantine for good. Nobody can bring it back after that.
func (q *Quarantine) Delete(ctx context.Context, id string) error {
	unlock, err := q.find(ctx, id)
	if err != nil {
		return err
	}
	defer unlock()
	return simpler(os.Remove(q.path(id, endKept)))
}

// Restore brings a file back to its old place, with its rights and with the mark that says where it came from. It
// never overwrites another file. If the folder is gone, it makes it again.
func (q *Quarantine) Restore(ctx context.Context, id string) (Kept, error) {
	unlock, err := q.find(ctx, id)
	if err != nil {
		return Kept{}, err
	}
	defer unlock()
	// From here on, repair knows that a part of the file can be at its old place.
	kept, back := q.path(id, endKept), q.path(id, endBack)
	if err := os.Rename(kept, back); err != nil {
		return Kept{}, simpler(err)
	}
	q.step("going back")
	k, err := q.bringBack(ctx, id)
	if err != nil {
		os.Rename(back, kept)
		return Kept{}, simpler(err)
	}
	os.Remove(back)
	return k, nil
}

func (q *Quarantine) bringBack(ctx context.Context, id string) (Kept, error) {
	k, content, close, err := openKept(q.path(id, endBack))
	if err != nil {
		return Kept{}, err
	}
	defer close()
	folder, name := filepath.Split(k.File)
	if !filepath.IsAbs(k.File) || name == "" {
		return Kept{}, errBroken
	}
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return Kept{}, err
	}
	place, err := openPlace(folder)
	if errors.Is(err, ErrFileChanged) {
		return Kept{}, fmt.Errorf("%s is a link to another folder now, so the file stays in the quarantine", filepath.Clean(folder))
	} else if err != nil {
		return Kept{}, err
	}
	defer place.Close()
	if _, err := place.Lstat(name); err == nil {
		return Kept{}, ErrPlaceTaken
	}
	helper := helperName(id)
	place.Remove(helper) // from an earlier crash
	defer place.Remove(helper)
	if err := copyOut(ctx, place, helper, k, content); err != nil {
		return Kept{}, err
	}
	q.step("written")
	if err := giveName(ctx, place, helper, name, k); err != nil {
		return Kept{}, err
	}
	syncFolder(folder)
	q.step("back")
	if err := sumIn(ctx, place, name, k.SHA256); err != nil {
		return Kept{}, errors.New("the file is gone again, or it changed. Maybe your antivirus program took it away. It is still in the quarantine too")
	}
	k.ID = id
	return k.Kept, nil
}

// helperName is the name that a file has on its way back, until it is complete.
func helperName(id string) string { return ".oopsdex-" + id + ".part" }

// copyOut writes the file next to its old place, and checks it.
func copyOut(ctx context.Context, place *os.Root, helper string, k keptFile, content io.Reader) error {
	f, err := place.OpenFile(helper, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	h := sha256.New()
	_, err = io.Copy(io.MultiWriter(f, h), untilStopped{ctx, content})
	if err == nil && hex.EncodeToString(h.Sum(nil)) != k.SHA256 {
		err = errBroken
	}
	if err == nil {
		err = f.Sync()
	}
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return dress(place, helper, k)
}

// dress gives a file its marks, its time and its rights back. The rights are the last: only then, it can start.
func dress(place *os.Root, name string, k keptFile) error {
	if err := writeMarks(filepath.Join(place.Name(), name), k.Marks); err != nil {
		return err
	}
	place.Chtimes(name, time.Time{}, k.Modified)
	return place.Chmod(name, k.Mode.Perm())
}

// giveName gives the complete file its old name, but only if nobody has this name.
func giveName(ctx context.Context, place *os.Root, helper, name string, k keptFile) error {
	err := place.Link(helper, name)
	if err == nil || errors.Is(err, fs.ErrExist) {
		if err != nil {
			return ErrPlaceTaken
		}
		return nil
	}
	// This disk can't give a file two names, like many USB sticks.
	from, err := place.Open(helper)
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := place.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return ErrPlaceTaken
	} else if err != nil {
		return err
	}
	_, err = io.Copy(to, untilStopped{ctx, from})
	if err == nil {
		err = to.Sync()
	}
	if err = errors.Join(err, to.Close()); err == nil {
		err = dress(place, name, k)
	}
	if err != nil {
		place.Remove(name) // Oopsdex made it a moment ago
	}
	return err
}

// sumIn says whether a file is there and has this SHA-256.
func sumIn(ctx context.Context, place *os.Root, name, sum string) error {
	info, err := place.Lstat(name)
	if err != nil {
		return err
	}
	if !normalFile(info) {
		return ErrFileChanged
	}
	f, err := place.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, untilStopped{ctx, f}); err != nil {
		return err
	}
	if hex.EncodeToString(h.Sum(nil)) != sum {
		return ErrFileChanged
	}
	return nil
}

// repair ends what a crash left in the middle. Somebody must have the lock.
func (q *Quarantine) repair() {
	entries, err := os.ReadDir(q.folder)
	if err != nil {
		return
	}
	for _, e := range entries {
		file, end := filepath.Join(q.folder, e.Name()), filepath.Ext(e.Name())
		id := strings.TrimSuffix(e.Name(), end)
		if !keptID.MatchString(id) {
			continue
		}
		switch end {
		case endPart:
			os.Remove(file)
		case endCopy, endBack:
			k, _, close, err := openKept(file)
			if err != nil {
				os.Rename(file, q.path(id, endKept)) // List shows that it is damaged
				continue
			}
			close()
			folder, name := filepath.Split(k.File)
			there := false
			if place, err := openPlace(folder); err == nil {
				place.Remove(helperName(id))
				there = sumIn(context.Background(), place, name, k.SHA256) == nil
				place.Close()
			}
			if there {
				os.Remove(file)
			} else {
				os.Rename(file, q.path(id, endKept))
			}
		}
	}
}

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

	// What only this computer can answer. Tests have their own ones.
	running func() (list []process, unread []string)
	starts  func() (list []Start, unread []string)
	written func(ctx context.Context, file string) bool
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
	Owner    *owner      `json:"owner,omitempty"`
	Origin   Origin      `json:"origin"`

	Result  Result   `json:"result"` // what Examine said
	Why     string   `json:"why"`    // in one sentence
	Threats []string `json:"threats,omitempty"`
	Family  string   `json:"family,omitempty"` // the ID in the handbook, like "malware/stealer/lumma-stealer"
	Kind    string   `json:"kind,omitempty"`   // what this malware does, like "stealer". "" if nobody knows

	// OtherNames is how many other names the same file has on this disk (hard links). It can still start with these.
	OtherNames int `json:"other_names,omitempty"`

	// Running is only set by Move. The program can't start again, but it still runs until somebody ends it.
	Running bool `json:"-"`
	// RunningUnknown is only set by Move too: the computer didn't say whether it runs.
	RunningUnknown bool `json:"-"`
	// StartedBy is what still tries to start the file, like a file for the autostart, each From once. Only Move sets it.
	StartedBy []Start `json:"-"`
	// Note is only set by Restore. It says what isn't the same as before, like the owner of the file. "" if nothing.
	Note string `json:"-"`
}

// Name is the name that the file had.
func (k Kept) Name() string { return filepath.Base(k.File) }

// These are the errors that somebody can do something about.
var (
	ErrFileChanged = errors.New("the file isn't the same any more as when Oopsdex looked at it, so it stays where it is. Look at it again first")
	ErrFileInUse   = errors.New("a program is using the file right now, so Windows doesn't let anybody move it. End the program, or start the computer again, and try once more")
	ErrSystemFile  = errors.New("this file belongs to the system. Without it, the computer maybe doesn't start any more, so Oopsdex doesn't move it")
	ErrFileWritten = errors.New("a program is still writing to this file, so it stays where it is. Wait until it is finished, or end the program, and try once more")
	ErrOddPath     = errors.New("Oopsdex can't see for sure where this path leads. Name the file with its usual path, like C:\\Users\\Sara\\Downloads\\setup.exe")
	ErrOnlyRuns    = errors.New("the file of this program was deleted already, so there is nothing to move. The program ends when you turn the computer off")
	ErrContained   = errors.New("this program is in a container or in another closed part of this computer, and Oopsdex can't reach its file there")
	ErrTooMuch     = errors.New("so much other data belongs to this file that Oopsdex can't keep all of it. So the file stays where it is")
	ErrOwnFile     = errors.New("this file belongs to Oopsdex itself")
	ErrIsApp       = errors.New("an app is a folder with many files, and Oopsdex can only move one file. Put the app in the trash yourself")
	ErrNoSpace     = errors.New("the disk is full. Nothing was moved or changed")
	ErrNoRight     = errors.New("your account has no right to move this file. An administrator can do it")
	ErrPlaceTaken  = errors.New("there is another file with this name at the old place now. Oopsdex never overwrites a file, so give that one another name first")
	ErrNotKept     = errors.New("there is no such file in the quarantine")
	ErrUnread      = errors.New("nobody could read this file, so Oopsdex can't move it. Maybe your antivirus program stops it already")
)

// OpenQuarantine opens the quarantine in a folder like the one of DataFolder. If something went wrong in the middle
// of a move before, like a power cut, it puts that in order: the file is then either at its place or in the quarantine.
func OpenQuarantine(folder string) (*Quarantine, error) {
	q := &Quarantine{folder: filepath.Join(folder, "quarantine"), step: func(string) {}, running: running, starts: Starts, written: isWrittenNow}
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
	case p.Deleted:
		return ErrOnlyRuns
	case p.Contained:
		return ErrContained
	case p.Gone:
		return fmt.Errorf("%s: %w", p.File, fs.ErrNotExist)
	case p.SHA256 == "":
		return ErrUnread
	case !filepath.IsAbs(p.File):
		return fmt.Errorf("%s isn't a whole path", p.File)
	case oddPath(runtime.GOOS, p.File):
		return ErrOddPath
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
	folder, name := filepath.Split(p.File)
	final := finalPath(folder)
	files := []string{p.File}
	if final != "" {
		files = append(files, filepath.Join(final, name))
	}
	for _, file := range files {
		if isOwnFile(file, filepath.Dir(q.folder)) {
			return Kept{}, ErrOwnFile
		}
		if inWindowsFolder(file) || isSystemFile(runtime.GOOS, file, os.Getenv("SYSTEMROOT")) {
			return Kept{}, ErrSystemFile
		}
	}
	unlock, err := lock(ctx, q.folder, lockWait)
	if err != nil {
		return Kept{}, err
	}
	defer unlock()
	q.repair()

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
	if q.written(ctx, p.File) {
		return Kept{}, ErrFileWritten
	}
	k := keptFile{Kept: about(p, info), Final: final}
	k.OtherNames = otherNames(p.File, info)
	if k.Marks, err = readMarks(p.File); err != nil {
		return Kept{}, simpler(err)
	}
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

	k.Running, k.RunningUnknown = q.runs(ctx, p.File)
	k.StartedBy = q.startedBy(ctx, p.File)
	err = q.takeAway(ctx, place, name, k.Kept, was)
	if runtime.GOOS == "windows" && errors.Is(err, fs.ErrPermission) && (k.Running || isHeld(p.File)) {
		err = ErrFileInUse // Windows says it like this about a program that runs
	}
	if err != nil {
		os.Remove(q.path(k.ID, endCopy)) // the file is still at its place
		return Kept{}, simpler(err)
	}
	syncFolder(folder)
	q.step("removed")
	os.Rename(q.path(k.ID, endCopy), q.path(k.ID, endKept)) // if this fails, repair does it
	syncFolder(q.folder)
	return k.Kept, nil
}

// takeAway deletes the file after its copy is complete. Between a look and a delete, a program can put another file in
// its place. So the file gets a name first that nobody else knows, and only what is surely the same goes away.
func (q *Quarantine) takeAway(ctx context.Context, place *os.Root, name string, k Kept, was fs.FileInfo) error {
	away := awayName(k.ID)
	now, err := place.Lstat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil // it is gone, so this is the only copy
	case err != nil:
		return err
	case !sameFile(was, now):
		return ErrFileChanged
	case q.written(ctx, filepath.Join(place.Name(), name)):
		return ErrFileWritten
	}
	err = renameNew(place, name, away)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	q.step("aside")
	if now, err = place.Lstat(away); err == nil && !sameFile(was, now) {
		err = ErrFileChanged
	}
	if err == nil && q.written(ctx, filepath.Join(place.Name(), away)) {
		err = ErrFileWritten
	}
	if err == nil {
		err = sumIn(ctx, place, away, k.SHA256)
	}
	if err == nil {
		err = place.Remove(away)
	}
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if back := renameNew(place, away, name); back != nil {
		return fmt.Errorf("%w. It has another name now: %s", err, filepath.Join(place.Name(), away))
	}
	return err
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

// keptMode are the parts of the rights that can come back.
const keptMode = fs.ModePerm | fs.ModeSetuid | fs.ModeSetgid | fs.ModeSticky

// about writes down what somebody wants to know later.
func about(p Program, info fs.FileInfo) Kept {
	k := Kept{File: p.File, Size: info.Size(), SHA256: p.SHA256, Moved: time.Now().Round(0), Modified: info.ModTime().Round(0), Mode: info.Mode() & keptMode, Owner: ownerOf(info), Origin: p.Origin,
		Result: p.Result(), Why: "You moved it away yourself. Oopsdex saw no sign in it."}
	if k.Result == Malware {
		k.Kind = p.Scan.kind(nil)
	}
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
		if !slices.ContainsFunc([]string{endPart, endCopy, endKept, endBack}, func(end string) bool {
			_, err := os.Lstat(q.path(id, end))
			return !errors.Is(err, fs.ErrNotExist)
		}) {
			return id, nil
		}
	}
	return "", errors.New("the quarantine is full")
}

// askPause is how long a move waits for what isn't needed to move the file.
const askPause = 3 * time.Second

// runs says whether a program is running from this file. unknown means that the computer didn't say it.
func (q *Quarantine) runs(ctx context.Context, file string) (runs, unknown bool) {
	list, err := patiently(ctx, askPause, func() ([]process, error) {
		list, _ := q.running()
		return list, nil
	})
	return slices.ContainsFunc(list, func(p process) bool { return p.link == "" && samePath(runtime.GOOS, p.file, file) }), err != nil || len(list) == 0
}

// startedBy says what tries to start this file by itself.
func (q *Quarantine) startedBy(ctx context.Context, file string) (out []Start) {
	list, _ := patiently(ctx, askPause, func() ([]Start, error) {
		list, _ := q.starts()
		return list, nil
	})
	for _, s := range list {
		if s.From != "" && !slices.ContainsFunc(out, func(o Start) bool { return o.From == s.From }) && slices.ContainsFunc(commandFiles(s), func(f string) bool { return samePath(runtime.GOOS, f, file) }) {
			out = append(out, s)
		}
	}
	return out
}

// keptFiles gives the old places of the files in the quarantine. It only reads.
func keptFiles(folder string) (out []string) {
	q := &Quarantine{folder: filepath.Join(folder, "quarantine")}
	list, _, _ := q.List()
	for _, k := range list {
		out = append(out, k.File)
	}
	return out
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
	place, undo, err := makePlace(folder, k.Final, k.Owner)
	if errors.Is(err, ErrFileChanged) {
		return Kept{}, fmt.Errorf("%s is a link to another folder now, so the file stays in the quarantine", filepath.Clean(folder))
	} else if err != nil {
		return Kept{}, err
	}
	back := false
	defer func() {
		place.Close() // first, because Windows doesn't delete a folder that somebody has open
		if !back {
			undo()
		}
	}()
	if _, err := place.Lstat(name); err == nil {
		return Kept{}, ErrPlaceTaken
	}
	helper := helperName(id)
	place.Remove(helper) // from an earlier crash
	defer place.Remove(helper)
	if err := copyOut(ctx, place, helper, k, content); err != nil {
		return Kept{}, err
	}
	giveBasics, done := holdBasics(filepath.Join(place.Name(), helper), k.Marks)
	defer done()
	lost, err := dress(place, helper, k)
	if err != nil {
		return Kept{}, err
	}
	giveBasics(filepath.Join(place.Name(), helper)) // a crash can come before the second time
	q.step("written")
	if err := renameNew(place, helper, name); errors.Is(err, fs.ErrExist) {
		return Kept{}, ErrPlaceTaken
	} else if err != nil {
		return Kept{}, err
	}
	// From here on, the file is back. Somebody who stops Oopsdex now can't change that any more.
	back = true
	syncFolder(folder)
	q.step("back")
	if err := sumIn(context.WithoutCancel(ctx), place, name, k.SHA256); err != nil {
		return Kept{}, errors.New("the file is gone again, or it changed. Maybe your antivirus program took it away. It is still in the quarantine too")
	}
	lost = append(lost, giveBasics(filepath.Join(place.Name(), name))...)
	if len(lost) > 0 {
		k.Note = "The file is back, but not everything is the same: " + strings.Join(lost, ", and ") + "."
	}
	k.ID = id
	return k.Kept, nil
}

// helperName is the name that a file has on its way back, until it is complete.
func helperName(id string) string { return ".oopsdex-" + id + ".part" }

// awayName is the name that a file has at its old place for a moment, right before it is deleted.
func awayName(id string) string { return ".oopsdex-" + id + ".away" }

// makePlace opens the folder where a file was, and makes it again if it is gone. final is where it really was, or "" if
// nobody knows it. undo removes what it made, if it is still empty.
func makePlace(folder, final string, o *owner) (place *os.Root, undo func(), err error) {
	folder = filepath.Clean(folder)
	there, missing := folder, []string(nil)
	for {
		if _, err := os.Lstat(there); !errors.Is(err, fs.ErrNotExist) || filepath.Dir(there) == there {
			break
		}
		missing = append([]string{filepath.Base(there)}, missing...)
		there = filepath.Dir(there)
	}
	place, err = openPlace(there)
	if err == nil && final != "" {
		if now := finalPath(there); now != "" && !strings.EqualFold(filepath.Join(now, filepath.Join(missing...)), final) {
			place.Close()
			return nil, nil, ErrFileChanged
		}
	}
	if err != nil || len(missing) == 0 {
		return place, func() {}, err
	}
	defer place.Close()
	var made []string
	undo = func() {
		for _, name := range slices.Backward(made) {
			os.Remove(filepath.Join(there, name)) // not if something is in it now
		}
	}
	for i := range missing {
		name := filepath.Join(missing[:i+1]...)
		if err := place.Mkdir(name, 0o755); err != nil {
			undo()
			return nil, nil, err
		}
		made = append(made, name)
		giveOwner(place, name, o)
	}
	inside, err := openPlace(folder)
	if err != nil {
		undo()
		return nil, nil, err
	}
	return inside, undo, nil
}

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
	return errors.Join(err, f.Close())
}

// These are what can get lost on the way back.
const (
	lostOwner  = "it belongs to you now, and not to its owner from before"
	lostRights = "some of its special rights or marks are gone"
)

// dress gives a file its owner, its marks, its times and its rights back. lost says what isn't possible. An error is only
// for the mark about where the file came from.
func dress(place *os.Root, name string, k keptFile) (lost []string, err error) {
	file := filepath.Join(place.Name(), name)
	mode := k.Mode & keptMode
	if !giveOwner(place, name, k.Owner) {
		lost, mode = append(lost, lostOwner), mode.Perm()
	}
	missing, err := writeMarks(file, k.Marks)
	if err != nil {
		return nil, err
	}
	// The rights come last, because they can forbid the other changes.
	place.Chtimes(name, time.Time{}, k.Modified)
	if err := place.Chmod(name, mode); err != nil {
		return nil, err
	}
	lost = append(lost, writeRights(file, k.Marks)...)
	if len(missing) > 0 && !slices.Contains(lost, lostRights) {
		lost = append(lost, lostRights)
	}
	if info, err := place.Lstat(name); err != nil || !info.ModTime().Equal(k.Modified) {
		lost = append(lost, "it looks as if somebody changed it at another time")
	}
	return lost, nil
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

// repairPlace puts in order what a crash left next to the old place of a file.
func (q *Quarantine) repairPlace(place *os.Root, name, id string, k keptFile) {
	away, helper := awayName(id), helperName(id)
	if _, err := place.Lstat(away); err == nil {
		if err := renameNew(place, away, name); err != nil && sumIn(context.Background(), place, away, k.SHA256) == nil {
			place.Remove(away) // another file has its name, and the quarantine has the same
		}
	}
	if _, err := place.Lstat(helper); err == nil {
		// On some disks, an empty file keeps the name for a moment.
		if info, err := place.Lstat(name); err == nil && normalFile(info) && info.Size() == 0 && k.Size > 0 {
			place.Remove(name)
		}
		place.Remove(helper)
	}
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
				q.repairPlace(place, name, id, k)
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

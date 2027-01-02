package guard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// process is a program that runs right now.
type process struct {
	pid  int
	file string

	// link leads to the program itself, if it isn't at the path file any more. Only Linux has that. Otherwise ""
	link    string
	deleted bool // the file was deleted. If not, the program is in a container, where a path means another file
}

const deletedUpdate = "This program runs, but its file was deleted or replaced. That is normal after an update. Restart the computer, and scan again."

// deletedText says that a deleted file of the system is nothing special.
func deletedText(why Reason, file string) string {
	if why == ReasonDeleted && isSystemFile(runtime.GOOS, file, os.Getenv("SYSTEMROOT")) {
		return deletedUpdate
	}
	return ""
}

// addHeld puts a running program on the list whose file isn't at its place any more. It stays open until the end of the
// scan, so that the antivirus program can read it too.
func (j *job) addHeld(n int, p process) {
	part := &j.report.Parts[n]
	name := p.file + " (in a container)"
	if p.deleted {
		name = p.file + " (deleted)"
	}
	fail := func(why Reason) {
		part.Total++
		part.Done++
		part.miss(why, deletedText(why, p.file), name)
	}
	f, err := patiently(j.ctx, ownLimit, func() (*os.File, error) { return os.Open(p.link) })
	if err != nil {
		if why := reasonOf(err); why != ReasonGone {
			fail(why)
		} // otherwise it has just ended
		return
	}
	info, err := f.Stat()
	if err != nil || !normalFile(info) {
		f.Close()
		fail(ReasonDeleted)
		return
	}
	for _, it := range j.items {
		if it.held != nil && os.SameFile(it.info, info) {
			f.Close()
			return
		}
	}
	if j.at[name] != nil {
		name += fmt.Sprintf(", program %d", p.pid)
	}
	j.add(n, &item{file: name, named: p.file, info: info, held: f, deleted: p.deleted})
}

// path is where another program finds the file.
func (it *item) path() string {
	if it.held != nil {
		return fmt.Sprintf("/proc/%d/fd/%d", os.Getpid(), it.held.Fd())
	}
	return it.file
}

// examineHeld is examine for a program that runs without its file.
func examineHeld(ctx context.Context, it *item, sys system, s Scan, o ScanOptions) (Program, error) {
	size := it.info.Size()
	c := readContents(it.held, size, filepath.Base(it.named))
	p := Program{File: it.named, Name: filepath.Base(it.named), Size: size, Kind: c.kind, Type: c.of, Deleted: it.deleted, Contained: !it.deleted, Scan: s,
		Warnings: c.nameWarnings(it.named, filepath.Base(it.named))}
	p.Scan.Threats = slices.Clone(s.Threats)
	for i := range p.Scan.Threats {
		p.Scan.Threats[i].Family = handbook.FamilyFor(o.Families, p.Scan.Threats[i].Name)
	}
	if f := traceOf(it.named, o.Families); f != nil {
		p.Warnings = append(p.Warnings, knownName(f))
	}
	if it.deleted {
		p.Unread = append(p.Unread, "The file of this program was deleted. Oopsdex looked at the program that still runs.")
	} else {
		p.Unread = append(p.Unread, "This program runs in a container, or in another closed part of this computer. So its path doesn't lead to its file.")
	}
	if !sys.light {
		h := sha256.New()
		if _, err := io.Copy(h, untilStopped{ctx, io.NewSectionReader(it.held, 0, size)}); err != nil {
			return Program{}, err
		}
		p.SHA256 = hex.EncodeToString(h.Sum(nil))
	}
	return p, nil
}

package guard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/project"
)

// Program is a file that somebody wants to know about before starting it.
type Program struct {
	File   string // its whole path. After a link, the file that the link leads to
	Link   string // the link, if somebody named one
	Name   string // as somebody named it
	Size   int64
	Main   string // the file in a macOS app that starts. SHA256 and the lines in Warnings are from this file
	SHA256 string // "" if nobody could read the file
	Kind   Kind
	Type   string // more exact than Kind, like "PowerShell" for a script or "ZIP" for an archive

	Signed Signed
	Signer string // who made it, if Signed is Valid and the system says it
	Origin Origin

	Warnings []Warning
	Scan     Scan
	Gone     bool     // it disappeared while Oopsdex looked at it
	Unread   []string // what nobody could look at, in whole sentences
}

// Origin is where a file came from. The browser writes that down when it saves a file, but not every
// program does.
type Origin struct {
	Internet bool   `json:"internet"`
	URL      string `json:"url,omitempty"`     // the address of the file
	Page     string `json:"page,omitempty"`    // the page with the link
	App      string `json:"app,omitempty"`     // what saved it, like "Safari". Only macOS says it
	Unclear  bool   `json:"unclear,omitempty"` // the computer wrote something down, but nothing that Oopsdex can read
}

// Warning is a reason to be careful. It is no proof.
type Warning struct {
	ID     string // like "double-name", or the ID of the sign
	Title  string
	Why    string
	Line   int              // in a script
	Code   string           // the line, or a file in an archive
	Sign   *handbook.Sign   // the sign that a script has
	Family *handbook.Family // the malware that leaves a file with this name
}

// Result says in one word what Examine found.
type Result string

const (
	Malware      Result = "malware"       // the antivirus program knows it and warns about it
	Look         Result = "look"          // there are warnings
	NotScanned   Result = "not scanned"   // no antivirus program looked at it, or maybe not at all of it
	NothingFound Result = "nothing found" // this proves nothing
)

// Result says what somebody should think about first.
func (p Program) Result() Result {
	switch {
	case p.Scan.Found:
		return Malware
	case len(p.Warnings) > 0:
		return Look
	case !p.Scan.Looked:
		return NotScanned
	}
	return NothingFound
}

// Examine looks at a program file before somebody starts it. It only reads the file, never starts it, and
// sends nothing. It asks the antivirus program of this computer, so it can take a minute. Without signs,
// it doesn't look for them in scripts.
func Examine(ctx context.Context, file string, families []handbook.Family, signs ...handbook.Sign) (Program, error) {
	return thisSystem().examine(ctx, file, families, signs)
}

func thisSystem() system {
	return system{open: os.Open, blocked: blocked, signer: signer, origin: originOf, refused: refused, scan: scan}
}

// system is what only this computer can answer. Tests have their own one.
type system struct {
	open    func(file string) (*os.File, error)
	blocked func(err error) bool // the antivirus program lets nobody open the file
	signer  func(ctx context.Context, file string, kind Kind) (Signed, string)
	origin  func(file string) Origin
	refused func(ctx context.Context, file string, kind Kind) bool // the system itself wouldn't start it
	scan    func(ctx context.Context, file string, size int64) Scan

	// light leaves out what takes long: the SHA-256, and the signs in a text that nobody starts, like a README.
	// A scan looks at many files, and most of them have nothing to show.
	light bool
}

func (s system) examine(ctx context.Context, named string, families []handbook.Family, signs []handbook.Sign) (Program, error) {
	// With the whole path, a name like "-x" can't become an option of another program.
	named, err := filepath.Abs(named)
	if err != nil {
		return Program{}, err
	}
	file, err := realFile(named)
	if err != nil {
		return Program{}, err
	}
	info, err := os.Stat(file)
	if err != nil {
		return Program{}, err
	}
	p := Program{File: file, Name: filepath.Base(named), Size: info.Size()}
	if isLink(named) {
		p.Link = named
	}
	main := file
	switch {
	case info.IsDir():
		var sure bool
		if main, sure = mainProgram(file); main == "" {
			return Program{}, fmt.Errorf("%s is a folder. Name a program file", file)
		}
		p.Main = main
		if !sure {
			p.Unread = append(p.Unread, "Oopsdex couldn't find out for sure which file of this app starts first. It looked at "+filepath.Base(main)+".")
		}
		if p.Size, err = sizeOf(ctx, file); err != nil {
			return Program{}, err
		}
	case !normalFile(info):
		return Program{}, fmt.Errorf("%s isn't a normal file", file)
	}

	seen, err := s.read(ctx, main, &p, signs)
	if err != nil {
		return Program{}, err
	}
	p.Kind, p.Type = seen.kind, seen.of
	p.Origin = s.origin(file)
	if p.Origin.Unclear {
		p.Unread = append(p.Unread, "The computer wrote down where this file came from, but Oopsdex can't read it.")
	}
	names := []string{p.Name}
	if name := filepath.Base(file); name != p.Name {
		names = append(names, name)
	}
	p.Warnings = append(seen.nameWarnings(names...), seen.lines...)
	if f := traceOf(file, families); f != nil {
		p.Warnings = append(p.Warnings, Warning{ID: "known-name", Title: "Its name is known from malware", Family: f,
			Why: fmt.Sprintf("%s leaves a file with exactly this name on a computer. Another file can have the same name.", f.Title)})
	}
	if start, err := realFile(main); p.Main != "" && err == nil && !strings.HasPrefix(start, file+string(filepath.Separator)) {
		p.Warnings = append(p.Warnings, Warning{ID: "program-elsewhere", Title: "It starts a file that isn't in the app", Code: start,
			Why: "The main program of this app is only a link. Your antivirus program looks at the app, but not at the file that the link leads to."})
	}
	if !seen.blocked {
		p.Signed, p.Signer = s.signer(ctx, file, p.Kind)
	}
	switch {
	case p.Signed == Unsigned && p.Origin.Internet && p.Kind != KindMacImage: // for a disk image, the app in it counts
		p.Warnings = append(p.Warnings, Warning{ID: unsignedDownload, Title: "It comes from the internet, and nobody confirms who made it",
			Why: "It has no valid signature. The programs of most companies have one, but many small and free tools don't."})
	case s.refused(ctx, file, p.Kind):
		p.Warnings = append(p.Warnings, Warning{ID: "refused", Title: "macOS doesn't accept it",
			Why: "Apple didn't check this program, or its maker isn't confirmed. Programs that somebody builds alone are like this too."})
	}
	if p.empty() {
		p.Scan.Problem = emptyFile
		return p, ctx.Err()
	}

	p.Scan = s.scan(ctx, file, p.Size)
	if err := ctx.Err(); err != nil {
		return p, err
	}
	for i := range p.Scan.Threats {
		p.Scan.Threats[i].Family = handbook.FamilyFor(families, p.Scan.Threats[i].Name)
	}
	switch {
	case p.Scan.Locked && p.Main != "":
		p.Unread = append(p.Unread, "A file in this app has a password, so no antivirus program could look into it.")
	case p.Scan.Locked && !slices.ContainsFunc(p.Warnings, func(w Warning) bool { return w.ID == locked.ID }):
		p.Warnings = append(p.Warnings, locked)
	}
	return p, s.stillTheSame(&p, main, seen)
}

const unsignedDownload = "unsigned-download"

const (
	emptyFile = "The file is empty. Maybe the download isn't finished, or it went wrong."
	goneFile  = "The file is gone. Maybe your antivirus program took it away while Oopsdex looked at it: look into its history."
)

var errChanged = errors.New("the file changed while Oopsdex looked at it. If it is a download, wait until it is finished, and try again")

func (p Program) empty() bool { return p.Size == 0 && p.Kind != KindMacApp }

// stillTheSame says what happened to the file while the antivirus program looked at it. If it isn't the same
// any more, the answers are about two different files.
func (s system) stillTheSame(p *Program, main string, seen seen) error {
	blocked := seen.blocked
	if !blocked {
		now, err := os.Stat(main)
		switch {
		case err == nil && os.SameFile(seen.info, now) && seen.info.Size() == now.Size() && seen.info.ModTime().Equal(now.ModTime()):
		case errors.Is(err, fs.ErrNotExist):
			p.Gone = true
			if !p.Scan.Found {
				p.Scan = Scan{By: p.Scan.By, Problem: goneFile}
			}
		case err != nil && s.blocked(err):
			blocked = true
		case p.Scan.Found: // this is more important
			p.SHA256 = ""
			p.Unread = append(p.Unread, "The file changed while Oopsdex looked at it, so there is no SHA-256.")
		default:
			return errChanged
		}
	}
	if blocked && !p.Scan.Found {
		p.Scan = Scan{By: "The antivirus program of this computer", Looked: true, Found: true}
	}
	return nil
}

// realFile follows links. An antivirus program can leave out a link and say nothing about it, as if it had
// looked at the file.
func realFile(name string) (string, error) {
	file, err := filepath.EvalSymlinks(name)
	if err != nil && !isLink(name) {
		if _, there := os.Stat(name); there == nil {
			return name, nil // some disks on Windows can't say where a folder leads
		}
	}
	return file, err
}

func isLink(name string) bool {
	info, err := os.Lstat(name)
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

// seen is what Oopsdex read in a file itself.
type seen struct {
	contents
	info    os.FileInfo
	lines   []Warning // the signs in the lines of a script
	blocked bool      // the antivirus program lets nobody read it
}

// read reads the file itself: what it is, its hash, and its lines.
func (s system) read(ctx context.Context, main string, p *Program, signs []handbook.Sign) (seen, error) {
	var out seen
	fail := func(err error) (seen, error) {
		if !s.blocked(err) {
			return seen{}, err
		}
		if out.kind == "" {
			out.kind = KindOther
		}
		if p.Main != "" {
			out.contents = contents{kind: KindMacApp}
		}
		out.blocked = true
		p.Unread = append(p.Unread, "Your antivirus program lets nobody read this file, so Oopsdex only saw its name.")
		return out, nil
	}
	f, err := s.open(main)
	if err != nil {
		return fail(err)
	}
	defer f.Close()
	if out.info, err = f.Stat(); err != nil {
		return fail(err)
	}
	size, whose := out.info.Size(), ""
	if p.Main == "" {
		p.Size = size
		out.contents = readContents(f, size, p.Name, filepath.Base(p.File))
	} else {
		out.contents, whose = readContents(f, size, filepath.Base(main)), " of its main program"
	}
	language, unread := out.of, out.unread
	if p.Main != "" {
		out.contents = contents{kind: KindMacApp, text: out.text}
	}
	if !s.light {
		h := sha256.New()
		if _, err := io.Copy(h, untilStopped{ctx, f}); err != nil {
			return fail(err)
		}
		p.SHA256 = hex.EncodeToString(h.Sum(nil))
	}
	if unread != "" {
		p.Unread = append(p.Unread, unread)
	}
	if out.text && len(signs) > 0 && !(s.light && out.kind == KindOther) {
		if size > maxScript {
			p.Unread = append(p.Unread, fmt.Sprintf("The file is very long. Oopsdex only looked for signs in its first %d MB.", maxScript>>20))
		}
		if out.lines, err = scriptWarnings(untilStopped{ctx, io.NewSectionReader(f, 0, maxScript)}, language, whose, signs); err != nil {
			return fail(err)
		}
	}
	return out, nil
}

// untilStopped ends a long file when nobody waits for it any more.
type untilStopped struct {
	ctx context.Context
	r   io.Reader
}

func (u untilStopped) Read(b []byte) (int, error) {
	if err := u.ctx.Err(); err != nil {
		return 0, err
	}
	return u.r.Read(b)
}

// mainProgram gives the file that starts when somebody opens a macOS app, which is a folder. "" if the
// folder is no app. sure is false if the app doesn't say it clearly.
func mainProgram(folder string) (file string, sure bool) {
	programs := filepath.Join(folder, "Contents", "MacOS")
	files, _ := os.ReadDir(programs)
	if len(files) == 0 {
		return "", false
	}
	about, _ := project.ReadFile(filepath.Join(folder, "Contents", "Info.plist"), 1<<20)
	if name := appProgram(about); name != "" && !strings.ContainsAny(name, `/\`) && isFile(filepath.Join(programs, name)) {
		return filepath.Join(programs, name), true
	}
	for _, name := range []string{strings.TrimSuffix(filepath.Base(folder), filepath.Ext(folder)), files[0].Name()} {
		if file := filepath.Join(programs, name); isFile(file) {
			return file, false
		}
	}
	return "", false
}

func isFile(name string) bool {
	info, err := os.Stat(name)
	return err == nil && normalFile(info)
}

func sizeOf(ctx context.Context, folder string) (size int64, err error) {
	err = filepath.WalkDir(folder, func(_ string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return nil // it only leaves out what it can't read
		}
		if info, err := d.Info(); err == nil && normalFile(info) {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

// What says what the file is in a few words, like "a script (PowerShell)".
func (p Program) What() string { return describe(p.Kind, p.Type) }

// Maker says in one sentence who made the file.
func (p Program) Maker() string { return p.maker(runtime.GOOS) }

func (p Program) maker(system string) string {
	switch {
	case p.Signed == Valid && p.Signer != "":
		return p.Signer + ", says its signature. " + notAsked
	case p.Signed == Valid:
		return "Somebody signed it, but the system doesn't say who. " + notAsked
	case p.Signed == Unsigned:
		return "Nobody knows. It has no valid signature: nobody signed it, or somebody changed it after that."
	case system != "windows" && system != "darwin":
		return "Nobody knows. This system can't check who made a program."
	}
	return "Nobody knows. This kind of file has no signature that Oopsdex can check."
}

// notAsked is what a signature doesn't say. Criminals also sign programs with a certificate that they stole.
const notAsked = "Oopsdex uses no internet, so it can't see whether somebody took that signature back."

// From says in one sentence where the file came from.
func (p Program) From() string {
	o := p.Origin
	switch {
	case o.URL != "":
		return o.URL
	case o.Page != "":
		return "The page " + o.Page
	case o.App != "":
		return "The internet, with " + o.App
	case o.Internet:
		return "The internet. The computer doesn't know the address."
	}
	return "The computer doesn't know it."
}

// About says in one or two sentences what Examine found.
func (p Program) About() string {
	s, careful := p.Scan, len(p.Warnings) > 0
	switch {
	case s.Found && len(s.Threats) == 0 && s.Problem != "":
		return s.Problem
	case s.Found && len(s.Threats) == 0:
		return s.By + " stops this file. It says that there is malware in it."
	case s.Found:
		return s.By + " knows this file, and warns about it."
	case s.Looked && careful:
		return s.By + " doesn't know this file as malware. But there are reasons to be careful."
	case s.Looked:
		return s.By + " doesn't know this file as malware, and Oopsdex saw no warning sign. This doesn't prove that it is fine: new malware is often unknown for some days."
	case (p.Gone || p.empty()) && careful:
		return s.Problem + " There are also reasons to be careful."
	case p.Gone, p.empty():
		return s.Problem
	case s.Partly && careful:
		return s.By + " found nothing, but maybe it didn't look at all of this file, and there are reasons to be careful. " + s.Problem
	case s.Partly:
		return s.By + " found nothing, but maybe it didn't look at all of this file. So nobody knows whether there is malware in it. " + s.Problem
	case careful:
		return "No antivirus program looked at this file, and there are reasons to be careful. " + s.Problem
	}
	return "Oopsdex saw no warning sign, but no antivirus program looked at this file. So nobody knows whether there is malware in it. " + s.Problem
}

const (
	doCompare = `If its maker shows a SHA-256 for the file, compare it with the SHA-256 of this file. They must be
   exactly the same.`
	doGetAgain = `If you need the program, get it again from the official page of its maker. Don't take an address from an
   ad, a chat or a video.`

	// These are for malware. OpenedGuide has the steps for somebody who opened it.
	doOpened  = "Did you open it already? Then it isn't enough that the file is gone. There is more to do."
	doScanAll = "Let your antivirus program look at the whole computer. This can take an hour."
	doDoubt   = "An antivirus program can be wrong too. If you think so, ask the maker of the program first."
)

// doAway is the first step for malware: how the file goes away.
func (p Program) doAway() string {
	switch err := p.CanMove(); {
	case err == nil:
		return "Don't open it. Move it into the quarantine: it can't start there, and you can bring it back."
	case p.Gone:
		return "The file isn't there any more. Maybe your antivirus program took it away. Then leave it there."
	case errors.Is(err, ErrIsApp):
		return "Don't open it. Put the app into the trash, and empty the trash."
	case errors.Is(err, ErrSystemFile):
		return "This file belongs to the system. Don't delete it yourself: let your antivirus program repair it."
	}
	return "Don't open it. Oopsdex can't read this file, so let your antivirus program remove it."
}

// Do says what to do now, as a list in Markdown.
func (p Program) Do() string {
	var steps []string
	switch result := p.Result(); {
	case result == Malware:
		steps = []string{p.doAway(), doOpened, doScanAll, doDoubt}
	case p.Gone:
		steps = []string{"Did your antivirus program take it away? Then leave it there.", doGetAgain}
	case p.empty():
		steps = []string{"Wait until the download is finished. If it is finished, delete the file.", doGetAgain}
	default:
		switch {
		case p.Scan.Partly:
			steps = append(steps, "Scan it with an antivirus program first. Maybe none has looked at all of it yet.")
		case !p.Scan.Looked:
			steps = append(steps, "Scan it with an antivirus program first. None has looked at it yet.")
		}
		if result == Look {
			steps = append(steps, "Did you expect this file, and do you know who made it? If not, don't start it, and delete it.", doGetAgain)
		} else {
			steps = append(steps, "Start it only if you know its maker, and if you got it from the official page.")
		}
		if p.SHA256 != "" {
			steps = append(steps, doCompare)
		}
	}
	return numbered(steps)
}

func numbered(steps []string) string {
	for i := range steps {
		steps[i] = fmt.Sprintf("%d. %s", i+1, steps[i])
	}
	return strings.Join(steps, "\n")
}

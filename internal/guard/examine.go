package guard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Program is a file that somebody wants to know about before starting it.
type Program struct {
	File   string // its whole path
	Name   string
	Size   int64
	SHA256 string // for a macOS app, of its main program. "" if nobody could read the file
	Kind   Kind
	Type   string // more exact than Kind, like "PowerShell" for a script or "ZIP" for an archive

	Signed Signed
	Signer string // who made it, if Signed is Valid and the system says it
	Origin Origin

	Warnings []Warning
	Scan     Scan
	Unread   []string // what nobody could look at, in whole sentences
}

// Origin is where a file came from. The browser writes that down when it saves a file, but not every
// program does.
type Origin struct {
	Internet bool
	URL      string // the address of the file
	Page     string // the page with the link
	App      string // what saved it, like "Safari". Only macOS says it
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
	NothingFound Result = "nothing found" // this proves nothing
)

// Result says what somebody should think about first.
func (p Program) Result() Result {
	switch {
	case p.Scan.Found:
		return Malware
	case len(p.Warnings) > 0:
		return Look
	}
	return NothingFound
}

// Examine looks at a program file before somebody starts it. It only reads the file, never starts it, and
// sends nothing. It asks the antivirus program of this computer, so it can take a minute. Without signs,
// it doesn't look for them in scripts.
func Examine(ctx context.Context, file string, families []handbook.Family, signs ...handbook.Sign) (Program, error) {
	return system{open: os.Open, blocked: blocked, signer: signer, origin: originOf, refused: refused, scan: scan}.examine(ctx, file, families, signs)
}

// system is what only this computer can answer. Tests have their own one.
type system struct {
	open    func(file string) (*os.File, error)
	blocked func(err error) bool // the antivirus program lets nobody open the file
	signer  func(ctx context.Context, file string, kind Kind) (Signed, string)
	origin  func(file string) Origin
	refused func(ctx context.Context, file string, kind Kind) bool // the system itself wouldn't start it
	scan    func(ctx context.Context, file string, size int64) Scan
}

func (s system) examine(ctx context.Context, file string, families []handbook.Family, signs []handbook.Sign) (Program, error) {
	// With the whole path, a name like "-x" can't become an option of another program.
	file, err := filepath.Abs(file)
	if err != nil {
		return Program{}, err
	}
	info, err := os.Stat(file)
	if err != nil {
		return Program{}, err
	}
	p := Program{File: file, Name: filepath.Base(file), Size: info.Size()}
	main, c := file, contents{}
	switch {
	case info.IsDir():
		if main = mainProgram(file); main == "" {
			return Program{}, fmt.Errorf("%s is a folder. Name a program file", file)
		}
		c.kind = KindMacApp
		if p.Size, err = sizeOf(ctx, file); err != nil {
			return Program{}, err
		}
	case !info.Mode().IsRegular():
		return Program{}, fmt.Errorf("%s isn't a normal file", file)
	}

	lines, isBlocked, err := s.read(ctx, main, &c, &p, signs)
	if err != nil {
		return Program{}, err
	}
	p.Kind, p.Type = c.kind, c.of
	p.Origin = s.origin(file)
	p.Warnings = append(c.nameWarnings(p.Name), lines...)
	if f := traceOf(file, families); f != nil {
		p.Warnings = append(p.Warnings, Warning{ID: "known-name", Title: "Its name is known from malware", Family: f,
			Why: fmt.Sprintf("%s leaves a file with exactly this name on a computer. Another file can have the same name.", f.Title)})
	}
	if !isBlocked {
		p.Signed, p.Signer = s.signer(ctx, file, p.Kind)
	}
	switch {
	case p.Signed == Unsigned && p.Origin.Internet && p.Kind != KindMacImage: // for a disk image, the app in it counts
		p.Warnings = append(p.Warnings, Warning{ID: "unsigned-download", Title: "It comes from the internet, and nobody confirms who made it",
			Why: "It has no valid signature. The programs of most companies have one, but many small and free tools don't."})
	case s.refused(ctx, file, p.Kind):
		p.Warnings = append(p.Warnings, Warning{ID: "refused", Title: "macOS doesn't accept it",
			Why: "Apple didn't check this program, or its maker isn't confirmed. Programs that somebody builds alone are like this too."})
	}

	p.Scan = s.scan(ctx, file, p.Size)
	for i := range p.Scan.Threats {
		p.Scan.Threats[i].Family = handbook.FamilyFor(families, p.Scan.Threats[i].Name)
	}
	if isBlocked && !p.Scan.Found {
		p.Scan = Scan{By: "The antivirus program of this computer", Looked: true, Found: true}
	}
	return p, ctx.Err()
}

// read reads the file itself: what it is, its hash, and the lines of a script.
func (s system) read(ctx context.Context, main string, c *contents, p *Program, signs []handbook.Sign) (lines []Warning, isBlocked bool, err error) {
	fail := func(err error) ([]Warning, bool, error) {
		if !s.blocked(err) {
			return nil, false, err
		}
		if c.kind == "" {
			c.kind = KindOther
		}
		p.Unread = append(p.Unread, "Your antivirus program lets nobody read this file, so Oopsdex only saw its name.")
		return nil, true, nil
	}
	f, err := s.open(main)
	if err != nil {
		return fail(err)
	}
	defer f.Close()
	if c.kind == "" {
		*c = readContents(f, p.Size, p.Name)
	}
	h := sha256.New()
	if _, err := io.Copy(h, untilStopped{ctx, f}); err != nil {
		return fail(err)
	}
	p.SHA256 = hex.EncodeToString(h.Sum(nil))
	if c.text && len(signs) > 0 && (c.kind == KindScript || c.kind == KindShortcut) {
		if p.Size > maxScript {
			p.Unread = append(p.Unread, fmt.Sprintf("The script is very long. Oopsdex only read its first %d MB.", maxScript>>20))
		}
		if lines, err = scriptWarnings(untilStopped{ctx, io.NewSectionReader(f, 0, maxScript)}, c.of, signs); err != nil {
			return fail(err)
		}
	}
	return lines, false, nil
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

var appProgram = regexp.MustCompile(`<key>CFBundleExecutable</key>\s*<string>([^</]+)</string>`)

// mainProgram gives the file that starts when somebody opens a macOS app, which is a folder. "" if the
// folder is no app.
func mainProgram(folder string) string {
	programs := filepath.Join(folder, "Contents", "MacOS")
	files, _ := os.ReadDir(programs)
	if len(files) == 0 {
		return ""
	}
	name := strings.TrimSuffix(filepath.Base(folder), filepath.Ext(folder))
	if about, err := os.ReadFile(filepath.Join(folder, "Contents", "Info.plist")); err == nil {
		if m := appProgram.FindSubmatch(about); m != nil {
			name = string(m[1])
		}
	}
	for _, name := range []string{name, files[0].Name()} {
		if file := filepath.Join(programs, name); isFile(file) {
			return file
		}
	}
	return ""
}

func isFile(name string) bool {
	info, err := os.Stat(name)
	return err == nil && info.Mode().IsRegular()
}

func sizeOf(ctx context.Context, folder string) (size int64, err error) {
	err = filepath.WalkDir(folder, func(_ string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			return nil // it only leaves out what it can't read
		}
		if info, err := d.Info(); err == nil && info.Mode().IsRegular() {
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
		return p.Signer + ". The signature is right."
	case p.Signed == Valid:
		return "Somebody signed it, and the signature is right."
	case p.Signed == Unsigned:
		return "Nobody knows. It has no valid signature: nobody signed it, or somebody changed it after that."
	case system != "windows" && system != "darwin":
		return "Nobody knows. This system can't check who made a program."
	}
	return "Nobody knows. This kind of file has no signature that Oopsdex can check."
}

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
	s := p.Scan
	switch {
	case s.Found && len(s.Threats) == 0:
		return s.By + " stops this file. It says that there is malware in it."
	case s.Found:
		return s.By + " knows this file, and warns about it."
	case s.Looked && len(p.Warnings) > 0:
		return s.By + " doesn't know this file as malware. But there are reasons to be careful."
	case s.Looked:
		return s.By + " doesn't know this file as malware, and Oopsdex saw no warning sign. This doesn't prove that it is fine: new malware is often unknown for some days."
	case len(p.Warnings) > 0:
		return "No antivirus program looked at this file, and there are reasons to be careful. " + s.Problem
	}
	return "Oopsdex saw no warning sign, but no antivirus program looked at this file. So nobody knows whether there is malware in it. " + s.Problem
}

// Do says what to do now, as a list in Markdown.
func (p Program) Do() string {
	switch p.Result() {
	case Malware:
		return `1. Don't start it. Delete it, and empty the trash.
2. Did you start it before? Then disconnect this computer from the internet, and scan the whole computer
   with your antivirus program. Change your passwords from another device, and end all sessions there.
3. An antivirus program can be wrong too. If you think so, ask the maker of the program first.`
	case Look:
		return `1. Did you expect this file, and do you know who made it? If not, don't start it, and delete it.
2. If you need the program, get it again from the official page of its maker. Don't take an address from an
   ad, a chat or a video.
3. If its maker shows a SHA-256 for the file, compare it with the SHA-256 of this file. They must be
   exactly the same.`
	}
	return `1. Start it only if you know its maker, and if you got it from the official page.
2. If its maker shows a SHA-256 for the file, compare it with the SHA-256 of this file. They must be
   exactly the same.`
}

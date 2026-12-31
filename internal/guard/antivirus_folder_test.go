package guard

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestReadDefenderFiles(t *testing.T) {
	const start = "Scan starting...\r\nScan finished.\r\n"
	const list = "\r\n<===========================LIST OF DETECTED THREATS==========================>\r\n----------------------------- Threat information ------------------------------\r\n"
	folder := string(filepath.Separator) + "d"
	in := func(name string) string { return filepath.Join(folder, name) }
	for what, tt := range map[string]struct {
		out   string
		files []string
		sure  bool
	}{
		// This is how the real one answers.
		"one file": {start + "Scanning " + folder + " found 1 threats.\r\n" + list + "Threat                  : Virus:DOS/EICAR_Test_File\r\nResources               : 1 total\r\n    file                : " + in("test.com") + "\r\n-------\r\n",
			[]string{in("test.com")}, true},
		"an archive": {start + "Scanning " + folder + " found 1 threats.\r\n" + list + "Threat                  : Virus:DOS/EICAR_Test_File\r\nResources               : 2 total\r\n    file                : " + in("archive.zip") + "->inside.com\r\n    containerfile       : " + in("archive.zip") + "\r\n",
			[]string{in("archive.zip")}, true},
		"in another language": {"Bedrohung               : Trojan:Win32/A.B!C\r\n    Datei               : " + in("a b.exe") + "\r\nBedrohung               : Trojan:Win32/D.E\r\n    Datei               : " + in("sub/b.exe") + "\r\n",
			[]string{in("a b.exe"), in("sub/b.exe")}, true},
		"a name is missing":                {"Threat : Trojan:Win32/A.B\r\nThreat : Trojan:Win32/D.E\r\n    file : " + in("b.exe") + "\r\n", []string{in("b.exe")}, false},
		"more than it says":                {"Scanning " + folder + " found 3 threats.\r\nThreat : Trojan:Win32/A.B\r\n    file : " + in("b.exe") + "\r\n", []string{in("b.exe")}, false},
		"no names at all":                  {"Scanning " + folder + " found 1 threats.\r\n", nil, false},
		"another folder":                   {"Threat : Trojan:Win32/A.B\r\n    file : " + folder + "ownloads/b.exe\r\n", nil, false},
		"nothing":                          {"", nil, false},
		"two names, but only one is there": {"Scanning " + folder + " found 1 threats.\r\nThreat : Trojan:Win32/A.B\r\nResources : 2 total\r\n    file : " + in("b.exe") + "\r\n", []string{in("b.exe")}, false},
		"the second threat has more names": {"Threat : Trojan:Win32/A.B\r\nResources : 1 total\r\n    file : " + in("b.exe") + "\r\nThreat : Trojan:Win32/D.E\r\nRessourcen : 3 gesamt\r\n    Datei : " + in("c.exe") + "\r\n", []string{in("b.exe"), in("c.exe")}, false},
	} {
		if files, sure := readDefenderFiles([]byte(tt.out), folder); !slices.Equal(files, tt.files) || sure != tt.sure {
			t.Errorf("%s: %q, sure: %v", what, files, sure)
		}
	}
}

// defenderExample answers like Microsoft Defender: a file with "bad" in its name is malware.
type defenderExample struct {
	busy   *sync.Mutex
	asked  []string // what it was asked about. A folder ends with /
	silent func(what string, times int) bool
	hides  func(file string) bool // it finds the file, but doesn't print its name
	works  bool                   // it has an answer about the small file of Oopsdex
}

func (d *defenderExample) one(_ context.Context, file string, _ int64) Scan {
	d.busy.Lock()
	defer d.busy.Unlock()
	d.asked = append(d.asked, filepath.Base(file))
	times := 0
	for _, a := range d.asked {
		if a == filepath.Base(file) {
			times++
		}
	}
	if d.silent != nil && d.silent(filepath.Base(file), times) {
		return Scan{By: defenderName, Problem: "off", NoAntivirus: true}
	}
	if strings.Contains(filepath.Base(file), "bad") {
		return Scan{By: defenderName, Looked: true, Found: true, Threats: []Threat{{Name: "Trojan:Win32/A.B"}}}
	}
	return Scan{By: defenderName, Looked: true}
}

func (d *defenderExample) folder(_ context.Context, folder string, _ time.Duration) (out []byte, code int, err error) {
	d.asked = append(d.asked, filepath.Base(folder)+"/")
	if d.silent != nil && d.silent(filepath.Base(folder)+"/", 1) {
		return nil, 0, errTooLong
	}
	var text strings.Builder
	n := 0
	filepath.WalkDir(folder, func(file string, e fs.DirEntry, _ error) error {
		if e.IsDir() || !strings.Contains(filepath.Base(file), "bad") {
			return nil
		}
		n++
		if d.hides == nil || !d.hides(file) {
			fmt.Fprintf(&text, "Threat                  : Trojan:Win32/A.B\r\n    file                : %s\r\n", file)
		}
		return nil
	})
	if n > 0 {
		code = 2
	}
	return []byte(fmt.Sprintf("Scanning %s found %d threats.\r\n", folder, n) + text.String()), code, nil
}

func TestDefenderAsks(t *testing.T) {
	many := func(folder string, n int) []string {
		var out []string
		for i := range n {
			out = append(out, fmt.Sprintf("%s/%d", folder, i))
		}
		return out
	}
	for what, tt := range map[string]struct {
		files  []string
		d      defenderExample
		wants  func(name string) bool // what the scan takes. nil = everything
		apart  string                 // a folder with something that isn't on the disk
		asked  []string               // nil: too many to list
		most   int
		others map[string]string // every other file has the answer "nothing"
	}{
		"one question for a folder":    {files: many("a/b", 50), asked: []string{"b/"}},
		"what it found is asked again": {files: append(many("a", 50), "a/bad", "z/bad2"), asked: []string{"bad", "bad2", "root/"}, others: map[string]string{"a/bad": "found", "z/bad2": "found"}},
		"few files in a large folder":  {files: append(many("films", 500), "x.exe", "films/y.exe"), wants: func(name string) bool { return strings.HasSuffix(name, ".exe") }, asked: []string{"x.exe", "y.exe"}},
		"a file that nobody asked about": {files: append(many("a", 50), "a/bad.jpg"), wants: func(name string) bool { return name != "bad.jpg" },
			asked: []string{"a/", "bad.jpg"}, others: map[string]string{"a/bad.jpg": "found"}},
		"a part is in the cloud": {files: append(many("here", 30), many("there", 2)...), apart: "there", asked: []string{"0", "1", "here/"}},
		"it hides a name": {files: append(many("a", 30), "a/bad测试", "a/测试"), d: defenderExample{hides: func(string) bool { return true }},
			most: 40, others: map[string]string{"a/bad测试": "found"}},
		"it hides two names, and one of them is normal": {files: append(many("a", 30), "a/bad测试", "a/测试", "a/bad.exe"), d: defenderExample{hides: func(string) bool { return true }},
			most: 40, others: map[string]string{"a/bad测试": "found", "a/bad.exe": "found"}},
		"it hides one of two names": {files: append(many("a", 30), "a/bad测试", "a/bad.exe", "a/bad2.exe"), d: defenderExample{hides: func(file string) bool { return !strings.HasSuffix(file, "bad.exe") }},
			most: 40, others: map[string]string{"a/bad测试": "found", "a/bad.exe": "found", "a/bad2.exe": "found"}},
		"the folder itself has a strange name": {files: append(many("Größe", 30), "Größe/bad.exe"), d: defenderExample{hides: func(string) bool { return true }}, most: 40,
			others: map[string]string{"Größe/bad.exe": "found"}},
		"three files without an answer": {files: append(many("a", 5), "a/x1", "a/x2", "a/x3", "bad"), apart: ".", d: defenderExample{works: true, silent: func(what string, _ int) bool { return what[0] == 'x' || what == "a/" }}, most: 15,
			others: map[string]string{"bad": "found", "a/x1": "nobody: " + defenderOne, "a/x2": "nobody: " + defenderOne, "a/x3": "nobody: " + defenderOne}},
		"it hides a normal name": {files: append(many("a", 30), "a/bad"), d: defenderExample{hides: func(string) bool { return true }}, most: 40,
			others: map[string]string{"a/bad": "found"}},
		"it hides one of too many": {files: append(many("a", 400), "a/z-bad"), d: defenderExample{hides: func(string) bool { return true }}, most: 301,
			others: map[string]string{"": "nobody: " + defenderUnclear}},
		"the folder takes too long": {files: append(many("a", 30), many("b", 30)...), d: defenderExample{silent: func(what string, _ int) bool { return what == "root/" }},
			asked: []string{"a/", "b/", "root/"}},
		"it is off": {files: many("a", 30), d: defenderExample{silent: func(string, int) bool { return true }}, most: 1 + 1 + 5, others: map[string]string{"": "nobody: off"}},
		"it is busy once": {files: []string{"a", "b", "c", "d", "bad"}, d: defenderExample{silent: func(what string, times int) bool { return what == "d" && times == 1 }}, wants: nil, apart: ".", most: 6,
			others: map[string]string{"bad": "found"}},
	} {
		t.Run(what, func(t *testing.T) {
			files := map[string]string{}
			for _, name := range tt.files {
				files["root/"+name] = "x"
			}
			root := filepath.Join(folderExample(t, files), "root")
			info, err := os.Lstat(root)
			if err != nil {
				t.Fatal(err)
			}
			w := &walker{ctx: context.Background(), depth: map[*item]int{}}
			if tt.wants != nil {
				w.wants = func(file string) bool { return tt.wants(filepath.Base(file)) }
			}
			top := w.folder(root, info, 0)
			for _, f := range append([]*tree{top}, top.folders...) {
				if name, _ := filepath.Rel(root, f.folder); name == tt.apart {
					f.apart = true
				}
			}
			got := map[string]string{}
			items := w.all
			tt.d.busy = &sync.Mutex{}
			asks := defenderAsks{one: tt.d.one, probe: func(context.Context) bool { return tt.d.works }, folder: tt.d.folder, questions: questions{items: items, trees: []*tree{top}, starts: func(string, string) {}, now: func(string) {},
				extra: func(file string) *item {
					info, err := os.Lstat(file)
					if err != nil {
						return nil
					}
					it := &item{file: file, info: info}
					items = append(items, it)
					return it
				},
				answer: func(it *item, s Scan) {
					it.done = true
					name, _ := filepath.Rel(root, it.file)
					name = filepath.ToSlash(name)
					if got[name] != "" {
						t.Errorf("%s has two answers", name)
					}
					switch {
					case s.Found:
						got[name] = "found"
					case s.Looked:
						got[name] = "nothing"
					default:
						got[name] = "nobody: " + s.Problem
					}
				}}}
			asks.run(context.Background())
			want := map[string]string{}
			for _, it := range items {
				name, _ := filepath.Rel(root, it.file)
				want[filepath.ToSlash(name)] = "nothing"
			}
			for name, answer := range tt.others {
				if name != "" {
					want[name] = answer
				}
			}
			if other := tt.others[""]; other != "" {
				n := 0
				for name, answer := range got {
					if answer == other {
						n++
						got[name], want[name] = "", ""
					}
				}
				if n == 0 {
					t.Errorf("nobody has the answer %q", other)
				}
			}
			if !maps.Equal(got, want) {
				t.Errorf("got %q\nwant %q", got, want)
			}
			slices.Sort(tt.d.asked)
			if tt.asked != nil && !slices.Equal(tt.d.asked, tt.asked) {
				t.Errorf("it asked about %q, want %q", tt.d.asked, tt.asked)
			}
			if tt.most > 0 && len(tt.d.asked) > tt.most {
				t.Errorf("it asked %d times, want at most %d", len(tt.d.asked), tt.most)
			}
		})
	}
}

func TestDefenderStops(t *testing.T) {
	root := folderExample(t, map[string]string{"a": "x", "b": "x", "c": "x", "d": "x", "e": "x"})
	ctx, stop := context.WithCancel(context.Background())
	var items []*item
	for _, name := range []string{"a", "b", "c", "d", "e"} {
		info, _ := os.Lstat(filepath.Join(root, name))
		items = append(items, &item{file: filepath.Join(root, name), info: info})
	}
	answers := 0
	d := defenderAsks{questions: questions{items: items, now: func(string) {}, answer: func(*item, Scan) { answers++; stop() }},
		one: func(ctx context.Context, file string, _ int64) Scan {
			if filepath.Base(file) != "a" {
				<-ctx.Done()
				return notLooked(defenderName, errors.New("stopped"))
			}
			return Scan{By: defenderName, Looked: true}
		}}
	d.run(ctx)
	if answers != 1 {
		t.Errorf("%d answers", answers)
	}
}

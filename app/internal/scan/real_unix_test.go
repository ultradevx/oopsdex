//go:build unix

package scan

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// clamscan is a small one for tests. It knows the EICAR test file by its content, and calls a file with the word
// "pretend-lumma" malware. Nothing here is malware.
const clamscan = `#!/bin/sh
look() {
  text=""
  IFS= read -r text < "$1"
  case "$text" in
  *EICAR-STANDARD-ANTIVIRUS-TEST*) echo "$1: Eicar-Signature FOUND"; found=1;;
  *pretend-lumma*) echo "$1: Win.Malware.Lumma-10012345-0 FOUND"; found=1;;
  *) [ $list = no ] || echo "$1: OK";;
  esac
}
list=no found=0
for file; do
  [ "$file" != "--file-list=/dev/stdin" ] || list=yes
done
if [ $list = no ]; then look "$file"; exit $found; fi
while IFS= read -r file; do look "$file"; done
exit $found
`

// real is a computer with the real engine, only its ClamAV is a small one. It never looks at the files of this computer.
func real(t *testing.T) *computer {
	t.Helper()
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "clamscan"), []byte(clamscan), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", folder)
	if found, err := exec.LookPath("clamscan"); err != nil || filepath.Dir(found) != folder {
		t.Fatal(found, err)
	}
	c := newComputer(t, Engine{Place: guard.ScanPlace})
	c.o.System = "linux"
	return c
}

func (c *computer) write(t *testing.T, name, text string) string {
	t.Helper()
	file := filepath.Join(c.folder, "files", name)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestMoveAndUndo(t *testing.T) {
	c := real(t)
	bad := c.write(t, "invoice.pdf.exe", "MZ pretend-lumma\n")
	c.write(t, "notes.txt", "hello\n")
	if err := c.Look(filepath.Dir(bad)); err != nil {
		t.Fatal(err)
	}
	v := c.wait(t)
	if v.Mark != guard.Malware || len(v.Findings) != 1 || v.Parts[0].Mark != "bad" {
		t.Fatalf("got %+v", v)
	}
	f := v.Findings[0]
	if f.Title != "Lumma Stealer is in what you chose" || f.Name != "invoice.pdf.exe" || !strings.Contains(f.About, "password") || f.Calls != "ClamAV calls it Win.Malware.Lumma-10012345-0." || !f.Again || f.Steps[0].Does != DoesMove {
		t.Errorf("got %+v", f)
	}
	if err := c.Move(f.ID); err != nil {
		t.Fatal(err)
	}
	if there(bad) {
		t.Error("the file is still there")
	}
	f = c.View().Findings[0]
	var does []string
	for _, s := range f.Steps {
		does = append(does, s.Does)
	}
	if !f.Moved || !f.Hide || f.Folder || f.Title != "invoice.pdf.exe is in the quarantine" || !f.Steps[0].Done || !slices.Equal(does, []string{DoesUndo, DoesOpened, DoesAll, ""}) {
		t.Errorf("in the quarantine: %+v", f)
	}
	if f.Steps[1].Guide != "guides/opened/stealer" {
		t.Errorf("got the guide %q", f.Steps[1].Guide)
	}
	if c.Summary().Count != 0 || c.Move(f.ID) == nil {
		t.Error("it still wants somebody to look at it")
	}
	if _, err := c.File(f.ID); err == nil {
		t.Error("it shows a folder without the file")
	}
	if err := c.Undo(f.ID); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(bad); string(data) != "MZ pretend-lumma\n" {
		t.Errorf("it brought back %q", data)
	}
	if f = c.View().Findings[0]; f.Moved || f.Steps[0].Does != DoesMove || c.Summary().Count != 1 {
		t.Errorf("after Undo: %+v", f)
	}

	// Another file is there now. It isn't the one that somebody looked at.
	c.write(t, "invoice.pdf.exe", "something else\n")
	if err := c.Move(f.ID); err == nil || !strings.Contains(err.Error(), "The file stays where it is. The file isn't the same any more") || !there(bad) {
		t.Errorf("it moves another file: %v", err)
	}
	list, _ := guard.OpenHistory(c.o.Data).List()
	var what []guard.What
	for _, r := range list {
		what = append(what, r.What)
	}
	if !slices.Equal(what, []guard.What{guard.WhatRestored, guard.WhatMoved, guard.WhatScan}) {
		t.Errorf("the history has %q", what)
	}
	if len(c.problems) > 0 {
		t.Error(c.problems)
	}

	// Look at it again: now, nobody warns about it.
	if err := c.Again(f.ID); err != nil {
		t.Fatal(err)
	}
	if v := c.wait(t); v.Mark == guard.Malware || slices.ContainsFunc(v.Findings, func(f Finding) bool { return f.Result == guard.Malware }) {
		t.Errorf("got %+v", v)
	}
}

// The EICAR file is harmless. It only shows that the antivirus program works.
func TestEICAR(t *testing.T) {
	c := real(t)
	eicar := strings.Join([]string{`X5O!P%@AP[4\PZX54(P^)`, `7CC)7}$EICAR-STANDARD`, `-ANTIVIRUS-TEST`, `-FILE!$H+H*`}, "")
	c.Look(c.write(t, "eicar.com", eicar))
	v := c.wait(t)
	if v.Mark != guard.TestFile || len(v.Findings) != 1 || v.Findings[0].Title != "A harmless test file is in what you chose" || !v.Findings[0].Hide {
		t.Fatalf("got %+v", v)
	}
	if c.Summary().Count != 0 {
		t.Error("Home asks somebody to look at a harmless file")
	}
	if err := c.Hide(v.Findings[0].ID); err != nil || len(c.View().Findings) != 0 {
		t.Errorf("it stays: %v", err)
	}
}

func TestQuarantine(t *testing.T) {
	c := real(t)
	bad, odd := c.write(t, "invoice.pdf.exe", "MZ pretend-lumma\n"), c.write(t, "photo.jpg.exe", "MZ something\n")
	c.Look(filepath.Dir(bad))
	for _, f := range c.wait(t).Findings {
		if err := c.Move(f.ID); err != nil {
			t.Fatal(err)
		}
	}
	list := c.History(9).Kept
	if len(list) != 2 {
		t.Fatalf("got %+v", list)
	}
	at := func(name string) Kept {
		return list[slices.IndexFunc(list, func(k Kept) bool { return k.Name == name })]
	}
	if k := at("invoice.pdf.exe"); !k.Ask || k.Where != bad || !strings.Contains(k.Why, "ClamAV") || !strings.HasPrefix(k.When, "Moved today at") {
		t.Errorf("got %+v", k)
	}
	// Malware needs a yes, and a file with only a warning sign doesn't.
	if err := c.BringBack(at("invoice.pdf.exe").ID, false); err == nil || there(bad) {
		t.Errorf("malware came back without a yes: %v", err)
	}
	if err := c.BringBack(at("photo.jpg.exe").ID, false); err != nil || !there(odd) {
		t.Errorf("it stays there: %v", err)
	}
	if v := c.History(9); !strings.HasPrefix(v.Said, "photo.jpg.exe is back at its place.") {
		t.Errorf("got %q", v.Said)
	}
	id := at("invoice.pdf.exe").ID
	if err := c.Delete(id, false); err == nil || len(c.History(9).Kept) != 1 {
		t.Errorf("it deleted a file without a yes: %v", err)
	}
	if err := c.Delete(id, true); err != nil || len(c.History(9).Kept) != 0 {
		t.Errorf("it is still there: %v", err)
	}
	if c.BringBack(id, true) == nil || c.Delete(id, true) == nil || c.Delete("../files", true) == nil || c.BringBack("", true) == nil {
		t.Error("it finds a file that isn't there")
	}
	for _, f := range c.View().Findings {
		if f.Moved {
			t.Errorf("the page Scan can still bring it back: %+v", f)
		}
	}
	if len(c.problems) > 0 {
		t.Error(c.problems)
	}
}

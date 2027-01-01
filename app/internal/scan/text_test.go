package scan

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// Somebody sends this file to another person. So it has the same careful words as the page, and not the folder of the user.
func TestText(t *testing.T) {
	strange := file("invoice.pdf.exe", 1)
	strange.Program.Origin = guard.Origin{Internet: true, URL: "https://private-clinic.example/patients/4711/invoice.pdf.exe", Page: "https://private-clinic.example/sara"}
	program := homeFile("old.exe")
	strange.Reasons = []guard.Finding{{Why: "It is in a folder for temporary files.", Start: &guard.Start{Name: "Updater", Command: program + " --password=hunter2hunter2", Program: program, From: "HKCU Run"}}}
	c := newComputer(t, Engine{})
	c.o.Home, c.o.System = strings.TrimRight(homeFile(""), `/\`), "linux"
	c.o.Engine = quickly(guard.Report{Antivirus: defender, Known: 1, Findings: []guard.Found{strange},
		Extensions: []guard.Extension{{ID: "maker.theme", Version: "2", Editor: "Cursor"}},
		Parts: downloads(guard.Part{Total: 4, Done: 4, Scanned: 2, Look: 1, Missed: []guard.Missed{
			{Reason: guard.ReasonBig, Text: "Too big.", Count: 2, Files: []string{homeFile("film.iso")}}}})})
	if _, _, err := c.Text(TabComputer, "1.2.3"); err == nil {
		t.Error("there was no scan")
	}
	c.Quick()
	c.wait(t)
	c.last[TabComputer].report.Ended = time.Date(2027, 1, 4, 14, 10, 0, 0, time.Local)
	text, name, err := c.Text(TabComputer, "1.2.3")
	if err != nil || name != "Oopsdex scan 2027-01-04 14.10.txt" {
		t.Fatalf("got %q, %v", name, err)
	}
	if strings.Contains(text, c.o.Home) {
		t.Errorf("the folder of the user is in it:\n%s", text)
	}
	if strings.Contains(text, "private-clinic") {
		t.Errorf("it says which website somebody visited:\n%s", text)
	}
	if v := c.View(); !strings.Contains(fmt.Sprint(v.Findings[0].Facts), "private-clinic") {
		t.Error("the page doesn't say where it came from, so this test proves nothing")
	}
	// Each system has other words for who made a file.
	got := regexp.MustCompile(`(?m)^   Made by: .+\n`).ReplaceAllString(strings.ReplaceAll(text, `\`, "/"), "")
	if got != wantText {
		t.Errorf("got:\n%s", got)
	}
	c.o.System = "windows"
	if text, _, _ := c.Text(TabComputer, "1.2.3"); strings.Count(text, "\r\n") != strings.Count(text, "\n") {
		t.Error("the lines don't end like on Windows")
	}
	if _, _, err := c.Text(TabDownloads, "1.2.3"); err == nil {
		t.Error("new downloads have no result of their own")
	}
	c.o.Home = c.o.Home[:len(c.o.Home)-1] // another user, whose name begins the same way
	if text, _, _ := c.Text(TabComputer, "1.2.3"); strings.Contains(text, "~a") {
		t.Errorf("it cuts a name:\n%s", text)
	}
}

const wantText = `Result of a scan with Oopsdex 1.2.3

Read this file before you send it to somebody. It has names of files and folders of this
computer. Your own folder is written as ~, but your name can be in other places.

Ended:              4 January 2027, 14:10
Antivirus program:  Microsoft Defender

Result
------
1 thing to look at.
There is a reason to be careful with 1 program or file. Nobody looked at 2 files, so nobody knows whether there is malware.
It left out 1 finding that you know.

What it found
-------------
1. invoice.pdf.exe starts by itself from an unusual place
   - It starts by itself from an unusual place. It is in a folder for temporary files.
     Command: ~/old.exe --password=[hidden]
     Started by: HKCU Run
   - Two endings. The real one is the last one.
   Place: ~/invoice.pdf.exe
   What it is: a Windows program
   SHA-256: abababababababababababababababababababababababababababababababab

Where nobody knows whether there is malware
-------------------------------------------
Downloads: 2 files. Too big.
   ~/film.iso
   and 1 more

Extensions of an editor that came from a file
---------------------------------------------
maker.theme 2 (Cursor)

What Oopsdex looked at
----------------------
Downloads: 4 files, 1 to look at, 2 not scanned
`

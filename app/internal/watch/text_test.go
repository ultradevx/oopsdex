package watch

import (
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// Somebody who helps a friend asks first what starts with the computer. The file has the words of the
// page and every tab, but no password.
func TestText(t *testing.T) {
	c := newComputer(t)
	if _, _, err := c.watch.Text("1.2.3"); err == nil {
		t.Error("there is a file before the first look")
	}
	c.watch.o.Home, c.watch.o.System = "/home/sara/", "linux"
	backup := start("Backup", "/home/sara/bin/backup --password=hunter2hunter2 --to /media/disk")
	backup.Signed = guard.Valid
	chat := start("Chat", "/opt/chat")
	chat.Off = true
	c.starts = []guard.Start{backup, chat}
	c.unread = []string{"/etc/cron.d"}
	c.browsers = []guard.BrowserExtension{{ID: "aaa", Name: "Quick PDF", Version: "1.2.0", Browser: "Chrome", Profile: "Default", Folder: "/home/sara/pdf", How: guard.FromFolder, AllWebsites: true}}
	c.first()
	c.starts = append(c.starts, start("Loader", bad), start("Notes", "/opt/notes"))
	c.later()

	text, name, err := c.watch.Text("1.2.3")
	if err != nil || name != "Oopsdex starts by itself 2026-03-09 14.02.txt" {
		t.Fatalf("got %q, %v", name, err)
	}
	if strings.Contains(text, "hunter2") {
		t.Errorf("a password is in the file:\n%s", text)
	}
	if strings.Contains(text, "/home/sara") {
		t.Errorf("the folder of the user is in the file:\n%s", text)
	}
	if text != wantStarts {
		t.Errorf("got:\n%s", text)
	}

	c.watch.o.System = "windows"
	if text, _, _ := c.watch.Text("1.2.3"); strings.Count(text, "\r\n") != strings.Count(text, "\n") || !strings.Contains(text, "\r\n") {
		t.Error("the lines don't end like on Windows, so the old Notepad shows one long line")
	}
	c.watch.o.Home = "/home/sar" // another user, whose name begins the same way
	if text, _, _ := c.watch.Text("1.2.3"); strings.Contains(text, "~a") {
		t.Errorf("it cuts a name:\n%s", text)
	}
}

const wantStarts = `What starts by itself, from Oopsdex 1.2.3

Read this file before you send it to somebody. There can be private things in it, like the name
of a user in a folder. Your own folder is written as ~, but your name can be in other places.
Oopsdex never sends this file.

Last look: 9 March 2026, 14:02

Programs
--------
3 programs start by themselves, 1 is turned off, 1 to look at.

1. Loader
   Loader starts by itself with the computer, and is new since 14:02. It gets a new program from the internet each time and runs it at once. So whoever owns that address decides every day what your computer does, and an antivirus program finds no file.
   Status: It loads a program from the internet at each start
   Started by: HKCU Run
   Signed: Not known
   Command: mshta https://203.0.113.24/a.hta

2. Notes
   Status: New since 14:02
   Started by: HKCU Run
   Signed: Not known
   Command: /opt/notes

3. Backup
   Status: No warning sign
   Started by: HKCU Run
   Signed: Yes
   Command: ~/bin/backup --password=[hidden] --to /media/disk

4. Chat
   Status: Turned off
   Started by: HKCU Run
   Signed: Not known
   Command: /opt/chat

Editor extensions
-----------------
Extensions can read your code and your files.
maker.file 3 (Cursor): Came from a file
maker.colours 1.2 (VS Code): From the store

Browser extensions
------------------
These didn't come from the store, or a policy installed them. Oopsdex looks at Chrome, Edge, Brave and Firefox.

Quick PDF 1.2.0 (Chrome): From a folder
   Somebody loaded it from a folder on this computer. Developers do that with their own extensions. Malware does it too, because then the store can't check it.
   Profile: Default
   Folder: ~/pdf
   May read: All websites. So it sees your emails there, and what you type

Not readable
------------
Mostly, this needs an administrator. So nobody knows what is there.
/etc/cron.d
`

package cli

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// inTerminal runs a command in a real terminal with this many columns, and gives what somebody sees there.
func inTerminal(t *testing.T, columns uint16, args ...string) string {
	t.Helper()
	main, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skip(err)
	}
	defer main.Close()
	number, err := unix.IoctlGetInt(int(main.Fd()), unix.TIOCGPTN)
	if err == nil {
		err = unix.IoctlSetPointerInt(int(main.Fd()), unix.TIOCSPTLCK, 0)
	}
	if err != nil {
		t.Skip(err)
	}
	window, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", number), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skip(err)
	}
	if err := unix.IoctlSetWinsize(int(window.Fd()), unix.TIOCSWINSZ, &unix.Winsize{Row: 40, Col: columns}); err != nil {
		t.Fatal(err)
	}
	seen := make(chan string)
	go func() {
		text, _ := io.ReadAll(main) // it ends with an error when the window closes
		seen <- string(text)
	}()
	app := App{Handbook: os.DirFS("../.."), Stdin: strings.NewReader(""), Stdout: window, Stderr: window}
	app.Run(args)
	window.Close()
	return regexp.MustCompile("\x1b\\[[0-9;?]*[A-Za-z]").ReplaceAllString(strings.ReplaceAll(<-seen, "\r", ""), "")
}

func TestHelpInATerminal(t *testing.T) {
	t.Setenv("TERM", "xterm")
	wide, small := inTerminal(t, 100, "help"), inTerminal(t, 44, "help")
	for _, want := range []string{"● Your computer\n", "  oopsdex guard --file <file>  look at a program before you start it\n", "\nEverything on one page: oopsdex help --all\n"} {
		if !strings.Contains(wide, want) {
			t.Errorf("100 columns: %q is missing in:\n%s", want, wide)
		}
	}
	if want := "  oopsdex guard --file <file>\n    look at a program before you start it\n"; !strings.Contains(small, want) {
		t.Errorf("44 columns: %q is missing in:\n%s", want, small)
	}
	// Whatever the width is, no word gets lost.
	words := func(text string) string {
		return strings.Join(strings.Fields(strings.NewReplacer("●", "", ":", "").Replace(text)), " ")
	}
	for _, text := range []string{wide, small} {
		if got, want := words(text), words(shortHelp); got != want {
			t.Errorf("got\n%s\nwant\n%s", got, want)
		}
	}
	for l := range strings.SplitSeq(small, "\n") {
		if len([]rune(l)) > 44 {
			t.Errorf("too long for 44 columns: %q", l)
		}
	}
}

func TestListInATerminal(t *testing.T) {
	t.Setenv("TERM", "xterm")
	out := inTerminal(t, 100, "list", "laravel")
	for _, want := range []string{" errors\n\n  php/laravel/", " security checks\n\n  security/php/laravel/", "  Next   See one of them, with its fix: oopsdex show <id>\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("%q is missing in:\n%s", want, out)
		}
	}
	if _, out, _ := oopsdex("", "list", "laravel"); strings.Contains(out, "●") || strings.Contains(out, "Next") {
		t.Errorf("other programs get only the rows:\n%s", out)
	}
}

func TestErrorInATerminal(t *testing.T) {
	t.Setenv("TERM", "xterm")
	if got, want := inTerminal(t, 100, "explain", "--follow"), "● Error: --follow needs one log file, like:\n  oopsdex explain --follow storage/logs/laravel.log\n"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

package hook

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

const mark = "\x1b]oopsdex;WORD;"

func newRecorder(t testing.TB, to io.Writer) *recorder {
	file := filepath.Join(t.TempDir(), "last.json")
	t.Setenv(FileEnv, file)
	return &recorder{to: to, mark: []byte(mark), file: file, now: time.Now}
}

func TestRecorder(t *testing.T) {
	var screen bytes.Buffer
	r := newRecorder(t, &screen)
	r.moved = func(folder string) { screen.WriteString("{" + folder + "}") }
	write := func(text string) {
		t.Helper()
		// In small parts, because a mark can come in two of them.
		for len(text) > 0 {
			n := min(3, len(text))
			if _, err := io.WriteString(r, text[:n]); err != nil {
				t.Fatal(err)
			}
			text = text[n:]
		}
	}
	last := func() Failed {
		t.Helper()
		f, err := Last()
		if err != nil {
			t.Fatal(err)
		}
		if f == nil {
			return Failed{}
		}
		return *f
	}

	write("~ % ls\r\n" + mark + "start;ls\aapp.js\r\n" + mark + "end;0;/shop\a~ % ")
	if got := last(); got.Command != "" {
		t.Errorf("a command that works was saved: %+v", got)
	}
	write("npm run build\r\n" + mark + "start;npm run build\a\x1b[31mnpm error\x1b[0m code ERESOLVE\r\n" + mark + "end;1;/shop\a~ % ")
	got := last()
	if got.Command != "npm run build" || got.Code != 1 || got.Output != "npm error code ERESOLVE\n" {
		t.Errorf("got %+v", got)
	}
	// These don't take its place.
	write(mark + "start;true\a" + mark + "end;0;/shop\a")
	write(mark + "start;test -e x\a" + mark + "end;1;/shop\a")
	write(mark + "start;oopsdex explain\aNo known error\r\n" + mark + "end;1;/shop\a")
	write(mark + "start;/opt/bin/oopsdex check\a1 problem\r\n" + mark + "end;1;/shop\a")
	write("text of the prompt\r\n" + mark + "end;1;/shop\a") // Enter, without a command
	if now := last(); now != got {
		t.Errorf("the saved command changed to %+v", now)
	}
	write(mark + "start;cat other\a\x1b]oopsdex;WRONG;end;1;/evil\a\x1b]0;title\a\x1b")
	write("[1mFatal" + mark + "end;2;/shop\a")
	if got := last(); got.Command != "cat other" || got.Code != 2 || got.Output != "Fatal" {
		t.Errorf("got %+v", got)
	}

	want := "~ % ls\r\napp.js\r\n{/shop}~ % npm run build\r\n\x1b[31mnpm error\x1b[0m code ERESOLVE\r\n{/shop}~ % " +
		"{/shop}{/shop}No known error\r\n{/shop}1 problem\r\n{/shop}text of the prompt\r\n{/shop}" +
		"\x1b]oopsdex;WRONG;end;1;/evil\a\x1b]0;title\a\x1b[1mFatal{/shop}"
	if screen.String() != want {
		t.Errorf("the screen got\n%q\nwant\n%q", screen.String(), want)
	}

	info, err := os.Stat(r.file)
	if err != nil || info.Mode().Perm() != 0o600 && runtime.GOOS != "windows" { // it has no such rights
		t.Errorf("only its owner should be able to read the file: %v %v", info, err)
	}
	r.now = func() time.Time { return time.Now().Add(-Keep - time.Minute) }
	write(mark + "start;old\aerror\r\n" + mark + "end;1;/shop\a")
	if got := last(); got.Command != "" {
		t.Errorf("an old command is still there: %+v", got)
	}
}

func TestRecorderKeepsTheEnd(t *testing.T) {
	r := newRecorder(t, io.Discard)
	io.WriteString(r, mark+"start;make\a")
	line := strings.Repeat("x", 99) + "\n"
	for range 20_000 {
		io.WriteString(r, line)
	}
	io.WriteString(r, "the error\n"+mark+"end;2;/\a")
	f, err := Last()
	if err != nil || f == nil {
		t.Fatal(f, err)
	}
	if len(f.Output) > keepBytes || len(f.Output) < keepBytes/2 || !strings.HasSuffix(f.Output, "x\nthe error\n") || !strings.HasPrefix(f.Output, line) {
		t.Errorf("got %d bytes, from %q to %q", len(f.Output), f.Output[:20], f.Output[len(f.Output)-20:])
	}
}

func TestPlain(t *testing.T) {
	for in, want := range map[string]string{
		"a\r\nb\r\n":                            "a\nb\n",
		"10%\r50%\r100%\r\ndone":                "10%\n50%\n100%\ndone",
		"\x1b[2K\x1b[1G⠋ building\x1b[?25l":     "⠋ building",
		"\x1b(B\x1b=x\x1b]8;;https://a\x1b\\y":  "xy",
		"a\x1b[?1049hsecret screen\x1b[?1049lb": "ab",
		"\x1b[":                                 "",
		"\x1b":                                  "",
		"a\xffb":                                "a\uFFFDb",
	} {
		if got := plain([]byte(in)); got != want {
			t.Errorf("plain(%q) = %q, want %q", in, got, want)
		}
	}
}

// Whatever a program writes, all of it must come to the screen, in the same order.
func FuzzRecorder(f *testing.F) {
	f.Add([]byte("a\x1b]oopsdex;WORD;end;1;/\ab"), 3)
	f.Add([]byte("\x1b\x1b]oopsdex;WORD\x1b[31m\x1b]"), 1)
	f.Fuzz(func(t *testing.T, text []byte, size int) {
		if size < 1 || bytes.Contains(text, []byte(mark)) {
			return
		}
		var screen bytes.Buffer
		r := newRecorder(t, &screen)
		io.WriteString(r, mark+"start;x\a")
		for part := text; len(part) > 0; {
			n := min(size, len(part))
			r.Write(part[:n])
			part = part[n:]
		}
		io.WriteString(r, "\n"+mark+"end;1;/\a")
		if want := string(text) + "\n"; screen.String() != want {
			t.Errorf("the screen got %q, want %q", screen.String(), want)
		}
	})
}

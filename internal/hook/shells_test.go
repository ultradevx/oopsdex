//go:build linux || darwin

package hook

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

// terminal is what somebody sees: a shell that runs in it, and the text on its screen.
type terminal struct {
	t      *testing.T
	keys   *os.File
	mutex  sync.Mutex
	screen bytes.Buffer
	seen   int // the text before this was looked at
}

func (s *terminal) text() string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.screen.String()
}

// until waits for a text on the screen, after the last one, and returns what came before it.
func (s *terminal) until(want string) string {
	s.t.Helper()
	for end := time.Now().Add(10 * time.Second); time.Now().Before(end); time.Sleep(10 * time.Millisecond) {
		rest := s.text()[s.seen:]
		if at := strings.Index(rest, want); at >= 0 {
			s.seen += at + len(want)
			return rest[:at]
		}
	}
	s.t.Fatalf("%q never came. The screen has:\n%q", want, s.text()[s.seen:])
	return ""
}

func (s *terminal) do(command string) {
	s.t.Helper()
	s.keys.WriteString(command + "\r")
}

// TestShells types commands into each real shell, like somebody at a terminal.
func TestShells(t *testing.T) {
	if testing.Short() {
		t.Skip("this builds the program")
	}
	bin := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "oopsdex"), "../..").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, tt := range []struct{ name, start, file string }{
		{"zsh", "zsh", ".zshrc"},
		{"bash", "bash", ".bashrc"},
		{"bash 3.2 of macOS, as a login shell", "/bin/bash --login", ".bash_profile"},
		{"fish", "fish", ".config/fish/config.fish"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			words := strings.Fields(tt.start)
			shell := filepath.Base(words[0])
			if _, err := exec.LookPath(words[0]); err != nil {
				t.Skip(shell + " isn't installed here")
			}
			tmp := t.TempDir()
			// Not t.TempDir: fish still writes into it in the background when the test is over.
			home, err := os.MkdirTemp("", "oopsdex-home-*")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(home) })
			start := `eval "$(oopsdex hook ` + shell + `)"` + "\nPS1='READY> '\n"
			if shell == "fish" {
				start = "oopsdex hook fish | source\nfunction fish_prompt; echo 'READY> '; end\nset -g fish_greeting\n"
			}
			file := filepath.Join(home, tt.file)
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte(start), 0o600); err != nil {
				t.Fatal(err)
			}
			// Ubuntu's own start file asks a question if a folder in the PATH belongs to somebody else.
			if err := os.WriteFile(filepath.Join(home, ".zshenv"), []byte("skip_global_compinit=1\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			keys, tty, err := openTerminal()
			if err != nil {
				t.Fatal(err)
			}
			if err := setSize(keys, 33, 111); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command(words[0], words[1:]...)
			cmd.Dir = home
			cmd.Env = []string{"HOME=" + home, "TMPDIR=" + tmp, "TERM=xterm-256color", "LANG=en_US.UTF-8", "NO_COLOR=1",
				"BASH_SILENCE_DEPRECATION_WARNING=1", "PATH=" + bin + ":" + os.Getenv("PATH")}
			cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			tty.Close()
			s := &terminal{t: t, keys: keys}
			go func() {
				part := make([]byte, 4096)
				for {
					n, err := keys.Read(part)
					s.mutex.Lock()
					s.screen.Write(part[:n])
					s.mutex.Unlock()
					if err != nil {
						return
					}
				}
			}()
			t.Cleanup(func() {
				cmd.Process.Kill()
				keys.Close()
			})

			s.until("READY> ")
			s.do("stty size; test -t 1 && echo a tty")
			s.until("33 111") // the size of the real terminal
			s.until("a tty")
			s.do("oopsdex explain")
			s.until("No command has failed in this terminal")
			s.until("Paste the error")
			keys.WriteString("\x03") // Ctrl+C ends it, and not the shell
			s.until("READY> ")

			s.do(`sh -c 'echo "SQLSTATE[HY000] [2002] Connection"" refused"; exit 3'`)
			s.until("Connection refused")
			s.do("mkdir -p 'a b' && cd 'a b' && echo in $PWD")
			s.until("in /")
			s.do("oopsdex explain")
			if got := s.until("which failed just now"); !strings.Contains(got, "Explaining the output of sh -c") {
				t.Errorf("it doesn't say which command failed: %q", got)
			}
			s.until("Laravel can't reach the database server")
			s.do("env | grep -c OOPSDEX_HOOK_MARK; echo done")
			s.until("0\r\ndone") // a command can't see the secret word

			files, _ := filepath.Glob(filepath.Join(tmp, "oopsdex-hook-*", "last.json"))
			if len(files) != 1 {
				t.Fatalf("there should be one saved command: %v", files)
			}
			if info, err := os.Stat(filepath.Dir(files[0])); err != nil || info.Mode().Perm() != 0o700 {
				t.Errorf("only its owner should be able to open the folder: %v %v", info.Mode(), err)
			}
			// One program does both. With "echo; sleep", Zsh can miss a Ctrl+C that comes between them,
			// also without the hook.
			s.do(`sh -c 'echo g""o; exec sleep 30'`)
			s.until("go")
			keys.WriteString("\x03")
			s.until("READY> ")
			s.do("exit 7")
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatalf("the shell doesn't end. The screen has:\n%q", s.text()[s.seen:])
			}
			if code := cmd.ProcessState.ExitCode(); code != 7 {
				t.Errorf("the exit code is %d, want 7", code)
			}
			if strings.Contains(s.text(), "\x1b]oopsdex") {
				t.Error("a mark came to the screen")
			}
			if left, _ := filepath.Glob(filepath.Join(tmp, "oopsdex-hook-*")); len(left) > 0 {
				t.Errorf("the saved output is still there: %v", left)
			}
		})
	}
}

// TestShellsWithoutHook: whatever goes wrong with the hook, somebody still gets one shell that works.
func TestShellsWithoutHook(t *testing.T) {
	if testing.Short() {
		t.Skip("this builds the program")
	}
	bin := t.TempDir()
	if out, err := exec.Command("go", "build", "-o", filepath.Join(bin, "oopsdex"), "../..").CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	// In some containers, a shell can't find out the name of its terminal.
	if err := os.WriteFile(filepath.Join(bin, "tty"), []byte("#!/bin/sh\necho 'not a tty'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct{ name, start, setting, want string }{
		{"a terminal without a name", "bash", "X=1", "hook yes off no"},
		{"no folder for the file", "bash", "TMPDIR=/nope", "hook no off no"},
		{"switched off", "bash", offEnv + "=1", "hook no off yes"},
		{"it fails after the check", "oopsdex hook --start bash", "TMPDIR=/nope", "hook no off yes"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			home := t.TempDir()
			start := `eval "$(oopsdex hook bash)"` + "\nPS1='READY> '\n"
			if err := os.WriteFile(filepath.Join(home, ".bashrc"), []byte(start), 0o600); err != nil {
				t.Fatal(err)
			}
			keys, tty, err := openTerminal()
			if err != nil {
				t.Fatal(err)
			}
			words := strings.Fields(tt.start)
			if words[0] == "oopsdex" {
				words[0] = filepath.Join(bin, words[0])
			}
			cmd := exec.Command(words[0], words[1:]...)
			cmd.Dir = home
			cmd.Env = []string{"HOME=" + home, "TMPDIR=" + home, "TERM=xterm-256color", "BASH_SILENCE_DEPRECATION_WARNING=1",
				"PATH=" + bin + ":" + os.Getenv("PATH"), tt.setting}
			cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			tty.Close()
			s := &terminal{t: t, keys: keys}
			go func() {
				part := make([]byte, 4096)
				for {
					n, err := keys.Read(part)
					s.mutex.Lock()
					s.screen.Write(part[:n])
					s.mutex.Unlock()
					if err != nil {
						return
					}
				}
			}()
			t.Cleanup(func() {
				ended := make(chan struct{})
				go func() {
					cmd.Wait()
					close(ended)
				}()
				for waiting := true; waiting; {
					cmd.Process.Signal(syscall.SIGHUP) // it also ends a shell inside of it
					select {
					case <-ended:
						waiting = false
					case <-time.After(200 * time.Millisecond): // Bash can miss the first one
					}
				}
				keys.Close()
			})
			s.until("READY> ")
			s.do(`echo "hook" ${OOPSDEX_HOOK_FILE:+yes} ${OOPSDEX_HOOK_FILE:-no} "off" ${OOPSDEX_HOOK_OFF:+yes} ${OOPSDEX_HOOK_OFF:-no} | sed 's# /[^ ]*##; s/yes 1/yes/'`)
			s.until(tt.want)
		})
	}
}

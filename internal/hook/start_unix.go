//go:build linux || darwin

package hook

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/term"
)

// Ready says whether Start can work here.
func Ready() error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("this only works in a terminal")
	}
	control, tty, err := openTerminal()
	if err != nil {
		return err
	}
	tty.Close()
	control.Close()
	folder, err := newFolder() // Start needs one, and a full disk has no room for it
	if err != nil {
		return err
	}
	return os.Remove(folder)
}

// Start runs a shell, like "zsh" or "/bin/bash --login", in a terminal of its own, and passes
// everything on until the shell ends. It returns the exit code of the shell.
//
// It runs in the place of the shell that somebody opened. If it only returned an error, their
// terminal would close. So then they get their shell without the hook.
func Start(shell ...string) (int, error) {
	folder, err := newFolder()
	if err != nil {
		return 0, without(err, shell)
	}
	defer os.RemoveAll(folder)
	control, tty, err := openTerminal()
	if err != nil {
		os.RemoveAll(folder)
		return 0, without(err, shell)
	}
	defer control.Close()
	copySize(control)
	// Also its settings, like which key deletes a letter, and that a letter can have several bytes.
	if settings, err := term.GetState(int(os.Stdin.Fd())); err == nil {
		term.Restore(int(tty.Fd()), settings)
	}

	mark := rand.Text()
	file := filepath.Join(folder, "last.json")
	cmd := exec.Command(shell[0], shell[1:]...)
	cmd.Env = append(os.Environ(), FileEnv+"="+file, ttyEnv+"="+tty.Name(), markEnv+"="+mark)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = tty, tty, tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err := cmd.Start(); err != nil {
		tty.Close()
		os.RemoveAll(folder)
		return 0, without(err, shell)
	}
	tty.Close() // the shell has it now, and reading ends when the last program lets go of it

	// Each key goes to the shell as it is, also Ctrl+C.
	if before, err := term.MakeRaw(int(os.Stdin.Fd())); err == nil {
		defer term.Restore(int(os.Stdin.Fd()), before)
	}
	signals := make(chan os.Signal, 4)
	signal.Notify(signals, syscall.SIGWINCH, syscall.SIGTERM, syscall.SIGHUP)
	// Nothing should come from the keyboard anymore, but another program can send these.
	signal.Ignore(syscall.SIGINT, syscall.SIGQUIT, syscall.SIGTSTP)
	go func() {
		clean := time.NewTicker(time.Minute)
		for {
			select {
			case s := <-signals:
				if s == syscall.SIGWINCH {
					copySize(control)
				} else {
					cmd.Process.Signal(s.(syscall.Signal)) // the shell ends, and then this program too
				}
			case <-clean.C:
				if info, err := os.Stat(file); err == nil && time.Since(info.ModTime()) > Keep {
					os.Remove(file)
				}
			}
		}
	}()
	go io.Copy(control, os.Stdin)

	r := &recorder{to: os.Stdout, mark: []byte("\x1b]oopsdex;" + mark + ";"), file: file, now: time.Now,
		moved: func(folder string) { os.Chdir(folder) }} // it's fine if that fails
	done := make(chan struct{})
	go func() {
		io.Copy(r, control) // ends with an error when the terminal has no program anymore
		close(done)
	}()
	err = cmd.Wait()
	select {
	case <-done:
	case <-time.After(time.Second): // a program in the background still has the terminal
	}
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return 0, err
	}
	if status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		return 128 + int(status.Signal()), nil
	}
	return cmd.ProcessState.ExitCode(), nil
}

// without puts the shell in the place of this program, without the hook. It only returns if that
// fails too.
func without(reason error, shell []string) error {
	fmt.Fprintf(os.Stderr, "The hook of Oopsdex can't start here (%v), so this is your shell without it.\n", reason)
	name, err := exec.LookPath(shell[0])
	if err != nil {
		return errors.Join(reason, err)
	}
	return errors.Join(reason, syscall.Exec(name, shell, append(os.Environ(), offEnv+"=1")))
}

// newFolder makes a private folder for this terminal, and removes the ones that are left from
// terminals that ended without saying goodbye.
func newFolder() (string, error) {
	old, _ := filepath.Glob(filepath.Join(os.TempDir(), "oopsdex-hook-*", "last.json"))
	for _, name := range old {
		info, err := os.Lstat(name)
		if err != nil || !info.Mode().IsRegular() || time.Since(info.ModTime()) < 2*Keep {
			continue
		}
		if s, ok := info.Sys().(*syscall.Stat_t); ok && int(s.Uid) == os.Getuid() {
			os.Remove(name)
			os.Remove(filepath.Dir(name))
		}
	}
	return os.MkdirTemp("", "oopsdex-hook-*") // only the owner can open it
}

func ioctl(f *os.File, request, value uintptr) error {
	if _, _, code := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), request, value); code != 0 {
		return code
	}
	return nil
}

//go:build !windows

package clipboard

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
	"unicode/utf8"
)

// readTime is how long a tool may take. On Linux, it asks the program where the text was
// copied, and that one can hang.
const readTime = 10 * time.Second

// Read returns the text in the clipboard, from the tool of this system.
func Read() (string, error) {
	command, err := tool(runtime.GOOS, os.Getenv, func(name string) bool {
		_, err := exec.LookPath(name)
		return err == nil
	})
	if err != nil {
		return "", err
	}
	return read(command, readTime)
}

// tool returns the command that prints the clipboard.
func tool(system string, env func(string) string, installed func(string) bool) ([]string, error) {
	if system == "darwin" {
		return []string{"pbpaste"}, nil // every Mac has it
	}
	wayland, x11 := env("WAYLAND_DISPLAY") != "", env("DISPLAY") != ""
	switch {
	case wayland && installed("wl-paste"):
		return []string{"wl-paste", "--no-newline"}, nil
	case x11 && installed("xclip"): // Wayland has it too, for older programs
		return []string{"xclip", "-o", "-selection", "clipboard"}, nil
	case wayland:
		return nil, errors.New("to read the clipboard, Oopsdex needs the program wl-paste. Install the package wl-clipboard, like: sudo apt install wl-clipboard")
	case x11:
		return nil, errors.New("to read the clipboard, Oopsdex needs the program xclip. Install it, like: sudo apt install xclip")
	}
	return nil, errors.New("this terminal can't reach a clipboard, because it has no display, like over SSH. " +
		"Paste the error instead: start oopsdex explain, and press Ctrl+D after it")
}

// read runs the tool and returns what it prints.
func read(command []string, limit time.Duration) (string, error) {
	ctx, stop := context.WithTimeout(context.Background(), limit)
	defer stop()
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.WaitDelay = time.Second // if the tool is a script, a program that it started can stay longer
	if runtime.GOOS == "darwin" {
		// Without this, pbpaste writes "?" for every letter that ASCII doesn't have.
		cmd.Env = append(os.Environ(), "LC_ALL=en_US.UTF-8")
	}
	out, err := cmd.Output()
	var exit *exec.ExitError
	switch {
	case ctx.Err() != nil:
		return "", fmt.Errorf("%s didn't answer, so the clipboard can't be read", command[0])
	case errors.As(err, &exit):
		// For an empty clipboard too, like "Nothing is copied".
		if says := strings.TrimSpace(string(exit.Stderr)); says != "" {
			return "", fmt.Errorf("%w (%s says: %s)", ErrNoText, command[0], strings.Join(strings.Fields(says), " "))
		}
		return "", ErrNoText
	case err != nil:
		return "", err
	}
	text := string(out)
	if strings.TrimSpace(text) == "" || strings.ContainsRune(text, 0) || !utf8.ValidString(text) {
		return "", ErrNoText // a picture, for example
	}
	return text, nil
}

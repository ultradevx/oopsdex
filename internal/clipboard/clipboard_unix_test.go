//go:build !windows

package clipboard

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestTool(t *testing.T) {
	for _, tt := range []struct{ system, env, installed, want, message string }{
		{system: "darwin", want: "pbpaste"},
		{system: "linux", env: "WAYLAND_DISPLAY DISPLAY", installed: "wl-paste xclip", want: "wl-paste --no-newline"},
		{system: "linux", env: "WAYLAND_DISPLAY DISPLAY", installed: "xclip", want: "xclip -o -selection clipboard"},
		{system: "linux", env: "WAYLAND_DISPLAY DISPLAY", message: "sudo apt install wl-clipboard"},
		{system: "linux", env: "WAYLAND_DISPLAY", installed: "xclip", message: "sudo apt install wl-clipboard"},
		{system: "linux", env: "DISPLAY", installed: "wl-paste xclip", want: "xclip -o -selection clipboard"},
		{system: "freebsd", env: "DISPLAY", installed: "wl-paste", message: "sudo apt install xclip"},
		{system: "linux", installed: "wl-paste xclip", message: "over SSH"},
	} {
		has := func(list, name string) bool { return slices.Contains(strings.Fields(list), name) }
		command, err := tool(tt.system, func(name string) string {
			if has(tt.env, name) {
				return "x"
			}
			return ""
		}, func(name string) bool { return has(tt.installed, name) })
		if got := strings.Join(command, " "); got != tt.want || (err != nil) != (tt.message != "") || err != nil && !strings.Contains(err.Error(), tt.message) {
			t.Errorf("%s with %q and %q: got %q, %v", tt.system, tt.env, tt.installed, got, err)
		}
	}
}

// TestRead uses a shell in place of the tools, so it needs no clipboard.
func TestRead(t *testing.T) {
	shell := func(script string) []string { return []string{"sh", "-c", script} }
	if got, err := read(shell(`printf 'Fehler: "größer"\n  at 1\n'`), time.Minute); err != nil || got != "Fehler: \"größer\"\n  at 1\n" {
		t.Errorf("got %q, %v", got, err)
	}
	for name, script := range map[string]string{
		"empty":     "printf ' \\n'",
		"a picture": `printf '\211PNG\r\n\032\n\000\000'`,
		"wl-paste":  "echo Nothing is copied >&2; exit 1",
		"no reason": "exit 1",
	} {
		if got, err := read(shell(script), time.Minute); !errors.Is(err, ErrNoText) || got != "" {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
	if _, err := read(shell("echo no such display >&2; exit 1"), time.Minute); err == nil || !strings.Contains(err.Error(), "no such display") {
		t.Errorf("the message of the tool is missing: %v", err)
	}
	if _, err := read(shell("exec sleep 60"), 50*time.Millisecond); err == nil || !strings.Contains(err.Error(), "didn't answer") {
		t.Errorf("a tool that hangs: %v", err)
	}
	start := time.Now()
	if _, err := read(shell("sleep 60; exit"), 50*time.Millisecond); err == nil || !strings.Contains(err.Error(), "didn't answer") || time.Since(start) > 30*time.Second {
		t.Errorf("a script that starts a tool that hangs: %v after %s", err, time.Since(start))
	}
}

func TestWriter(t *testing.T) {
	for _, tt := range []struct{ system, env, installed, want string }{
		{system: "darwin", want: "pbcopy"},
		{system: "darwin", env: "SSH_CONNECTION"}, // the other Mac has the clipboard, and not the person
		{system: "linux", env: "WAYLAND_DISPLAY DISPLAY", installed: "wl-copy xclip", want: "wl-copy"},
		{system: "linux", env: "WAYLAND_DISPLAY DISPLAY", installed: "xclip", want: "xclip -i -selection clipboard"},
		{system: "linux", env: "WAYLAND_DISPLAY", installed: "xclip"},
		{system: "linux", env: "DISPLAY", installed: "wl-copy"},
		{system: "linux", installed: "wl-copy xclip"},
	} {
		has := func(list, name string) bool { return slices.Contains(strings.Fields(list), name) }
		command := writer(tt.system, func(name string) string {
			if has(tt.env, name) {
				return "x"
			}
			return ""
		}, func(name string) bool { return has(tt.installed, name) })
		if got := strings.Join(command, " "); got != tt.want {
			t.Errorf("%s with %q and %q: got %q, want %q", tt.system, tt.env, tt.installed, got, tt.want)
		}
	}
}

// TestWrite uses a shell in place of the tools, so it changes no clipboard.
func TestWrite(t *testing.T) {
	file := filepath.Join(t.TempDir(), "copied")
	const text = "1. Größer: `php artisan`\n"
	// A tool like xclip stays in the background with the text.
	if err := write([]string{"sh", "-c", `cat > "$0"; sleep 30 &`, file}, text, 10*time.Second); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(file); err != nil || string(got) != text {
		t.Errorf("got %q, %v", got, err)
	}
	if write([]string{"sh", "-c", "exit 1"}, text, time.Minute) == nil {
		t.Error("the tool failed, but nobody says so")
	}
	if err := write([]string{"sh", "-c", "exec sleep 60"}, text, 50*time.Millisecond); err == nil || !strings.Contains(err.Error(), "didn't answer") {
		t.Errorf("a tool that hangs: %v", err)
	}
}

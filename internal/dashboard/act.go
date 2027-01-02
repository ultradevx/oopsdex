package dashboard

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/ultradevx/oopsdex/internal/clipboard"
	"github.com/ultradevx/oopsdex/internal/editor"
)

// target is a place that an editor can open. The file is relative to the project, as it is, and never cleaned or cut.
type target struct {
	file string
	line int // 0 if nobody knows it
}

// helper does what the dashboard can't do by itself: it opens an editor and copies a text. Without a function, the
// dashboard doesn't show the key for it.
type helper struct {
	editor string // its name, like "VS Code"
	open   func(file string, line int) error
	copy   func(text string) error
}

// newHelper looks for an editor on this computer.
func newHelper() helper {
	h := helper{copy: clipboard.Write}
	if !hasWindows(runtime.GOOS, os.Getenv) {
		return h
	}
	if found := editor.Find(); len(found) > 0 {
		h.editor, h.open = found[0].Name, found[0].Open
	}
	return h
}

// hasWindows says whether a program that starts here can show a window to the person. Over SSH, it would open on the other
// computer, where nobody sees it.
func hasWindows(system string, env func(string) string) bool {
	if system == "linux" && env("DISPLAY") == "" && env("WAYLAND_DISPLAY") == "" {
		return false
	}
	return env("SSH_CONNECTION") == "" && env("SSH_TTY") == ""
}

// openFile opens a file of the project, and says what happened. The editor gets the whole path.
func (h helper) openFile(root string, t target) string {
	file := filepath.Join(root, filepath.FromSlash(t.file))
	if info, err := os.Stat(file); err != nil || !info.Mode().IsRegular() {
		return t.file + " isn't there any more."
	}
	if err := h.open(file, t.line); err != nil {
		return fmt.Sprintf("Couldn't open %s: %v", h.editor, err)
	}
	return "" // the editor shows it
}

// copyText copies a text, like the fix, and says what happened. It only says that it is copied if that is certain. Where no program can
// do it, like over SSH, it returns the code that asks the terminal to. Many do, but none of them answers.
func (h helper) copyText(what, text string) (says, ask string) {
	switch err := h.copy(text); {
	case errors.Is(err, clipboard.ErrNoTool):
		return "Asked your terminal to copy the " + what + ". Not every terminal does that, so paste it to see.", askToCopy(text)
	case err != nil:
		return fmt.Sprintf("Couldn't copy the %s: %v", what, err), ""
	}
	return "Copied the " + what + ".", ""
}

// askToCopy is the code OSC 52. The text is in Base64, so nothing in it can be a code for the terminal.
func askToCopy(text string) string {
	return "\x1b]52;c;" + base64.StdEncoding.EncodeToString([]byte(text)) + "\a"
}

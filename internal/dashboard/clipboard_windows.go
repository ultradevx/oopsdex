package dashboard

import clip "github.com/ultradevx/oopsdex/internal/clipboard"

// clipboardText returns the text that the user copied, or nothing. Windows Terminal pastes by
// itself. The older console window doesn't while keys arrive one by one: there, Ctrl+V is
// a key like the others.
func clipboardText() string {
	text, err := clip.Read()
	if err != nil {
		return ""
	}
	return text[:min(len(text), maxPaste)]
}

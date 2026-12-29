package dashboard

import clip "github.com/ultradevx/oopsdex/internal/clipboard"

// clipboard returns the text that the user copied, or nothing. Windows Terminal pastes by
// itself. The older console window doesn't while keys arrive one by one: there, Ctrl+V is
// a key like the others.
func clipboard() string {
	text, err := clip.Read()
	if err != nil {
		return ""
	}
	return text[:min(len(text), maxPaste)]
}

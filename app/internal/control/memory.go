package control

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// memory is a small file next to the settings. It has what was there before Oopsdex changed it, so that somebody can
// undo it, also after a restart.
type memory struct {
	Kept []kept   `json:"kept,omitempty"`
	Path pathKept `json:"path,omitzero"`

	file string
}

// kept is one thing that Oopsdex changed.
type kept struct {
	Back Change    `json:"back"`           // this brings back what was there before
	Set  *Change   `json:"set,omitempty"`  // this is there now. If it isn't, somebody else has changed it after that
	Next *Change   `json:"next,omitempty"` // Oopsdex was about to change it to this
	When time.Time `json:"when,omitzero"`
}

func openMemory(file string) *memory {
	m := &memory{}
	if data, err := os.ReadFile(file); err != nil || json.Unmarshal(data, m) != nil {
		m = &memory{}
	}
	m.Kept = slices.DeleteFunc(m.Kept, func(k kept) bool {
		return !k.Back.valid() || k.Set != nil && !k.Set.valid() || k.Next != nil && !k.Next.valid()
	})
	m.file = file
	return m
}

func (m *memory) save() error {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.file), 0o700); err != nil {
		return err
	}
	return os.WriteFile(m.file, append(data, '\n'), 0o600)
}

// undone says whether a change can be undone in Oopsdex. The rules of the firewall and the websites aren't here: Windows
// itself has them, in a group and in lines of their own.
func (c Change) undone() bool { return c.Kind != Block && c.Kind != Website }

// plan remembers what is there, before Oopsdex changes it.
func (m *memory) plan(s System, changes []Change, now time.Time) error {
	for _, c := range changes {
		if !c.undone() {
			continue
		}
		was, err := before(s, c)
		if err != nil {
			return err
		}
		i := m.about(c)
		if i < 0 {
			m.Kept = append(m.Kept, kept{Back: was[0]})
			i = len(m.Kept) - 1
		}
		m.Kept[i].Next, m.Kept[i].When = &c, now
	}
	return m.save()
}

func (m *memory) about(c Change) int {
	return slices.IndexFunc(m.Kept, func(k kept) bool { return k.Back.thing() == c.thing() })
}

// settle compares the file with the computer. What somebody else has changed isn't ours any more, and a change that
// didn't happen neither.
func (m *memory) settle(s System) {
	size := len(m.Kept)
	changed := false
	for i := range m.Kept {
		k := &m.Kept[i]
		if k.Next == nil {
			continue
		}
		if holds(s, *k.Next) {
			k.Set = k.Next
		}
		k.Next, changed = nil, true
	}
	m.Kept = slices.DeleteFunc(m.Kept, func(k kept) bool {
		return k.Set == nil || !holds(s, *k.Set) || holds(s, k.Back)
	})
	if changed || len(m.Kept) != size {
		m.save() // if this fails, the next look does the same again
	}
}

// holds says whether the computer is like after this change.
func holds(s System, c Change) bool {
	is, err := before(s, c)
	return err == nil && len(is) == 1 && same(is[0], c)
}

func same(a, b Change) bool {
	if a.Kind != b.Kind || a.thing() != b.thing() || a.On != b.On || a.Where != b.Where {
		return false
	}
	if (a.Number == nil) != (b.Number == nil) || (a.Tries == nil) != (b.Tries == nil) {
		return false
	}
	return (a.Number == nil || *a.Number == *b.Number) && (a.Tries == nil || *a.Tries == *b.Tries)
}

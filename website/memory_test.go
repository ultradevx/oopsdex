package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// TestMemory checks that a build goes on with the last answers when GitHub refuses a question, but not for ever.
func TestMemory(t *testing.T) {
	refused := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusForbidden) }))
	t.Cleanup(refused.Close)
	no := github{api: refused.URL}
	now := time.Date(2027, 1, 1, 1, 0, 0, 0, time.UTC)
	file := filepath.Join(t.TempDir(), "github.json")

	var first, later, late site
	if err := first.askGitHub(no, readMemory(file), now); err == nil {
		t.Error("without an old answer, nothing can replace the new one")
	}
	m := readMemory(file)
	if err := first.askGitHub(fakeGitHub(t), m, now); err != nil {
		t.Fatal(err)
	}
	if err := m.save(file); err != nil {
		t.Fatal(err)
	}

	m = readMemory(file)
	if err := later.askGitHub(no, m, now.Add(longest)); err != nil {
		t.Fatal(err)
	}
	if later.Version != "v9.8.7" || len(later.Tasks) < 5 || len(later.pictures) != 3 || len(later.made) == 0 {
		t.Errorf("the last answers are not complete: %q, %d tasks, %d pictures, %d commits", later.Version, len(later.Tasks), len(later.pictures), len(later.made))
	}
	if !reflect.DeepEqual(later.Tasks, first.Tasks) || !reflect.DeepEqual(later.pictures, first.pictures) || !reflect.DeepEqual(later.made, first.made) {
		t.Error("the last answers changed in the file")
	}
	for i, p := range later.People {
		if want := first.People[i]; p.Name != want.Name || p.Picture != want.Picture {
			t.Errorf("person %d is %+v, want %+v", i, p, want)
		}
	}
	// An old answer doesn't get younger when a build takes it.
	if err := late.askGitHub(no, m, now.Add(longest+time.Minute)); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("after that time, the build must stop and say why: %v", err)
	}

	if err := os.WriteFile(file, []byte("{broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if m := readMemory(file); len(m) != 0 {
		t.Errorf("a broken file must count as an empty one: %v", m)
	}
}

package main

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPack(t *testing.T) {
	at := time.Date(2026, 12, 29, 10, 41, 36, 0, time.UTC)
	make := func(names ...string) string {
		folder := t.TempDir()
		for _, name := range names {
			path := filepath.Join(folder, name)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte("text of "+name), 0o600); err != nil {
				t.Fatal(err)
			}
			// Another time for each folder
			if err := os.Chtimes(path, time.Now(), time.Now().Add(-time.Duration(len(folder))*time.Hour)); err != nil {
				t.Fatal(err)
			}
		}
		out := filepath.Join(t.TempDir(), "new.zip")
		if err := pack(out, folder, at); err != nil {
			t.Fatal(err)
		}
		return out
	}
	first, second := make("b.txt", "a/c.txt", "[x].xml"), make("[x].xml", "a/c.txt", "b.txt")
	x, _ := os.ReadFile(first)
	if y, _ := os.ReadFile(second); !bytes.Equal(x, y) {
		t.Error("the same files should give the same ZIP file")
	}

	r, err := zip.OpenReader(first)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if len(r.File) != 3 {
		t.Fatalf("got %d files", len(r.File))
	}
	for _, f := range r.File {
		in, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		if text, _ := io.ReadAll(in); string(text) != "text of "+f.Name || !f.Modified.Equal(at) || f.Mode() != 0o644 {
			t.Errorf("%s: %q, %v, %v", f.Name, text, f.Modified, f.Mode())
		}
		if len(f.Extra) > 0 {
			t.Errorf("%s has extra fields, which Open VSX refuses", f.Name)
		}
		in.Close()
	}
	if err := pack(filepath.Join(t.TempDir(), "new.zip"), filepath.Join(t.TempDir(), "nope"), at); err == nil {
		t.Error("a missing folder should give an error")
	}
}

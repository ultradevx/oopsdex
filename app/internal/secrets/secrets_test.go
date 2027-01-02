package secrets

import (
	"bytes"
	"compress/gzip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	files "github.com/ultradevx/oopsdex/handbook"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

func newHider(t *testing.T) *Hider {
	t.Helper()
	checks, err := handbook.LoadChecks(files.Files)
	if err != nil {
		t.Fatal(err)
	}
	return New(Options{Checks: checks, Clean: clean.New(checks), Changed: func() {}})
}

const log = "start\nDATABASE_URL=postgres://sara:geheim123@db.example.com/shop\nmail to sara@my-shop.de from 203.0.113.9\n"

func wait(t *testing.T, h *Hider) View {
	t.Helper()
	for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if v := h.View(); v.State == StateDone {
			return v
		}
	}
	t.Fatal("it doesn't end")
	return View{}
}

func TestHide(t *testing.T) {
	h := newHider(t)
	if _, err := h.Text(); err == nil || h.View().State != StateReady {
		t.Error("there is a result before the first text")
	}
	v, err := h.Hide(log, Keep{})
	if err != nil || strings.Contains(v.Text, "geheim123") || strings.Contains(v.Text, "sara@") || strings.Contains(v.Text, "203.0.113.9") || !strings.HasPrefix(v.Text, "start\nDATABASE_URL=postgres://") || v.More {
		t.Errorf("got %+v, %v", v, err)
	}
	if !strings.Contains(v.Says, "Read it before you share it") {
		t.Errorf("it must say that somebody has to look: %s", v.Says)
	}
	v, _ = h.Hide(log, Keep{Emails: true, IPs: true, Users: true})
	if strings.Contains(v.Text, "geheim123") || !strings.Contains(v.Text, "sara@my-shop.de from 203.0.113.9") {
		t.Errorf("a password stays hidden, and the rest stays: %s", v.Text)
	}
	if all, err := h.Text(); err != nil || all != v.Text {
		t.Errorf("got %q, %v", all, err)
	}
	h.Forget()
	if _, err := h.Text(); err == nil || h.View() != (View{State: StateReady}) {
		t.Errorf("it still knows %+v", h.View())
	}
	if _, err := h.Hide(" \n", Keep{}); err == nil {
		t.Error("nothing is no text")
	}
}

func TestLongText(t *testing.T) {
	h := newHider(t)
	v, err := h.Hide(strings.Repeat("a line of a long log\n", 20_000)+"password=geheim123\n", Keep{})
	all, _ := h.Text()
	if err != nil || !v.More || len(v.Text) > mostShown || !strings.HasPrefix(all, v.Text) || strings.Count(all, "\n") != 20_001 || strings.Contains(all, "geheim123") {
		t.Errorf("got %d letters, more: %v, all: %d, %v", len(v.Text), v.More, len(all), err)
	}
}

func TestRead(t *testing.T) {
	before := mostLog
	mostLog = 1 << 20
	defer func() { mostLog = before }()
	h := newHider(t)
	folder := t.TempDir()
	file := filepath.Join(folder, "app.log")
	if err := os.WriteFile(file, []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := h.Read(file, Keep{}); err != nil {
		t.Fatal(err)
	}
	if v := wait(t, h); v.Title != "app.log is ready" || strings.Contains(v.Text, "geheim123") {
		t.Errorf("got %+v", v)
	}
	if now, _ := os.ReadFile(file); string(now) != log {
		t.Error("the log itself changed")
	}
	for _, bad := range []string{folder, file + "x"} {
		if err := h.Read(bad, Keep{}); err == nil {
			t.Errorf("it reads %s", bad)
		}
	}
	// Half of a log could look like all of it.
	if err := os.WriteFile(file, []byte("\x1f\x8b\x08\x00broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := h.Read(file, Keep{}); err != nil {
		t.Fatal(err)
	}
	if v := wait(t, h); v.Title != "Oopsdex couldn't read app.log" || v.Text != "" {
		t.Errorf("got %+v", v)
	}
	if _, err := h.Text(); err == nil {
		t.Error("somebody can copy the half of it")
	}
	var packed bytes.Buffer
	z := gzip.NewWriter(&packed)
	for range 4 {
		z.Write([]byte(strings.Repeat("a line of a long log\n", 50_000)))
	}
	z.Close()
	if err := os.WriteFile(file, packed.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := h.Read(file, Keep{}); err != nil {
		t.Fatal(err)
	}
	if v := wait(t, h); !strings.Contains(v.Says, "too large") || v.Text != "" {
		t.Errorf("a packed log with 4 MB: got %s, %s", v.Title, v.Says)
	}
	if err := os.Truncate(file, int64(mostLog)+1); err != nil {
		t.Fatal(err)
	}
	if err := h.Read(file, Keep{}); err == nil || !strings.Contains(err.Error(), "oopsdex redact") {
		t.Errorf("a log that is too large: %v", err)
	}
	if err := os.WriteFile(file, []byte(strings.Repeat("password=geheim123 and more\n", 30_000)), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := h.Read(file, Keep{}); err != nil {
		t.Fatal(err)
	}
	h.Stop()
	if v := wait(t, h); v.Title != "Stopped" || v.Text != "" {
		t.Errorf("got %s", v.Title)
	}
}

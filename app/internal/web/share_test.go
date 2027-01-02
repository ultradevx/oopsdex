package web

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/internal/peek"
)

func TestShare(t *testing.T) {
	ctx := context.Background()
	logs, data := t.TempDir(), filepath.Join(t.TempDir(), "oopsdex")
	log := write(t, logs, "app.log", "")
	w, send := live(t, func(rw http.ResponseWriter, r *http.Request) {
		add(t, log, "connect ECONNREFUSED with sun-flower-77\n")
		rw.Header().Set("Content-Type", "application/json")
		if r.Method == "POST" {
			rw.WriteHeader(500)
		}
		io.WriteString(rw, `{"token":"token-of-the-answer"}`)
	})
	w.o.Data = data
	w.LogFolder(logs)
	send("GET", "/", "")
	send("POST", "/login", `{"email":"sara@example.com","password":"sun-flower-77"}`, "Content-Type", "application/json", "Cookie", "id=cookie-of-sara")
	id := newest(w)
	said1(t, w, id)

	closed := func(when string) {
		t.Helper()
		if _, err := peek.Look(ctx, data, peek.Question{}); !errors.Is(err, peek.ErrClosed) {
			t.Errorf("%s: an AI tool sees the requests: %v", when, err)
		}
		if left, _ := os.ReadDir(data); len(left) != 0 {
			t.Errorf("%s: %v is left", when, left)
		}
		if ai := w.View("").AI; ai.On || ai.Says != "" {
			t.Errorf("%s: the page says %+v", when, ai)
		}
	}
	closed("before somebody turned it on")
	if err := w.Share(true); err != nil {
		t.Fatal(err)
	}
	door := w.shared.door
	w.Share(true)
	if w.shared.door != door || w.View("").AI.Says != "No AI tool has looked yet." {
		t.Errorf("got %+v", w.View("").AI)
	}

	// Somebody looks at the hidden values in the page. The AI still doesn't get them.
	d, _ := w.Details(id)
	for _, s := range slices.Concat(d.Sent.Secrets, d.Came.Secrets) {
		if v, err := w.Value(id, s.N); err != nil || v == "" {
			t.Fatal("no value")
		}
	}
	l, err := peek.Look(ctx, data, peek.Question{})
	if err != nil || l.App != w.View("").Name || l.Total != 2 || len(l.Rows) != 2 || l.Rows[0].Path != "/login" || !l.Rows[0].Failed {
		t.Fatalf("got %+v, %v", l, err)
	}
	if l, _ := peek.Look(ctx, data, peek.Question{Failed: true}); len(l.Rows) != 1 || l.Rows[0].ID != id {
		t.Errorf("only the failed ones: got %+v", l)
	}
	r, err := peek.LookAt(ctx, data, id)
	if err != nil || r.Status != 500 || r.About == "" || !strings.Contains(r.Sent.Body, `"password": "[hidden]"`) || !slices.Contains(r.Sent.Headers, "Cookie: id=[hidden]") || len(r.Log) != 1 || r.Log[0].Lines != "connect ECONNREFUSED with [hidden]" || r.Log[0].Known != "The database doesn't answer" {
		t.Errorf("got %+v, %v", r, err)
	}
	all, _ := json.Marshal([]any{l, r})
	for _, secret := range []string{"sun-flower-77", "cookie-of-sara", "token-of-the-answer", logs, `"secrets"`} {
		if strings.Contains(string(all), secret) {
			t.Errorf("the AI gets %s", secret)
		}
	}
	if says := w.View("").AI.Says; !strings.Contains(says, "It saw 2 requests, 1 of them with everything.") {
		t.Errorf("got %q", says)
	}
	if _, err := peek.LookAt(ctx, data, 999); !errors.Is(err, peek.ErrGone) {
		t.Errorf("got %v", err)
	}

	w.Share(false)
	closed("after the switch")
	w.Share(true)
	if says := w.View("").AI.Says; says != "No AI tool has looked yet." {
		t.Errorf("a new switch-on starts again: got %q", says)
	}
	port := w.View("").Port
	w.Listen(3000) // another app
	closed("another app")
	w.Listen(port)
	closed("the same app again")
	w.Share(true)
	w.Stop()
	closed("after Stop")
	if err := w.Share(true); err == nil {
		t.Error("there is no app")
	}
	closed("without an app")
}

// An answer that was on its way while somebody turned it off is empty.
func TestShareEndsInTheMiddle(t *testing.T) {
	w, send := live(t, func(http.ResponseWriter, *http.Request) {})
	w.o.Data = t.TempDir()
	send("GET", "/", "")
	w.Share(true)
	s := source{w, w.session}
	id := newest(w)
	w.Share(false)
	if l := s.List(peek.Question{Most: 5}); len(l.Rows) != 0 || l.App != "" {
		t.Errorf("got %+v", l)
	}
	if _, ok := s.Request(id); ok {
		t.Error("it gives a request")
	}
}

func TestShareFails(t *testing.T) {
	w, _ := live(t, func(http.ResponseWriter, *http.Request) {})
	w.o.Data = filepath.Join(write(t, t.TempDir(), "file", ""), "oopsdex")
	if err := w.Share(true); err == nil || w.View("").AI.On {
		t.Errorf("got %v", err)
	}
}

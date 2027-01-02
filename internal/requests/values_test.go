package requests

import (
	"fmt"
	"io"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func echo(w http.ResponseWriter, req *http.Request) {
	body, _ := io.ReadAll(req.Body)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Set-Cookie", "session=cookie-of-the-answer; Path=/")
	fmt.Fprintf(w, `{"got": %d, "token": "token-of-the-answer", "text": "you sent geheim-geheim"}`, len(body))
}

const login = `{"user": "sara", "password": "geheim-geheim", "pin": {"secret": ["a", "b"]}, "api_key": 1234567}`

// with is record with the option for hidden values.
func with(t *testing.T, r *Recorder) *Recorder {
	t.Helper()
	out, err := StartWith(r.AppPort, Options{Values: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(out.Close)
	return out
}

func TestValues(t *testing.T) {
	r := with(t, start(t, echo))
	send(t, r, "POST", "/login?token=in-the-address", login, "Content-Type", "application/json", "Cookie", "id=first-cookie; lang=second-cookie", "Authorization", "Bearer abc.def.ghi")
	e := wait(t, r)
	if all := fmt.Sprintf("%+v", e); strings.Contains(all, "geheim") || strings.Contains(all, "cookie-of") || strings.Contains(all, "first-cookie") || strings.Contains(all, "abc.def") || strings.Contains(all, "token-of") || strings.Contains(all, "1234567") || strings.ContainsAny(all, "\uE000\uE001") {
		t.Fatalf("a hidden value is in the request: %s", all)
	}
	want := map[string]string{
		"password": "geheim-geheim", "api_key": "1234567", "id": "first-cookie", "lang": "second-cookie", "Authorization": "abc.def.ghi",
		"session": "cookie-of-the-answer", "token": "token-of-the-answer",
	}
	got := map[string]string{}
	for _, m := range []Message{e.Request, e.Response} {
		for _, s := range m.Secrets {
			value, ok := r.Value(e.ID, s.ID)
			if !ok {
				t.Errorf("%+v has no value", s)
			}
			got[s.Name] = value
			text := m.Body
			if s.Header >= 0 {
				text = m.Headers[s.Header]
			}
			// The value belongs to the place: there is its name right before it.
			before := strings.Join(strings.SplitN(text, hidden, s.Nth+2)[:s.Nth+1], hidden)
			if tail := before[max(0, len(before)-len(s.Name)-10):]; !strings.Contains(tail, s.Name) {
				t.Errorf("%+v is at %q", s, tail)
			}
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	// A secret that is a whole list, and one in the middle of a text, stay hidden without a Secret.
	if strings.Count(e.Request.Body, hidden) != 3 || strings.Count(e.Response.Body, hidden) != 2 {
		t.Errorf("got %s and %s", e.Request.Body, e.Response.Body)
	}
	for _, id := range []int{-1, 1000} {
		if value, ok := r.Value(e.ID, id); ok || value != "" {
			t.Errorf("got %q for %d", value, id)
		}
	}
	r.Close()
	if _, ok := r.Value(e.ID, e.Request.Secrets[0].ID); ok || r.values != nil {
		t.Error("it still has the values after Close")
	}
}

// Without the option nothing is kept, like in the dashboard, and the texts are the same.
func TestValuesAreOff(t *testing.T) {
	off := start(t, echo)
	on := with(t, off)
	for _, r := range []*Recorder{off, on} {
		send(t, r, "POST", "/login", login, "Content-Type", "application/json", "Cookie", "id=first-cookie")
	}
	a, b := wait(t, off), wait(t, on)
	if off.values != nil || a.Request.Secrets != nil || a.Response.Secrets != nil {
		t.Errorf("got %v, %+v", off.values, a)
	}
	if _, ok := off.Value(a.ID, 0); ok {
		t.Error("it gives a value")
	}
	same := func(list []string) []string { // the time and the port differ
		return slices.DeleteFunc(list, func(h string) bool { return strings.HasPrefix(h, "Date: ") || strings.HasPrefix(h, "Host: ") })
	}
	if a.Request.Body != b.Request.Body || a.Response.Body != b.Response.Body || !slices.Equal(same(a.Response.Headers), same(b.Response.Headers)) || !slices.Equal(same(a.Request.Headers), same(b.Request.Headers)) {
		t.Errorf("the option changes the texts:\n%+v\n%+v", a, b)
	}
}

// The values go with their request.
func TestValuesOfOldRequests(t *testing.T) {
	r := with(t, start(t, echo))
	send(t, r, "POST", "/login", login, "Content-Type", "application/json")
	first := wait(t, r)
	for range Keep {
		send(t, r, "POST", "/login", login, "Content-Type", "application/json")
	}
	wait(t, r)
	if _, ok := r.Value(first.ID, first.Request.Secrets[0].ID); ok {
		t.Error("it still has the values of a request that is gone")
	}
	if _, ok := r.Find(first.ID); ok {
		t.Error("it still finds a request that is gone")
	}
	if len(r.values) > Keep {
		t.Errorf("it has the values of %d requests", len(r.values))
	}
}

func TestValuesHaveLimits(t *testing.T) {
	h := &hider{keep: newKeeper()}
	for range mostValues + 5 {
		h.secret("password", "x")
	}
	if len(h.keep.values) != mostValues {
		t.Errorf("it keeps %d", len(h.keep.values))
	}
	h = &hider{keep: newKeeper()}
	if got := h.secret("password", strings.Repeat("x", mostValuesSize+1)); got != hidden || len(h.keep.values) != 0 {
		t.Errorf("got %q", got)
	}
}

// A value that was cut isn't the value, and nobody can send a mark.
func TestValuesThatStay(t *testing.T) {
	for what, c := range map[string]struct {
		kind, body string
		secrets    int
	}{
		"json":      {"application/json", `{"password": "` + strings.Repeat("x", maxBody), 0},
		"form":      {"application/x-www-form-urlencoded", "token=abc&password=" + strings.Repeat("x", maxBody), 1},
		"text":      {"text/plain", "password=geheim123", 0},
		"fake mark": {"application/json", `{"a": "[hidden]` + "\uE000\uE010\uE001" + `", "password": "abc"}`, 1},
	} {
		h := &hider{keep: newKeeper()}
		m := h.message(http.Header{"Content-Type": {c.kind}}, &copied{start: []byte(c.body)[:min(len(c.body), maxBody)], size: int64(len(c.body))})
		h.keep.takeAll(&m)
		if len(m.Secrets) != c.secrets {
			t.Errorf("%s: got %+v in %.200s", what, m.Secrets, m.Body)
		}
		for _, s := range m.Secrets {
			if got := h.keep.values[s.ID]; got != "abc" {
				t.Errorf("%s: got %q", what, got)
			}
		}
	}
}

func TestFields(t *testing.T) {
	h := &hider{}
	m := h.message(http.Header{"Content-Type": {"application/x-www-form-urlencoded"}}, &copied{start: []byte("name=Ali+B&password=x"), size: 21})
	if want := []Field{{Name: "name", Value: "Ali B"}, {Name: "password", Value: hidden}}; !reflect.DeepEqual(m.Fields, want) || m.Cut {
		t.Errorf("got %+v", m)
	}
}

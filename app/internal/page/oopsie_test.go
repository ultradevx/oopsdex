package page

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/oopsie"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// TestActions checks that everything that Oopsie can do says what happens, what the risk is and how to undo it.
func TestActions(t *testing.T) {
	_, win, _ := start(t)
	for _, system := range []string{"windows", "darwin", "linux"} {
		actions := win.parts.actions(system, func() []string { return nil }, clean.New(nil))
		for _, name := range handbook.OopsieActions {
			a, ok := actions[name]
			if !ok {
				t.Errorf("Oopsie can't do %s", name)
				continue
			}
			for what, text := range map[string]string{"title": a.Title, "does": a.Does, "risk": a.Risk, "undo": a.Undo, "yes": a.Yes} {
				if len(text) < 4 {
					t.Errorf("%s doesn't say its %s", name, what)
				}
			}
			if a.Do == nil {
				t.Errorf("%s does nothing", name)
			}
		}
		if len(actions) != len(handbook.OopsieActions) {
			t.Errorf("there are %d actions, and %d in handbook.OopsieActions", len(actions), len(handbook.OopsieActions))
		}
		for name, has := range map[string]bool{"open-network": system != "linux", "open-updates": system != "linux", "open-antivirus": system == "windows"} {
			if actions[name].Has() != has {
				t.Errorf("%s on %s: got %v", name, system, !has)
			}
		}
	}
}

// TestPagesOfActions checks that each page that Oopsie opens is there.
func TestPagesOfActions(t *testing.T) {
	_, win, _ := start(t)
	page, _ := static.ReadFile("static/index.html")
	for name, a := range win.parts.actions("windows", func() []string { return nil }, clean.New(nil)) {
		if !strings.HasPrefix(name, "open-") || slices.Contains([]string{"open-network", "open-updates", "open-antivirus"}, name) {
			continue
		}
		r, err := a.Do()
		if r.Page == "files" { // a tab of the page Scan
			r.Page = "scan"
		}
		if err != nil || !strings.Contains(string(page), `<main id="`+r.Page+`"`) {
			t.Errorf("%s opens %q, %v", name, r.Page, err)
		}
	}
	if len(win.did) != 0 {
		t.Errorf("opening a page of Oopsdex did %v", win.did)
	}
}

func TestShowVariables(t *testing.T) {
	_, win, _ := start(t)
	a := win.parts.actions("linux", func() []string { return []string{"LANG=en", "API_TOKEN=abc"} }, clean.New(nil))["env-show"]
	r, err := a.Do()
	if err != nil || len(r.Rows) != 2 || r.Rows[0].Value != "[hidden]" || !strings.Contains(r.Says, "API_TOKEN") {
		t.Errorf("got %+v, %v", r, err)
	}
}

func TestChat(t *testing.T) {
	_, win, _ := start(t)
	h := Handler(win.parts)
	type answer struct {
		Page, Says string
		Lines      []oopsie.Line
	}
	post := func(what, body string) (int, answer) {
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, httptest.NewRequest("POST", "/api/oopsie/"+what, strings.NewReader(body)))
		var got answer
		if err := json.Unmarshal(rw.Body.Bytes(), &got); err != nil {
			t.Fatalf("%s: %v in %s", what, err, rw.Body)
		}
		return rw.Code, got
	}
	_, got := post("say", "is this message a scam?")
	card := got.Lines[1].Cards[0]
	if card.State != oopsie.Asks || card.Risk == "" {
		t.Fatalf("got %+v", card)
	}
	if code, got := post("answer?yes=true&id="+strconv.Itoa(card.ID), ""); code != http.StatusOK || got.Page != "scam" {
		t.Errorf("got %d, %+v", code, got)
	}
	if code, got := post("answer?yes=true&id="+strconv.Itoa(card.ID), ""); code != http.StatusConflict || got.Says == "" {
		t.Errorf("the second yes: got %d, %+v", code, got)
	}
	// Everything that isn't exactly "true" is a no.
	_, got = post("say", "update oopsdex")
	card = got.Lines[len(got.Lines)-1].Cards[0]
	if _, got = post("answer?id="+strconv.Itoa(card.ID), "yes=true"); got.Lines[len(got.Lines)-1].Cards[0].State != oopsie.No {
		t.Errorf("got %+v", got)
	}
	if code, _ := post("say", strings.Repeat("x", 70<<10)); code != http.StatusConflict {
		t.Errorf("a very long text: got %d", code)
	}
	if code, got := post("mail", "{"); code != http.StatusConflict {
		t.Errorf("got %d, %+v", code, got)
	}
	if _, got = post("forget", ""); len(got.Lines) != 0 {
		t.Errorf("got %+v", got)
	}
}

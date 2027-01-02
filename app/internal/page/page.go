// Package page has the pages of the window, and answers what they ask. The pages are plain HTML,
// CSS and JavaScript in the folder static. Nothing here opens a port: the window asks the program
// itself.
package page

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/checkup"
	"github.com/ultradevx/oopsdex/app/internal/clean"
	"github.com/ultradevx/oopsdex/app/internal/code"
	"github.com/ultradevx/oopsdex/app/internal/control"
	"github.com/ultradevx/oopsdex/app/internal/copied"
	"github.com/ultradevx/oopsdex/app/internal/deps"
	"github.com/ultradevx/oopsdex/app/internal/hacked"
	"github.com/ultradevx/oopsdex/app/internal/help"
	"github.com/ultradevx/oopsdex/app/internal/lookup"
	"github.com/ultradevx/oopsdex/app/internal/malware"
	"github.com/ultradevx/oopsdex/app/internal/newer"
	"github.com/ultradevx/oopsdex/app/internal/oopsie"
	"github.com/ultradevx/oopsdex/app/internal/remove"
	"github.com/ultradevx/oopsdex/app/internal/scams"
	"github.com/ultradevx/oopsdex/app/internal/scan"
	"github.com/ultradevx/oopsdex/app/internal/secrets"
	"github.com/ultradevx/oopsdex/app/internal/settings"
	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/app/internal/web"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/scam"
)

//go:embed static
var static embed.FS

// Window is what only the window itself can do.
type Window interface {
	OpenFolder(program string) error
	OpenLink(address string) error  // in the browser of the computer
	OpenPanel(address string) error // a page of the settings of the computer
	Copy(text string) error
	Pasted() string                                         // the text in the clipboard. Only somebody who clicks asks for it
	Choose(folder bool, chosen func(places []string)) error // asks for files, or for a folder. It doesn't wait
	Save(name string, saves func(place string)) error       // asks where a new file should be. It doesn't wait either
	Go(page string)                                         // shows a page
	Dark() bool                                             // the desktop is dark, but the pages can't know it by themselves
	Zoom(by int)                                            // 1 makes the text larger, -1 smaller, and 0 normal again
	Close()
	Quit()
}

// On some Windows computers, the registry says that a .js file is a plain text. The window wouldn't
// run it then.
func init() {
	for end, kind := range map[string]string{".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8", ".js": "text/javascript; charset=utf-8", ".svg": "image/svg+xml", ".woff2": "font/woff2"} {
		mime.AddExtensionType(end, kind)
	}
}

// StopFor is how long "Stop watching" lasts.
const StopFor = time.Hour

// Website is what somebody copies for a friend.
const Website = "https://oopsdex.com/"

// links are the addresses that the pages can open. They only know the names.
var links = map[string]string{
	"star":    "https://github.com/ultradevx/oopsdex",
	"tasks":   Website + "contribute/",
	"report":  "https://github.com/ultradevx/oopsdex/issues/new/choose",
	"news":    Website + "news/",
	"install": newer.Page,
	"privacy": Website + "privacy/",
	"donate":  Website + "donate/", // never an address of a wallet: an old version would show an old one
	"license": "https://github.com/ultradevx/oopsdex/blob/main/LICENSE",
}

// Menu is the line in the menu of the right mouse button.
type Menu interface {
	Has() bool // this system has such a menu
	On() bool
	Set(on bool) error
}

// Parts is what the pages show and use.
type Parts struct {
	Watch   *watch.Watch
	Help    *help.Help
	Scan    *scan.Scan
	Code    *code.Code
	Malware *malware.List
	Errors  *lookup.Lookup
	Secrets *secrets.Hider
	Deps    *deps.Checker
	Web     *web.Web // the page Requests
	Remove  *remove.Remover
	Update  *newer.Updater
	Control *control.Panel
	Copied  *copied.Copied
	Hacked  *hacked.Way
	Scams   []handbook.Scam // the signs of a scam
	Checkup *checkup.Checkup
	Oopsie  *oopsie.Oopsie // the chat
	Clean   *clean.Cleaner
	Menu    Menu
	Version string
	Window  Window
	Extra   http.Handler // is asked for what isn't here
}

var errOnlyWindows = &watch.Problem{Says: "Oopsdex only has this page on Windows."}

// shows asks Windows something for a page.
func shows[T any](c *control.Panel, ask func() (T, error)) (any, error) {
	if !c.Has() {
		return nil, errOnlyWindows
	}
	v, err := ask()
	if err != nil {
		return nil, watch.ProblemOf("Windows doesn't answer right now, so Oopsdex can't show this page.", err)
	}
	return v, nil
}

// Handler answers the pages.
func Handler(p Parts) http.Handler {
	w, window := p.Watch, p.Window
	mux := http.NewServeMux()
	// The page shows the error, see watch.Problem.
	failed := func(rw http.ResponseWriter, err error) {
		rw.Header().Set("Content-Type", "application/json")
		rw.WriteHeader(http.StatusConflict)
		json.NewEncoder(rw).Encode(watch.ProblemOf("This didn't work.", err))
	}
	mux.HandleFunc("GET /api/view", func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		json.NewEncoder(rw).Encode(struct {
			watch.View
			Colors     string          `json:"colors"`
			Version    string          `json:"version"`
			Protection help.Protection `json:"protection"`
			Scan       scan.Summary    `json:"scan"`
			Code       code.Summary    `json:"code"`
			HasDisks   bool            `json:"hasDisks"` // this system can tell about a new USB stick
			Menu       string          `json:"menu"`     // "on" or "off", or "" if this system has none
			Update     newer.View      `json:"update"`
			Control    control.Summary `json:"control"`
			Copied     copied.View     `json:"copied"`
			Hacked     hacked.View     `json:"hacked"`
		}{w.View(), p.colors(), p.Version, p.Help.Protection(), p.Scan.Summary(), p.Code.Summary(), p.Scan.HasDisks(), p.menu(), p.Update.View(), p.Control.Summary(), p.Copied.View(), p.Hacked.View()})
	})
	// get adds something that the page can read.
	get := func(what string, f func(r *http.Request) (any, error)) {
		mux.HandleFunc("GET /api/"+what, func(rw http.ResponseWriter, r *http.Request) {
			answer, err := f(r)
			if err != nil {
				failed(rw, err)
				return
			}
			rw.Header().Set("Content-Type", "application/json")
			json.NewEncoder(rw).Encode(answer)
		})
	}
	get("malware", func(r *http.Request) (any, error) {
		return p.Malware.Look(r.FormValue("text"), r.FormValue("kind"), number(r, "most"))
	})
	get("scan", func(r *http.Request) (any, error) { return p.Scan.View(scan.Tab(r.FormValue("tab"))), nil })
	get("code", func(r *http.Request) (any, error) { return p.Code.View(number(r, "most")), nil })
	get("code/places", func(r *http.Request) (any, error) { return p.Code.Places(id(r), number(r, "from")) })
	get("ports", func(*http.Request) (any, error) { return w.Ports(), nil })
	get("network", func(*http.Request) (any, error) { return w.Network(), nil })
	get("names", func(*http.Request) (any, error) { return w.Names(), nil })
	get("rules", func(*http.Request) (any, error) { return shows(p.Control, p.Control.Rules) })
	get("users", func(*http.Request) (any, error) { return shows(p.Control, p.Control.Users) })
	get("firewall", func(*http.Request) (any, error) { return shows(p.Control, p.Control.Firewall) })
	get("history", func(r *http.Request) (any, error) { return p.Scan.History(max(1, number(r, "most"))), nil })
	get("remove", func(*http.Request) (any, error) { return p.Remove.View(), nil })
	get("guide", func(r *http.Request) (any, error) { return p.Help.Guide(r.FormValue("id")) })
	// take adds something that answers a text that somebody pasted.
	take := func(what string, f func(r *http.Request, text string) (any, error)) {
		mux.HandleFunc("POST /api/"+what, func(rw http.ResponseWriter, r *http.Request) {
			data, err := io.ReadAll(http.MaxBytesReader(rw, r.Body, lookup.MostText))
			if err != nil {
				failed(rw, &watch.Problem{Says: "This text is too long to paste. Open it as a file."})
				return
			}
			answer, err := f(r, string(data))
			if err != nil {
				failed(rw, err)
				return
			}
			rw.Header().Set("Content-Type", "application/json")
			json.NewEncoder(rw).Encode(answer)
		})
	}
	get("errors", func(*http.Request) (any, error) { return p.Errors.View(), nil })
	take("scam/look", func(_ *http.Request, text string) (any, error) { return scams.Look(text, p.Scams) })
	take("scam/paste", func(*http.Request, string) (any, error) { // a page of the internet can't ask for it
		text := window.Pasted()
		if strings.TrimSpace(text) == "" {
			return nil, &watch.Problem{Says: "There is no text in the clipboard. Copy the message first."}
		}
		if len(text) > scam.Most {
			return nil, &watch.Problem{Says: "This is too long for a message. Copy only the important part, with its link."}
		}
		return struct {
			Text string `json:"text"`
		}{text}, nil
	})
	take("errors/look", func(_ *http.Request, text string) (any, error) { return p.Errors.Look(text) })
	// Only the address says what stays, because the body is the text.
	keeps := func(r *http.Request) secrets.Keep {
		q := r.URL.Query()
		return secrets.Keep{Emails: q.Get("emails") == "keep", IPs: q.Get("ips") == "keep", Users: q.Get("users") == "keep"}
	}
	get("secrets", func(*http.Request) (any, error) { return p.Secrets.View(), nil })
	take("secrets/hide", func(r *http.Request, text string) (any, error) { return p.Secrets.Hide(text, keeps(r)) })
	// do adds something that the page can ask for.
	do := func(what string, f func(r *http.Request) error) {
		mux.HandleFunc("POST /api/"+what, func(rw http.ResponseWriter, r *http.Request) {
			if err := f(r); err != nil {
				failed(rw, err)
			}
		})
	}
	sure := func(r *http.Request) bool { return r.FormValue("sure") == "true" }
	open := func(address string) error {
		if !strings.HasPrefix(address, "https://") {
			return &watch.Problem{Says: "Oopsdex doesn't have this link."}
		}
		if err := window.OpenLink(address); err != nil {
			return &watch.Problem{Says: "Oopsdex couldn't open your browser. The link is " + address, Detail: err.Error()}
		}
		return nil
	}
	openHere := func(address string) error { // a web app on this computer
		if err := window.OpenLink(address); err != nil {
			return &watch.Problem{Says: "Oopsdex couldn't open your browser. The address is " + address, Detail: err.Error()}
		}
		return nil
	}
	do("know", func(r *http.Request) error { return w.Know(id(r)) })
	do("undo", func(*http.Request) error { return w.Undo() })
	do("next", func(*http.Request) error { w.Next(); return nil })
	do("turn", func(r *http.Request) error { return w.Turn(id(r), r.FormValue("off") == "true") })
	do("starts/save", func(*http.Request) error {
		text, name, err := w.Text(p.Version)
		if err != nil {
			return err
		}
		return window.Save(name, func(place string) { p.save(place, text) })
	})
	do("hide", func(r *http.Request) error { return w.Hide(id(r)) })
	do("back", func(r *http.Request) error { return w.TakeBack(id(r)) })
	do("extensions", func(*http.Request) error { return w.KnowExtensions() })
	do("host", func(r *http.Request) error { return w.KnowHost(id(r)) })
	do("browser", func(r *http.Request) error { return w.KnowBrowser(id(r)) })
	do("folder", func(r *http.Request) error { return p.openFolder(w.Program(id(r))) })
	do("zoom", func(r *http.Request) error {
		window.Zoom(number(r, "by"))
		return nil
	})
	do("link", func(r *http.Request) error { return open(links[r.FormValue("to")]) })
	do("source", func(r *http.Request) error { // of some malware
		link, err := p.Malware.Link(id(r), number(r, "link"))
		if err != nil {
			return err
		}
		return open(link)
	})
	do("scan/start", func(*http.Request) error { return p.Scan.Quick() })
	do("scan/disk", func(r *http.Request) error { return p.Scan.AnswerDisk(id(r), r.FormValue("yes") == "true") })
	do("disks", func(r *http.Request) error { return w.SetDisks(r.FormValue("on") == "true") })
	do("scan/all", func(*http.Request) error { return p.Scan.Everything() })
	do("scan/stop", func(*http.Request) error { p.Scan.Stop(); return nil })
	do("scan/choose", func(r *http.Request) error {
		return window.Choose(r.FormValue("what") == "folder", func(places []string) { p.look(places) })
	})
	do("scan/save", func(r *http.Request) error {
		text, name, err := p.Scan.Text(scan.Tab(r.FormValue("tab")), p.Version)
		if err != nil {
			return err
		}
		return window.Save(name, func(place string) { p.save(place, text) })
	})
	do("found/move", func(r *http.Request) error { return p.Scan.Move(id(r)) })
	do("found/undo", func(r *http.Request) error { return p.Scan.Undo(id(r)) })
	do("found/opened", func(r *http.Request) error { return p.Scan.Answer(id(r), r.FormValue("yes") == "true") })
	do("found/know", func(r *http.Request) error { return p.Scan.Know(id(r)) })
	do("found/hide", func(r *http.Request) error { return p.Scan.Hide(id(r)) })
	do("found/again", func(r *http.Request) error { return p.Scan.Again(id(r)) })
	do("found/folder", func(r *http.Request) error { return p.openFolder(p.Scan.File(id(r))) })
	do("found/copy", func(r *http.Request) error { return p.copyText(p.Scan.Sum(id(r))) })
	do("copy/text", func(r *http.Request) error { return p.copyText(w.CopyText(id(r))) })
	do("code/choose", func(*http.Request) error {
		return window.Choose(true, func(places []string) {
			if len(places) == 0 {
				return
			}
			if err := p.Code.Check(places[0]); err != nil {
				w.Say(watch.ProblemOf("Oopsdex couldn't check this.", err))
				return
			}
			window.Go("code")
		})
	})
	do("errors/open", func(*http.Request) error {
		return window.Choose(false, func(places []string) {
			if len(places) == 0 {
				return
			}
			if err := p.Errors.Read(places[0]); err != nil {
				w.Say(watch.ProblemOf("Oopsdex couldn't read this log.", err))
				return
			}
			window.Go("errors")
		})
	})
	do("errors/stop", func(*http.Request) error { p.Errors.Stop(); return nil })
	do("errors/link", func(r *http.Request) error {
		link, err := p.Errors.Link(id(r), number(r, "n"))
		if err != nil {
			return err
		}
		return open(link)
	})
	do("secrets/open", func(r *http.Request) error {
		keep := keeps(r)
		return window.Choose(false, func(places []string) {
			if len(places) == 0 {
				return
			}
			if err := p.Secrets.Read(places[0], keep); err != nil {
				w.Say(watch.ProblemOf("Oopsdex couldn't read this log.", err))
				return
			}
			window.Go("secrets")
		})
	})
	do("secrets/stop", func(*http.Request) error { p.Secrets.Stop(); return nil })
	do("secrets/forget", func(*http.Request) error { p.Secrets.Forget(); return nil })
	do("secrets/copy", func(*http.Request) error {
		text, err := p.Secrets.Text()
		if err != nil {
			return err
		}
		if err := window.Copy(text); err != nil {
			return watch.ProblemOf("Oopsdex couldn't copy this. Save it as a file instead.", err)
		}
		return nil
	})
	do("secrets/save", func(*http.Request) error {
		text, err := p.Secrets.Text()
		if err != nil {
			return err
		}
		return window.Save("log without secrets.txt", func(place string) { p.save(place, text) })
	})
	get("requests", func(r *http.Request) (any, error) { return p.Web.View(r.FormValue("find")), nil })
	get("requests/one", func(r *http.Request) (any, error) { return p.Web.Details(id(r)) })
	do("requests/start", func(r *http.Request) error { return p.Web.Listen(number(r, "port")) }) // this one opens a port
	do("requests/ai", func(r *http.Request) error { return p.Web.Share(r.FormValue("on") == "true") })
	do("requests/stop", func(*http.Request) error { p.Web.Stop(); return nil })
	do("requests/open", func(*http.Request) error {
		address, err := p.Web.Address()
		if err != nil {
			return err
		}
		return openHere(address)
	})
	do("requests/address", func(*http.Request) error { return p.copyText(p.Web.Address()) })
	do("requests/copy", func(r *http.Request) error { return p.copyText(p.Web.Part(id(r), r.FormValue("part"))) })
	do("requests/curl", func(r *http.Request) error { return p.copyText(p.Web.Curl(id(r))) })
	take("requests/value", func(r *http.Request, _ string) (any, error) { // one hidden value, after a click on it
		n, err := strconv.Atoi(r.URL.Query().Get("n"))
		if err != nil {
			return nil, &watch.Problem{Says: "Oopsdex can't show this value."}
		}
		request, _ := strconv.Atoi(r.URL.Query().Get("id"))
		value, err := p.Web.Value(request, n)
		return struct {
			Value string `json:"value"`
		}{value}, err
	})
	do("requests/folder", func(*http.Request) error { // of the log
		return window.Choose(true, func(places []string) {
			if len(places) == 0 {
				return
			}
			if err := p.Web.LogFolder(places[0]); err != nil {
				w.Say(watch.ProblemOf("Oopsdex couldn't read this folder.", err))
				return
			}
			window.Go("requests")
		})
	})
	do("requests/forget", func(*http.Request) error { return p.Web.ForgetFolder() })
	do("requests/explain", func(r *http.Request) error { // the page Errors shows it
		text, err := "", error(nil)
		if n, isLog := strconv.Atoi(r.FormValue("log")); isLog == nil {
			text, err = p.Web.LogError(id(r), n)
		} else {
			text, err = p.Web.Error(id(r))
		}
		if err != nil {
			return err
		}
		_, err = p.Errors.Look(text)
		return err
	})
	get("packages", func(*http.Request) (any, error) { return p.Deps.View(), nil })
	do("packages/choose", func(*http.Request) error {
		return window.Choose(true, func(places []string) {
			if len(places) == 0 {
				return
			}
			if err := p.Deps.Read(places[0]); err != nil {
				w.Say(watch.ProblemOf("Oopsdex couldn't read this folder.", err))
				return
			}
			window.Go("packages")
		})
	})
	do("packages/ask", func(r *http.Request) error { // this one goes online
		if !sure(r) {
			return &watch.Problem{Says: "Oopsdex needs a clear yes for this."}
		}
		return p.Deps.Ask()
	})
	do("packages/stop", func(*http.Request) error { p.Deps.Stop(); return nil })
	do("packages/link", func(r *http.Request) error {
		link, err := p.Deps.Link(id(r))
		if err != nil {
			return err
		}
		return open(link)
	})
	do("code/know", func(r *http.Request) error { return p.Code.Know(id(r)) })
	do("code/again", func(*http.Request) error { return p.Code.Again() })
	do("code/stop", func(*http.Request) error { p.Code.Stop(); return nil })
	do("code/folder", func(r *http.Request) error { return p.openFolder(p.Code.File(id(r))) })
	do("code/edit", func(r *http.Request) error { return p.Code.Edit(id(r), number(r, "n")) })
	do("code/link", func(r *http.Request) error {
		link, err := p.Code.Link(id(r), number(r, "n"))
		if err != nil {
			return err
		}
		return open(link)
	})
	do("code/answer", func(r *http.Request) error { // to the question about a project that somebody dropped
		folder, err := p.Code.Answer()
		if err != nil {
			return err
		}
		switch r.FormValue("is") {
		case "malware":
			return p.Scan.Look(folder)
		case "code":
			return p.Code.Check(folder)
		}
		return nil
	})
	do("ports/stop", func(r *http.Request) error { return w.StopProgram(id(r), r.FormValue("force") == "true", sure(r)) })
	do("ports/pause", func(r *http.Request) error { return w.PauseProgram(id(r), r.FormValue("on") == "true", sure(r)) })
	do("ports/open", func(r *http.Request) error {
		address, err := w.PortAddress(number(r, "port"), number(r, "pid"), sure(r))
		if err != nil {
			return err
		}
		return openHere(address)
	})
	do("ports/copy", func(r *http.Request) error { return p.copyText(w.PortCopy(number(r, "port"), number(r, "pid"))) })
	do("ports/folder", func(r *http.Request) error { return p.openFolder(w.PortFolder(number(r, "port"), number(r, "pid"))) })
	do("kept/back", func(r *http.Request) error { return p.Scan.BringBack(r.FormValue("id"), sure(r)) })
	do("kept/delete", func(r *http.Request) error { return p.Scan.Delete(r.FormValue("id"), sure(r)) })
	do("history/delete", func(r *http.Request) error { return p.Scan.ClearHistory(sure(r)) })
	do("step", func(r *http.Request) error { // of a guide
		link, err := p.Help.Link(r.FormValue("id"), number(r, "n"))
		if err != nil {
			return err
		}
		return open(link)
	})
	do("panel", func(r *http.Request) error {
		address, err := p.Help.Settings(r.FormValue("id"))
		if err != nil {
			return err
		}
		if err := window.OpenPanel(address); err != nil {
			return watch.ProblemOf("Oopsdex couldn't open the settings. The steps below also lead there.", err)
		}
		return nil
	})
	do("commands", func(r *http.Request) error {
		commands, err := p.Help.Commands(r.FormValue("id"), number(r, "n"))
		if err != nil {
			return err
		}
		if err := window.Copy(commands); err != nil {
			return watch.ProblemOf("Oopsdex couldn't copy this. You can type it.", err)
		}
		return nil
	})
	do("protection", func(*http.Request) error { p.Help.Look(); return nil })
	do("copy", func(*http.Request) error {
		if err := window.Copy(Website); err != nil {
			return &watch.Problem{Says: "Oopsdex couldn't copy the link. It is " + Website, Detail: err.Error()}
		}
		return nil
	})
	do("first/done", func(r *http.Request) error { return w.EndFirstStart(r.FormValue("copied") == "true") })
	get("checkup", func(*http.Request) (any, error) { return p.Checkup.View(), nil })
	do("checkup/look", func(*http.Request) error { go p.Checkup.Look(context.Background()); return nil })
	do("checkup/repair", func(r *http.Request) error { return p.Checkup.Repair(context.Background(), r.FormValue("id")) })
	do("checkup/save", func(*http.Request) error {
		text, name, ok := p.Checkup.Report()
		if !ok {
			return &watch.Problem{Says: "Oopsdex still looks at itself. Try it again in a moment."}
		}
		return window.Save(name, func(place string) { p.save(place, text) })
	})
	do("hacked/start", func(r *http.Request) error { return p.Hacked.Start(r.FormValue("what")) })
	do("hacked/done", func(r *http.Request) error { return p.Hacked.Done(number(r, "n"), r.FormValue("left") != "true") })
	do("hacked/show", func(r *http.Request) error { return p.Hacked.Show(number(r, "n")) })
	do("hacked/end", func(*http.Request) error { return p.Hacked.End() })
	mux.HandleFunc("GET /phone.svg", func(rw http.ResponseWriter, _ *http.Request) { // for the page with the steps
		picture, err := p.Hacked.Picture()
		if err != nil {
			http.NotFound(rw, nil)
			return
		}
		rw.Header().Set("Content-Type", "image/svg+xml")
		rw.Header().Set("Cache-Control", "no-store")
		io.WriteString(rw, picture)
	})
	do("copied", func(r *http.Request) error { return w.SetCopied(r.FormValue("on") == "true") })
	do("copied/empty", func(*http.Request) error {
		if err := p.Copied.Empty(); err != nil {
			return &watch.Problem{Says: "Oopsdex couldn't empty the clipboard. Copy something else, like a word. Then the command is gone too.", Detail: err.Error()}
		}
		return nil
	})
	do("copied/close", func(r *http.Request) error { p.Copied.Close(r.FormValue("known") == "true"); return nil })
	do("first/tea", func(*http.Request) error { return w.TeaShown() })
	do("downloads", func(r *http.Request) error { return w.SetDownloads(r.FormValue("on") == "true") })
	do("notices", func(r *http.Request) error { return w.SetOnlyWarnings(r.FormValue("only") == "true") })
	do("scanweekly", func(r *http.Request) error { return w.SetScanWeekly(r.FormValue("on") == "true") })
	do("weekly", func(r *http.Request) error { return w.SetWeekly(r.FormValue("on") == "true") })
	do("look", func(r *http.Request) error { return w.SetLook(r.FormValue("is")) })
	do("startup", func(r *http.Request) error { return w.SetStartup(r.FormValue("on") == "true") })
	do("menu", func(r *http.Request) error {
		if err := p.Menu.Set(r.FormValue("on") == "true"); err != nil {
			return watch.ProblemOf("Oopsdex couldn't change this menu.", err)
		}
		return nil
	})
	// change is a do for the pages Rules, Users and Firewall.
	change := func(what string, f func(r *http.Request) error) {
		do(what, func(r *http.Request) error {
			if !p.Control.Has() {
				return errOnlyWindows
			}
			return f(r)
		})
	}
	change("rules/save", func(r *http.Request) error {
		if err := r.ParseForm(); err != nil {
			return err
		}
		chosen := map[string]string{}
		for line := range r.Form {
			chosen[line] = r.Form.Get(line)
		}
		return p.Control.Save(chosen)
	})
	change("rules/undo", func(r *http.Request) error { return p.Control.Undo(r.FormValue("line")) })
	change("rules/lock", func(r *http.Request) error { return p.Control.Lock(number(r, "by")) })
	change("rules/read", func(*http.Request) error { p.Control.Read(); return nil })
	change("path/keep", func(*http.Request) error { return p.Control.KeepPath() })
	change("path/back", func(*http.Request) error { return p.Control.BackPath() })
	change("users/set", func(r *http.Request) error { return p.Control.SetUser(id(r), r.FormValue("to")) })
	change("users/password", func(r *http.Request) error { return p.Control.Password(id(r)) })
	change("users/add", func(*http.Request) error { return p.Control.Open(control.Accounts) })
	change("rules/unknown", func(*http.Request) error { return p.Control.Open(control.Unknown) })
	change("firewall/set", func(r *http.Request) error { return p.Control.SetProgram(id(r), r.FormValue("to")) })
	change("firewall/again", func(r *http.Request) error { return p.Control.Again(id(r)) })
	change("firewall/choose", func(*http.Request) error {
		return window.Choose(false, func(places []string) {
			if len(places) == 0 {
				return
			}
			if err := p.Control.BlockFile(places[0]); err != nil {
				w.Say(watch.ProblemOf("Oopsdex couldn't block this.", err))
			}
		})
	})
	change("firewall/site", func(r *http.Request) error { return p.Control.BlockSites(r.FormValue("sites")) })
	change("firewall/open", func(r *http.Request) error { return p.Control.AllowSite(r.FormValue("site")) })
	// These two take longer than the question of the page.
	do("update/look", func(r *http.Request) error { go p.Update.Look(context.WithoutCancel(r.Context())); return nil })
	do("update/on", func(r *http.Request) error { return p.Update.Turn(r.FormValue("on") == "true") })
	do("update/install", func(r *http.Request) error {
		if p.Update.ByHand() {
			return open(links["install"])
		}
		return p.Update.Install(context.WithoutCancel(r.Context()))
	})
	do("remove", func(r *http.Request) error { // the page asks for the result after that
		c := remove.Choice{Files: remove.Files(r.FormValue("files")), Settings: r.FormValue("settings") == "true", Known: r.FormValue("known") == "true"}
		if !sure(r) || !slices.Contains([]remove.Files{remove.Keep, remove.Delete, remove.Back}, c.Files) {
			return &watch.Problem{Says: "Oopsdex needs a clear yes for this."}
		}
		if result := p.Remove.Do(context.WithoutCancel(r.Context()), c); result.Stuck > 0 {
			return &watch.Problem{Says: stuck(result), Detail: result.Why}
		}
		return nil
	})
	do("remove/start", func(*http.Request) error { // the uninstaller of Windows
		if err := p.Remove.Start(); err != nil {
			return &watch.Problem{Says: "Oopsdex couldn't open its uninstaller. You also find it in the settings of Windows, under Apps.", Detail: err.Error()}
		}
		return nil
	})
	do("remove/copy", func(*http.Request) error {
		if err := window.Copy(p.Remove.Command()); err != nil {
			return watch.ProblemOf("Oopsdex couldn't copy this. You can type it.", err)
		}
		return nil
	})
	do("remove/show", func(*http.Request) error {
		place := p.Remove.Place()
		if place == "" {
			return &watch.Problem{Says: "There is nothing to show."}
		}
		if err := window.OpenFolder(place); err != nil {
			return watch.ProblemOf("Oopsdex couldn't open the folder.", err)
		}
		return nil
	})
	do("stop", func(*http.Request) error { w.Stop(StopFor); return nil })
	do("start", func(*http.Request) error { w.Start(); return nil })
	do("stay", func(*http.Request) error { w.Stay(); return nil })
	do("close", func(*http.Request) error { w.Told(); window.Close(); return nil })
	do("quit", func(*http.Request) error { window.Quit(); return nil })
	p.oopsie(mux, failed)
	mux.HandleFunc("/api/", http.NotFound)

	files, _ := fs.Sub(static, "static")
	server := http.FileServerFS(files)
	mux.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/wails/") {
			p.Extra.ServeHTTP(rw, r)
			return
		}
		if r.URL.Path == "/" {
			rw.Header().Set("Content-Type", "text/html; charset=utf-8")
			rw.Write(first(p.colors()))
			return
		}
		server.ServeHTTP(rw, r)
	})
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw.Header().Set("X-Content-Type-Options", "nosniff")
		rw.Header().Set("Cache-Control", "no-store")
		mux.ServeHTTP(rw, r)
	})
}

// colors says how the pages look: like one of these, or "" if they know it by themselves.
func (p Parts) colors() string {
	if look := p.Watch.Look(); look != "" {
		return look
	}
	if p.Window.Dark() {
		return settings.Dark
	}
	return ""
}

// first is the page with its colors already in it. If page.js set them, a dark window would be white
// for a moment.
func first(colors string) []byte {
	page, _ := static.ReadFile("static/index.html")
	return bytes.Replace(page, []byte(`data-colors=""`), []byte(`data-colors="`+colors+`"`), 1)
}

func (p Parts) menu() string {
	switch {
	case p.Menu == nil || !p.Menu.Has():
		return ""
	case p.Menu.On():
		return "on"
	}
	return "off"
}

// stuck says that files in the quarantine didn't go where somebody wanted.
func stuck(r remove.Result) string {
	if r.Stuck == 1 {
		return "1 file is still in the quarantine, so Oopsdex is still installed."
	}
	return strconv.Itoa(r.Stuck) + " files are still in the quarantine, so Oopsdex is still installed."
}

func id(r *http.Request) int { return number(r, "id") }

func number(r *http.Request, name string) int {
	n, _ := strconv.Atoi(r.FormValue(name))
	return n
}

// openFolder shows a file that Go knows, or gives the reason why it doesn't.
func (p Parts) openFolder(file string, err error) error {
	if err != nil {
		return err
	}
	if err := p.Window.OpenFolder(file); err != nil {
		return watch.ProblemOf("Oopsdex couldn't open the folder.", err)
	}
	return nil
}

// copyText copies a text that the page shows, for a button Copy.
func (p Parts) copyText(text string, err error) error {
	if err != nil {
		return err
	}
	if err := p.Window.Copy(text); err != nil {
		return watch.ProblemOf("Oopsdex couldn't copy this. You can mark it with the mouse.", err)
	}
	return nil
}

// Dropped looks at files and folders that somebody dropped on the window. The paths come from the system. For a project,
// the page asks first whether somebody wants to look for malware, or for problems in the code.
func Dropped(p Parts, places []string) {
	if len(places) == 1 && p.Code.Asks(places[0]) {
		return
	}
	p.look(places)
}

// look begins a scan of files and folders that somebody chose.
func (p Parts) look(places []string) {
	if len(places) == 0 {
		return
	}
	if err := p.Scan.Look(places...); err != nil {
		p.Watch.Say(watch.ProblemOf("Oopsdex couldn't look at this.", err))
		return
	}
	p.Window.Go(string(scan.TabFiles))
}

// save writes a file that somebody wanted, and shows it in its folder.
func (p Parts) save(place, text string) {
	if place == "" {
		return // they closed the window
	}
	if err := os.WriteFile(place, []byte(text), 0o600); err != nil {
		p.Watch.Say(watch.ProblemOf("Oopsdex couldn't save this file. Choose another folder.", err))
		return
	}
	p.Window.OpenFolder(place) // if this fails, they know where they put it
}

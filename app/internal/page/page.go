// Package page has the two pages of the window, and answers what they ask. The pages are plain HTML,
// CSS and JavaScript in the folder static. Nothing here opens a port: the window asks the program
// itself.
package page

import (
	"embed"
	"encoding/json"
	"io/fs"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/watch"
)

//go:embed static
var static embed.FS

// Window is what only the window itself can do.
type Window interface {
	OpenFolder(program string) error
	Zoom(by int) // 1 makes the text larger, -1 smaller, and 0 normal again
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

// Handler answers the pages. extra is asked for what it doesn't have.
func Handler(w *watch.Watch, window Window, extra http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/view", func(rw http.ResponseWriter, _ *http.Request) {
		rw.Header().Set("Content-Type", "application/json")
		json.NewEncoder(rw).Encode(w.View())
	})
	// do adds something that the page can ask for. The page shows the error, see watch.Problem.
	do := func(what string, f func(r *http.Request) error) {
		mux.HandleFunc("POST /api/"+what, func(rw http.ResponseWriter, r *http.Request) {
			if err := f(r); err != nil {
				rw.Header().Set("Content-Type", "application/json")
				rw.WriteHeader(http.StatusConflict)
				json.NewEncoder(rw).Encode(watch.ProblemOf("This didn't work.", err))
			}
		})
	}
	do("know", func(r *http.Request) error { return w.Know(id(r)) })
	do("undo", func(*http.Request) error { return w.Undo() })
	do("next", func(*http.Request) error { w.Next(); return nil })
	do("hide", func(r *http.Request) error { return w.Hide(id(r)) })
	do("back", func(r *http.Request) error { return w.TakeBack(id(r)) })
	do("extensions", func(*http.Request) error { return w.KnowExtensions() })
	do("folder", func(r *http.Request) error {
		program, err := w.Program(id(r))
		if err != nil {
			return err
		}
		if err := window.OpenFolder(program); err != nil {
			return watch.ProblemOf("Oopsdex couldn't open the folder.", err)
		}
		return nil
	})
	do("zoom", func(r *http.Request) error {
		by, _ := strconv.Atoi(r.FormValue("by"))
		window.Zoom(by)
		return nil
	})
	do("startup", func(r *http.Request) error { return w.SetStartup(r.FormValue("on") == "true") })
	do("stop", func(*http.Request) error { w.Stop(StopFor); return nil })
	do("start", func(*http.Request) error { w.Start(); return nil })
	do("stay", func(*http.Request) error { w.Stay(); return nil })
	do("close", func(*http.Request) error { w.Told(); window.Close(); return nil })
	do("quit", func(*http.Request) error { window.Quit(); return nil })
	mux.HandleFunc("/api/", http.NotFound)

	files, _ := fs.Sub(static, "static")
	server := http.FileServerFS(files)
	mux.HandleFunc("/", func(rw http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/wails/") {
			extra.ServeHTTP(rw, r)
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

func id(r *http.Request) int {
	id, _ := strconv.Atoi(r.FormValue("id"))
	return id
}

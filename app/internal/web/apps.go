package web

import (
	"cmp"
	"path"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
)

const mostApps = 8 // in the list

// App is a program that waits at a port, and that is probably a web app.
type App struct {
	Name  string `json:"name"`
	About string `json:"about"` // the program, and its folder if the system says it
	Port  int    `json:"port"`
}

// apps are the programs that are probably a web app. Oopsdex asks none of them: an unknown program can do something when
// somebody connects to it.
func (w *Web) apps() (apps []App, hidden string) {
	apps = []App{}
	list, unread := w.o.Listeners()
	type found struct {
		guard.Listener
		rank int
	}
	var all []found
	for _, l := range list {
		rank, ok := l.WebApp()
		if !ok || slices.ContainsFunc(all, func(o found) bool { return o.At.Port() == l.At.Port() }) {
			continue
		}
		all = append(all, found{l, rank})
	}
	slices.SortStableFunc(all, func(a, b found) int { return cmp.Or(a.rank-b.rank, cmp.Compare(a.At.Port(), b.At.Port())) })
	all = all[:min(len(all), mostApps)]
	var pids []int
	for _, f := range all {
		if f.PID > 0 {
			pids = append(pids, f.PID)
		}
	}
	folders := map[int]string{}
	if w.o.Folders != nil && len(pids) > 0 {
		folders = w.o.Folders(pids)
	}
	for _, f := range all {
		program := cmp.Or(f.Name, "A program of another user")
		app := App{Name: program, About: cmp.Or(f.Program, "It waits at this port"), Port: int(f.At.Port())}
		if folder := folders[f.PID]; folder != "" && path.Dir(folder) != folder { // a server of the system runs in /
			app.Name, app.About = path.Base(folder), program+", in "+folder
		}
		app.Name, app.About = w.o.Clean.Name(app.Name), w.o.Clean.Text(app.About)
		apps = append(apps, app)
	}
	for _, u := range unread {
		if !strings.HasPrefix(u, guard.PathOf) { // the program is in the list, only its folder isn't
			hidden = "Oopsdex can't see all programs here, like the ones of other users. So yours can be missing."
		}
	}
	return apps, hidden
}

package web

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strconv"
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

// runtimes are programs that run web apps.
var runtimes = regexp.MustCompile(`(?i)^(node|nodejs|deno|bun|php[\d.]*|php-cgi|php-fpm[\d.]*|python[\d.]*w?|uvicorn|gunicorn|hypercorn|flask|ruby[\d.]*|puma|java|javaw|dotnet|iisexpress|w3wp|go|air|beam(\.smp)?|erl|caddy|nginx|httpd|apache2?|docker-proxy|com\.docker\.backend|wslrelay)(\.exe)?$`)

// others wait at a port that web apps like too, and are none: parts of macOS, and Oopsdex itself.
var others = regexp.MustCompile(`(?i)^(controlcenter|controlce|rapportd|sharingd|oopsdex)(\.exe)?$`)

// usual says whether a web app in development often waits at this port.
func usual(port int) bool {
	switch {
	case port >= 3000 && port <= 3010, port >= 5173 && port <= 5180, port >= 8000 && port <= 8010, port >= 8080 && port <= 8090:
		return true
	}
	return slices.Contains([]int{80, 1313, 1337, 3333, 4000, 4200, 4321, 5000, 5001, 5500, 7000, 7071, 8787, 8888, 9000, 9090}, port)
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
		name := strings.TrimSpace(l.Name)
		if _, known := l.Service(); known || l.UDP || others.MatchString(name) || slices.ContainsFunc(all, func(o found) bool { return o.At.Port() == l.At.Port() }) {
			continue
		}
		runs, dev := runtimes.MatchString(name), usual(int(l.At.Port()))
		switch {
		case runs && dev:
			all = append(all, found{l, 0})
		case runs:
			all = append(all, found{l, 1})
		case dev:
			all = append(all, found{l, 2})
		}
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

// readFolders reads what lsof prints on macOS: a line like p123 for a program, and then one like n/Users/sara/shop.
func readFolders(out string) map[int]string {
	folders, pid := map[int]string{}, 0
	for _, line := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(line, "p"):
			pid, _ = strconv.Atoi(line[1:])
		case strings.HasPrefix(line, "n/") && pid > 0:
			folders[pid] = line[1:]
		}
	}
	return folders
}

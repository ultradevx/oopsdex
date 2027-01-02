package guard

import (
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// webRuntimes are programs that run web apps.
var webRuntimes = regexp.MustCompile(`(?i)^(node|nodejs|deno|bun|php[\d.]*|php-cgi|php-fpm[\d.]*|python[\d.]*w?|uvicorn|gunicorn|hypercorn|flask|ruby[\d.]*|puma|java|javaw|dotnet|iisexpress|w3wp|go|air|beam(\.smp)?|erl|caddy|nginx|httpd|apache2?|docker-proxy|com\.docker\.backend|wslrelay)(\.exe)?$`)

// noWebApps wait at a port that web apps like too, and are none: parts of macOS, and Oopsdex itself.
var noWebApps = regexp.MustCompile(`(?i)^(controlcenter|controlce|rapportd|sharingd|oopsdex)(\.exe)?$`)

// usualForWeb says whether a web app in development often waits at this port.
func usualForWeb(port int) bool {
	switch {
	case port >= 3000 && port <= 3010, port >= 5173 && port <= 5180, port >= 8000 && port <= 8010, port >= 8080 && port <= 8090:
		return true
	}
	return slices.Contains([]int{80, 1313, 1337, 3333, 4000, 4200, 4321, 5000, 5001, 5500, 7000, 7071, 8787, 8888, 9000, 9090}, port)
}

// WebApp says whether a program that waits is probably a web app, without asking it: an unknown program can do something when
// somebody connects to it. The lower the rank, the more it looks like one.
func (l Listener) WebApp() (rank int, ok bool) {
	name := strings.TrimSpace(l.Name)
	if _, known := l.Service(); known || l.UDP || noWebApps.MatchString(name) {
		return 0, false
	}
	switch runs, dev := webRuntimes.MatchString(name), usualForWeb(int(l.At.Port())); {
	case runs && dev:
		return 0, true
	case runs:
		return 1, true
	case dev:
		return 2, true
	}
	return 0, false
}

// WebAddress is where a browser on this computer finds a program. list has all the addresses where it waits at one port.
func WebAddress(list []Listener) string {
	if len(list) == 0 {
		return ""
	}
	scheme, host, port := "http", "localhost", int(list[0].At.Port())
	if port == 443 || port == 8443 {
		scheme = "https"
	}
	if !slices.ContainsFunc(list, func(l Listener) bool { return l.At.Addr().IsUnspecified() || l.At.Addr().IsLoopback() }) {
		host = list[0].At.Addr().WithZone("").String() // it only waits at this one
	}
	return scheme + "://" + net.JoinHostPort(host, strconv.Itoa(port))
}

// AddressToCopy is the same for a web app. For all others, it is what somebody writes into the settings of another program.
func AddressToCopy(list []Listener) string {
	address := WebAddress(list)
	if len(list) > 0 {
		if _, web := list[0].WebApp(); web {
			return address
		}
	}
	_, host, _ := strings.Cut(address, "://")
	return host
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

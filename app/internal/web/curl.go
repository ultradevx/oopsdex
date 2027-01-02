package web

import (
	"slices"
	"strconv"
	"strings"

	"github.com/ultradevx/oopsdex/internal/hide"
	"github.com/ultradevx/oopsdex/internal/requests"
)

// own are headers that curl sends by itself, or that only say something about this browser and this way to the app.
var own = []string{"Host", "Content-Length", "Connection", "Accept-Encoding", "Transfer-Encoding", "Keep-Alive", "Te", "Upgrade", "Upgrade-Insecure-Requests", "Dnt", "Priority", "User-Agent"}

// option is one option of curl. Some have no value.
type option struct {
	name, value string
	alone       bool
}

// curl makes the command out of what the page shows, for the shell of this system. missing says what isn't in it, or is "".
func curl(e requests.Exchange, port int, system string) (command, missing string) {
	m := e.Request
	var gaps []string
	gap := func(says string) {
		if !slices.Contains(gaps, says) {
			gaps = append(gaps, says)
		}
	}
	form := len(m.Fields) > 0
	parts := form && strings.HasPrefix(strings.ToLower(header(m, "Content-Type")), "multipart/")
	// globoff: without it, curl reads a [ in the address in its own way.
	options := []option{{name: "globoff", alone: true}, {name: "url", value: address(port) + e.URL}}
	if with := form || m.Body != ""; with && e.Method != "POST" || !with && e.Method != "GET" { // these two are what curl takes by itself
		if e.Method == "HEAD" {
			options = append(options, option{name: "head", alone: true}) // with --request, it would wait for a body
		} else {
			options = append(options, option{name: "request", value: e.Method})
		}
	}
	for _, h := range m.Headers {
		name, value, _ := strings.Cut(h, ": ")
		switch {
		case slices.Contains(own, name), strings.HasPrefix(name, "Sec-"), parts && name == "Content-Type":
		case value == "":
			options = append(options, option{name: "header", value: name + ";"}) // for curl, "Name:" would take the header out
		case name == "Origin", name == "Referer": // the command goes to the app itself, and some apps compare these
			value = strings.Replace(value, "http://"+header(m, "Host"), address(port), 1)
			fallthrough
		default:
			options = append(options, option{name: "header", value: name + ": " + value})
		}
	}
	switch {
	case parts:
		for _, f := range m.Fields {
			if f.File {
				options = append(options, option{name: "form", value: f.Name + `=@"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(f.Value) + `"`})
				gap("Oopsdex doesn't keep files, so go to the folder with the file first.")
				continue
			}
			options = append(options, option{name: "form-string", value: f.Name + "=" + f.Value})
		}
	case form:
		for _, f := range m.Fields {
			options = append(options, option{name: "data-urlencode", value: urlName(f.Name) + "=" + f.Value})
		}
	case m.Body != "":
		options = append(options, option{name: "data-raw", value: m.Body})
	case m.Size > 0:
		gap("What was sent isn't in the command, because Oopsdex can't show it.")
	}
	if m.Cut {
		gap("It has only the start of what was sent.")
	}
	for i := range options {
		o := &options[i]
		// A sign that nobody sees could do something in a terminal.
		if clean := plain(o.value); clean != o.value {
			o.value = strings.ReplaceAll(clean, "\uFFFD", "")
			gap("Some signs that nobody sees are missing.")
		}
		if strings.Contains(o.value, hide.Hidden) {
			gap("Write your own values where it says " + hide.Hidden + ".")
		}
	}
	if len(gaps) > 0 {
		missing = "It doesn't work as it is. " + strings.Join(gaps, " ")
	}
	if system == "windows" {
		return forPowerShell(options), missing
	}
	return forShell(options), missing
}

// urlName is the name of a field. curl sends it as it is, and only changes the value.
func urlName(name string) string {
	var out strings.Builder
	for _, b := range []byte(name) {
		if b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || strings.IndexByte("-._~", b) >= 0 {
			out.WriteByte(b)
			continue
		}
		out.WriteString("%" + strings.ToUpper(strconv.FormatInt(int64(b)+0x100, 16)[1:]))
	}
	return out.String()
}

// forShell is for sh, bash and zsh. In single quotes, only a single quote is special.
func forShell(options []option) string {
	lines := []string{"curl"}
	for _, o := range options {
		if o.alone {
			lines[0] += " --" + o.name
			continue
		}
		lines = append(lines, "--"+o.name+" '"+strings.ReplaceAll(o.value, "'", `'\''`)+"'")
	}
	return strings.Join(lines, " \\\n  ")
}

// forPowerShell gives curl its options through its input. Windows PowerShell 5 and PowerShell 7 change a " in an option in
// different ways. Here, both change nothing: in this kind of text, nothing is special, and each option is in one line.
func forPowerShell(options []option) string {
	lines := []string{"$OutputEncoding = [Text.UTF8Encoding]::new($false)", "@'"}
	for _, o := range options {
		if o.alone {
			lines = append(lines, o.name)
			continue
		}
		lines = append(lines, o.name+` = "`+strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`).Replace(o.value)+`"`)
	}
	return strings.Join(append(lines, "'@ | curl.exe --config -"), "\n")
}

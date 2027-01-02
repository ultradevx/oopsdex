package guard

import (
	"bytes"
	"encoding/xml"
	"io"
	"strings"
)

// programOf finds the file that a Windows command starts, like C:\Program Files\App\app.exe. The path
// often has spaces, also without " around it.
func programOf(command string) string {
	command = strings.TrimSpace(command)
	if rest, ok := strings.CutPrefix(command, `"`); ok {
		program, _, _ := strings.Cut(rest, `"`)
		return program
	}
	// strings.ToLower would move the positions: some letters, like İ, get longer.
	lower := []byte(command)
	for i, c := range lower {
		if 'A' <= c && c <= 'Z' {
			lower[i] = c + 'a' - 'A'
		}
	}
	for _, end := range []string{".exe", ".com", ".bat", ".cmd", ".scr", ".vbs", ".js", ".lnk"} {
		if i := bytes.Index(lower, []byte(end)); i >= 0 && (i+len(end) == len(command) || command[i+len(end)] == ' ') {
			return command[:i+len(end)]
		}
	}
	program, _, _ := strings.Cut(command, " ")
	return program
}

// windowsWords splits a Windows command. There, a \ is only a part of a path.
func windowsWords(command string) (out []string) {
	for i, part := range strings.Split(command, `"`) {
		if i%2 == 1 { // between two "
			out = append(out, part)
		} else {
			out = append(out, strings.Fields(part)...)
		}
	}
	return out
}

// words splits the command of a Unix system. It knows '…' and "…", but starts no program for it.
func words(command string) []string {
	var out []string
	var word strings.Builder
	quote, open := byte(0), false
	for i := 0; i < len(command); i++ {
		c := command[i]
		switch {
		case quote != 0 && c == quote:
			quote = 0
		case quote != '\'' && c == '\\' && i+1 < len(command):
			i++
			word.WriteByte(command[i])
			open = true
		case quote == 0 && (c == '"' || c == '\''):
			quote, open = c, true
		case quote == 0 && (c == ' ' || c == '\t'):
			if open {
				out = append(out, word.String())
				word.Reset()
				open = false
			}
		default:
			word.WriteByte(c)
			open = true
		}
	}
	if open {
		out = append(out, word.String())
	}
	return out
}

// readDesktop reads a file of ~/.config/autostart on Linux. on is false if somebody turned it off.
func readDesktop(data []byte) (name, command string, on bool) {
	on = true
	main := false
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			main = line == "[Desktop Entry]"
			continue
		}
		key, value, _ := strings.Cut(line, "=")
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		switch {
		case !main:
		case key == "Name":
			name = value
		case key == "Exec":
			command = value
		case key == "Hidden" && value == "true", key == "X-GNOME-Autostart-enabled" && value == "false":
			on = false
		}
	}
	return name, command, on
}

// readUnit gives the commands of a systemd service.
func readUnit(data []byte) (commands []string) {
	text := strings.ReplaceAll(string(data), "\\\n", " ")
	for line := range strings.Lines(text) {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		if strings.HasPrefix(key, "ExecStart") {
			// The signs in front only say how systemd handles an error, and who runs it.
			if value = strings.TrimLeft(strings.TrimSpace(value), "-@:+!|"); value != "" {
				commands = append(commands, value)
			}
		}
	}
	return commands
}

// readCron gives the commands in a list of cron. system is true for the ones in /etc, which also say
// the name of a user.
func readCron(data []byte, system bool) (commands []string) {
	for line := range strings.Lines(string(data)) {
		line = strings.TrimSpace(line)
		times := 5
		if strings.HasPrefix(line, "@") {
			times = 1
		}
		if system {
			times++
		}
		parts := strings.Fields(line)
		if len(parts) <= times || strings.HasPrefix(line, "#") || !strings.ContainsAny(line[:1], "@*0123456789") {
			continue
		}
		rest := line
		for range times {
			rest = strings.TrimLeft(rest[strings.IndexAny(rest, " \t"):], " \t")
		}
		commands = append(commands, rest)
	}
	return commands
}

// readPlist reads the file of a program that macOS starts. It has pairs of a key and a value.
func readPlist(data []byte) (label string, command []string) {
	d := xml.NewDecoder(bytes.NewReader(data))
	depth, key := 0, ""
	for {
		token, err := d.Token()
		if err != nil {
			return label, command
		}
		switch t := token.(type) {
		case xml.StartElement:
			if t.Name.Local == "dict" {
				depth++
			}
			if t.Name.Local != "key" && t.Name.Local != "string" {
				continue
			}
			var text string
			if err := d.DecodeElement(&text, &t); err != nil {
				return label, command
			}
			switch {
			case depth != 1:
			case t.Name.Local == "key":
				key = text
			case key == "Label":
				label = text
			case key == "Program":
				command = append([]string{text}, command[min(len(command), 1):]...)
			case key == "ProgramArguments":
				if len(command) == 1 && command[0] == text {
					continue // Program says the same
				}
				command = append(command, text)
			}
		case xml.EndElement:
			if t.Name.Local == "dict" {
				depth--
			}
		}
	}
}

// task is a scheduled task of Windows.
type task struct {
	Info struct {
		URI string `xml:"URI"`
	} `xml:"RegistrationInfo"`
	Settings struct {
		Enabled string `xml:"Enabled"`
	} `xml:"Settings"`
	Actions struct {
		Exec []struct {
			Command   string `xml:"Command"`
			Arguments string `xml:"Arguments"`
		} `xml:"Exec"`
	} `xml:"Actions"`
}

// readTasks reads what "schtasks /query /xml ONE" prints. The name of each task is in a comment
// before it.
func readTasks(data []byte) []Start {
	d := xml.NewDecoder(bytes.NewReader(bytes.ToValidUTF8(data, []byte("?"))))
	d.Strict = false
	// It says UTF-16, but a program gets it in another encoding.
	d.CharsetReader = func(_ string, in io.Reader) (io.Reader, error) { return in, nil }
	var out []Start
	name := ""
	for {
		token, err := d.Token()
		if err != nil {
			return out
		}
		switch t := token.(type) {
		case xml.Comment:
			name = strings.TrimSpace(string(t))
		case xml.StartElement:
			if t.Name.Local != "Task" {
				continue
			}
			var one task
			if d.DecodeElement(&one, &t) != nil || one.Settings.Enabled == "false" {
				continue
			}
			for _, e := range one.Actions.Exec {
				id := name
				if id == "" {
					id = one.Info.URI
				}
				program := strings.Trim(strings.TrimSpace(e.Command), `"`)
				command := program
				if strings.Contains(program, " ") {
					command = `"` + program + `"`
				}
				command = strings.TrimSpace(command + " " + e.Arguments)
				out = append(out, Start{Name: id[strings.LastIndex(id, `\`)+1:], From: "Task Scheduler: " + id,
					Command: command, Program: program, Script: scriptOf(append([]string{program}, windowsArguments(e.Arguments)...))})
			}
		}
	}
}

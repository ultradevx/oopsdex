package startup

import (
	"encoding/xml"
	"path/filepath"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// onMacOS isn't in startup_darwin.go, so that its tests run on every system.
func onMacOS(program, home string) *Startup {
	entry := filepath.Join(home, "Library", "LaunchAgents", label+".plist")
	return &Startup{program: program, place: file(entry), content: launchAgent, start: func(program string) guard.Start {
		return guard.Start{Name: label, Command: program + " " + Hidden, From: entry}
	}}
}

// launchAgent is the content of the file. macOS reads it at the next login, so nothing starts now.
func launchAgent(program string) (string, error) {
	var text strings.Builder
	if err := xml.EscapeText(&text, []byte(program)); err != nil {
		return "", err
	}
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + label + `</string>
	<key>ProgramArguments</key>
	<array>
		<string>` + text.String() + `</string>
		<string>` + Hidden + `</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>ProcessType</key>
	<string>Interactive</string>
	<key>LimitLoadToSessionType</key>
	<string>Aqua</string>
	<key>AssociatedBundleIdentifiers</key>
	<string>` + label + `</string>
</dict>
</plist>
`, nil
}

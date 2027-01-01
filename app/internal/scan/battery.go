package scan

import (
	"os"
	"path/filepath"
	"strings"
)

// batteryIn reads the folder where Linux has each battery and each cable. It isn't in battery_linux.go, so that its
// tests run on every system. A mouse can have a battery too, so only a battery without any cable counts.
func batteryIn(folder string) bool {
	read := func(parts ...string) string {
		data, _ := os.ReadFile(filepath.Join(append([]string{folder}, parts...)...))
		return strings.TrimSpace(string(data))
	}
	list, _ := os.ReadDir(folder)
	empties := false
	for _, e := range list {
		switch name := e.Name(); read(name, "type") {
		case "Mains", "USB":
			if read(name, "online") == "1" {
				return false
			}
		case "Battery":
			if read(name, "scope") != "Device" && read(name, "status") == "Discharging" {
				empties = true
			}
		}
	}
	return empties
}

// batteryOfMac reads the answer of pmset, like "Now drawing from 'Battery Power'".
func batteryOfMac(says string) bool {
	line, _, _ := strings.Cut(says, "\n")
	return strings.Contains(line, "'Battery Power'")
}

package guard

import (
	"os"
	"path/filepath"
)

// desktopFolders are the folders of the desktop on this computer.
func desktopFolders() autostart {
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		home, _ := os.UserHomeDir()
		config = filepath.Join(home, ".config")
	}
	return autostart{user: filepath.Join(config, "autostart"), system: "/etc/xdg/autostart"}
}

// WhoTurnsOff says who can turn a program off that starts by itself. Services and cron have no such switch.
func WhoTurnsOff(s Start) TurnsOff { return desktopFolders().who(s) }

// TurnOff does the same as the settings of the desktop for a program that starts with it. What runs right now goes on.
func TurnOff(s Start, off bool) error { return desktopFolders().turn(s, off) }

package guard

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/windows/registry"
)

// approvedFor gives the place with the switch of a program, below approvedKey.
func approvedFor(s Start) (root registry.Key, place string, who TurnsOff) {
	if s.Way != WayItself {
		return 0, "", Nobody
	}
	for _, k := range runKeys {
		if k.off != "" && strings.EqualFold(s.From, k.name+`\`+k.path) {
			if k.root == registry.CURRENT_USER {
				return k.root, k.off, User
			}
			return k.root, k.off, Administrator
		}
	}
	switch s.From {
	case "":
	case startupFolder("APPDATA"):
		return registry.CURRENT_USER, "StartupFolder", User
	case startupFolder("PROGRAMDATA"):
		return registry.LOCAL_MACHINE, "StartupFolder", Administrator
	}
	return 0, "", Nobody
}

// startupFolder is the folder of this user, or the one of all users.
func startupFolder(variable string) string {
	return filepath.Join(os.Getenv(variable), `Microsoft\Windows\Start Menu\Programs\Startup`)
}

// WhoTurnsOff says who can turn a program off that starts by itself.
func WhoTurnsOff(s Start) TurnsOff {
	_, _, who := approvedFor(s)
	return who
}

// TurnOff does the same as the Task Manager for a program of this user. Its entry stays, and Windows doesn't start it any
// more, or starts it again. What runs right now goes on.
func TurnOff(s Start, off bool) error {
	root, place, who := approvedFor(s)
	if who != User {
		return os.ErrPermission
	}
	if !isStillThere(s, place) {
		return ErrStartChanged
	}
	key, _, err := registry.CreateKey(root, approvedKey+place, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetBinaryValue(s.Name, approved(off, time.Now()))
}

// isStillThere says whether the entry still starts the same. Otherwise, somebody would turn off something that they never saw.
func isStillThere(s Start, place string) bool {
	if place == "StartupFolder" {
		info, err := os.Lstat(filepath.Join(s.From, s.Name))
		return err == nil && !info.IsDir()
	}
	_, path, _ := strings.Cut(s.From, `\`)
	key, err := registry.OpenKey(registry.CURRENT_USER, path, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	command, _, err := key.GetStringValue(s.Name)
	if err != nil {
		return false
	}
	if full, err := registry.ExpandString(command); err == nil {
		command = full
	}
	return command == s.Command
}

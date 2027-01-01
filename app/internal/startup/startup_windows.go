package startup

import (
	"errors"

	"golang.org/x/sys/windows/registry"

	"github.com/ultradevx/oopsdex/internal/guard"
)

func onThisSystem(program string) (*Startup, error) {
	return onWindows(program, value{runKey, name}), nil
}

// value is an entry that is a value in the registry of the user.
type value struct{ key, name string }

func (v value) read() (string, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, v.key, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	defer key.Close()
	content, _, err := key.GetStringValue(v.name)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	return content, err
}

func (v value) write(content string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, v.key, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(v.name, content)
}

func (v value) remove() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, v.key, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer key.Close()
	if err := key.DeleteValue(v.name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// approvedKey is where Windows remembers that somebody turned a program off in the Task Manager. Package guard reads it
// too. The uninstaller removes the value.
const approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`

func (v value) off() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	data, _, err := key.GetBinaryValue(v.name)
	return err == nil && guard.TurnedOff(data)
}

// turnOn is for somebody who turns it on in Oopsdex. Without this value, the program is on.
func (v value) turnOn() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, approvedKey, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.DeleteValue(v.name)
}

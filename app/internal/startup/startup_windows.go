package startup

import (
	"errors"

	"golang.org/x/sys/windows/registry"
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

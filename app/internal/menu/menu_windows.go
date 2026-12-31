package menu

import (
	"errors"
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

// Has says whether this system has such a menu.
const Has = true

// places are for each file and for each folder.
var places = []string{`Software\Classes\*\shell\Oopsdex`, `Software\Classes\Directory\shell\Oopsdex`}

// On says whether the line is in the menu, and starts this program.
func On(program string) bool {
	want, err := command(program)
	if err != nil {
		return false
	}
	for _, place := range places {
		key, err := registry.OpenKey(registry.CURRENT_USER, place+`\command`, registry.QUERY_VALUE)
		if err != nil {
			return false
		}
		got, _, err := key.GetStringValue("")
		key.Close()
		if err != nil || got != want {
			return false
		}
	}
	return true
}

// Set puts the line into the menu, or takes it away.
func Set(program string, on bool) error {
	for _, place := range places {
		if !on {
			for _, key := range []string{place + `\command`, place} {
				if err := registry.DeleteKey(registry.CURRENT_USER, key); err != nil && !errors.Is(err, registry.ErrNotExist) {
					return err
				}
			}
			// Before Oopsdex, there was maybe no menu at all.
			for key := filepath.Dir(place); key != `Software\Classes`; key = filepath.Dir(key) {
				deleteEmpty(key)
			}
			continue
		}
		starts, err := command(program)
		if err != nil {
			return err
		}
		for _, one := range []struct{ key, name, value string }{{place, "", text}, {place, "Icon", program}, {place + `\command`, "", starts}} {
			if err := write(one.key, one.name, one.value); err != nil {
				return err
			}
		}
	}
	return nil
}

// deleteEmpty deletes a key if it has nothing in it.
func deleteEmpty(place string) {
	key, err := registry.OpenKey(registry.CURRENT_USER, place, registry.QUERY_VALUE)
	if err != nil {
		return
	}
	is, err := key.Stat()
	key.Close()
	if err == nil && is.SubKeyCount == 0 && is.ValueCount == 0 {
		registry.DeleteKey(registry.CURRENT_USER, place)
	}
}

func write(place, name, value string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, place, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue(name, value)
}

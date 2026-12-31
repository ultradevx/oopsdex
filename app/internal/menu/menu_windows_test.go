package menu

import (
	"testing"

	"golang.org/x/sys/windows/registry"
)

func TestSet(t *testing.T) {
	const program, other = `C:\Oopsdex test\Oopsdex.exe`, `C:\Other\Oopsdex.exe`
	was := places
	places = []string{`Software\Classes\*\shell\OopsdexTest`, `Software\Classes\Directory\shell\OopsdexTest`}
	defer func() { Set(program, false); places = was }()
	if On(program) {
		t.Fatal("it is on before anybody turned it on")
	}
	for range 2 {
		if err := Set(program, true); err != nil {
			t.Fatal(err)
		}
		if !On(program) || On(other) {
			t.Errorf("on: %v, and for another program %v", On(program), On(other))
		}
	}
	for range 2 {
		if err := Set(program, false); err != nil {
			t.Fatal(err)
		}
	}
	for _, place := range places {
		if key, err := registry.OpenKey(registry.CURRENT_USER, place, registry.QUERY_VALUE); err == nil {
			key.Close()
			t.Errorf("%s is still there", place)
		}
	}
}

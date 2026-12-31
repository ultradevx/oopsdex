package menu

import "testing"

func TestCommand(t *testing.T) {
	got, err := command(`C:\Users\Sara Lee\AppData\Local\Programs\Oopsdex\Oopsdex.exe`)
	if want := `"C:\Users\Sara Lee\AppData\Local\Programs\Oopsdex\Oopsdex.exe" --check "%1"`; err != nil || got != want {
		t.Errorf("got %s and %v, want %s", got, err, want)
	}
	for _, bad := range []string{`C:\a"b.exe`, `C:\%1\Oopsdex.exe`} {
		if got, err := command(bad); err == nil {
			t.Errorf("%s gives %s", bad, got)
		}
	}
}

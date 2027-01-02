package clean

import "testing"

// A saved file has ~ for the folder of the user, and on Windows lines that the old Notepad shows.
func TestForFile(t *testing.T) {
	for _, c := range []struct{ text, home, system, want string }{
		{"\"C:\\users\\sara\\app.exe\" --to C:\\Users\\Sara\\backup\n", `C:\Users\Sara\`, "windows", "\"~\\app.exe\" --to ~\\backup\r\n"},
		{"/home/sara/bin\n/home/sarah/bin\n/home/sara\n", "/home/sara", "linux", "~/bin\n/home/sarah/bin\n~\n"},
		{"one\r\ntwo\n", "", "windows", "one\r\ntwo\r\n"},
		{"one\ntwo\n", "", "darwin", "one\ntwo\n"},
	} {
		if got := ForFile(c.text, c.home, c.system); got != c.want {
			t.Errorf("ForFile(%q, %q, %q) = %q, want %q", c.text, c.home, c.system, got, c.want)
		}
	}
}

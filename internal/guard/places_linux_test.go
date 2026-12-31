package guard

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestReadMounts(t *testing.T) {
	at := readMounts(`/dev/sda1 / ext4 rw 0 0
proc /proc proc rw 0 0
nas:/share /mnt/nas nfs4 rw 0 0
//nas/x /mnt/my\040files cifs rw 0 0
sara@host:/ /home/sara/remote fuse.sshfs rw 0 0
/dev/sdb1 /mnt/usb fuseblk rw 0 0
Editor.AppImage /tmp/.mount_EditorAbCdEf fuse.Editor.AppImage ro 0 0
nas:/share /mnt/over nfs rw 0 0
/dev/sdc1 /mnt/over ext4 rw 0 0
broken
`)
	d := disks{at: at}
	for path, want := range map[string]Reason{
		"/home/sara/a": "", "/proc/1/exe": ReasonSpecial, "/mnt/nas": ReasonNetwork, "/mnt/nas/a/b": ReasonNetwork, "/mnt/nasty/a": "",
		"/mnt/my files/x": ReasonNetwork, "/home/sara/remote/x": ReasonNetwork, "/mnt/usb/x": "", "/tmp/.mount_EditorAbCdEf/a": "", "/mnt/over/x": "",
	} {
		if got := d.of(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}

func TestUserFolder(t *testing.T) {
	const names = "# a comment\nXDG_DESKTOP_DIR=\"$HOME/Escritorio\"\nXDG_DOWNLOAD_DIR=\"/data/Descargas\"\n"
	for _, tt := range []struct{ names, which, want string }{
		{names, "DESKTOP", "/home/sara/Escritorio"}, {names, "DOWNLOAD", "/data/Descargas"}, {"", "DESKTOP", "/home/sara/usual"},
		{"XDG_DESKTOP_DIR=\"$HOME/\"", "DESKTOP", ""}, // there is no desktop
		{"XDG_DESKTOP_DIR=\"nonsense\"", "DESKTOP", "/home/sara/usual"},
	} {
		if got := userFolder(tt.names, tt.which, "/home/sara", "usual"); got != tt.want {
			t.Errorf("%q: %s, want %s", tt.names, got, tt.want)
		}
	}
}

// A copy of "sleep" runs, and then its file goes away, like in an update.
func TestRunning(t *testing.T) {
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Skip(err)
	}
	sleep, _ = filepath.EvalSymlinks(sleep)
	data, err := os.ReadFile(sleep)
	if err != nil {
		t.Skip(err)
	}
	file := filepath.Join(folderExample(t, nil), "my program")
	if err := os.WriteFile(file, data, 0o700); err != nil {
		t.Fatal(err)
	}
	program := exec.Command(file, "60")
	program.Args[0] = "sleep"
	if err := program.Start(); err != nil {
		t.Skip(err)
	}
	defer func() { program.Process.Kill(); program.Wait() }()
	mine := func() process {
		for range 100 { // it needs a moment to start
			list, _ := running()
			if i := slices.IndexFunc(list, func(p process) bool { return p.pid == program.Process.Pid && strings.HasPrefix(p.file, file) }); i >= 0 {
				return list[i]
			}
			time.Sleep(10 * time.Millisecond)
		}
		return process{}
	}
	if p := mine(); p.file != file || p.why != "" {
		t.Errorf("%+v", p)
	}
	os.Remove(file)
	if p := mine(); p.file != file || p.why != ReasonNoFile {
		t.Errorf("after its file is gone: %+v", p)
	}
}

//go:build !windows

package guard

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// fakeLinux is a computer in a temporary folder. A file that ends with / is a folder, and one with "-> x" as
// its text is a link. The keys of programs are whole commands.
func fakeLinux(t *testing.T, files, programs map[string]string) linuxComputer {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		file := filepath.Join(root, name)
		folder := filepath.Dir(file)
		if strings.HasSuffix(name, "/") {
			folder = file
		}
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
		var err error
		if target, ok := strings.CutPrefix(text, "-> "); ok {
			err = os.Symlink(target, file)
		} else if !strings.HasSuffix(name, "/") {
			err = os.WriteFile(file, []byte(text), 0o644)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	return linuxComputer{root: root, home: "/home/kim", now: testNow, run: func(_ context.Context, program string, args ...string) string {
		return programs[strings.Join(append([]string{program}, args...), " ")]
	}, find: func(program string) string {
		for name := range files {
			if path.Base(name) == program {
				return "/" + name
			}
		}
		return ""
	}}
}

type linuxCase struct {
	name     string
	files    map[string]string
	programs map[string]string
	days     map[string]int // how old a file or folder is
	state    State
	text     string
}

func runLinuxCases(t *testing.T, cases []linuxCase, ask func(linuxComputer) answer) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			l := fakeLinux(t, c.files, c.programs)
			for name, days := range c.days {
				if err := os.Chtimes(l.path(name), ago(days), ago(days)); err != nil {
					t.Fatal(err)
				}
			}
			checkAnswer(t, ask(l), c.state, c.text)
		})
	}
}

func TestLinuxAntivirus(t *testing.T) {
	clam := func(day string) map[string]string {
		return map[string]string{"usr/bin/clamscan": "", "var/lib/clamav/daily.cld": "ClamAV-VDB:" + day + ":27800:2076000:90:abc:def:svc.clamav-publisher:1767169560   "}
	}
	runLinuxCases(t, []linuxCase{
		{name: "none", state: StateUnknown, text: "found none"},
		{name: "new list", files: clam("31 Dec 2026 09-26 +0000"), state: StateOn, text: "ClamAV: it is ready, its list is from today. It only looks"},
		{name: "old list", files: clam("01 Dec 2026 09-26 +0000"), state: StateOld, text: "30 days old"},
		{name: "no list", files: map[string]string{"usr/bin/clamscan": ""}, state: StateOld, text: "no list"},
		{name: "only the program for the service", files: map[string]string{"usr/bin/clamdscan": ""}, state: StateOld, text: "no list"},
		{name: "in another place", files: map[string]string{"opt/local/bin/clamscan": ""}, state: StateUnknown, text: "ClamAV: Oopsdex can't see it. It is on this computer, but Oopsdex can't see where its list is"},
		{name: "in another place, with a list", files: map[string]string{"home/kim/tools/clamscan": "", "var/lib/clamav/daily.cld": clam("31 Dec 2026 09-26 +0000")["var/lib/clamav/daily.cld"]}, state: StateOn, text: "its list is from today"},
		{name: "a list that nobody can read", files: clam("yesterday"), state: StateUnknown, text: "can't read"},
		{name: "a list from the future", files: clam("01 Dec 2036 09-26 +0000"), state: StateUnknown, text: "can't read"},
		{name: "another one that runs", files: map[string]string{"opt/CrowdStrike/": ""}, programs: map[string]string{"systemctl is-active falcon-sensor": "active\n"}, state: StateOn, text: "CrowdStrike Falcon: it runs"},
		{name: "another one that says nothing", files: map[string]string{"opt/CrowdStrike/": ""}, state: StateUnknown, text: "CrowdStrike Falcon"},
	}, func(l linuxComputer) answer { return l.antivirus(context.Background()) })
}

func TestLinuxFirewall(t *testing.T) {
	services := func(ufw, firewalld, nft, ipt, persistent string) map[string]string {
		return map[string]string{"systemctl is-active ufw firewalld nftables iptables netfilter-persistent": strings.Join([]string{ufw, firewalld, nft, ipt, persistent}, "\n") + "\n"}
	}
	ufw := func(enabled string) map[string]string {
		return map[string]string{"etc/ufw/ufw.conf": "# /etc/ufw/ufw.conf\n#ENABLED=maybe\nENABLED=" + enabled + "\nLOGLEVEL=low\n"}
	}
	const x = "inactive"
	runLinuxCases(t, []linuxCase{
		{name: "ufw on", files: ufw("yes"), programs: services("active", x, x, x, x), state: StateOn, text: "ufw"},
		{name: "ufw off, but its service runs", files: ufw("no"), programs: services("active", x, x, x, x), state: StateOff, text: "ufw is here, but it is off"},
		{name: "ufw off, but there are other rules", files: ufw("no"), programs: services("active", x, "active", x, x), state: StateUnknown, text: "own rules"},
		{name: "ufw off, and nobody knows the rest", files: ufw("no"), state: StateUnknown, text: "whether it runs"},
		{name: "ufw on, and nobody knows whether it runs", files: ufw("yes"), programs: services(x, x, x, x, x), state: StateUnknown, text: "sudo ufw status"},
		{name: "firewalld on", programs: services(x, "active", x, x, x), state: StateOn, text: "firewalld"},
		{name: "firewalld off", files: map[string]string{"usr/sbin/firewalld": ""}, programs: services(x, x, x, x, x), state: StateOff, text: "firewalld is here"},
		{name: "own rules", programs: services(x, x, x, x, "active"), state: StateUnknown, text: "own rules"},
		{name: "nothing", programs: services(x, x, x, x, x), state: StateUnknown, text: "found no firewall"},
		{name: "no systemd", programs: map[string]string{"systemctl is-active ufw firewalld nftables iptables netfilter-persistent": "System has not been booted with systemd as init system (PID 1). Can't operate.\n"}, state: StateUnknown, text: "found no firewall"},
	}, func(l linuxComputer) answer { return l.firewall(context.Background()) })
}

func TestLinuxUpdates(t *testing.T) {
	with := func(files map[string]string, release string) map[string]string {
		out := map[string]string{"etc/os-release": release}
		for name, text := range files {
			out[name] = text
		}
		return out
	}
	const mint = "NAME=\"Linux Mint\"\nID=linuxmint\nID_LIKE=\"ubuntu debian\"\n"
	const fedora = "NAME=\"Fedora Linux\"\nID=fedora\n"
	lists := map[string]string{"var/lib/apt/lists/": "", "usr/bin/unattended-upgrade": ""}
	setting := func(enable, upgrade string) map[string]string {
		return map[string]string{"apt-config dump": "APT::Periodic \"\";\nAPT::Periodic::Enable \"" + enable + "\";\nAPT::Periodic::Unattended-Upgrade \"" + upgrade + "\";\n"}
	}
	days := func(n int) map[string]int { return map[string]int{"var/lib/apt/lists": n} }
	rpm := map[string]string{"var/lib/rpm/rpmdb.sqlite": ""}
	rpmDays := func(n int) map[string]int { return map[string]int{"var/lib/rpm/rpmdb.sqlite": n} }
	timers := map[string]string{"systemctl is-active dnf5-automatic.timer dnf-automatic.timer dnf-automatic-install.timer": "active\ninactive\ninactive\n"}
	apply := func(value string) map[string]string {
		return map[string]string{"var/lib/rpm/rpmdb.sqlite": "", "etc/dnf/automatic.conf": "[commands]\n# apply_updates = no\napply_updates = " + value + "\n"}
	}
	runLinuxCases(t, []linuxCase{
		{name: "by themselves", files: with(lists, mint), programs: setting("1", "1"), days: days(0), state: StateOn, text: "by themselves"},
		{name: "not by themselves", files: with(lists, mint), programs: setting("1", "0"), days: days(1), state: StateOff, text: "yesterday"},
		{name: "all turned off", files: with(lists, mint), programs: setting("0", "1"), days: days(1), state: StateOff, text: "don't come"},
		{name: "the program is missing", files: with(map[string]string{"var/lib/apt/lists/": ""}, mint), programs: setting("1", "1"), days: days(1), state: StateOff, text: "don't come"},
		{name: "not looked for long", files: with(lists, mint), programs: setting("1", "1"), days: days(40), state: StateOld, text: "40 days ago"},
		{name: "restart", files: with(map[string]string{"var/lib/apt/lists/": "", "run/reboot-required": ""}, mint), programs: setting("1", "1"), days: days(0), state: StateOld, text: "restart"},
		{name: "no answer from apt", files: with(lists, mint), days: days(2), state: StateUnknown, text: "2 days ago"},
		{name: "no date", files: with(nil, mint), state: StateUnknown, text: "doesn't say"},
		{name: "Fedora by itself", files: with(apply("True"), fedora), programs: timers, days: rpmDays(3), state: StateOn, text: "3 days ago"},
		{name: "Fedora only downloads", files: with(apply("no"), fedora), programs: timers, days: rpmDays(3), state: StateUnknown, text: "3 days ago"},
		{name: "Fedora without the timer", files: with(rpm, fedora), days: rpmDays(3), state: StateUnknown, text: "software center"},
		{name: "old Fedora", files: with(rpm, fedora), days: rpmDays(80), state: StateOld, text: "80 days"},
		{name: "Silverblue", files: with(map[string]string{"run/ostree-booted": ""}, fedora), state: StateUnknown, text: "as a whole"},
		{name: "Arch", files: with(nil, "ID=arch\n"), state: StateUnknown, text: "only look at"},
		{name: "nothing known", state: StateUnknown, text: "only look at"},
	}, func(l linuxComputer) answer { return l.updates(context.Background()) })
}

func TestLinuxDisk(t *testing.T) {
	mounts := func(lines ...string) string {
		return "22 28 0:21 / /proc rw,relatime - proc proc rw\n" + strings.Join(lines, "\n") + "\n"
	}
	root := func(device, kind, source string) string {
		return "28 1 " + device + " / / rw,relatime shared:1 - " + kind + " " + source + " rw"
	}
	home := func(device, kind, source string) string {
		return "30 28 " + device + " / /home rw,relatime - " + kind + " " + source + " rw"
	}
	plain := map[string]string{"sys/dev/block/8:2/": ""}
	add := func(parts ...map[string]string) map[string]string {
		out := map[string]string{}
		for _, part := range parts {
			for name, text := range part {
				out[name] = text
			}
		}
		return out
	}
	luks := map[string]string{"sys/dev/block/253:0/dm/uuid": "CRYPT-LUKS2-abc-luks-abc\n", "sys/class/block/dm-0/dm/uuid": "CRYPT-LUKS2-abc-luks-abc\n"}
	table := func(lines ...string) map[string]string {
		return map[string]string{"proc/self/mountinfo": mounts(lines...)}
	}
	runLinuxCases(t, []linuxCase{
		{name: "encrypted", files: add(luks, table(root("253:0", "ext4", "/dev/mapper/luks-abc"))), state: StateOn, text: "on"},
		{name: "not encrypted", files: add(plain, table(root("8:2", "ext4", "/dev/sda2"))), state: StateOff, text: "off"},
		{name: "LVM on top", files: add(luks, table(root("253:1", "ext4", "/dev/mapper/vg-root")), map[string]string{"sys/dev/block/253:1/dm/uuid": "LVM-xyz", "sys/dev/block/253:1/slaves/dm-0": ""}), state: StateOn, text: "on"},
		{name: "one of two disks is open", files: add(luks, table(root("9:0", "ext4", "/dev/md0")), map[string]string{"sys/dev/block/9:0/slaves/dm-0": "", "sys/dev/block/9:0/slaves/sdb1": "", "sys/class/block/sdb1/": ""}), state: StateOff, text: "off"},
		{name: "btrfs of Fedora", files: add(luks, table(root("0:35", "btrfs", "/dev/mapper/luks-abc")), map[string]string{"dev/mapper/luks-abc": "-> ../dm-0", "dev/dm-0": ""}), state: StateOn, text: "on"},
		{name: "btrfs without encryption", files: add(table(root("0:35", "btrfs", "/dev/nvme0n1p3")), map[string]string{"dev/nvme0n1p3": "", "sys/class/block/nvme0n1p3/": ""}), state: StateOff, text: "off"},
		{name: "only the files", files: add(plain, luks, table(root("8:2", "ext4", "/dev/sda2"), home("253:0", "ext4", "/dev/mapper/home"))), state: StateOn, text: "own files"},
		{name: "only the system", files: add(plain, luks, table(root("253:0", "ext4", "/dev/mapper/luks-abc"), home("8:2", "ext4", "/dev/sda2"))), state: StateOff, text: "own files aren't"},
		{name: "ecryptfs", files: add(plain, table(root("8:2", "ext4", "/dev/sda2"), "31 28 0:50 / /home/kim rw - ecryptfs /home/.ecryptfs/kim/.Private rw")), state: StateOn, text: "own files"},
		{name: "single folders", files: add(plain, table(root("8:2", "ext4", "/dev/sda2")), map[string]string{".fscrypt/": ""}), state: StateUnknown, text: "can't look into"},
		{name: "a home in the network", files: add(plain, table(root("8:2", "ext4", "/dev/sda2"), home("0:60", "nfs4", "server:/home"))), state: StateUnknown, text: "can't look into"},
		{name: "a container", files: table(root("0:99", "overlay", "overlay")), state: StateUnknown, text: "can't look into"},
		{name: "a disk without a name", files: table(root("0:35", "btrfs", "none")), state: StateUnknown, text: "can't look into"},
		{name: "Windows", files: add(plain, table(root("8:2", "ext4", "/dev/sdc")), map[string]string{"proc/version": "Linux version 6.6.87.2-microsoft-standard-WSL2"}), state: StateUnknown, text: "inside of Windows"},
		{name: "no mounts", state: StateUnknown, text: "which disk"},
	}, func(l linuxComputer) answer { return l.disk(context.Background()) })
}

// The files in /proc say that they are empty, which no file in a temporary folder does.
func TestLinuxReadsProc(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("only Linux has /proc")
	}
	if _, ok := mountOf(readMounts(linuxComputer{root: "/"}.read("/proc/self/mountinfo")), "/"); !ok {
		t.Error("the mounts of this computer are missing")
	}
}

func TestLinuxLogin(t *testing.T) {
	const manager = "etc/systemd/system/display-manager.service"
	good := map[string]string{"passwd -S": "kim P 2026-01-02 0 99999 7 -1\n"}
	runLinuxCases(t, []linuxCase{
		{name: "a password", files: map[string]string{manager: "-> /usr/lib/systemd/system/gdm3.service", "etc/gdm3/custom.conf": "[daemon]\n#AutomaticLoginEnable = true\n#AutomaticLogin = user1\n"}, programs: good, state: StateOn, text: "password"},
		{name: "a server", programs: good, state: StateOn, text: "password"},
		{name: "gdm by itself", files: map[string]string{manager: "-> /usr/lib/systemd/system/gdm.service", "etc/gdm/custom.conf": "[daemon]\nAutomaticLoginEnable=True\nAutomaticLogin=kim\n"}, programs: good, state: StateOff, text: "without asking"},
		{name: "lightdm by itself", files: map[string]string{manager: "-> /lib/systemd/system/lightdm.service", "etc/lightdm/lightdm.conf.d/50.conf": "[Seat:*]\nautologin-user=kim\n"}, programs: good, state: StateOff, text: "without asking"},
		{name: "sddm by itself", files: map[string]string{manager: "-> /usr/lib/systemd/system/sddm.service", "etc/sddm.conf.d/kde.conf": "[Autologin]\nUser=kim\nSession=plasma\n"}, programs: good, state: StateOff, text: "without asking"},
		{name: "old settings of another program", files: map[string]string{manager: "-> /usr/lib/systemd/system/sddm.service", "etc/gdm3/custom.conf": "AutomaticLoginEnable=true\nAutomaticLogin=kim\n"}, programs: good, state: StateOn, text: "password"},
		{name: "a program that nobody knows", files: map[string]string{manager: "-> /usr/lib/systemd/system/ly.service"}, programs: good, state: StateUnknown, text: "doesn't know"},
		{name: "no password", programs: map[string]string{"passwd -S": "kim NP 2026-01-02 0 99999 7 -1\n"}, state: StateOff, text: "no password"},
		{name: "Fedora", programs: map[string]string{"passwd -S": "Only root can do that.\n"}, state: StateUnknown, text: "doesn't tell"},
		{name: "no answer", state: StateUnknown, text: "doesn't tell"},
	}, func(l linuxComputer) answer { return l.login(context.Background()) })
}

func TestLinuxKinds(t *testing.T) {
	for release, want := range map[string]string{
		"ID=ubuntu\nID_LIKE=debian\n":                    "ubuntu debian linux",
		"ID=\"rocky\"\nID_LIKE=\"rhel centos fedora\"\n": "rocky rhel centos fedora linux",
		"ID=arch\n": "arch linux",
		"":          "linux",
	} {
		l := fakeLinux(t, map[string]string{"etc/os-release": release}, nil)
		if got := strings.Join(l.kinds(), " "); got != want {
			t.Errorf("%q: got %q, want %q", release, got, want)
		}
	}
}

func TestAskSystem(t *testing.T) {
	folder := t.TempDir()
	file := filepath.Join(folder, "program")
	if err := os.WriteFile(file, []byte("#!/bin/sh\nif [ \"$1\" = wait ]; then sleep 20; fi\necho \"$LC_ALL out\"; echo err >&2; exit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if out, ok := askSystem(context.Background(), file); !ok || out != "C out\nerr\n" {
		t.Errorf("got %q, %v", out, ok)
	}
	if out, ok := askSystem(context.Background(), filepath.Join(folder, "nothing")); ok || out != "" {
		t.Errorf("got %q, %v for a program that isn't there", out, ok)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	if out, ok := askSystem(ctx, file, "wait"); ok || out != "" || time.Since(start) > 5*time.Second {
		t.Errorf("got %q, %v after %v", out, ok, time.Since(start))
	}
}

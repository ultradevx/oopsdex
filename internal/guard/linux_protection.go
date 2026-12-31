package guard

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// linuxComputer is what the checks of Linux ask. Its files are read below root, so that a test can have a
// computer in a temporary folder.
type linuxComputer struct {
	root string
	home string
	now  time.Time
	run  func(ctx context.Context, program string, args ...string) string // "" if it isn't there
	find func(program string) string                                      // its path, or "". It is the same search as for a scan
}

const linuxLookMost = 14 * 24 * time.Hour // Debian and Ubuntu look for updates every day

func (l linuxComputer) path(name string) string { return filepath.Join(l.root, name) }

// read gives a small text file, or "".
func (l linuxComputer) read(name string) string { return readSmall(l.path(name)) }

// readSmall doesn't trust the size of a file: in /proc, every file says that it is empty.
func readSmall(file string) string {
	if !isFile(file) {
		return "" // a pipe would never end
	}
	f, err := os.Open(file)
	if err != nil {
		return ""
	}
	defer f.Close()
	data, _ := io.ReadAll(io.LimitReader(f, 1<<20))
	return string(data)
}

func (l linuxComputer) has(name string) bool {
	_, err := os.Stat(l.path(name))
	return err == nil
}

// changed is when the newest of these files changed. No file, no time.
func (l linuxComputer) changed(names ...string) time.Time {
	var newest time.Time
	for _, name := range names {
		if info, err := os.Stat(l.path(name)); err == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}
	}
	return past(newest, l.now)
}

// kinds gives the names of this Linux and of the ones that it comes from, like ubuntu and debian for Mint.
// They are folders in handbook/guides/.
func (l linuxComputer) kinds() []string {
	release := l.read("/etc/os-release")
	if release == "" {
		release = l.read("/usr/lib/os-release")
	}
	about := settingsOf(release, "=")
	kinds := append([]string{about["ID"]}, strings.Fields(about["ID_LIKE"])...)
	return append(slices.DeleteFunc(kinds, func(s string) bool { return s == "" }), "linux")
}

func (l linuxComputer) is(kind string) bool { return slices.Contains(l.kinds(), kind) }

// settingsOf reads lines like "ENABLED=yes". What is behind a # doesn't count, and quotes are left out.
func settingsOf(text, sign string) map[string]string {
	out := map[string]string{}
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		if key, value, ok := strings.Cut(line, sign); ok && !strings.HasPrefix(line, "#") && !strings.HasPrefix(line, ";") {
			out[strings.TrimSpace(key)] = strings.Trim(strings.TrimSpace(value), `"';`)
		}
	}
	return out
}

// services asks systemd which of these run. Everything else than these three words means that nobody knows.
func (l linuxComputer) services(ctx context.Context, names ...string) map[string]string {
	out := map[string]string{}
	lines := strings.Split(strings.TrimSpace(l.run(ctx, "systemctl", append([]string{"is-active"}, names...)...)), "\n")
	if len(lines) != len(names) {
		return out // it couldn't answer, and says why
	}
	for i, name := range names {
		if slices.Contains([]string{"active", "inactive", "failed"}, lines[i]) {
			out[name] = lines[i]
		}
	}
	return out
}

// linuxScanners are antivirus programs of companies, with their folder and their service.
var linuxScanners = []struct{ name, folder, service string }{
	{defenderName, "/opt/microsoft/mdatp", "mdatp"},
	{"CrowdStrike Falcon", "/opt/CrowdStrike", "falcon-sensor"},
	{"Sophos", "/opt/sophos-spl", "sophos-spl"},
	{"Bitdefender", "/opt/bitdefender-security-tools", "bdsec"},
	{"SentinelOne", "/opt/sentinelone", "sentinelone"},
	{"Kaspersky", "/opt/kaspersky/kesl", "kesl"},
	{"ESET", "/opt/eset", "eea"},
}

func (l linuxComputer) antivirus(ctx context.Context) answer {
	for _, s := range linuxScanners {
		if !l.has(s.folder) {
			continue
		}
		if l.services(ctx, s.service)[s.service] == "active" {
			return on("it runs", "Oopsdex can't see how old its list is.").of(s.name)
		}
		return unknown("It is on this computer, but it doesn't say without an administrator whether it is on.").of(s.name)
	}
	clam := l.find("clamscan")
	if clam == "" {
		clam = l.find("clamdscan")
	}
	if clam == "" {
		return answer{state: StateUnknown, text: "Oopsdex found none", reason: "Linux has none of its own. Oopsdex knows ClamAV and some others. If you have another one, look there."}
	}
	const onlyAsked = "It only looks at a file when somebody asks it."
	list := l.clamList()
	switch {
	case list.IsZero() && l.has("/var/lib/clamav/daily.cvd"), list.IsZero() && l.has("/var/lib/clamav/daily.cld"):
		return unknown("Oopsdex can't read how old its list is.").of(clamName)
	case list.IsZero() && !slices.Contains([]string{"/usr/bin", "/bin"}, filepath.Dir(clam)):
		// Only the one of the system surely has its list in /var/lib/clamav.
		return unknown("It is on this computer, but Oopsdex can't see where its list is, and how old.").of(clamName)
	case list.IsZero():
		return old("it has no list of malware yet", "Without a list, it finds nothing.").of(clamName)
	case l.now.Sub(list) > listMost:
		return old("its list is "+fromDay(list, l.now), "It doesn't know the newest malware. "+onlyAsked).of(clamName)
	}
	return on("it is ready, its list is "+fromDay(list, l.now), onlyAsked).of(clamName)
}

// clamHead is the start of a list of ClamAV: "ClamAV-VDB:18 Dec 2026 09-26 +0000:27800:...". In older ones,
// the day can have a space in front.
var clamHead = regexp.MustCompile(`^ClamAV-VDB:\s*(\d{1,2} [A-Z][a-z]{2} \d{4} \d{2}-\d{2} [+-]\d{4}):`)

func (l linuxComputer) clamList() time.Time {
	var newest time.Time
	for _, name := range []string{"/var/lib/clamav/daily.cvd", "/var/lib/clamav/daily.cld"} {
		f, err := os.Open(l.path(name))
		if err != nil {
			continue
		}
		head, _ := io.ReadAll(io.LimitReader(f, 512))
		f.Close()
		if m := clamHead.FindSubmatch(head); m != nil {
			if t, err := time.Parse("2 Jan 2006 15-04 -0700", string(m[1])); err == nil && t.After(newest) {
				newest = t
			}
		}
	}
	return past(newest, l.now)
}

func (l linuxComputer) firewall(ctx context.Context) answer {
	services := l.services(ctx, "ufw", "firewalld", "nftables", "iptables", "netfilter-persistent")
	ufw := strings.ToLower(settingsOf(l.read("/etc/ufw/ufw.conf"), "=")["ENABLED"])
	hasFirewalld := l.has("/usr/sbin/firewalld") || l.has("/usr/bin/firewalld")
	ownRules, othersOff := false, services["firewalld"] == "inactive"
	for _, name := range []string{"nftables", "iptables", "netfilter-persistent"} {
		ownRules = ownRules || services[name] == "active"
		othersOff = othersOff && services[name] == "inactive"
	}
	switch {
	case services["firewalld"] == "active":
		return on("on (firewalld)", "")
	case ufw == "yes" && services["ufw"] == "active":
		return on("on (ufw)", "")
	case ufw == "yes":
		return unknown("Its settings say that ufw is on, but Oopsdex can't see whether it runs. This shows it: sudo ufw status")
	case ownRules:
		return unknown("This computer has its own rules, but only an administrator can read what they do.")
	case ufw == "no" && othersOff:
		return off("ufw is here, but it is off", "")
	case hasFirewalld && othersOff:
		return off("firewalld is here, but it is off", "")
	case ufw != "" || hasFirewalld:
		return unknown("Oopsdex can't see whether it runs.")
	}
	return unknown("Oopsdex found no firewall that it knows. Only an administrator can see whether Linux has other rules.")
}

func (l linuxComputer) updates(ctx context.Context) answer {
	switch {
	case l.has("/run/ostree-booted"):
		return unknown("This Linux gets its updates as a whole. Look into its software center.")
	case l.is("debian"):
		return l.debianUpdates(ctx)
	case l.is("fedora"):
		return l.fedoraUpdates(ctx)
	}
	return unknown("Oopsdex can only look at the updates of Debian, Ubuntu, Fedora and their relatives.")
}

var aptSetting = regexp.MustCompile(`(?m)^APT::Periodic::(Enable|Unattended-Upgrade) "([^"]*)";`)

func (l linuxComputer) debianUpdates(ctx context.Context) answer {
	looked := l.changed("/var/lib/apt/periodic/update-success-stamp", "/var/lib/apt/periodic/update-stamp", "/var/lib/apt/lists")
	settings := map[string]string{}
	out := l.run(ctx, "apt-config", "dump")
	for _, m := range aptSetting.FindAllStringSubmatch(out, -1) {
		settings[m[1]] = m[2]
	}
	none := func(s string) bool { return s == "" || s == "0" }
	automatic := l.has("/usr/bin/unattended-upgrade") && !none(settings["Unattended-Upgrade"]) && settings["Enable"] != "0"
	switch {
	case l.has("/run/reboot-required"), l.has("/var/run/reboot-required"):
		return old("one waits for a restart", "Some updates only work after a restart.")
	case looked.IsZero():
		return unknown("This computer doesn't say when it last looked for updates.")
	case l.now.Sub(looked) > linuxLookMost:
		return old("this computer last looked for them "+daysAgo(looked, l.now), "")
	case automatic:
		return on("security updates come by themselves", "This computer last looked for them "+daysAgo(looked, l.now)+".")
	case out == "":
		return unknown("This computer last looked for them " + daysAgo(looked, l.now) + ". Oopsdex can't see whether it installs them by itself.")
	}
	return off("they don't come by themselves", "This computer last looked for them "+daysAgo(looked, l.now)+", but somebody must install them.")
}

func (l linuxComputer) fedoraUpdates(ctx context.Context) answer {
	installed := l.changed("/usr/lib/sysimage/rpm/rpmdb.sqlite", "/usr/lib/sysimage/rpm/rpmdb.sqlite-wal",
		"/var/lib/rpm/rpmdb.sqlite", "/var/lib/rpm/rpmdb.sqlite-wal", "/var/lib/rpm/Packages")
	services := l.services(ctx, "dnf5-automatic.timer", "dnf-automatic.timer", "dnf-automatic-install.timer")
	apply := strings.ToLower(settingsOf(l.read("/etc/dnf/automatic.conf"), "=")["apply_updates"])
	automatic := services["dnf-automatic-install.timer"] == "active" ||
		slices.Contains([]string{"yes", "true", "1"}, apply) && (services["dnf5-automatic.timer"] == "active" || services["dnf-automatic.timer"] == "active")
	switch {
	case installed.IsZero():
		return unknown("This computer doesn't say when it was updated.")
	case l.now.Sub(installed) > 30*24*time.Hour:
		return old(fmt.Sprintf("nothing was installed for %d days", daysOld(installed, l.now)), "Fedora gets new updates nearly every day.")
	case automatic:
		return on("they come by themselves", "The last time that something was installed was "+daysAgo(installed, l.now)+".")
	}
	return unknown("Something was installed " + daysAgo(installed, l.now) + ". Oopsdex can't see whether newer updates wait. Look into the software center.")
}

// mount is one line of /proc/self/mountinfo.
type mount struct{ device, folder, kind, source string }

func readMounts(text string) []mount {
	unescape := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, `\`)
	var out []mount
	for line := range strings.Lines(text) {
		first, second, ok := strings.Cut(line, " - ")
		a, b := strings.Fields(first), strings.Fields(second)
		if ok && len(a) >= 5 && len(b) >= 2 {
			out = append(out, mount{a[2], unescape.Replace(a[4]), b[0], unescape.Replace(b[1])})
		}
	}
	return out
}

// mountOf gives the last mount that has this folder in it. A later one lies on top of an earlier one.
func mountOf(mounts []mount, folder string) (best mount, ok bool) {
	for _, m := range mounts {
		inside := m.folder == "/" || folder == m.folder || strings.HasPrefix(folder, m.folder+"/")
		if inside && len(m.folder) >= len(best.folder) {
			best, ok = m, true
		}
	}
	return best, ok
}

func (l linuxComputer) disk(context.Context) answer {
	if strings.Contains(strings.ToLower(l.read("/proc/version")), "microsoft") {
		return unknown("This Linux runs inside of Windows, so the disk of Windows counts. Run Oopsdex in Windows to see it.")
	}
	mounts := readMounts(l.read("/proc/self/mountinfo"))
	system, ok1 := mountOf(mounts, "/")
	files, ok2 := mountOf(mounts, l.home)
	if !ok1 || !ok2 {
		return unknown("Linux doesn't say which disk it uses.")
	}
	ofFiles, known := l.encrypted(files)
	ofSystem, knownSystem := l.encrypted(system)
	switch {
	case !known:
		return unknown("Your files are on a disk that Oopsdex can't look into.")
	case ofFiles && knownSystem && !ofSystem:
		return on("on for your own files", "The disk with the system isn't encrypted.")
	case ofFiles:
		return on("on", "")
	case ofSystem:
		return off("your own files aren't encrypted", "Only the disk with the system is.")
	}
	return off("off", "Linux doesn't encrypt this disk. Oopsdex can't see whether the disk does it by itself.")
}

// encrypted says whether everything in a mount is encrypted. known is false for what isn't a simple disk.
func (l linuxComputer) encrypted(m mount) (yes, known bool) {
	switch m.kind {
	case "ecryptfs", "fuse.gocryptfs", "fuse.encfs":
		return true, true
	case "ext2", "ext3", "ext4", "xfs", "btrfs", "f2fs", "bcachefs", "jfs", "reiserfs":
	default:
		return false, false // it can be a network, a part of memory, or have its own encryption
	}
	if l.has(filepath.Join(m.folder, ".fscrypt")) {
		return false, false // single folders can be encrypted
	}
	folder := l.path("/sys/dev/block/" + m.device)
	if _, err := os.Stat(folder); err != nil {
		// btrfs has no number of a disk, only its name
		name, ok := strings.CutPrefix(m.source, "/dev/")
		if !ok {
			return false, false
		}
		if real, err := filepath.EvalSymlinks(l.path("/dev/" + name)); err == nil {
			name = filepath.Base(real)
		}
		folder = l.path("/sys/class/block/" + filepath.Base(name))
		if _, err := os.Stat(folder); err != nil {
			return false, false
		}
	}
	return l.blockEncrypted(folder, 0), true
}

// blockEncrypted follows a disk down to the real ones. LVM and RAID lie between the files and the encryption.
func (l linuxComputer) blockEncrypted(folder string, depth int) bool {
	if strings.HasPrefix(readSmall(filepath.Join(folder, "dm/uuid")), "CRYPT-") {
		return true
	}
	below, _ := os.ReadDir(filepath.Join(folder, "slaves"))
	if len(below) == 0 || depth > 8 {
		return false
	}
	return !slices.ContainsFunc(below, func(d os.DirEntry) bool {
		return !l.blockEncrypted(l.path("/sys/class/block/"+d.Name()), depth+1)
	})
}

// login looks at the program that shows the login. Others can still have old settings.
func (l linuxComputer) login(ctx context.Context) answer {
	screen := ""
	if target, err := os.Readlink(l.path("/etc/systemd/system/display-manager.service")); err == nil {
		screen = strings.TrimSuffix(filepath.Base(target), ".service")
	}
	if l.automaticLogin(screen) {
		return off("this computer starts without asking who you are", "")
	}
	state := ""
	if words := strings.Fields(l.run(ctx, "passwd", "-S")); len(words) >= 2 {
		state = words[1]
	}
	switch {
	case state == "NP":
		return off("your account has no password", "")
	case state != "P" && state != "PS":
		return unknown("Linux doesn't tell other programs whether your account has a password.")
	case screen == "", slices.Contains([]string{"gdm", "gdm3", "lightdm", "sddm"}, screen):
		return on("on, your account has a password", "")
	}
	return unknown("Your account has a password, but Oopsdex doesn't know the program that shows your login.")
}

func (l linuxComputer) automaticLogin(screen string) bool {
	var files []string
	switch screen {
	case "gdm", "gdm3":
		s := settingsOf(l.read("/etc/gdm3/custom.conf")+"\n"+l.read("/etc/gdm/custom.conf"), "=")
		return slices.Contains([]string{"true", "yes", "1"}, strings.ToLower(s["AutomaticLoginEnable"])) && s["AutomaticLogin"] != ""
	case "lightdm":
		files = filesIn(l.path("/etc/lightdm/lightdm.conf.d"), ".conf", nil)
		files = append(files, l.path("/etc/lightdm/lightdm.conf"))
	case "sddm":
		files = filesIn(l.path("/etc/sddm.conf.d"), ".conf", nil)
		files = append(files, l.path("/etc/sddm.conf"))
	}
	found := false
	for _, file := range files {
		s := settingsOf(readSmall(file), "=")
		found = found || s["autologin-user"] != "" || screen == "sddm" && s["User"] != ""
	}
	return found
}

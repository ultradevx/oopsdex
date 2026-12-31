package guard

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// process is a program that runs right now.
type process struct {
	pid  int
	file string
	why  Reason // why nobody can look at its file, or ""
}

// running gives the running programs. unread says whose programs it can't see.
func running() (list []process, unread []string) {
	folders, err := os.ReadDir("/proc")
	if err != nil {
		return nil, []string{"/proc"}
	}
	mounts, _ := os.ReadFile("/proc/self/mounts")
	others := 0
	for _, f := range folders {
		pid, err := strconv.Atoi(f.Name())
		if err != nil {
			continue
		}
		link := procFile(pid, "exe")
		file, err := os.Readlink(link)
		switch {
		case errors.Is(err, fs.ErrPermission):
			others++
			continue
		case err != nil: // a part of Linux itself, or it has just ended
			continue
		}
		p := process{pid: pid, file: programFile(pid, mounts)}
		if p.file == strings.TrimSuffix(file, " (deleted)") {
			// Another file can be in its place, after an update. And in a container, the same path is another file.
			if now, err := os.Stat(p.file); err != nil {
				p.why = ReasonNoFile
			} else if real, err := os.Stat(link); err == nil && !os.SameFile(now, real) {
				p.why = ReasonNoFile
			}
		}
		list = append(list, p)
	}
	if others > 0 {
		unread = append(unread, counted(others, "program of another user", "programs of other users"))
	}
	return list, unread
}

var (
	// farDisks are the types of folders that are on another computer.
	farDisks = strings.Fields("nfs nfs4 cifs smb3 smbfs ncpfs afs ceph glusterfs coda davfs lustre beegfs orangefs")
	// farPrograms do the same as a normal program.
	farPrograms = strings.Fields("sshfs rclone gvfsd-fuse s3fs gcsfuse mount-s3 goofys google-drive-ocamlfuse onedriver davfs2 curlftpfs smbnetfs glusterfs ceph-fuse juicefs blobfuse blobfuse2 kio-fuse")
	// unrealDisks have no files. Some of these never end.
	unrealDisks = strings.Fields("proc sysfs devtmpfs devpts cgroup cgroup2 debugfs tracefs securityfs pstore bpf configfs fusectl mqueue hugetlbfs efivarfs binfmt_misc autofs nsfs rpc_pipefs selinuxfs")
)

// disksNow reads the list of Linux. To ask about a folder itself could take for ever, if the other computer is off.
func disksNow() disks {
	mounts, _ := os.ReadFile("/proc/self/mountinfo")
	return disks{at: leftOut(readMounts(string(mounts)))}
}

// leftOut gives the folders where a scan doesn't look, and why.
func leftOut(mounts []mount) map[string]Reason {
	out := map[string]Reason{}
	for _, m := range mounts {
		program, _ := strings.CutPrefix(m.kind, "fuse.")
		switch {
		case slices.Contains(unrealDisks, m.kind) || program == "lxcfs":
			out[m.folder] = ReasonSpecial
		case slices.Contains(farDisks, m.kind), program != m.kind && slices.Contains(farPrograms, program):
			out[m.folder] = ReasonNetwork
		default:
			delete(out, m.folder) // it hides what was there before
		}
	}
	return out
}

func cloudOnly(fs.FileInfo) bool { return false }

// userFolders gives the folder for downloads and the desktop. They have other names in other languages.
func userFolders() (downloads, desktop string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", ""
	}
	config := os.Getenv("XDG_CONFIG_HOME")
	if config == "" {
		config = filepath.Join(home, ".config")
	}
	names, _ := os.ReadFile(filepath.Join(config, "user-dirs.dirs"))
	return userFolder(string(names), "DOWNLOAD", home, "Downloads"), userFolder(string(names), "DESKTOP", home, "Desktop")
}

// userFolder reads a line like XDG_DESKTOP_DIR="$HOME/Escritorio". It gives "" if it is the home folder itself:
// then there is no such folder.
func userFolder(names, which, home, usual string) string {
	folder := filepath.Join(home, usual)
	for line := range strings.Lines(names) {
		if value, ok := strings.CutPrefix(strings.TrimSpace(line), "XDG_"+which+"_DIR="); ok {
			value = strings.Trim(value, `"`)
			if inside, ok := strings.CutPrefix(value, "$HOME"); ok {
				value = home + "/" + inside
			}
			if filepath.IsAbs(value) {
				folder = filepath.Clean(value)
			}
		}
	}
	if folder == filepath.Clean(home) {
		return ""
	}
	return folder
}

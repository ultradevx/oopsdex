package guard

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Folders are the folders that somebody trusts, like the one with their own code. In them, a missing
// signature or the place alone is no reason for a warning. They have their own file, so that an older
// Oopsdex can still read what is known.
type Folders struct {
	file string
	list []string // real paths

	// What the tests replace.
	system     string
	home, temp string
	resolve    func(string) (string, error)
	origin     func(string) Origin
}

// OpenFolders reads the file. If it isn't there, no folder is trusted yet.
func OpenFolders(file, home string) (*Folders, error) {
	f := &Folders{file: file, system: runtime.GOOS, home: home, temp: os.TempDir(), resolve: realPath, origin: originOf}
	data, err := os.ReadFile(file)
	if errors.Is(err, fs.ErrNotExist) {
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &f.list); err != nil {
		return nil, fmt.Errorf("%s can't be read, delete it to start again: %w", file, err)
	}
	return f, nil
}

// List gives the folders that are trusted.
func (f *Folders) List() []string { return slices.Clone(f.list) }

// Add trusts a folder, and gives its real path. A folder that is too big or too open is refused.
func (f *Folders) Add(folder string) (string, error) {
	if f.system == "linux" {
		return "", errors.New("on Linux, Oopsdex doesn't warn about programs in your own folders, so there is nothing to trust. It only warns about temporary files and downloads, and you can't trust these")
	}
	absolute, err := filepath.Abs(folder)
	if err != nil {
		return "", err
	}
	real, err := f.resolve(absolute)
	if err != nil {
		return "", fmt.Errorf("there is no folder %s", folder)
	}
	info, err := os.Stat(real)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("%s is no folder. For a single program, use --trust", folder)
	}
	home := f.home
	if h, err := f.resolve(home); err == nil {
		home = h
	}
	temp := f.temp
	if t, err := f.resolve(temp); err == nil {
		temp = t
	}
	if why := tooOpen(real, home, temp); why != "" {
		return "", fmt.Errorf("Oopsdex doesn't trust %s: %s. Choose a folder with only your own code in it", real, why)
	}
	if f.system != "windows" && info.Mode().Perm()&0o022 != 0 {
		return "", fmt.Errorf("Oopsdex doesn't trust %s: other users can write to it", real)
	}
	if !slices.Contains(f.list, real) {
		f.list = append(f.list, real)
		slices.Sort(f.list)
	}
	return real, f.save()
}

// Remove takes a folder out again. The folder itself needn't be there anymore.
func (f *Folders) Remove(folder string) error {
	absolute, err := filepath.Abs(folder)
	if err != nil {
		return err
	}
	real, err := f.resolve(absolute)
	if err != nil {
		real = absolute
	}
	before := len(f.list)
	f.list = slices.DeleteFunc(f.list, func(one string) bool {
		return one == real || one == absolute || f.system == "windows" && (strings.EqualFold(one, real) || strings.EqualFold(one, absolute))
	})
	if len(f.list) == before {
		return fmt.Errorf("%s isn't a folder that you trust. oopsdex guard --trusted-folders shows them", folder)
	}
	return f.save()
}

func (f *Folders) save() error {
	data, err := json.MarshalIndent(append([]string{}, f.list...), "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.file), 0o700); err != nil {
		return err
	}
	return os.WriteFile(f.file, append(data, '\n'), 0o600)
}

// Trusts gives the trusted folder that a program is in. It says no for a file that came from the
// internet, for a link that leads outside, and for temporary files and downloads inside the folder.
func (f *Folders) Trusts(program string) (string, bool) {
	if f == nil || len(f.list) == 0 || !filepath.IsAbs(program) {
		return "", false
	}
	real, err := f.resolve(program)
	if err != nil || placeOf(program) == placeTemporary || placeOf(program) == placeDownloads {
		return "", false
	}
	for _, folder := range f.list {
		if !under(folder, real) {
			continue
		}
		if o := f.origin(real); o.Internet || o.Unclear {
			return "", false
		}
		return folder, true
	}
	return "", false
}

// under says whether a path is inside a folder. On Windows, capital letters don't count.
func under(folder, path string) bool {
	rel, err := filepath.Rel(folder, path)
	return err == nil && rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// tooOpen says why a folder would give malware a place to hide, or "".
func tooOpen(folder, home, temp string) string {
	folder = filepath.Clean(folder)
	p := strings.ToLower(filepath.ToSlash(folder)) + "/"
	has := func(parts ...string) bool {
		return slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(p, part) })
	}
	contains := func(other string) bool {
		return other != "" && (folder == filepath.Clean(other) || under(folder, other))
	}
	switch {
	case filepath.Dir(folder) == folder:
		return "it is a whole drive"
	case strings.HasPrefix(folder, `\\`):
		return "it is on another computer"
	case contains(home):
		return "your home folder is in it, or it is your home folder"
	case has("/appdata/") || contains(filepath.Join(home, "AppData")):
		return "it is part of AppData, where programs put their files"
	case has("/temp/", "/tmp/", "/var/folders/") || contains(temp):
		return "it has temporary files"
	case has("/downloads/"):
		return "it has downloads"
	case has("/programdata/", "/users/public/", "/users/shared/"):
		return "every user and program can put files there"
	}
	return ""
}

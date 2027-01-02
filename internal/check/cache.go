package check

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// hit is a line in which a check found something.
type hit struct {
	Check int // its number in the list of checks
	Line  int
	Text  string // without passwords and keys, as it is shown
	From  int    // the same as in Place
	Near  Near
	fix   *LineFix
}

// fileResult is what was found in one file.
type fileResult struct {
	HasLines bool
	IsCode   bool   // a check reads it for more than passwords and keys
	Unclear  string // why a YAML file can't be read
	Hits     []hit
	key      cacheKey
	unread   bool
	notText  bool
	done     bool // false if somebody stopped the check before
}

type cacheKey [sha256.Size]byte

// resultCache has the results of an earlier run on the same folder. There is one file for
// each folder, because reading thousands of small files would be slow.
type resultCache struct {
	file  string
	stamp cacheKey // the program and the checks that made the results
	old   map[cacheKey]fileResult
}

type cacheFile struct {
	Stamp   cacheKey
	Results map[cacheKey]fileResult
}

// openCache gives nil if there is no cache. Every method works with nil.
func openCache(dir, root string, checks []handbook.Check) *resultCache {
	if dir == "" {
		return nil
	}
	full, err := filepath.Abs(root)
	if err != nil || inProject(dir, full) {
		return nil
	}
	// Any other program, also a build of your own with the same version number, can find
	// something else in the same file. So the stamp is made of the program itself.
	program, err := os.Executable()
	if err != nil {
		return nil
	}
	f, err := os.Open(program)
	if err != nil {
		return nil
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil
	}
	for _, c := range checks {
		io.WriteString(h, c.ID+"\x00")
	}
	folder := sha256.Sum256([]byte(full))
	cache := &resultCache{file: filepath.Join(dir, hex.EncodeToString(folder[:16])+".cache")}
	h.Sum(cache.stamp[:0])

	// A missing or broken cache only means that every file is checked.
	data, err := os.ReadFile(cache.file)
	if err != nil {
		return cache
	}
	var saved cacheFile
	if len(data) < sha256.Size || cacheKey(data[:sha256.Size]) != sha256.Sum256(data[sha256.Size:]) {
		return cache // broken, so its lines can be wrong
	}
	if gob.NewDecoder(bytes.NewReader(data[sha256.Size:])).Decode(&saved) == nil && saved.Stamp == cache.stamp {
		cache.old = saved.Results
	}
	return cache
}

// inProject says if the cache would be in the project itself, or in the repository around it.
// Somebody could send a project with a cache that says there is nothing to find.
func inProject(dir, root string) bool {
	top := root
	for folder := root; ; folder = filepath.Dir(folder) {
		if _, err := os.Lstat(filepath.Join(folder, ".git")); err == nil {
			top = folder
			break
		}
		if folder == filepath.Dir(folder) {
			break
		}
	}
	project, err := os.Stat(top)
	if err != nil {
		return true
	}
	if dir, err = filepath.Abs(dir); err != nil {
		return true
	}
	// The folder may not be there yet. Then the first one above it counts.
	for {
		real, err := filepath.EvalSymlinks(dir)
		if err == nil {
			dir = real
			break
		}
		if !errors.Is(err, fs.ErrNotExist) || dir == filepath.Dir(dir) {
			return true
		}
		dir = filepath.Dir(dir)
	}
	for ; ; dir = filepath.Dir(dir) {
		if info, err := os.Stat(dir); err == nil && os.SameFile(info, project) {
			return true
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
}

// get gives the key of a file, and its result if it is in the cache. The key has the name
// too, because it decides which checks read the file.
func (c *resultCache) get(name string, content []byte) (cacheKey, fileResult, bool) {
	var key cacheKey
	if c == nil {
		return key, fileResult{}, false
	}
	h := sha256.New()
	io.WriteString(h, name+"\x00")
	h.Write(content)
	h.Sum(key[:0])
	r, ok := c.old[key]
	r.key = key
	return key, r, ok
}

// save keeps the results of this run, and forgets those of files that are gone. A cache
// that can't be written is no problem: the next run checks everything again. Files with something
// private, like a password that Git ignores and that the output doesn't show, aren't kept.
func (c *resultCache) save(results []fileResult, private func(i int, h hit) bool) {
	if c == nil {
		return
	}
	saved := cacheFile{Stamp: c.stamp, Results: map[cacheKey]fileResult{}}
	added := false
	for i, r := range results {
		// A fix holds the line as it is in the file. It isn't written to another place.
		if r.unread || !r.done || slices.ContainsFunc(r.Hits, func(h hit) bool { return h.fix != nil || private(i, h) }) {
			continue
		}
		if _, ok := c.old[r.key]; !ok {
			added = true
		}
		saved.Results[r.key] = r
	}
	if !added && len(saved.Results) == len(c.old) {
		now := time.Now()
		os.Chtimes(c.file, now, now) // it is still used
		return
	}
	var data bytes.Buffer
	if gob.NewEncoder(&data).Encode(saved) != nil || os.MkdirAll(filepath.Dir(c.file), 0o700) != nil {
		return
	}
	removeOld(filepath.Dir(c.file))
	// Written beside and then renamed, so that another run never reads half a file.
	temp, err := os.CreateTemp(filepath.Dir(c.file), "oopsdex-*.tmp")
	if err != nil {
		return
	}
	sum := sha256.Sum256(data.Bytes())
	_, err = temp.Write(append(sum[:], data.Bytes()...))
	if closeErr := temp.Close(); err != nil || closeErr != nil || os.Rename(temp.Name(), c.file) != nil {
		os.Remove(temp.Name())
	}
}

// ownFile are the names that Oopsdex gives to the files of its cache.
var ownFile = regexp.MustCompile(`^(?:[0-9a-f]{32}\.cache|oopsdex-\d+\.tmp)$`)

// removeOld deletes the cache of projects that nobody checked for a month.
func removeOld(dir string) {
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		if info, err := f.Info(); err == nil && info.Mode().IsRegular() && ownFile.MatchString(f.Name()) &&
			time.Since(info.ModTime()) > 30*24*time.Hour {
			os.Remove(filepath.Join(dir, f.Name()))
		}
	}
}

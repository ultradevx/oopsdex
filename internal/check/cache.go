package check

import (
	"bytes"
	"crypto/sha256"
	"encoding/gob"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// hit is a line in which a check found something.
type hit struct {
	Check int // its number in the list of checks
	Line  int
	Text  string // without passwords and keys, as it is shown
	fix   *LineFix
}

// fileResult is what was found in one file.
type fileResult struct {
	HasLines bool
	Hits     []hit
	key      cacheKey
	unread   bool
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
	if err != nil {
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
	if gob.NewDecoder(bytes.NewReader(data)).Decode(&saved) == nil && saved.Stamp == cache.stamp {
		cache.old = saved.Results
	}
	return cache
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
// that can't be written is no problem: the next run checks everything again.
func (c *resultCache) save(results []fileResult) {
	if c == nil {
		return
	}
	saved := cacheFile{Stamp: c.stamp, Results: map[cacheKey]fileResult{}}
	added := false
	for _, r := range results {
		// A fix holds the line as it is in the file. It isn't written to another place.
		if r.unread || hasFix(r) {
			continue
		}
		if _, ok := c.old[r.key]; !ok {
			added = true
		}
		saved.Results[r.key] = r
	}
	if !added && len(saved.Results) == len(c.old) {
		return
	}
	var data bytes.Buffer
	if gob.NewEncoder(&data).Encode(saved) != nil || os.MkdirAll(filepath.Dir(c.file), 0o700) != nil {
		return
	}
	// Written beside and then renamed, so that another run never reads half a file.
	temp, err := os.CreateTemp(filepath.Dir(c.file), "*.tmp")
	if err != nil {
		return
	}
	_, err = temp.Write(data.Bytes())
	if closeErr := temp.Close(); err != nil || closeErr != nil || os.Rename(temp.Name(), c.file) != nil {
		os.Remove(temp.Name())
	}
}

func hasFix(r fileResult) bool {
	for _, h := range r.Hits {
		if h.fix != nil {
			return true
		}
	}
	return false
}

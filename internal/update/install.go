package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

const (
	maxDownload = 200 << 20 // the program is about 17 MB, and the app is smaller than 100 MB
	maxSums     = 64 << 10
	timeLimit   = 5 * time.Minute
)

// ErrRights means that the user may not change the folder of the program.
var ErrRights = errors.New("your user may not change this folder")

// Install downloads the release newest, checks it, and puts it in the place of this program.
// releases is the address that leads to the newest release, and say gets what happens.
//
// The download goes into a new file in the same folder. Only a complete one with the right
// checksum, that also starts and knows its version, takes the place of the program, in one step.
// Until then, the program stays as it is, so nothing is broken if it stops halfway.
func (p Program) Install(ctx context.Context, releases, newest string, say func(string)) error {
	ctx, cancel := context.WithTimeout(ctx, timeLimit)
	defer cancel()
	name := "oopsdex_" + p.System + "_" + p.Processor
	if p.System == "windows" {
		name += ".exe"
	}
	old, err := os.Stat(p.Path)
	if err != nil {
		return err
	}

	// First the file, so that missing rights show before the download.
	pattern := ".oopsdex-new-*"
	if runtime.GOOS == "windows" {
		pattern += ".exe" // or it doesn't start
	}
	file, err := os.CreateTemp(filepath.Dir(p.Path), pattern)
	if errors.Is(err, os.ErrPermission) {
		return ErrRights
	}
	if err != nil {
		return err
	}
	defer os.Remove(file.Name()) // fails if it became the program, which is fine
	defer file.Close()

	if err := Fetch(ctx, releases, newest, name, file, func(done, _ int64) {
		if done == 0 {
			say("Downloading " + newest + " …")
		}
	}); err != nil {
		return err
	}
	// The same rights as before, and everybody who may read it may start it.
	if err := errors.Join(file.Sync(), file.Chmod(old.Mode().Perm()|0o100), file.Close()); err != nil {
		return err
	}
	out, err := exec.CommandContext(ctx, file.Name(), "version").Output()
	if err != nil || strings.TrimSpace(string(out)) != "oopsdex "+newest {
		return errors.New("the new program doesn't start on this computer, so it was deleted. The old program is still there")
	}
	say("It matches checksums.txt.")
	return replace(file.Name(), p.Path)
}

// Fetch downloads the file name of the release newest, and writes it to file. If it doesn't fit checksums.txt of that
// release, it gives an error, and nobody may use the file. got gets how many bytes are there and how many come, first
// with 0 bytes. The total is -1 if GitHub doesn't say it.
func Fetch(ctx context.Context, releases, newest, name string, file io.Writer, got func(done, total int64)) error {
	want, err := Sum(ctx, releases, newest, name)
	if err != nil {
		return err
	}
	hash := sha256.New()
	if err := download(ctx, folderOf(releases, newest)+name, io.MultiWriter(file, hash), maxDownload, got); err != nil {
		return err
	}
	if got := hex.EncodeToString(hash.Sum(nil)); got != want {
		return fmt.Errorf("the download doesn't match checksums.txt of %s, so it was deleted. The old program is still there", newest)
	}
	return nil
}

func folderOf(releases, version string) string {
	return strings.TrimSuffix(releases, "/latest") + "/download/" + version + "/"
}

// Sum gives the checksum of a file of a release. An error can also mean that the release doesn't have this file.
func Sum(ctx context.Context, releases, version, name string) (string, error) {
	var sums strings.Builder
	if err := download(ctx, folderOf(releases, version)+"checksums.txt", &sums, maxSums, nil); err != nil {
		return "", err
	}
	sum, err := sumOf(sums.String(), name)
	if err != nil {
		return "", fmt.Errorf("%w. The old program is still there", err)
	}
	return sum, nil
}

// oldSuffix is behind the name of the program that Windows still runs during an update.
const oldSuffix = ".old"

// replace puts the new file in the place of the program. Windows can't overwrite a program that
// runs, but it can give it another name.
func replace(file, program string) error {
	if runtime.GOOS != "windows" {
		err := os.Rename(file, program)
		if errors.Is(err, os.ErrPermission) {
			return ErrRights
		}
		return err
	}
	old := program + oldSuffix
	os.Remove(old) // from the last update
	if err := os.Rename(program, old); err != nil {
		return err
	}
	if err := os.Rename(file, program); err != nil {
		return errors.Join(err, os.Rename(old, program))
	}
	return nil
}

// RemoveOld deletes the program that an update on Windows has left, because it still ran then.
func (p Program) RemoveOld() {
	if p.System == "windows" && p.Release && p.Path != "" {
		os.Remove(p.Path + oldSuffix)
	}
}

var sumLine = regexp.MustCompile(`^([0-9a-f]{64}) [ *](\S+)$`)

// sumOf finds the checksum of a file in checksums.txt.
func sumOf(sums, name string) (string, error) {
	lines := bufio.NewScanner(strings.NewReader(sums))
	for lines.Scan() {
		if m := sumLine.FindStringSubmatch(strings.TrimSpace(lines.Text())); m != nil && m[2] == name {
			return m[1], nil
		}
	}
	return "", fmt.Errorf("the release has no checksum for %s", name)
}

// hosts are where GitHub keeps the files of a release.
var hosts = []string{"github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com"}

// allowed says whether a download may go on at another address: only with https at GitHub, or at
// the server where it started, which is how the tests do it.
func allowed(start, next *url.URL) bool {
	return next.Scheme == "https" && slices.Contains(hosts, next.Host) || next.Scheme == start.Scheme && next.Host == start.Host
}

func download(ctx context.Context, address string, to io.Writer, limit int64, got func(done, total int64)) error {
	client := http.Client{CheckRedirect: func(next *http.Request, before []*http.Request) error {
		if len(before) >= 5 || !allowed(before[0].URL, next.URL) {
			return errors.New("the download would come from " + next.URL.Host + ", which isn't GitHub")
		}
		return nil
	}}
	name := address[strings.LastIndex(address, "/")+1:]
	fail := func(reason string) error {
		return fmt.Errorf("can't download %s: %s. The old program is still there", name, reason)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return fail(reason(ctx, err))
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fail("GitHub answered " + res.Status)
	}
	if got != nil {
		got(0, res.ContentLength)
		to = io.MultiWriter(to, &counter{total: res.ContentLength, got: got})
	}
	n, err := io.Copy(to, io.LimitReader(res.Body, limit+1))
	switch {
	case err != nil:
		return fail(reason(ctx, err))
	case n > limit:
		return fail("it is too big")
	}
	return nil
}

// counter says how much of a download is there.
type counter struct {
	done, total int64
	got         func(done, total int64)
}

func (c *counter) Write(data []byte) (int, error) {
	c.done += int64(len(data))
	c.got(c.done, c.total)
	return len(data), nil
}

func reason(ctx context.Context, err error) string {
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return "you stopped it"
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "it took too long"
	}
	var u *url.Error
	if errors.As(err, &u) {
		err = u.Err // without the long address
	}
	return err.Error()
}

//go:build !js

package packages

import (
	"archive/zip"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// oldFile is the age after which a file with known problems gets a warning. Every day has new ones.
const oldFile = 7 * 24 * time.Hour

// phpFile has the list of Packagist, which "packages" asks about PHP packages too.
const phpFile = "packagist.json"

// Offline is a file with all known problems, so that nothing has to be sent.
//
// It is a ZIP file with the ZIP files of OSV.dev in it, like npm.zip, exactly as they were
// downloaded. So only the ecosystems of a project have to be read.
type Offline struct {
	name string
	file *os.File
	in   *zip.Reader

	records map[[2]string][]record // ecosystem, name
	php     map[string][]advisory
}

// OpenOffline opens a file that DownloadOffline made.
func OpenOffline(name string) (*Offline, error) {
	f, err := os.Open(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("there is no file called %q. To download the known problems into it: oopsdex packages --download-db %s", name, name)
	}
	if err != nil {
		return nil, err
	}
	o := &Offline{name: name, file: f}
	info, err := f.Stat()
	if err == nil {
		o.in, err = zip.NewReader(f, info.Size())
	}
	if err != nil {
		f.Close()
		return nil, o.damaged()
	}
	return o, nil
}

func (o *Offline) Close() error { return o.file.Close() }

func (o *Offline) damaged() error {
	return fmt.Errorf("%s isn't a file with known problems, or it is damaged. To download it again: oopsdex packages --download-db %s", o.name, o.name)
}

// Ask looks for the packages in the file. It gives the same answer as the function Ask.
func (o *Offline) Ask(list []Package) ([]Result, error) {
	if err := o.read(list); err != nil {
		return nil, err
	}
	return ask(o, list)
}

// Old returns when the oldest part of the file that these packages need is from, and whether
// that is long ago. The time is zero if the file has nothing about them. Then Ask says so.
func (o *Offline) Old(list []Package, now time.Time) (from time.Time, old bool) {
	for _, e := range ecosystems(list) {
		if f := o.part(e + ".zip"); f != nil && (from.IsZero() || f.Modified.Before(from)) {
			from = f.Modified
		}
	}
	return from, !from.IsZero() && now.Sub(from) > oldFile
}

func (o *Offline) part(name string) *zip.File {
	if i := slices.IndexFunc(o.in.File, func(f *zip.File) bool { return f.Name == name }); i >= 0 {
		return o.in.File[i]
	}
	return nil
}

func ecosystems(list []Package) []string {
	var all []string
	for _, p := range list {
		if !slices.Contains(all, p.Ecosystem) {
			all = append(all, p.Ecosystem)
		}
	}
	return all
}

// read takes everything about these packages out of the file.
func (o *Offline) read(list []Package) error {
	names := map[[2]string]bool{}
	for _, p := range list {
		names[[2]string{p.Ecosystem, p.Name}] = true
	}
	o.records, o.php = map[[2]string][]record{}, nil
	for _, e := range ecosystems(list) {
		part := o.part(e + ".zip")
		if part == nil {
			return fmt.Errorf("%s has no known problems of %s, so the packages weren't checked. To download them: oopsdex packages --download-db %s", o.name, e, o.name)
		}
		in, err := inner(o.file, part)
		if err != nil {
			return o.damaged()
		}
		if err := o.readEcosystem(e, in, names); err != nil {
			return o.damaged()
		}
		if e != "Packagist" {
			continue
		}
		part = o.part(phpFile)
		if part == nil {
			return o.damaged()
		}
		f, err := part.Open()
		if err != nil {
			return o.damaged()
		}
		o.php, err = readAdvisories(f)
		if f.Close(); err != nil {
			return o.damaged()
		}
	}
	return nil
}

// inner opens a ZIP file in another one. It wasn't made smaller again, so it can be read where
// it is.
func inner(file io.ReaderAt, part *zip.File) (*zip.Reader, error) {
	start, err := part.DataOffset()
	if err != nil {
		return nil, err
	}
	if part.Method != zip.Store {
		return nil, errors.New("it was packed again")
	}
	return zip.NewReader(io.NewSectionReader(file, start, int64(part.UncompressedSize64)), int64(part.UncompressedSize64))
}

// packageName finds the names in a record. Reading only these is much faster than all of its
// JSON, and npm has more than 200,000 records.
var packageName = regexp.MustCompile(`"name"\s*:\s*("(?:[^"\\]|\\.)*")`)

func (o *Offline) readEcosystem(ecosystem string, in *zip.Reader, names map[[2]string]bool) error {
	var mu sync.Mutex
	var work sync.WaitGroup
	files := make(chan *zip.File)
	errs := make([]error, runtime.GOMAXPROCS(0))
	for i := range errs {
		work.Go(func() {
			var data bytes.Buffer
			for f := range files {
				if errs[i] != nil {
					continue // but empty the channel
				}
				data.Reset()
				if errs[i] = unpack(&data, f); errs[i] != nil {
					continue
				}
				found := map[[2]string]bool{}
				for _, m := range packageName.FindAllSubmatch(data.Bytes(), -1) {
					var name string
					if json.Unmarshal(m[1], &name) == nil {
						if who := [2]string{ecosystem, normalName(ecosystem, name)}; names[who] {
							found[who] = true
						}
					}
				}
				if len(found) == 0 {
					continue
				}
				var r record
				if errs[i] = json.Unmarshal(data.Bytes(), &r); errs[i] != nil {
					continue
				}
				mu.Lock()
				for who := range found {
					o.records[who] = append(o.records[who], r)
				}
				mu.Unlock()
			}
		})
	}
	for _, f := range in.File {
		if strings.HasSuffix(f.Name, ".json") {
			files <- f
		}
	}
	close(files)
	work.Wait()
	return cmp.Or(errs...)
}

// maxRecord is more than any real record has.
const maxRecord = 50 << 20

func unpack(to *bytes.Buffer, f *zip.File) error {
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	n, err := io.Copy(to, io.LimitReader(r, maxRecord+1))
	if err == nil && n > maxRecord {
		err = errors.New("a record is too large")
	}
	return err
}

func (o *Offline) haveProblems(list []Package) ([]bool, error) {
	bad := make([]bool, len(list))
	for i, p := range list {
		records, _ := o.recordsOf(p)
		bad[i] = len(records) > 0
	}
	return bad, nil
}

// recordsOf returns the records that name this version, in a fixed order.
func (o *Offline) recordsOf(p Package) ([]record, error) {
	var list []record
	for _, r := range o.records[[2]string{p.Ecosystem, p.Name}] {
		if r.Withdrawn == "" && r.names(p) {
			list = append(list, r)
		}
	}
	slices.SortFunc(list, func(a, b record) int { return cmp.Compare(a.ID, b.ID) })
	return list, nil
}

// names says whether a record is about this version, with the rules of OSV.dev: it is in the
// list of versions or in one of the ranges. https://ossf.github.io/osv-schema/#evaluation
func (r record) names(p Package) bool {
	for _, a := range r.Affected {
		if a.Package.Ecosystem != p.Ecosystem || normalName(p.Ecosystem, a.Package.Name) != p.Name {
			continue
		}
		if slices.ContainsFunc(a.Versions, func(v string) bool { return sameVersion(v, p.Version) }) {
			return true
		}
	}
	return slices.ContainsFunc(rangesFor(p, r), func(v versionRange) bool {
		if v.introduced == "0" { // before every version, also before 0.0.0-beta
			v.introduced = p.Version
		}
		return v.has(p.Version)
	})
}

func (o *Offline) advisories(list []Package) (map[string][]advisory, error) {
	known := map[string][]advisory{}
	for _, p := range list {
		if found := o.php[p.Name]; len(found) > 0 {
			known[p.Name] = found
		}
	}
	return known, nil
}

// Ecosystems are all that Read knows, by their names at OSV.dev.
func Ecosystems() []string {
	var all []string
	for _, f := range formats {
		if !slices.Contains(all, f.ecosystem) {
			all = append(all, f.ecosystem)
		}
	}
	slices.Sort(all)
	return all
}

// EcosystemsOf returns the ones that these packages come from.
func EcosystemsOf(list List) []string { return ecosystems(list.Packages) }

// DownloadOffline downloads all known problems of these ecosystems into a file. It sends
// nothing. If there is such a file already, it stays as it is until the new one is complete.
// say gets a sentence for each part.
func DownloadOffline(from Sources, name string, ecosystems []string, say func(string)) (err error) {
	tmp, err := os.CreateTemp(filepath.Dir(name), "."+filepath.Base(name)+".oopsdex-*")
	if err != nil {
		return err
	}
	defer func() {
		tmp.Close()
		if err != nil {
			os.Remove(tmp.Name())
		}
	}()
	out := zip.NewWriter(tmp)
	add := func(name, address string) error {
		size, err := download(out, name, address)
		if err != nil {
			return err
		}
		say(fmt.Sprintf("%s: %.1f MB", name, float64(size)/1e6))
		return nil
	}
	for _, e := range ecosystems {
		if err := add(e+".zip", from.Downloads+"/"+url.PathEscape(e)+"/all.zip"); err != nil {
			return err
		}
		if e == "Packagist" {
			if err := add(phpFile, from.Packagist+"/api/security-advisories/?updatedSince=0"); err != nil {
				return err
			}
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := usable(tmp.Name(), ecosystems); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}

// usable makes sure that every part arrived completely.
func usable(name string, ecosystems []string) error {
	o, err := OpenOffline(name)
	if err != nil {
		return err
	}
	defer o.Close()
	for _, e := range ecosystems {
		in, err := inner(o.file, o.part(e+".zip"))
		if err != nil || len(in.File) == 0 {
			return fmt.Errorf("the known problems of %s didn't arrive completely. Please try again", e)
		}
		if e == "Packagist" {
			f, err := o.part(phpFile).Open()
			if err != nil {
				return err
			}
			defer f.Close()
			if list, err := readAdvisories(f); err != nil || len(list) == 0 {
				return errors.New("the known problems of Packagist didn't arrive completely. Please try again")
			}
		}
	}
	return nil
}

var downloader = http.Client{Transport: &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	ForceAttemptHTTP2:     true,
	ResponseHeaderTimeout: maxWait, // the rest can take long on a slow connection
}, CheckRedirect: client.CheckRedirect}

func download(out *zip.Writer, name, address string) (size int64, err error) {
	host := address
	if u, err := url.Parse(address); err == nil {
		host = u.Host
	}
	res, err := downloader.Get(address)
	if err != nil {
		return 0, fmt.Errorf("can't reach %s. Check your internet connection", host)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("%s answered with the status %d. Please try again later", host, res.StatusCode)
	}
	from, err := http.ParseTime(res.Header.Get("Last-Modified"))
	if err != nil {
		from = time.Now()
	}
	method := zip.Store // a ZIP file can't get smaller, and stays readable where it is
	if name == phpFile {
		method = zip.Deflate
	}
	w, err := out.CreateHeader(&zip.FileHeader{Name: name, Method: method, Modified: from.UTC()})
	if err != nil {
		return 0, err
	}
	if size, err = io.Copy(w, res.Body); err != nil {
		return 0, fmt.Errorf("the download from %s stopped in the middle. Please try again", host)
	}
	return size, nil
}

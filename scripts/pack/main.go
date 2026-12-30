// Pack puts the files of a folder into a ZIP file. The same files always give the same ZIP file,
// byte by byte: their order is fixed, and it has the time of the commit instead of theirs.
//
// Usage: go run ./scripts/pack <new ZIP file> <folder> <time in seconds since 1970>
package main

import (
	"archive/zip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "Usage: go run ./scripts/pack <new ZIP file> <folder> <time in seconds since 1970>")
		os.Exit(2)
	}
	seconds, err := strconv.ParseInt(os.Args[3], 10, 64)
	if err == nil {
		err = pack(os.Args[1], os.Args[2], time.Unix(seconds, 0).UTC())
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func pack(name, folder string, at time.Time) (err error) {
	out, err := os.Create(name)
	if err != nil {
		return err
	}
	defer func() {
		if e := out.Close(); err == nil {
			err = e
		}
	}()
	w := zip.NewWriter(out)
	// WalkDir goes through the files in the order of their names.
	err = filepath.WalkDir(folder, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s isn't a file", path)
		}
		inside, err := filepath.Rel(folder, path)
		if err != nil {
			return err
		}
		// Open VSX refuses files with extra fields, and Go writes one for Modified. These two are the
		// old way without it. They count from 1980, in steps of two seconds.
		header := &zip.FileHeader{
			Name:         filepath.ToSlash(inside),
			Method:       zip.Deflate,
			ModifiedDate: uint16(at.Day() + int(at.Month())<<5 + (at.Year()-1980)<<9),
			ModifiedTime: uint16(at.Second()/2 + at.Minute()<<5 + at.Hour()<<11),
		}
		// Other rights depend on the settings of the computer.
		header.SetMode(0o644)
		if info.Mode()&0o100 != 0 {
			header.SetMode(0o755)
		}
		to, err := w.CreateHeader(header)
		if err != nil {
			return err
		}
		from, err := os.Open(path)
		if err != nil {
			return err
		}
		defer from.Close()
		_, err = io.Copy(to, from)
		return err
	})
	if err != nil {
		return err
	}
	return w.Close()
}

// Website turns the handbook into a website, with one page per error and security
// check. Run it from the main folder:
//
//	go run ./website          writes the website into website/public
//	go run ./website -serve   also shows it on http://localhost:8080
//	go run ./website -online  also asks for the newest version, the contributors and the news
//	go run ./website -data .  only writes oopsdex.json, the handbook for other tools, see docs/data.md
//	go run ./website -texts   puts new texts into the files of the languages, see CONTRIBUTING.md
package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	address := flag.String("url", "https://oopsdex.ultradevx.dev/", "the address of the website, with / at the end")
	serve := flag.Bool("serve", false, "show the website on http://localhost:8080")
	online := flag.Bool("online", false, "also ask for the newest version, the contributors and the news")
	texts := flag.Bool("texts", false, "only put new texts of the pages into website/languages, for the translators")
	data := flag.String("data", "", "only write oopsdex.json and its checksum into this folder")
	flag.Parse()
	if *data != "" {
		if err := writeData(*address, *data); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		return
	}
	if *texts {
		if err := updateLanguages(*address); err != nil {
			fmt.Fprintln(os.Stderr, "Error:", err)
			os.Exit(1)
		}
		return
	}
	if *serve {
		*address = "http://localhost:8080/"
	}
	if err := run(*address, *online, *serve); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

// updateLanguages writes the files of the languages again: with the new texts, which are empty
// until somebody translates them, and without the texts that no page has anymore.
func updateLanguages(address string) error {
	s, err := load(os.DirFS("."), address)
	if err != nil {
		return err
	}
	if _, err := s.build(); err != nil {
		return err
	}
	for _, l := range s.languages[1:] {
		file := filepath.Join("website", "languages", l.ID+".json")
		if err := os.WriteFile(file, l.file(), 0o644); err != nil {
			return err
		}
		fmt.Printf("%s: %d of %d texts are still in English\n", file, l.missing(), len(l.used))
	}
	return nil
}

func run(address string, online, serve bool) error {
	out := filepath.Join("website", "public")
	s, err := load(os.DirFS("."), address)
	if err != nil {
		return err
	}
	if online {
		if err := s.addOnline(); err != nil {
			return err
		}
	}
	// Without all commits, the file for other tools has the day of the newest test instead.
	if s.Changed, err = lastChange(); err != nil && online {
		return err
	}
	if s.program, err = buildProgram(); err != nil {
		return err
	}
	files, err := s.build()
	if err != nil {
		return err
	}
	// Pages of deleted entries must not stay.
	if err := os.RemoveAll(out); err != nil {
		return err
	}
	for name, data := range files {
		file := filepath.Join(out, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(file, data, 0o644); err != nil {
			return err
		}
	}
	fmt.Printf("Wrote %d files into %s\n", len(files), out)
	if !serve {
		return nil
	}
	fmt.Println("Open", address)
	return http.ListenAndServe("localhost:8080", http.FileServer(http.Dir(out)))
}

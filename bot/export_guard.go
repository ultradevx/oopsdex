package main

import (
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/scam"
)

// What scam.js and malware.js need, and what the program itself finds, for the tests.

type scamData struct {
	Signs []scamSign `json:"signs"`
	Lists scam.Lists `json:"lists"`
}

type scamSign struct {
	Title  string   `json:"title"`
	Why    string   `json:"why"`
	Strong bool     `json:"strong,omitempty"`
	Match  []string `json:"match"`
	Except []string `json:"except,omitempty"`
	Check  string   `json:"check,omitempty"`
}

func scams(files fs.FS) (scamData, error) {
	signs, err := handbook.LoadScams(files)
	out := scamData{Lists: scam.Data()}
	for _, s := range signs {
		out.Signs = append(out.Signs, scamSign{s.Title, s.Why, s.Strong, texts(s.Match), texts(s.Except), s.Check})
	}
	return out, err
}

type malwareData struct {
	Kinds    map[string]string   `json:"kinds"` // like "stealer": "Steals passwords"
	Families []malwareFamily     `json:"families"`
	Shared   []malwareFamily     `json:"shared"` // names like Wacatac, which antivirus programs give to many different things
	General  []string            `json:"general"`
	Systems  map[string][]string `json:"systems"`
}

type malwareFamily struct {
	ID       string         `json:"id"`
	Title    string         `json:"title"`
	Names    []string       `json:"names,omitempty"`
	Systems  []string       `json:"systems"`
	Since    int            `json:"since,omitempty"`
	About    string         `json:"about"`
	Page     string         `json:"page"`
	Parts    []handbookPart `json:"parts,omitempty"`
	Defender []string       `json:"defender,omitempty"` // only for the shared names
}

type handbookPart struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

// The questions that somebody in a chat has first. The page has the others.
var firstParts = []string{"Is it a false alarm?", "Is it dangerous?", "What to do now"}

func malware(files fs.FS) (malwareData, error) {
	out := malwareData{Kinds: map[string]string{}}
	out.General, out.Systems = handbook.ThreatWords()
	for _, k := range handbook.FamilyKinds {
		out.Kinds[k.ID] = k.Title
	}
	families, err := handbook.LoadFamilies(files)
	if err != nil {
		return out, err
	}
	named := handbook.NamedTogether(families)
	for _, f := range families {
		out.Families = append(out.Families, familyOf(f, handbook.OwnPage(f, len(named[f.ID]) > 0)))
	}
	shared, err := handbook.LoadNames(files)
	for _, f := range shared {
		one := familyOf(f, true)
		one.Defender = f.Defender
		out.Shared = append(out.Shared, one)
	}
	return out, err
}

func familyOf(f handbook.Family, own bool) malwareFamily {
	out := malwareFamily{ID: f.ID, Title: f.Title, Names: f.Names, Systems: f.Systems, Since: f.Since, About: f.About, Page: f.PagePath(own)}
	for _, p := range f.More {
		if slices.Contains(firstParts, p.Title) {
			out.Parts = append(out.Parts, handbookPart(p))
		}
	}
	return out
}

// golden prints what the program finds in the messages and names of its own tests.
func golden() error {
	files := os.DirFS(".")
	signs, err := handbook.LoadScams(files)
	if err != nil {
		return err
	}
	families, err := handbook.LoadFamilies(files)
	if err != nil {
		return err
	}
	shared, err := handbook.LoadNames(files)
	if err != nil {
		return err
	}
	var tests struct {
		Messages map[string][]string
		Exam     map[string][]string
		Links    map[string]any
		Real     []string
		Fake     []string
		Foreign  map[string]any
		Slow     []string
	}
	var threats struct {
		One     map[string]map[string]string
		Several map[string]string
	}
	for name, into := range map[string]any{"internal/scam/testdata/messages.json": &tests, "internal/handbook/testdata/threats.json": &threats} {
		data, err := os.ReadFile(name)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(data, into); err != nil {
			return err
		}
	}

	messages := slices.Concat(slices.Concat(slices.Collect(maps.Values(tests.Messages))...), slices.Concat(slices.Collect(maps.Values(tests.Exam))...),
		slices.Collect(maps.Keys(tests.Links)), slices.Collect(maps.Keys(tests.Foreign)))
	for _, site := range append(tests.Real, tests.Fake...) {
		messages = append(messages, "https://login."+site+"/a", "https://"+site+"/a")
	}
	for _, s := range signs {
		messages = append(append(messages, s.Scam...), s.Fine...)
	}
	for _, piece := range tests.Slow {
		messages = append(messages, strings.Repeat(piece, 500/len(piece)))
	}
	type found struct {
		Text   string      `json:"text"`
		Report scam.Report `json:"report"`
	}
	var out struct {
		Scam    []found             `json:"scam"`
		Malware map[string][]string `json:"malware"` // a name → the IDs, and "sure" in front of it if FamilyFor knows it
	}
	slices.Sort(messages)
	for _, text := range slices.Compact(messages) {
		out.Scam = append(out.Scam, found{text, scam.Look(text, signs)})
	}

	const each = 12 // the program needs some milliseconds for a name, so not every family is in it
	var names []string
	for _, group := range threats.One {
		names = append(names, slices.Collect(maps.Keys(group))...)
	}
	names = append(names, slices.Collect(maps.Keys(threats.Several))...)
	for i, f := range append(slices.Clone(families), shared...) {
		names = append(names, f.Defender...)
		if i%each == 0 {
			names = append(append(names, f.Names...), f.Title, "Trojan:Win32/"+strings.ReplaceAll(f.Title, " ", "")+".A!MTB", "Win.Ransomware."+f.Title+"-123-0")
		}
	}
	out.Malware = map[string][]string{}
	for _, name := range names {
		ids := []string{}
		if handbook.FamilyFor(families, name) != nil {
			ids = append(ids, "sure")
		}
		for _, f := range handbook.FamiliesFor(families, name) {
			ids = append(ids, f.ID)
		}
		out.Malware[name] = ids
	}
	return write(out)
}

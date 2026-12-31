package guard

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestHistory(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "data")
	h := OpenHistory(folder)
	if list, err := h.List(); err != nil || len(list) != 0 {
		t.Errorf("nothing yet: %v %v", err, list)
	}
	if err := h.Clear(); err != nil {
		t.Error(err)
	}

	s, o := scanExample(t)
	root := folderExample(t, map[string]string{"a.exe": "malware", "b": "x"})
	report, err := s.place(context.Background(), root, o)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range []Record{report.Record(), Kept{ID: "0123abcd", File: "/a\nb", Why: "x"}.Record(WhatMoved)} {
		if err := h.Add(r); err != nil {
			t.Fatal(err)
		}
	}
	list, err := h.List()
	if err != nil || len(list) != 2 || list[0].What != WhatMoved || list[0].File != "/a\nb" || list[0].ID != "0123abcd" {
		t.Fatalf("%v %+v", err, list)
	}
	r := list[1]
	if r.What != WhatScan || r.Place != root || r.Result != Malware || r.Total != 2 || r.Findings != 1 || r.Found[0].Title != "Lumma Stealer is in what you chose" ||
		r.Parts[0].Text != "2 files, 1 with malware" || r.About != report.About() || !r.Time.Equal(report.Ended) {
		t.Errorf("%+v", r)
	}
	if info, err := os.Stat(h.file()); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("%v %v", err, info)
	}

	// A crash in the middle of a line, and then one more.
	data, _ := os.ReadFile(h.file())
	os.WriteFile(h.file(), data[:len(data)-10], 0o600)
	if err := h.Add(Record{What: WhatDeleted, Time: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if list, err := h.List(); err != nil || len(list) != 2 || list[0].What != WhatDeleted || list[1].What != WhatScan {
		t.Errorf("after a crash: %v %+v", err, list)
	}
	if err := h.Clear(); err != nil {
		t.Error(err)
	}
	if list, err := h.List(); err != nil || len(list) != 0 {
		t.Errorf("after Clear: %v %v", err, list)
	}
}

func TestHistoryLimit(t *testing.T) {
	h := OpenHistory(t.TempDir())
	h.most = 20_000
	for i := range 700 {
		if err := h.Add(Record{What: WhatMoved, Time: time.Now(), File: fmt.Sprint(i)}); err != nil {
			t.Fatal(err)
		}
		if info, err := os.Stat(h.file()); err != nil || info.Size() > h.most {
			t.Fatalf("%v %v", err, info.Size())
		}
	}
	list, err := h.List()
	if err != nil || len(list) < 100 || list[0].File != "699" || list[99].File != "600" {
		t.Errorf("%v: %d lines", err, len(list))
	}
	if files, _ := os.ReadDir(h.folder); len(files) != 2 { // and the lock
		t.Errorf("%v", files)
	}
}

// TestHistoryTwoAtOnce starts itself several times, because a lock must also work between programs.
func TestHistoryTwoAtOnce(t *testing.T) {
	const most = 8_000
	if folder := os.Getenv("OOPSDEX_TEST_HISTORY"); folder != "" {
		h := OpenHistory(folder)
		h.most = most
		for i := range 50 {
			if err := h.Add(Record{What: WhatMoved, Time: time.Now(), File: strings.Repeat(fmt.Sprint(i%10), 10)}); err != nil {
				t.Fatal(err)
			}
		}
		return
	}
	folder := t.TempDir()
	var programs []*exec.Cmd
	for range 4 {
		p := exec.Command(os.Args[0], "-test.run=TestHistoryTwoAtOnce")
		p.Env = append(os.Environ(), "OOPSDEX_TEST_HISTORY="+folder)
		if err := p.Start(); err != nil {
			t.Fatal(err)
		}
		programs = append(programs, p)
	}
	for _, p := range programs {
		if err := p.Wait(); err != nil {
			t.Error(err)
		}
	}
	data, err := os.ReadFile(OpenHistory(folder).file())
	if err != nil {
		t.Fatal(err)
	}
	list, err := OpenHistory(folder).List()
	if lines := strings.Count(string(data), "\n"); err != nil || lines != len(list) || lines < 20 {
		t.Errorf("%v: %d lines, and only %d are readable", err, lines, len(list))
	}
}

// A large file that is damaged at its start must not keep the newest lines out.
func TestHistoryDamagedAndLarge(t *testing.T) {
	h := OpenHistory(t.TempDir())
	if err := os.WriteFile(h.file(), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(h.file(), 9*mostHistory); err != nil {
		t.Skip(err)
	}
	for _, name := range []string{"first", "second"} {
		if err := h.Add(Record{What: WhatMoved, Time: time.Now(), File: name}); err != nil {
			t.Fatal(err)
		}
	}
	if list, err := h.List(); err != nil || len(list) != 2 || list[0].File != "second" || list[1].File != "first" {
		t.Errorf("%v %+v", err, list)
	}
	if info, _ := os.Stat(h.file()); info.Size() > mostHistory {
		t.Errorf("it is still %d bytes", info.Size())
	}
}

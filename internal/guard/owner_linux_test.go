package guard

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// An administrator moves a file of somebody else.
func TestMoveKeepsOwner(t *testing.T) {
	if os.Geteuid() != 0 {
		t.Skip("only an administrator can do this")
	}
	ctx := context.Background()
	q, p, root := quarantineExample(t, "a.exe", "malware")
	if err := os.Chown(p.File, 1234, 2345); err != nil {
		t.Skip(err)
	}
	os.Chmod(p.File, 0o751|os.ModeSetuid)
	k, err := q.Move(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if k, err = q.Restore(ctx, k.ID); err != nil || k.Note != "" {
		t.Errorf("%v %q", err, k.Note)
	}
	info, err := os.Lstat(p.File)
	if err != nil || *ownerOf(info) != (owner{1234, 2345}) || info.Mode() != 0o751|os.ModeSetuid {
		t.Errorf("%v %v %+v", err, info.Mode(), ownerOf(info))
	}

	home := filepath.Join(root, "home")
	os.Mkdir(home, 0o755)
	os.Chown(home, 1234, 2345)
	if _, err := OpenQuarantine(filepath.Join(home, ".local", "share", "oopsdex")); !errors.Is(err, ErrOtherHome) {
		t.Errorf("the quarantine of another user: %v", err)
	}
	if err := OpenHistory(filepath.Join(home, "data")).Add(Record{What: WhatScan}); !errors.Is(err, ErrOtherHome) {
		t.Errorf("the history of another user: %v", err)
	}
	trusted := &Folders{file: filepath.Join(home, ".config", "guard-folders.json"), list: []string{home}, resolve: realPath}
	if err := trusted.Remove(home); !errors.Is(err, ErrOtherHome) {
		t.Errorf("the trusted folders of another user: %v", err)
	}
	if files, _ := os.ReadDir(home); len(files) > 0 {
		t.Errorf("it made %v", files)
	}
}

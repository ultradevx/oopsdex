package scan

import (
	"context"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ultradevx/oopsdex/internal/guard"
)

func TestWatchDisks(t *testing.T) {
	c := newComputer(t, Engine{})
	synctest.Test(t, func(t *testing.T) {
		var looked []string
		c.o.Engine.Place = func(_ context.Context, place string, _ guard.ScanOptions) (guard.Report, error) {
			looked = append(looked, place)
			return guard.Report{Started: time.Now(), Ended: time.Now(), Place: place}, nil
		}
		there, stick, card := Disk{`D:\`, "OLD"}, Disk{`E:\`, "STICK"}, Disk{`F:\`, ""}
		var now atomic.Pointer[[]Disk]
		var off atomic.Bool
		plug := func(list ...Disk) { now.Store(&list); later(2 * diskPause) }
		c.o.Disks = func() []Disk { return *now.Load() }
		c.o.AsksDisks = func() bool { return !off.Load() }
		now.Store(&[]Disk{there})
		go c.WatchDisks()
		later(20 * time.Second)
		plug(there, card) // the desktop opens it a moment after somebody logs in
		later(diskStart)
		names := func() (out []string) {
			for _, d := range c.Summary().Disks {
				out = append(out, d.Name)
			}
			return out
		}
		want := func(what string, notices int, want ...string) {
			t.Helper()
			if got := names(); !slices.Equal(got, want) || len(c.notices) != notices {
				t.Errorf("%s: got %q and the notices %q", what, got, c.notices)
			}
			c.notices = nil
		}
		want("both were there at the start", 0)
		plug(there)
		plug(there, stick)
		want("a new stick", 1, `STICK (E:\)`)
		later(10 * diskPause)
		want("only once", 0, `STICK (E:\)`)
		plug(there)
		want("somebody took it out", 0)
		plug(there, stick)
		want("it was only away for a moment, like after the computer slept", 0)
		plug(there, Disk{`E:\`, "NEW NAME"})
		want("somebody gave it another name", 0)
		plug(there)
		later(2 * diskGone)
		plug(there, stick, card)
		want("it is back, with another one", 2, `STICK (E:\)`, `The disk F:\`)
		if len(looked) > 0 {
			t.Errorf("nobody clicked, and it looked at %q", looked)
		}

		ask := c.Summary().Disks
		if err := c.AnswerDisk(ask[1].ID, false); err != nil {
			t.Error(err)
		}
		if err := c.AnswerDisk(ask[0].ID, true); err != nil {
			t.Error(err)
		}
		synctest.Wait()
		if !slices.Equal(looked, []string{`E:\`}) {
			t.Errorf("it looked at %q", looked)
		}
		c.notices = nil
		want("both have an answer", 0)
		if c.AnswerDisk(ask[0].ID, true) == nil {
			t.Error("this question is over")
		}
		later(5 * diskPause)
		want("they are still there, and nobody asks again", 0)

		off.Store(true)
		plug(there)
		later(2 * diskGone)
		plug(there, stick)
		want("somebody turned it off", 0)
		off.Store(false)
		later(3 * diskPause)
		want("what came in the meantime isn't new", 0)

		plug(there)
		later(2 * diskGone)
		plug(there, stick)
		c.notices = nil
		c.mu.Lock()
		c.running = &run{}
		c.mu.Unlock()
		if id := c.Summary().Disks[0].ID; c.AnswerDisk(id, true) == nil {
			t.Error("another scan runs")
		}
		want("the question stays until that scan is over", 0, `STICK (E:\)`)
		c.mu.Lock()
		c.running = nil
		c.mu.Unlock()
		c.End()
		plug(there, card)
		want("after the end", 0, `STICK (E:\)`)
	})
}

func TestMounted(t *testing.T) {
	const list = `22 1 8:2 / / rw,relatime shared:1 - ext4 /dev/sda2 rw
36 22 8:17 / /media/sara/MY\040STICK rw,nosuid shared:1 - vfat /dev/sdb1 rw
37 22 8:33 / /run/media/sara/CARD rw - exfat /dev/sdc1 rw
38 22 0:52 / /media/sara/office rw - cifs //server/office rw
39 22 7:1 / /media/sara/image rw - iso9660 /dev/loop1 ro
40 22 8:17 /folder /media/sara/part rw - vfat /dev/sdb1 rw
42 22 8:65 / /media/sara/builtin rw - ext4 /dev/sde1 rw
41 22 8:49 / /mnt/data rw - ext4 /dev/sdd1 rw
broken
`
	want := []Disk{{"/media/sara/MY STICK", "MY STICK"}, {"/run/media/sara/CARD", "CARD"}}
	if got := mounted(list, func(device string) bool { return device != "8:65" }); !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
	Disks() // it only has to answer on each system
}

func TestNameOf(t *testing.T) {
	root := string(filepath.Separator)
	if runtime.GOOS == "windows" {
		root = `E:\`
	}
	if got := nameOf(root); got != root {
		t.Errorf("got %q", got)
	}
	if got := nameOf(filepath.Join(root, "photos")); got != "photos" {
		t.Errorf("got %q", got)
	}
}

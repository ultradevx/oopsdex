package scan

import (
	"slices"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/notice"
	"github.com/ultradevx/oopsdex/app/internal/watch"
)

// Disk is a USB stick, a memory card or another disk that somebody can take out.
type Disk struct {
	Place string // like E:\ or /media/sara/STICK
	Name  string // like STICK. "" if it has none
}

// newDisk is a question on the page: does somebody want to scan this disk?
type newDisk struct {
	id int
	Disk
}

// DiskView is such a question as JSON.
type DiskView struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// diskPause is between two looks at which disks are there. That only asks the system, and reads nothing from the disks.
const diskPause = 5 * time.Second

const (
	// diskStart is how long it waits before the first look: a desktop opens the sticks that are already there a moment after
	// somebody logs in, and they aren't new.
	diskStart = time.Minute
	// diskGone is how long a disk has to be away to be new again. After the computer slept, one can be missing for a moment.
	diskGone = time.Minute
)

// WatchDisks asks about each new disk, until End. What is there at the start isn't new. Only a click starts a scan.
func (s *Scan) WatchDisks() {
	if s.o.Disks == nil {
		return
	}
	time.Sleep(diskStart)
	last := map[string]time.Time{} // the place of each disk → when it was there the last time
	for first := true; ; first = false {
		s.mu.Lock()
		ended := s.ended
		s.mu.Unlock()
		if ended {
			return
		}
		now, at := s.o.Disks(), s.now()
		var fresh []Disk
		for _, d := range now {
			// Only the place counts: somebody can give a stick another name while it is there.
			if was, ok := last[d.Place]; !first && (!ok || at.Sub(was) > diskGone) && s.o.AsksDisks() && !s.o.Paused() {
				fresh = append(fresh, d)
			}
			last[d.Place] = at
		}
		s.setDisks(now, fresh)
		time.Sleep(diskPause)
	}
}

func (s *Scan) setDisks(now, fresh []Disk) {
	s.mu.Lock()
	before := len(s.disks)
	s.disks = slices.DeleteFunc(slices.Clone(s.disks), func(d newDisk) bool {
		return !slices.ContainsFunc(now, func(n Disk) bool { return n.Place == d.Place }) // somebody took it out
	})
	changed := len(s.disks) != before || len(fresh) > 0
	var notices []notice.Notice
	for _, d := range fresh {
		s.disks = append(s.disks, newDisk{s.nextID, d})
		s.nextID++
		notices = append(notices, notice.Notice{Title: s.diskName(d) + " is new here", Text: "Do you want to look for malware on this disk? Open Oopsdex, and click on “Scan it”."})
	}
	s.mu.Unlock()
	if len(notices) > 0 {
		s.o.Notify(notices...)
	}
	if changed {
		s.o.Changed()
	}
}

// diskName has the name and the place, because many sticks have the same name.
func (s *Scan) diskName(d Disk) string {
	if d.Name == "" {
		return s.o.Clean.Name("The disk " + d.Place)
	}
	return s.o.Clean.Name(d.Name + " (" + d.Place + ")")
}

// disksView needs mu.
func (s *Scan) disksView() []DiskView {
	out := []DiskView{}
	for _, d := range s.disks {
		out = append(out, DiskView{d.id, s.diskName(d.Disk)})
	}
	return out
}

// AnswerDisk ends the question about a disk. If somebody said yes, the scan starts.
func (s *Scan) AnswerDisk(id int, yes bool) error {
	s.mu.Lock()
	n := slices.IndexFunc(s.disks, func(d newDisk) bool { return d.id == id })
	if n < 0 {
		s.mu.Unlock()
		return &watch.Problem{Says: "This disk isn't there any more."}
	}
	place := s.disks[n].Place
	s.mu.Unlock()
	if yes {
		if err := s.Look(place); err != nil {
			return err // the question stays, for example until another scan is over
		}
	}
	s.mu.Lock()
	s.disks = slices.DeleteFunc(slices.Clone(s.disks), func(d newDisk) bool { return d.id == id })
	s.mu.Unlock()
	s.o.Changed()
	return nil
}

// HasDisks says whether there is such a question on this system.
func (s *Scan) HasDisks() bool { return s.o.Disks != nil }

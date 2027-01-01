package scan

import "time"

// scanWeek is the time between two scans that start by themselves.
const scanWeek = 7 * 24 * time.Hour

// WatchScan starts a scan of this computer once a week, if somebody wants that. It is the same as "Scan now". It waits for
// a good moment: not right after the start of the computer, not while another scan runs, and not on a battery.
func (s *Scan) WatchScan() {
	for {
		time.Sleep(weekPause)
		s.mu.Lock()
		ended, busy := s.ended, s.running != nil
		// Somebody who scans by hand needs no second one.
		fresh := s.quick != nil && !s.quick.Stopped && s.now().Sub(s.quick.Time) < scanWeek && !s.quick.Time.After(s.now())
		s.mu.Unlock()
		if ended {
			return
		}
		if busy || fresh || !s.o.ScanIsDue() || s.battery() {
			continue
		}
		// First, it remembers the time. If it can't, or if somebody stops this scan, it would start again in ten minutes.
		if s.o.ScanBegins() != nil {
			continue
		}
		s.begin(&run{kind: quick, alone: true}) // if another one was faster, that is fine too
	}
}

package web

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ultradevx/oopsdex/app/internal/watch"
	"github.com/ultradevx/oopsdex/internal/requests"
)

// Log is what the app wrote into its logs during a request.
type Log struct {
	State string    `json:"state"`
	Says  string    `json:"says"`  // for a person, or "" if the lines are there
	Notes []string  `json:"notes"` // about the lines
	Files []LogFile `json:"files"`
}

// LogFile is one log.
type LogFile struct {
	Name  string `json:"name"`
	Text  string `json:"text"`
	Known string `json:"known"` // the title of an error that the handbook knows, or ""
}

// The states of a Log.
const (
	LogOff    = "off"    // nobody chose a folder
	LogWaits  = "waits"  // the request isn't complete yet, or Oopsdex reads right now
	LogNone   = "none"   // nothing was written, or nobody knows. Says has more
	LogNoFile = "nofile" // the folder has no log
	LogLines  = "lines"
)

const (
	// Apps write a part of their log only after the answer. So Oopsdex waits this long, and then until nothing new comes.
	waitFirst = 300 * time.Millisecond
	waitMore  = 150 * time.Millisecond
	waitMost  = 1200 * time.Millisecond

	mostWaiting = 30 // requests that wait for somebody to read their lines
)

// session is one app that Oopsdex listens to, from Listen to Stop.
type session struct {
	knows func(string) string

	reading sync.Mutex // only one request at a time reads, and uses folder and the functions in knowing

	mu      sync.Mutex
	ended   bool
	folder  *folder // nil if nobody chose one
	name    string  // of the folder, for the page
	waiting int
	open    []*during
	said    map[int]*said // a request → its lines. They go together
	knowing []knowing     // of the newest requests
}

// during is a request on its way.
type during struct {
	start  time.Time
	shared bool // another one was there at the same time
	folder *folder
	before sizes
}

type knowing struct {
	end  time.Time
	hide func(string) string
}

type said struct {
	Log
	read time.Time
}

func newSession(knows func(string) string) *session {
	return &session{knows: knows, said: map[int]*said{}}
}

// begin is requests.Options.During.
func (s *session) begin() func(id int, known func(string) string) {
	d := &during{start: time.Now()}
	s.mu.Lock()
	for _, other := range s.open {
		other.shared, d.shared = true, true
	}
	s.open = append(s.open, d)
	folder := s.folder
	s.mu.Unlock()
	if folder != nil {
		if before, err := folder.sizes(); err == nil {
			d.folder, d.before = folder, before
		}
	}
	return func(id int, known func(string) string) { s.end(d, id, known) }
}

func (s *session) close(d *during) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open = slices.DeleteFunc(s.open, func(o *during) bool { return o == d })
}

// end reads what the app wrote during a request.
func (s *session) end(d *during, id int, known func(string) string) {
	defer func() {
		s.close(d)
		if d.shared && known != nil {
			s.later(d, known)
		}
	}()
	s.mu.Lock()
	use := d.folder != nil && d.folder == s.folder && !s.ended
	if use && known != nil { // a line of another request can have a secret of this one
		s.knowing = append(s.knowing, knowing{time.Now(), known})
		s.knowing = s.knowing[max(0, len(s.knowing)-50):]
	}
	if !use || id == 0 {
		s.mu.Unlock()
		return
	}
	one := &said{Log: Log{State: LogWaits}}
	s.said[id] = one
	for old := range s.said {
		if old <= id-requests.Keep { // the recorder forgets these too
			delete(s.said, old)
		}
	}
	busy := s.waiting >= mostWaiting
	if !busy {
		s.waiting++
	}
	s.mu.Unlock()

	log := Log{State: LogNone, Says: "Oopsdex didn't read the log here: too many requests came at the same time."}
	if !busy {
		log = s.read(d, known)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !busy {
		s.waiting--
	}
	if s.ended || s.folder != d.folder || s.said[id] != one {
		return
	}
	one.Log, one.read = log, time.Now()
}

func (s *session) read(d *during, known func(string) string) Log {
	couldNot := Log{State: LogNone, Says: "Oopsdex couldn't read the log during this request."}
	if known == nil {
		return couldNot
	}
	time.Sleep(waitFirst)
	now, err := d.folder.sizes()
	for end := time.Now().Add(waitMost - waitFirst); err == nil && time.Now().Before(end); {
		time.Sleep(waitMore)
		next, nextErr := d.folder.sizes()
		if nextErr == nil && next.same(now) {
			break
		}
		now, err = next, nextErr
	}
	s.close(d) // what comes now doesn't belong to these lines any more
	if err != nil {
		return couldNot
	}

	s.reading.Lock()
	defer s.reading.Unlock()
	s.mu.Lock()
	over := s.ended || s.folder != d.folder
	shared := d.shared
	var hides []func(string) string
	for _, k := range s.knowing {
		if k.end.After(d.start.Add(-time.Minute)) {
			hides = append(hides, k.hide)
		}
	}
	s.mu.Unlock()
	if over {
		return couldNot
	}
	all, err := d.folder.since(d.before, now, func(text string) string {
		for _, hide := range hides {
			text = hide(text)
		}
		return text
	})
	if err != nil {
		return couldNot
	}
	d.folder.lookAgain() // for the next request
	log := Log{State: LogLines}
	more := false
	for _, a := range all {
		file := LogFile{Name: line(a.name), Text: a.text}
		if s.knows != nil {
			file.Known = s.knows(a.text)
		}
		log.Files, more = append(log.Files, file), more || a.more
	}
	switch {
	case len(log.Files) > 0:
		if shared {
			log.Notes = append(log.Notes, "These lines can also belong to another request: it ran at the same time.")
		}
		if more {
			log.Notes = append(log.Notes, fmt.Sprintf("These are only the first lines, %d at most. Your log has all of them.", mostLines))
		}
	case len(now.logs) == 0:
		return Log{State: LogNoFile}
	default:
		return Log{State: LogNone, Says: "Your app wrote nothing into its log during this request."}
	}
	return log
}

// log gives the lines of a request. They change a bit if a request that ended later had a secret that is in them.
func (s *session) log(e requests.Exchange, system string) Log {
	s.mu.Lock()
	defer s.mu.Unlock()
	log := Log{State: LogOff}
	if s.folder != nil {
		if one := s.said[e.ID]; one != nil {
			log = one.Log
		} else if e.Done {
			log = Log{State: LogNone, Says: "Oopsdex didn't read the log yet during this request. It does from the next one on."}
		} else {
			log = Log{State: LogWaits}
		}
	}
	switch log.State {
	case LogOff:
		log.Says = "See here what your app writes into its log during each request. Choose the folder of your project once."
	case LogWaits:
		log.Says = "Oopsdex reads the log as soon as the request is complete."
	case LogNoFile:
		log.Says = noFile(s.name, system)
	}
	log.Files, log.Notes = append([]LogFile{}, log.Files...), append([]string{}, log.Notes...)
	return log
}

// noFile says what somebody can do if their app has no log.
func noFile(name, system string) string {
	command := "2>&1 | tee app.log"
	if system == "windows" {
		command = "2>&1 | Tee-Object app.log"
	}
	return "Oopsdex found no log in " + name + ". Your app probably only writes into its terminal, and Oopsdex can't read that. Put this at the end of the command that starts your app, and it writes into a file too: " + command
}

// later hides the secrets of a request in the lines of others that were read while it was on its way.
func (s *session) later(d *during, known func(string) string) {
	s.reading.Lock()
	defer s.reading.Unlock()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, one := range s.said {
		if one.read.After(d.start) {
			for i := range one.Files {
				one.Files[i].Text = known(one.Files[i].Text)
			}
		}
	}
}

// has says whether these small letters are in the lines of a request.
func (s *session) has(id int, find string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	one := s.said[id]
	return one != nil && slices.ContainsFunc(one.Files, func(f LogFile) bool { return strings.Contains(strings.ToLower(f.Text), find) })
}

// use changes the folder. Without one, it reads no log. All lines go.
func (s *session) use(f *folder, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.folder, s.name, s.said, s.knowing = f, name, map[int]*said{}, nil
}

func (s *session) folderName() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.name
}

func (s *session) stop() {
	s.use(nil, "")
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ended = true
}

// ---- The folder ----

// LogFolder remembers the folder that somebody chose in the window of the system, and reads its logs from the next request on.
// The page never says a path.
func (w *Web) LogFolder(place string) error {
	w.mu.Lock()
	r, s, name := w.recorder, w.session, w.name
	w.mu.Unlock()
	if r == nil {
		return errStopped
	}
	f, err := openFolder(place, w.o.Checks)
	if err != nil {
		return err
	}
	w.mu.Lock()
	still := w.session == s
	w.mu.Unlock()
	if !still {
		return errStopped
	}
	s.use(f, w.o.Clean.Name(filepath.Base(f.place)))
	if w.o.Remember == nil {
		return nil
	}
	if err := w.o.Remember(r.AppPort, name, f.place); err != nil {
		return watch.ProblemOf("Oopsdex reads the log now, but it couldn't remember the folder for the next time.", err)
	}
	return nil
}

// ForgetFolder ends that, and forgets the folder and all lines.
func (w *Web) ForgetFolder() error {
	w.mu.Lock()
	r, s, name := w.recorder, w.session, w.name
	w.mu.Unlock()
	if r == nil {
		return errStopped
	}
	s.use(nil, "")
	if w.o.Remember == nil {
		return nil
	}
	return w.o.Remember(r.AppPort, name, "")
}

// remembered gives the folder that somebody chose for this app before. If it is gone, they can choose again.
func (w *Web) remembered(port int, name string) (*folder, string) {
	if w.o.Remembered == nil {
		return nil, ""
	}
	place := w.o.Remembered(port, name)
	if place == "" {
		return nil, ""
	}
	f, err := openFolder(place, w.o.Checks)
	if err != nil {
		return nil, ""
	}
	return f, w.o.Clean.Name(filepath.Base(f.place))
}

// logFile gives one log of a request, for the buttons Copy and Explain the error.
func (w *Web) logFile(id, n int) (LogFile, error) {
	e, _, err := w.find(id)
	if err != nil {
		return LogFile{}, err
	}
	w.mu.Lock()
	s := w.session
	w.mu.Unlock()
	if s == nil {
		return LogFile{}, errStopped
	}
	if files := s.log(e, w.o.System).Files; n >= 0 && n < len(files) {
		return files[n], nil
	}
	return LogFile{}, &watch.Problem{Says: "These lines aren't there any more."}
}

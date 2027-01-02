// Package peek lets the AI tools of a person look at the requests to their own web app. The app for the desktop has these
// requests, and "oopsdex mcp" is another program. So the app opens a door for it, only after a click, and "oopsdex mcp" can
// only look through it: there is no question that changes, sends, starts or stops something.
//
// The door is a port at 127.0.0.1, and a small file that only this user can read, with the port and a random key. Each time
// that somebody turns it on, the port and the key are new. Everybody on the computer can reach such a port, also another user
// and a website in the browser. So:
//
//   - The key never goes through the port. A question has a proof that only somebody with the key can make, and the answer has
//     one too. So another program that got the port after a crash learns nothing, and can't give false requests to an AI.
//   - A question from a browser is refused: it has an Origin or a Sec-Fetch-Site, or another Host. No answer allows another
//     website to read it.
//   - Everything else gets the same empty answer, so nobody finds out what is missing.
//
// It can't stop another program of the same user. That one could read the memory of the app just as well.
package peek

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// File is the name of the file in the data folder of Oopsdex. It is only there while the door is open.
const File = "requests-for-ai.json"

// List is the newest requests to an app.
type List struct {
	App   string `json:"app"`
	Port  int    `json:"port"`
	Total int    `json:"total"` // how many Oopsdex has. Rows can have less
	Rows  []Row  `json:"requests"`
}

// Row is one request in the list. The secrets in all these texts are hidden, and nothing says what they were.
type Row struct {
	ID     int    `json:"id"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Status int    `json:"status"` // 0 without an answer
	Means  string `json:"means"`
	Time   string `json:"time"`
	Took   string `json:"took"` // "" while it waits
	Failed bool   `json:"failed"`
	Slow   bool   `json:"slow"`
}

// Request is all of one request.
type Request struct {
	Row
	About    string     `json:"about"`          // what happened, in the words of Oopsdex
	Known    string     `json:"handbook_error"` // the title of the error in the answer that the handbook knows, or ""
	Sent     Message    `json:"sent"`
	Came     Message    `json:"came_back"`
	Log      []LogLines `json:"log"`
	LogNotes string     `json:"log_notes"` // why there are no lines, or what is uncertain about them
}

// Message is what one side sent.
type Message struct {
	Headers []string `json:"headers"`
	Body    string   `json:"body"`
	Note    string   `json:"note"`
}

// LogLines is what the app wrote into one of its logs during the request.
type LogLines struct {
	Name  string `json:"name"`
	Lines string `json:"lines"`
	Known string `json:"handbook_error"`
}

// Question is what somebody wants to see in the list.
type Question struct {
	Failed bool // only the ones that failed
	Most   int
}

// MostRows is how many requests one answer has at most.
const MostRows = 50

var (
	// ErrClosed means that nobody opened the door: the app doesn't run, it listens to no app, or the switch is off.
	ErrClosed = errors.New("Oopsdex doesn't show its requests to AI tools right now")
	// ErrGone means that there is no request with this ID any more.
	ErrGone = errors.New("this request isn't there any more")
)

// way is the content of the file.
type way struct {
	Port int    `json:"port"`
	Key  string `json:"key"`
}

const keySize = 32

// proof shows that somebody has the key, without the key. what says for which side it is: nobody can send an answer back as a
// question.
func proof(key []byte, what, nonce string, data []byte) string {
	sum := hmac.New(sha256.New, key)
	for _, part := range [][]byte{[]byte(what), []byte(nonce), data} {
		h := sha256.Sum256(part)
		sum.Write(h[:])
	}
	return hex.EncodeToString(sum.Sum(nil))
}

func same(a, b string) bool { return hmac.Equal([]byte(a), []byte(b)) } // takes the same time for every wrong one

const (
	nonceHeader = "Oopsdex-Nonce"
	proofHeader = "Oopsdex-Proof"
)

func random() []byte {
	b := make([]byte, keySize)
	rand.Read(b) // never fails
	return b
}

// write puts the way into the file. Nobody else ever sees a part of it: it gets its name when it is complete.
func write(folder string, w way) error {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(folder, File+"-*") // only this user can read it
	if err != nil {
		return err
	}
	err = json.NewEncoder(f).Encode(w)
	err = errors.Join(err, f.Close())
	if err == nil {
		err = os.Rename(f.Name(), filepath.Join(folder, File))
	}
	if err != nil {
		os.Remove(f.Name())
	}
	return err
}

// read reads the file. One that others can read or write doesn't count: somebody else can have made it.
func read(folder string) (way, error) {
	name := filepath.Join(folder, File)
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1000 || runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return way{}, ErrClosed
	}
	data, err := os.ReadFile(name)
	var w way
	if err != nil || json.Unmarshal(data, &w) != nil || len(w.Key) != 2*keySize || w.Port < 1 || w.Port > 65535 {
		return way{}, ErrClosed
	}
	return w, nil
}

// Sweep removes the file that a crash left. Only the app may call it, when it is certain that no other one runs.
func Sweep(folder string) {
	left, _ := os.ReadDir(folder)
	for _, e := range left {
		if strings.HasPrefix(e.Name(), File) {
			os.Remove(filepath.Join(folder, e.Name()))
		}
	}
}

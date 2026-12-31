package gifts

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"
)

const size = 8 << 20 // of one answer, in bytes, at most. They are much smaller

// A reader asks one source, and never too often, because all of them are free for everybody.
type reader struct {
	address string
	pause   time.Duration // between two questions
	again   time.Duration // before it tries once more
	most    time.Duration // for one answer
	tries   int           // how often it asks a busy source, or 4 times
	leave   bool          // when it asks too often, it stops at once, because another source can help

	lock sync.Mutex // one question after the other
	free time.Time  // when the next one can start
}

var (
	errNotThere = errors.New("it doesn't exist")
	errNothing  = errors.New("nothing new")
)

func (r *reader) get(ctx context.Context, path string) ([]byte, error) { return r.ask(ctx, path, nil) }

// ask sends a question. Without a body, it is a GET. A source that is busy gets some more tries,
// and until then nobody else asks it: more questions would only keep it busy.
func (r *reader) ask(ctx context.Context, path string, body []byte) ([]byte, error) {
	r.lock.Lock()
	defer r.lock.Unlock()
	for try := 1; ; try++ {
		if err := wait(ctx, time.Until(r.free)); err != nil {
			return nil, err
		}
		data, busy, err := r.once(ctx, path, body)
		r.free = time.Now().Add(r.pause)
		if !busy || try == cmp.Or(r.tries, 4) {
			return data, err
		}
		if wait(ctx, time.Duration(try)*r.again) != nil {
			return nil, err
		}
	}
}

func (r *reader) once(ctx context.Context, path string, body []byte) (data []byte, busy bool, err error) {
	ctx, stop := context.WithTimeout(ctx, r.most)
	defer stop()
	method := http.MethodGet
	if body != nil {
		method = http.MethodPost
	}
	req, err := http.NewRequestWithContext(ctx, method, r.address+path, bytes.NewReader(body))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", "oopsdex-website")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer res.Body.Close()
	data, err = io.ReadAll(io.LimitReader(res.Body, size+1))
	switch {
	case res.StatusCode == http.StatusNotFound:
		return nil, false, errNotThere
	case res.StatusCode == http.StatusNoContent:
		return nil, false, errNothing
	case res.StatusCode != http.StatusOK:
		busy = res.StatusCode == http.StatusTooManyRequests && !r.leave || res.StatusCode >= 500
		return nil, busy, fmt.Errorf("%s: %s %s", req.URL.Host, res.Status, short(data))
	case err != nil:
		return nil, true, err
	case len(data) > size:
		return nil, false, fmt.Errorf("%s: the answer is too long", req.URL.Host)
	}
	return data, false, nil
}

func wait(ctx context.Context, d time.Duration) error {
	if ctx.Err() != nil || d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// short is the start of an answer, for a warning in the log.
func short(data []byte) string {
	text := strings.Map(func(r rune) rune {
		if !unicode.IsPrint(r) {
			return ' '
		}
		return r
	}, string(data[:min(len(data), 200)]))
	return cmp.Or(strings.TrimSpace(text), "(empty)")
}

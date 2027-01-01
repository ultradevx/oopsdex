package explain

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"reflect"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"testing/iotest"
	"time"
	"unicode/utf16"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// result is everything that reading a log gives.
type result struct {
	Report Report
	lines  []string
}

// oneByOne reads a log in the simple and slow way: every line, one after the other, is compared
// with every entry. The fast way must always give the same.
func oneByOne(t testing.TB, log []byte, entries []handbook.Entry) result {
	t.Helper()
	c := newCollector(nil)
	err := logs.EachLine(bytes.NewReader(log), func(number int, line []byte) {
		s := seen{line: line, wrong: looksLikeError(line)}
		look := func(text []byte, inJSON bool) {
			for i := range entries {
				if start := entries[i].Find(text); start >= 0 {
					s.known = append(s.known, known{entry: &entries[i], text: text[start:], inJSON: inJSON})
				}
			}
		}
		look(line, false)
		jsonTexts(line, func(text []byte) { look(text, true) })
		c.add(number, s)
	})
	if err != nil {
		t.Fatal(err)
	}
	report, lines := c.report()
	return result{report, lines}
}

func withoutSimilar(r Report) Report {
	r.Similar = nil
	return r
}

// sameAsOneByOne reads the log in several ways, and compares each with the simple one.
func sameAsOneByOne(t *testing.T, log []byte, entries []handbook.Entry) result {
	t.Helper()
	want := oneByOne(t, log, entries)
	for _, size := range []int{logs.MaxPiece, logs.MaxPiece + 4321, blockSize} {
		for _, scanners := range []int{1, 2, 5} {
			c := newCollector(entries)
			if err := c.readBlocks(bytes.NewReader(log), size, scanners); err != nil {
				t.Fatal(err)
			}
			report, lines := c.report()
			if got := (result{report, lines}); !reflect.DeepEqual(got, want) {
				t.Fatalf("blocks of %d, %d scanners, a log of %d bytes that starts with %.200q:\ngot\n%+v\nwant\n%+v", size, scanners, len(log), log, got, want)
			}
		}
	}
	return want
}

func inUTF16(log []byte, order binary.AppendByteOrder) []byte {
	b := order.AppendUint16(nil, 0xFEFF)
	for _, u := range utf16.Encode([]rune(string(log))) {
		b = order.AppendUint16(b, u)
	}
	return b
}

func compressed(t testing.TB, log []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write(log); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// randomLog has a bit of everything: ordinary lines, known and unknown errors, their traces, JSON,
// passwords, very long lines, colors, and bytes that aren't text. quiet says how many lines of
// 100 have nothing special.
func randomLog(t *testing.T, r *rand.Rand, entries []handbook.Entry, size, quiet int) []byte {
	example := func() string {
		e := entries[r.IntN(len(entries))]
		return e.Examples[r.IntN(len(e.Examples))]
	}
	second := 0
	at := func() string {
		if r.IntN(3) > 0 {
			second++
		}
		return fmt.Sprintf("2026-12-23 %02d:%02d:%02d", second/3600%24, second/60%60, second%60)
	}
	secret := func() string { return fmt.Sprintf("hunter%dx99", r.IntN(4)) }
	long := func() string {
		return strings.Repeat("0123456789abcde ", logs.MaxPiece/16)[r.IntN(40):] + strings.Repeat("y", r.IntN(40))
	}
	var log bytes.Buffer
	for log.Len() < size {
		kind := r.IntN(17)
		if r.IntN(100) < quiet {
			kind = 0
		}
		switch kind {
		case 0:
			fmt.Fprintf(&log, "[%s] production.INFO: Request %d handled", at(), r.IntN(1000))
		case 1:
			log.WriteString(example())
		case 2:
			fmt.Fprintf(&log, "[%s] production.ERROR: %s", at(), example())
		case 3:
			fmt.Fprintf(&log, "[%s] Error: the machine %d said no to %s", at(), r.IntN(5), secret())
		case 4:
			log.WriteString(strings.Repeat("    at run (app.js:5) after an Error\n", r.IntN(2*near)))
		case 5:
			log.WriteString("Caused by: SomeException")
		case 6:
			log.WriteString(inJSON(t, "level", 50, "time", at(), "msg", example(), "password", secret()))
		case 7:
			log.WriteString(inJSON(t, "log", inJSON(t, "msg", "fine\n"+example()+"\nfatal")+"\n", "stream", "stderr"))
		case 8:
			log.WriteString(inJSON(t, "level", "info", "msg", "Request handled with \xff and é", "path", "/orders/42"))
		case 9:
			fmt.Fprintf(&log, "\x1b[31mError\x1b[0m: %s password=%s", example(), secret())
		case 10:
			fmt.Fprintf(&log, "?\xff\xfe\x00 %s \xc2\x80 %s", secret(), example()) // not first: FF FE means UTF-16
		case 11:
			if r.IntN(10) == 0 {
				fmt.Fprintf(&log, "%s%s%s", long(), example(), long())
			}
		case 12:
			if r.IntN(10) == 0 {
				fmt.Fprintf(&log, "%s fatal %s", example(), long())
			}
		case 13:
			log.WriteString(strings.Repeat("\n", r.IntN(5)))
		case 14:
			fmt.Fprintf(&log, "web-1  | %s %s", at(), secret())
		case 15:
			log.WriteString(strings.Repeat("fine\n", r.IntN(2*near)))
		case 16:
			log.WriteString("Class App\\Post not found")
		}
		log.WriteString([]string{"\n", "\n", "\n", "\r\n", "\r"}[r.IntN(5)])
	}
	return log.Bytes()[:max(0, log.Len()-r.IntN(3))]
}

func TestLogSameAsOneByOne(t *testing.T) {
	all := realEntries(t)
	for _, log := range []string{"", "\n", "fatal", "fatal\n\nfatal", all[0].Examples[0]} {
		sameAsOneByOne(t, []byte(log), all)
	}
	// Each log has its own numbers, so they can be tried at the same time.
	for i := range uint64(16) {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			r := rand.New(rand.NewPCG(1, i))
			if i < 4 { // small logs with all entries
				for range 10 {
					sameAsOneByOne(t, randomLog(t, r, all, r.IntN(4000), 30), all)
				}
				return
			}
			// Logs of several blocks. With fewer entries, the slow way isn't that slow.
			var entries []handbook.Entry
			for _, e := range r.Perm(len(all))[:5+r.IntN(25)] {
				entries = append(entries, all[e])
			}
			log := randomLog(t, r, entries, 200<<10+r.IntN(600<<10), []int{0, 50, 95}[i%3])
			switch i % 6 {
			case 1:
				log = inUTF16(log, binary.LittleEndian)
			case 2:
				log = inUTF16(log, binary.BigEndian)
			case 3:
				log = compressed(t, log)
			case 4:
				log = append([]byte{0xEF, 0xBB, 0xBF}, log...)
			}
			if got := sameAsOneByOne(t, log, entries).Report; len(got.Findings) == 0 || got.OtherCount == 0 {
				t.Errorf("%d known and %d unknown errors, so this log says little", len(got.Findings), got.OtherCount)
			}
		})
	}
}

func TestLogOnlyUnknownInManyBlocks(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "first problem")}
	log := strings.Repeat("fine\n", 2*blockSize/5) + "Error: a\n" + strings.Repeat("fine\n", 2*blockSize/5) + "Error: b\nError: b\nfatal"
	if got := sameAsOneByOne(t, []byte(log), entries); len(got.Report.Unknown) != 3 || len(got.lines) != 3 {
		t.Errorf("got %+v", got)
	}
}

// The pieces of a very long line belong together: if one has a known error, another one isn't an
// unknown error, and the line counts once.
func TestLogVeryLongLine(t *testing.T) {
	entries := []handbook.Entry{entry(t, "a", "first problem")}
	first := "11:54:41 first problem"
	line := first + strings.Repeat("x", logs.MaxPiece-len(first)) + "11:54:42 Error: new, and again the first problem\n"
	got := sameAsOneByOne(t, []byte("fine\n"+line+"11:54:43 Error: other\n"), entries).Report
	if len(got.Findings) != 1 || got.Findings[0].FirstLine != 2 || got.Findings[0].Count != 1 {
		t.Errorf("got %+v", got.Findings)
	}
	if got.OtherCount != 1 || got.Others[0].Line != 3 {
		t.Errorf("got %d others: %+v", got.OtherCount, got.Others)
	}
	// The time of the last piece counts too: what else fails in that second belongs to the error.
	line = first + strings.Repeat("x", logs.MaxPiece-len(first)) + "11:54:42 and that is all\n"
	got = sameAsOneByOne(t, []byte(line+"11:54:42 Error: it failed\n"), entries).Report
	if len(got.Findings) != 1 || got.OtherCount != 0 {
		t.Errorf("got %+v", got)
	}
}

// A log that can't be read to its end gives an error, and nothing waits forever.
func TestLogThatBreaks(t *testing.T) {
	broken := errors.New("the disk is broken")
	for _, size := range []int{0, 10, blockSize, 9 * blockSize} {
		log := io.MultiReader(strings.NewReader(strings.Repeat("Error: x\n", size/9)), iotest.ErrReader(broken))
		for _, scanners := range []int{1, maxScanners} {
			if err := newCollector(nil).readBlocks(log, blockSize, scanners); err != broken {
				t.Errorf("%d bytes, %d scanners: got %v", size, scanners, err)
			}
		}
	}
}

// repeated is a log of any size that needs no memory. Now and then, it measures how much
// memory the program uses.
type repeated struct {
	text []byte
	left int
	most uint64
}

func (r *repeated) Read(p []byte) (int, error) {
	if r.left == 0 {
		return 0, io.EOF
	}
	if r.left--; r.left%64 == 0 {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		r.most = max(r.most, m.HeapAlloc)
	}
	return copy(p, r.text), nil
}

func TestLogMemory(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(10)) // memory that is only not cleaned up yet doesn't count
	entries := realEntries(t)
	lines := inJSON(t, "log", "Error: "+entries[0].Examples[0]+"\n", "stream", "stderr") + "\n" + "Error: something new\n"
	text := []byte(strings.Repeat(lines, logs.MaxPiece/len(lines)))
	most := func(times int) uint64 {
		runtime.GC()
		log := &repeated{text: text, left: times}
		if _, err := Log(log, entries); err != nil {
			t.Fatal(err)
		}
		return log.most
	}
	small, big := most(128), most(1024) // 8 MB and 64 MB
	if big > small+32<<20 {
		t.Errorf("a big log needs %d MB, and a small one %d MB", big>>20, small>>20)
	}
}

// ordinaryLog has lines like a healthy app writes them.
func ordinaryLog(kind string, size int) []byte {
	r := rand.New(rand.NewPCG(1, 2))
	pick := func(list ...string) string { return list[r.IntN(len(list))] }
	var log bytes.Buffer
	for n := 0; log.Len() < size; n++ {
		at := fmt.Sprintf("2026-12-23 %02d:%02d:%02d", n/3600%24, n/60%60, n%60)
		path := fmt.Sprintf("%s/%d", pick("/orders", "/users/profile", "/api/v2/products", "/login", "/checkout/payment"), r.IntN(10_000))
		does := pick("Request handled", "Cache refreshed", "Job finished", "User signed in", "Connection opened to the database", "Loaded configuration from disk")
		switch kind {
		case "app":
			fmt.Fprintf(&log, "[%s] production.INFO: %s {\"path\":\"%s\",\"status\":200,\"ms\":%d}\n", at, does, path, r.IntN(900))
		case "server":
			fmt.Fprintf(&log, "10.0.%d.%d - - [%s +0000] \"GET %s HTTP/1.1\" 200 %d \"https://shop.example/\" \"Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/143.0 Safari/537.36\"\n",
				r.IntN(256), r.IntN(256), at, path, r.IntN(90_000))
		case "JSON":
			fmt.Fprintf(&log, "{\"level\":\"info\",\"time\":\"%s\",\"msg\":\"%s in %d ms\",\"path\":\"%s\"}\n", at, does, r.IntN(900), path)
		case "Docker":
			fmt.Fprintf(&log, "{\"log\":\"[%s] production.INFO: %s {\\\"path\\\":\\\"%s\\\"}\\n\",\"stream\":\"stdout\",\"time\":\"%s\"}\n", at, does, path, at)
		case "unknown errors":
			fmt.Fprintf(&log, "[%s] production.ERROR: %s, but the machine said no to %s\n", at, does, path)
		}
	}
	return log.Bytes()
}

// TestLogIsFast fails if the search compares every line with every entry again. The fast way is
// more than 20 times faster on one processor core, so 5 times is also sure on a busy computer.
func TestLogIsFast(t *testing.T) {
	entries, log := realEntries(t), ordinaryLog("app", 300<<10)
	best := func(read func()) time.Duration {
		best := time.Hour
		for range 3 {
			start := time.Now()
			read()
			best = min(best, time.Since(start))
		}
		return best
	}
	slow := best(func() { oneByOne(t, log, entries) })
	fast := best(func() {
		if err := newCollector(entries).readBlocks(bytes.NewReader(log), blockSize, 1); err != nil {
			t.Fatal(err)
		}
	})
	if fast*5 > slow {
		t.Errorf("reading a log took %v, and comparing each line with each entry %v", fast, slow)
	}
}

// moreEntries adds made-up errors, with words that real errors have, until there are count.
func moreEntries(b *testing.B, entries []handbook.Entry, count int) []handbook.Entry {
	r := rand.New(rand.NewPCG(1, 2))
	var words []string
	for _, e := range entries {
		words = append(words, regexp.MustCompile(`[A-Za-z]{3,}`).FindAllString(e.Examples[0], -1)...)
	}
	for i := len(entries); i < count; i++ {
		text := fmt.Sprintf("%s %s %s", words[r.IntN(len(words))], words[r.IntN(len(words))], words[r.IntN(len(words))])
		e, err := handbook.Parse(fmt.Sprintf("made-up/%d", i), "---\ntitle: x\nmatch: '"+text+"'\nexample: '"+text+"'\n---\n## Cause\nx\n## Fix\nx\n")
		if err != nil {
			b.Fatal(err)
		}
		entries = append(entries, e)
	}
	return entries
}

// BenchmarkLog shows how many MB of a log are read per second. Try it before and after a
// change: go test ./internal/explain -run '^$' -bench Log
func BenchmarkLog(b *testing.B) {
	entries := realEntries(b)
	run := func(name string, log []byte, entries []handbook.Entry) {
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(log)))
			for b.Loop() {
				if _, _, err := read(bytes.NewReader(log), entries); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	const size = 16 << 20
	for _, kind := range []string{"app", "server", "JSON", "Docker", "unknown errors"} {
		run(kind, ordinaryLog(kind, size), entries)
	}
	run("one unknown error, again and again", bytes.Repeat([]byte("ERROR: the frobnicator of the shop is broken, token=abc123def456\n"), 100_000), entries)
	run("2000 entries", ordinaryLog("app", size), moreEntries(b, entries, 2000))
	run("one line", []byte(entries[0].Examples[0]), entries)
}

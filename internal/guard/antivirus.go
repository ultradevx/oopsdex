package guard

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// Scan is what the antivirus program of this computer says about a file.
type Scan struct {
	By      string // who looked, like "Microsoft Defender". "" if there is nobody to ask
	Looked  bool   // it looked at all of the file. Otherwise Problem says why it didn't
	Partly  bool   // it found nothing, but maybe it only looked at a part. Looked is then false
	Found   bool   // it knows this file as malware, or ended as if it did. Then there are no Threats, and Problem says it
	Locked  bool   // it says that the file has a password
	Threats []Threat
	Problem string

	// NoAntivirus means that there is no antivirus program that can answer: it isn't there, it is off, or it has no
	// list of malware. Then AntivirusGuide helps.
	NoAntivirus bool
}

// Threat is one name that the antivirus program gives a file.
type Threat struct {
	Name   string           // like "Trojan:Win32/LummaStealer.CCJB!MTB"
	Family *handbook.Family // nil if the handbook doesn't have it, or if the name can mean several
}

// scanLimit is how long the antivirus program may take. ClamAV needs up to a minute only to start.
const scanLimit = 5 * time.Minute

var errTooLong = errors.New("too long")

// ask runs a program and gives what it prints and its exit code. It uses no shell, so a file name can't
// become a command. err is only for a program that didn't come to its end.
func ask(ctx context.Context, program string, args ...string) (out []byte, code int, err error) {
	return askFor(ctx, scanLimit, program, args...)
}

// askFor is ask with another time limit.
func askFor(ctx context.Context, limit time.Duration, program string, args ...string) (out []byte, code int, err error) {
	limited, cancel := context.WithTimeoutCause(ctx, limit, errTooLong)
	defer cancel()
	cmd := exec.CommandContext(limited, program, args...)
	hideWindow(cmd)
	cmd.WaitDelay = 5 * time.Second
	out, err = cmd.Output()
	if limited.Err() != nil {
		return out, 0, context.Cause(limited)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() >= 0 {
		if len(out) == 0 {
			out = exit.Stderr // the reason
		}
		return out, exit.ExitCode(), nil
	}
	return out, 0, err
}

// notLooked says why an antivirus program gave no answer.
func notLooked(by string, err error) Scan {
	if errors.Is(err, errTooLong) {
		return Scan{By: by, Problem: fmt.Sprintf("%s didn't finish in %d minutes.", by, int(scanLimit.Minutes()))}
	}
	return Scan{By: by, Problem: by + " couldn't start.", NoAntivirus: true}
}

const defenderName = "Microsoft Defender"

var (
	// defenderThreat is the shape of a name like "Trojan:Win32/LummaStealer.CCJB!MTB". The words around
	// it are in the language of Windows.
	defenderThreat = regexp.MustCompile(`^[A-Z][A-Za-z]{2,}:[A-Za-z0-9]+/[^\s:/\\]+$`)
	// defenderError is a line like "CmdTool: Failed with hr = 0x800106ba. Check C:\Temp\MpCmdRun.log for more
	// information". A file can have such a number in its name, but only after a \.
	defenderError = regexp.MustCompile(`(?m)^[^\\/\r\n]*\bhr ?= ?((?:0x)?[0-9A-Fa-f]{8})\b`)
	defenderCount = regexp.MustCompile(`[0-9]+`)
)

// defenderFound is how MpCmdRun.exe ends if it found something and didn't delete it, but also if it couldn't
// look. Only then it prints an error.
const defenderFound = 2

// readDefender reads what MpCmdRun.exe prints about a file. For some names, like ones with Chinese letters, it
// doesn't print what it found.
func readDefender(out []byte, code int, file string) Scan {
	s := Scan{By: defenderName}
	text := strings.ReplaceAll(string(out), "\x00", "")
	count := 0 // how many threats it says that it found. 0 if it can't be read
	for line := range strings.Lines(text) {
		if before, after, ok := strings.Cut(line, file); ok && count == 0 {
			count, _ = strconv.Atoi(defenderCount.FindString(before + after))
		}
		// The lines with files are indented and have a \. A file can be called like a threat.
		if words := strings.Fields(line); len(words) > 1 && line[0] != ' ' && !strings.Contains(line, `\`) && defenderThreat.MatchString(words[len(words)-1]) {
			s.add(words[len(words)-1])
		}
	}
	if count > 0 && len(s.Threats) > count {
		// The name of a file in an archive can have line breaks in it, and look like more threats. The first
		// one comes before all files.
		s.Threats = s.Threats[:1]
	}
	number := defenderError.FindStringSubmatch(text)
	switch {
	case len(s.Threats) > 0:
		s.Looked, s.Found = true, true
	case code == 0:
		s.Looked = true
	case number != nil:
		s.NoAntivirus = true
		s.Problem = fmt.Sprintf("Microsoft Defender gave no answer (error %s). Maybe it is off, or you have another antivirus program.", number[1])
	case code == defenderFound:
		s.Looked, s.Found = true, true
		s.Problem = "Microsoft Defender ended as if it found malware in this file, but gave no name. To see more, click on the file with the right mouse button, and scan it with Microsoft Defender."
	default:
		s.NoAntivirus = true
		s.Problem = fmt.Sprintf("Microsoft Defender gave no answer (exit code %d). Maybe it is off, or you have another antivirus program.", code)
	}
	return s
}

func (s *Scan) add(name string) {
	if !slices.ContainsFunc(s.Threats, func(t Threat) bool { return t.Name == name }) {
		s.Threats = append(s.Threats, Threat{Name: name})
	}
}

// newestVersion gives the folder with the newest version of Microsoft Defender, like "4.18.24090.11-0".
func newestVersion(folders []string) string {
	numbers := func(name string) (out []int) {
		for _, part := range strings.FieldsFunc(name, func(r rune) bool { return r == '.' || r == '-' }) {
			n, err := strconv.Atoi(part)
			if err != nil {
				return nil
			}
			out = append(out, n)
		}
		return out
	}
	best := ""
	for _, f := range folders {
		if n := numbers(f); n != nil && (best == "" || slices.Compare(n, numbers(best)) > 0) {
			best = f
		}
	}
	return best
}

const clamName = "ClamAV"

const (
	// clamLimit is what ClamAV says instead of a threat if it left out a part of a file.
	clamLimit = "Heuristics.Limits.Exceeded"
	// clamLocked is what it says about an archive or a document with a password.
	clamLocked = "Heuristics.Encrypted."
)

const (
	clamLeft   = "It is too big for ClamAV, or has too much in it."
	clamBig    = "The file is too big for ClamAV."
	clamSilent = "ClamAV gave no answer. Maybe it has no list of malware yet: the program freshclam gets it."
)

// clam adds what ClamAV found. left is true if it isn't a threat: ClamAV left out a part.
func (s *Scan) clam(name string) (left bool) {
	switch {
	case strings.HasPrefix(name, clamLimit):
		return true
	case strings.HasPrefix(name, clamLocked):
		s.Locked = true
	default:
		s.add(name)
	}
	return false
}

// readClam reads what clamscan and clamdscan print about a file or a folder. They end with 1 if they found
// something, and with 2 after an error, also if it is only the size of a file.
//
// They print a line like "/home/sara/setup.exe: Win.Malware.Lumma-10012345-0 FOUND". The name of a file can
// have a line break in it and look like such a line. So a line only counts if it begins with the file that
// they were asked about. unsure means that a file in the folder has such a name: then no line counts.
func readClam(out []byte, code int, file string, unsure bool) Scan {
	s := Scan{By: clamName}
	left := false
	for rest := string(out); rest != "" && code != 0 && !unsure; {
		name := ""
		if after, ok := strings.CutPrefix(rest, file+": "); ok {
			name, rest, _ = strings.Cut(after, "\n")
		} else {
			inFolder := strings.HasPrefix(rest, file+"/")
			var line string
			line, rest, _ = strings.Cut(rest, "\n")
			if i := strings.LastIndex(line, ": "); inFolder && i >= 0 {
				name = line[i+2:]
			}
		}
		if name, found := strings.CutSuffix(strings.TrimSuffix(name, "\r"), " FOUND"); found {
			left = s.clam(name) || left
		}
	}
	switch {
	case len(s.Threats) > 0:
		s.Looked, s.Found = true, true
	case left:
		s.Partly, s.Problem = true, clamLeft
	case code == 0, code == 1 && s.Locked:
		s.Looked = true
	case code == 1:
		s.Looked, s.Found = true, true
		s.Problem = "ClamAV ended as if it found malware in this file, but Oopsdex can't read which."
	default:
		s.Problem, s.NoAntivirus = clamSilent, true
	}
	return s
}

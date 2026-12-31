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
	Looked  bool   // it gave an answer. Otherwise Problem says why nobody looked
	Found   bool   // it knows this file as malware
	Threats []Threat
	Problem string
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
	limited, cancel := context.WithTimeoutCause(ctx, scanLimit, errTooLong)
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
	return Scan{By: by, Problem: by + " couldn't start."}
}

const defenderName = "Microsoft Defender"

var (
	// defenderThreat is the shape of a name like "Trojan:Win32/LummaStealer.CCJB!MTB". The words around
	// it are in the language of Windows.
	defenderThreat = regexp.MustCompile(`^[A-Z][A-Za-z]{2,}:[A-Za-z0-9]+/[^\s:/\\]+$`)
	defenderError  = regexp.MustCompile(`0x[0-9A-Fa-f]{8}`)
)

// readDefender reads what MpCmdRun.exe prints. It ends with 2 if it found something, but also if it
// couldn't look.
func readDefender(out []byte, code int) Scan {
	s := Scan{By: defenderName}
	text := strings.ReplaceAll(string(out), "\x00", "")
	for line := range strings.Lines(text) {
		// The lines with files have a \. A file can be called like a threat.
		if words := strings.Fields(line); len(words) > 1 && !strings.Contains(line, `\`) && defenderThreat.MatchString(words[len(words)-1]) {
			s.add(words[len(words)-1])
		}
	}
	switch {
	case len(s.Threats) > 0:
		s.Looked, s.Found = true, true
	case code == 0:
		s.Looked = true
	default:
		s.Problem = fmt.Sprintf("Microsoft Defender gave no answer (exit code %d). Maybe it is off, or you have another antivirus program.", code)
		if number := defenderError.FindString(text); number != "" {
			s.Problem = fmt.Sprintf("Microsoft Defender gave no answer (error %s). Maybe it is off, or you have another antivirus program.", number)
		}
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

// clamFound is a line like "/home/sara/setup.exe: Win.Malware.Lumma-10012345-0 FOUND".
var clamFound = regexp.MustCompile(`(?m): (\S+) FOUND\r?$`)

// clamLimit is what ClamAV says instead of a threat if it left out a part of a file.
const clamLimit = "Heuristics.Limits.Exceeded"

// readClam reads what clamscan and clamdscan print. They end with 1 if they found something, and with 2
// after an error, also if it is only the size of a file.
func readClam(out []byte, code int) Scan {
	s := Scan{By: clamName}
	left := false
	if code != 0 {
		for _, m := range clamFound.FindAllSubmatch(out, -1) {
			if name := string(m[1]); strings.HasPrefix(name, clamLimit) {
				left = true
			} else {
				s.add(name)
			}
		}
	}
	switch {
	case len(s.Threats) > 0:
		s.Looked, s.Found = true, true
	case code == 0:
		s.Looked = true
	case left:
		s.Problem = "ClamAV couldn't look at all of it, because it is too big or has too much in it."
	default:
		s.Problem = "ClamAV gave no answer. Maybe it has no list of malware yet: the program freshclam gets it."
	}
	return s
}

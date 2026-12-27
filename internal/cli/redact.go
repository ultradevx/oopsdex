package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
	"github.com/ultradevx/oopsdex/internal/redact"
)

// runRedact writes a log with its secrets and personal data hidden, so it can be shared.
// It never changes the log itself.
func runRedact(args []string, checks []handbook.Check, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	var inputs []string
	output := ""
	var keep redact.Keep
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--output" || a == "-o":
			if i+1 == len(args) || args[i+1] == "" || strings.HasPrefix(args[i+1], "-") {
				return 0, errors.New("--output needs a file, like: oopsdex redact app.log --output safe.log")
			}
			i++
			output = args[i]
		case strings.HasPrefix(a, "--output="):
			output = strings.TrimPrefix(a, "--output=")
		case a == "--keep":
			if i+1 == len(args) || strings.HasPrefix(args[i+1], "-") {
				return 0, errKeepNothing
			}
			i++
			if err := addKept(&keep, args[i]); err != nil {
				return 0, err
			}
		case strings.HasPrefix(a, "--keep="):
			if err := addKept(&keep, strings.TrimPrefix(a, "--keep=")); err != nil {
				return 0, err
			}
		case strings.HasPrefix(a, "-") && a != "-":
			return 0, fmt.Errorf("unknown option %s", a)
		default:
			inputs = append(inputs, a)
		}
	}
	if len(inputs) > 1 {
		return 0, errors.New("redact reads one log at a time. Give one file, or - for what you pipe in")
	}

	in, name := stdin, ""
	if len(inputs) == 1 && inputs[0] != "-" {
		name = inputs[0]
		f, err := os.Open(name)
		if errors.Is(err, os.ErrNotExist) {
			return 0, fmt.Errorf("there is no file called %q", name)
		}
		if err != nil {
			return 0, err
		}
		defer f.Close()
		if info, err := f.Stat(); err == nil && info.IsDir() {
			return 0, isFolder(name)
		}
		in = f
	} else if f, ok := stdin.(*os.File); ok && isTerminal(f) {
		fmt.Fprintln(stderr, "Paste the log, then press Ctrl+D (on Windows: Ctrl+Z, then Enter). Or give a file: oopsdex redact app.log")
	}

	out := stdout
	if output != "" {
		if name != "" && sameFile(name, output) {
			return 0, errors.New("--output is the log itself. Give another file, so that the log stays as it is")
		}
		f, err := os.Create(output)
		if err != nil {
			return 0, err
		}
		defer f.Close()
		out = f
	}

	r := redact.New(checks)
	r.Keep = keep
	if err := redact.Copy(in, out, r); err != nil {
		if errors.Is(err, logs.ErrDamaged) && name != "" {
			err = fmt.Errorf("%s: %w", name, err)
		}
		return 0, err
	}
	if f, ok := out.(*os.File); ok && output != "" {
		if err := f.Close(); err != nil {
			return 0, err
		}
	}
	said := r.Summary()
	fmt.Fprintln(stderr, "oopsdex: "+strings.ToLower(said[:1])+said[1:])
	return exitOK, nil
}

// kinds are what --keep knows. Secrets are not among them, so they can't be kept.
var kinds = []string{"emails", "ips", "users"}

var errKeepNothing = errors.New("--keep needs a list, like: oopsdex redact app.log --keep ips,emails")

// addKept reads a list like "ips,emails" into keep.
func addKept(keep *redact.Keep, list string) error {
	for _, word := range strings.Split(list, ",") {
		switch word = strings.TrimSpace(word); word {
		case "ips":
			keep.IPs = true
		case "emails":
			keep.Emails = true
		case "users":
			keep.Users = true
		case "":
			return errKeepNothing
		default:
			return fmt.Errorf("--keep doesn't know %q. It can keep ips, emails and users. Passwords, keys and tokens are always hidden", word)
		}
	}
	return nil
}

func sameFile(a, b string) bool {
	x, errA := os.Stat(a)
	y, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(x, y)
}

package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/hook"
)

// runHook prints what the start file of a shell runs. That script calls the command again, with
// --ready and --start, which nobody has to type.
func runHook(args []string, stdout io.Writer) (int, error) {
	switch {
	case len(args) == 1 && args[0] == "--ready":
		return exitOK, hook.Ready()
	case len(args) > 1 && args[0] == "--start":
		return hook.Start(args[1:]...)
	case len(args) != 1:
		return 0, errors.New("name your shell, like: oopsdex hook zsh. It knows bash, zsh and fish")
	}
	script, ok := hook.Script(args[0])
	if !ok {
		return 0, fmt.Errorf("there is no hook for %q. Oopsdex knows bash, zsh and fish", args[0])
	}
	fmt.Fprint(stdout, script)
	return exitOK, nil
}

// lastFailed explains the last command that failed in this terminal. ok is false if there is
// none, or if the text comes from a pipe. Then it says how to get one, if somebody has to paste.
func lastFailed(entries []handbook.Entry, stdin io.Reader, stderr io.Writer) (s source, ok bool, err error) {
	if f, isFile := stdin.(*os.File); !isFile || !isTerminal(f) {
		return source{}, false, nil
	}
	last, err := hook.Last()
	switch {
	case errors.Is(err, hook.ErrNoHook):
		fmt.Fprintln(stderr, `Tip: with "oopsdex hook", this explains the last command that failed, without pasting. See: oopsdex hook --help`)
		return source{}, false, nil
	case err != nil:
		return source{}, false, err
	case last == nil:
		fmt.Fprintln(stderr, "No command has failed in this terminal in the last hour.")
		return source{}, false, nil
	}
	command := last.Command
	if command == "" {
		command = "the last command"
	}
	fmt.Fprintf(stderr, "Explaining the output of %s, which failed %s:\n\n", printable(command), ago(time.Since(last.Time)))
	report, err := explain.Log(strings.NewReader(last.Output), entries)
	return source{report: report}, true, err
}

func ago(d time.Duration) string {
	if d < time.Minute {
		return "just now"
	}
	return plural(int(d.Minutes()), "minute") + " ago"
}

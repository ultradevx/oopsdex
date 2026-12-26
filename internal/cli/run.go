package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// runRun starts a command like a shell would, and explains the known errors in its output
// when it fails. The command's output stays as it is, and its exit code becomes ours, so
// scripts and CI still notice the failure. Nothing is sent anywhere.
// With --json, the explanation is JSON, on standard error like the text.
func runRun(args []string, entries []handbook.Entry, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	asJSON, command, err := runArguments(args)
	if err != nil {
		return 0, err
	}
	cmd := exec.Command(command[0], command[1:]...)
	if cmd.Err != nil {
		return 0, fmt.Errorf("can't start %q: %w", command[0], cmd.Err)
	}

	// The output goes to the screen and, at the same time, to the search for known errors.
	// A pipe instead of a buffer keeps the memory small, however long the command runs.
	read, write := io.Pipe()
	result := make(chan explain.Report, 1)
	go func() {
		report, _ := explain.Log(read, entries)
		io.Copy(io.Discard, read) // if the search stops early, the command must not wait for it
		result <- report
	}()
	cmd.Stdin = stdin
	cmd.Stdout = io.MultiWriter(stdout, write)
	cmd.Stderr = io.MultiWriter(stderr, write)
	cmd.Env = runEnv(os.Environ(), stdout)

	// Ctrl+C reaches the command too. Oopsdex waits for it to end, and then says nothing,
	// because the person stopped it on purpose.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)

	err = cmd.Run()
	write.Close()
	report := <-result
	var exit *exec.ExitError
	switch {
	case len(stop) > 0:
		return 130, nil // what shells use after Ctrl+C
	case errors.As(err, &exit):
		code := max(exit.ExitCode(), 1) // -1 if a signal ended it
		if asJSON {
			fmt.Fprintln(stderr) // so that the JSON starts on its own line, whatever the command printed
			return code, printJSON(stderr, []source{{report: report}})
		}
		fmt.Fprintf(stderr, "\noopsdex: %q failed with exit code %d.\n\n", strings.Join(command, " "), code)
		printReportIn(stderr, report, false)
		return code, nil
	case err != nil:
		return 0, fmt.Errorf("can't start %q: %w", command[0], err)
	}
	return exitOK, nil
}

// runArguments splits the words after "run" into its options and the command after "--".
func runArguments(args []string) (asJSON bool, command []string, err error) {
	i := slices.Index(args, "--")
	if i < 0 || i == len(args)-1 {
		return false, nil, errors.New(`write the command after "--", like: oopsdex run -- npm run build`)
	}
	for _, a := range args[:i] {
		if a != "--json" {
			return false, nil, fmt.Errorf(`run has no option %q. It has --json, and the command goes after "--"`, a)
		}
		asJSON = true
	}
	return asJSON, args[i+1:], nil
}

// runEnv keeps the command's output as it would be without Oopsdex. Many tools turn off
// colors when they write to a pipe, and Python waits before it shows what it prints. These
// settings undo that, but only where the person didn't set them already.
func runEnv(env []string, stdout io.Writer) []string {
	add := func(name, value string) {
		if !slices.ContainsFunc(env, func(v string) bool { return strings.HasPrefix(v, name+"=") }) {
			env = append(env, name+"="+value)
		}
	}
	add("PYTHONUNBUFFERED", "1")
	if f, ok := stdout.(*os.File); ok && isTerminal(f) {
		add("FORCE_COLOR", "1")
		add("CLICOLOR_FORCE", "1")
	}
	return env
}

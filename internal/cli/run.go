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
	"time"

	"github.com/ultradevx/oopsdex/internal/dashboard"
	"github.com/ultradevx/oopsdex/internal/explain"
	"github.com/ultradevx/oopsdex/internal/handbook"
)

// runRun starts a command like a shell would, and explains the known errors in its output
// when it fails. The command's output stays as it is, and its exit code becomes ours, so
// scripts and CI still notice the failure. Nothing is sent anywhere.
// With --json, the explanation is JSON, on standard error like the text. With --log, it
// also explains the errors that the command added to that log.
func runRun(args []string, entries []handbook.Entry, wait func() bool, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	options, command, err := runArguments(args)
	if err != nil {
		return 0, err
	}
	once := func() (code int, stopped bool, err error) {
		return runOnce(options, command, entries, stdin, stdout, stderr)
	}
	if options.watch {
		return runAgain(once, options.log, wait, stderr)
	}
	code, _, err := once()
	return code, err
}

// runOnce also reports whether the person stopped the command with Ctrl+C.
func runOnce(options runOptions, command []string, entries []handbook.Entry, stdin io.Reader, stdout, stderr io.Writer) (code int, stopped bool, err error) {
	cmd := exec.Command(command[0], command[1:]...)
	if cmd.Err != nil {
		return 0, false, fmt.Errorf("can't start %q: %w", command[0], cmd.Err)
	}

	// Before the command starts, so that everything it adds to the log counts as new.
	finishLog := func() (explain.Report, error) { return explain.Report{}, nil }
	if options.log != "" {
		if finishLog, err = watchLog(options.log, entries); err != nil {
			return 0, false, err
		}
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
	// A background process can inherit the output pipes. Bound the wait for
	// them to close after the command exits, without limiting the command itself.
	cmd.WaitDelay = time.Second

	// Ctrl+C reaches the command too. Oopsdex waits for it to end, and then says nothing,
	// because the person stopped it on purpose.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	defer signal.Stop(stop)

	err = cmd.Run()
	write.Close()
	report := <-result
	added, logErr := finishLog()
	var exit *exec.ExitError
	switch {
	case len(stop) > 0:
		return stoppedCode, true, nil
	case errors.As(err, &exit):
		code := max(exit.ExitCode(), 1) // -1 if a signal ended it
		if logErr != nil {
			fmt.Fprintf(stderr, "\noopsdex: can't read the log: %s\n", printableError(logErr))
		}
		sources := []source{{report: report}}
		if options.log != "" {
			sources = append(sources, source{name: options.log, report: onlyNew(added, report)})
		}
		if options.asJSON {
			fmt.Fprintln(stderr) // so that the JSON starts on its own line, whatever the command printed
			return code, false, printJSON(stderr, sources)
		}
		out, done := dashboard.Colors(stderr) // only now: the output of the command stays as it is
		defer done()
		fmt.Fprintln(out)
		dashboard.Dim(out, fmt.Sprintf("oopsdex: %q failed with exit code %d.", strings.Join(command, " "), code))
		fmt.Fprintln(out)
		printRunReports(out, sources)
		return code, false, nil
	case err != nil && !errors.Is(err, exec.ErrWaitDelay):
		return 0, false, fmt.Errorf("can't start %q: %w", command[0], err)
	}
	return exitOK, false, nil
}

const stoppedCode = 130 // what shells use after Ctrl+C

// watchLog reads what is added to a log while the command runs, like explain --follow. So
// it also gets the lines of a log that is emptied, written again or replaced in the meantime. finish
// reads the rest and returns what was found.
func watchLog(path string, entries []handbook.Entry) (finish func() (explain.Report, error), err error) {
	read, err := explain.Added(path, entries)
	if err != nil {
		return nil, err
	}
	done := make(chan struct{})
	var report explain.Report
	result := make(chan error, 1)
	go func() {
		looks := 0 // since the end
		var err error
		report, err = read(func() bool {
			if looks == 2 {
				return false
			}
			select {
			case <-done:
				looks++ // for what was added just before the end, and for a log with only a new time
			case <-time.After(logPause):
			}
			return true
		})
		result <- err
	}()
	return func() (explain.Report, error) {
		close(done)
		err := <-result
		return report, err
	}, nil
}

// onlyNew leaves out the errors of the log that the output of the command has too, so that
// they aren't explained twice. Unknown lines stay, if they are only in the log.
func onlyNew(log, output explain.Report) explain.Report {
	log.Findings = slices.DeleteFunc(log.Findings, func(f explain.Finding) bool {
		return slices.ContainsFunc(output.Findings, func(o explain.Finding) bool { return o.Entry == f.Entry })
	})
	all := len(log.Others)
	log.Others = slices.DeleteFunc(log.Others, func(u explain.Unknown) bool {
		return slices.ContainsFunc(output.Others, func(o explain.Unknown) bool { return o.Text == u.Text })
	})
	log.OtherCount -= all - len(log.Others)
	if len(log.Others) == 0 {
		log.OtherCount = 0 // only older ones are left, and nobody can see which
	}
	return log
}

// printRunReports explains the known errors of the output, and then those of the log.
// Without any, it shows the lines of both that look like errors.
func printRunReports(w io.Writer, sources []source) {
	var all explain.Report // of the sources without a known error
	found := false
	for _, s := range sources {
		if len(s.report.Findings) == 0 && len(s.report.Others) > 0 { // the known ones are in the output too
			fmt.Fprintln(w)
			dashboard.Dim(w, "In "+printable(s.name)+":")
			printOthers(w, s.report, false)
			continue
		}
		if len(s.report.Findings) == 0 {
			all.Unknown = append(all.Unknown, s.report.Unknown...)
			if len(s.report.Similar) > 0 {
				all.Similar = s.report.Similar // the log comes last, and says more
			}
			continue
		}
		if found {
			fmt.Fprintln(w)
		}
		if s.name != "" {
			dashboard.Dim(w, "In "+printable(s.name)+":")
			fmt.Fprintln(w)
		}
		printReportIn(w, s.report, false)
		found = true
	}
	if !found {
		printReportIn(w, all, false)
	}
}

type runOptions struct {
	asJSON bool
	log    string // a log that the command writes to, or ""
	watch  bool   // run it again after each change
}

// runArguments splits the words after "run" into its options and the command after "--".
func runArguments(args []string) (options runOptions, command []string, err error) {
	i := slices.Index(args, "--")
	if i < 0 || i == len(args)-1 {
		return options, nil, errors.New(`write the command after "--", like: oopsdex run -- npm run build`)
	}
	for j := 0; j < i; j++ {
		switch a := args[j]; a {
		case "--json":
			options.asJSON = true
		case "--watch":
			options.watch = true
		case "--log":
			if j+1 == i || strings.HasPrefix(args[j+1], "-") {
				return options, nil, errors.New("--log needs a file, like: oopsdex run --log storage/logs/laravel.log -- php artisan migrate")
			}
			if options.log != "" {
				return options, nil, errors.New("run takes one --log")
			}
			j++
			options.log = args[j]
		default:
			return options, nil, fmt.Errorf(`run has no option %q. It has --json, --log and --watch, and the command goes after "--"`, a)
		}
	}
	if options.watch && options.asJSON {
		return options, nil, errors.New("--watch can't print JSON, because it has no end. Use one of the two")
	}
	return options, args[i+1:], nil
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

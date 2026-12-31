package guard

import (
	"path"
	"slices"
	"strings"
)

// Much malware is a script, and the program that runs is only Node.js or PowerShell. This finds the
// script in a command. It reads no files and prints nothing.

// options says how a program that runs scripts reads what comes before the script. Only options that
// take the next word as their value are here, because every other option is one word.
type options struct {
	values []string // like "--require"
	noFile []string // after these, there is no script, like "--eval"
	// Some programs allow several short options in one word, like "-uc". These are the letters that
	// take the rest of the word or the next word, the ones that only take the rest, and the ones
	// after which there is no script.
	letters, attached, noFileLetters string
	commands                         []string // words before the script, like "run"
	endings                          []string // if it isn't empty, only a file with one of these is a script
}

var shell = options{values: []string{"--rcfile", "--init-file"}, letters: "oO", noFileLetters: "cs", noFile: []string{"--command"}}

var javaScript = []string{".js", ".mjs", ".cjs", ".jsx", ".ts", ".mts", ".cts", ".tsx"}

// runners are the programs that run a script, by their names without a version and ".exe".
var runners = map[string]options{
	"node": {values: []string{"-r", "--require", "--import", "--loader", "--experimental-loader", "-C", "--conditions", "--env-file", "--env-file-if-exists",
		"--input-type", "--title", "--icu-data-dir", "--openssl-config", "--watch-path", "--inspect-port", "--debug-port", "--disable-warning",
		"--allow-fs-read", "--allow-fs-write", "--cpu-prof-dir", "--cpu-prof-interval", "--cpu-prof-name", "--diagnostic-dir", "--disable-proto",
		"--dns-result-order", "--experimental-config-file", "--experimental-default-type", "--heap-prof-dir", "--heap-prof-interval", "--heap-prof-name",
		"--heapsnapshot-near-heap-limit", "--heapsnapshot-signal", "--inspect-publish-uid", "--localstorage-file", "--max-http-header-size",
		"--max-old-space-size-percentage", "--network-family-autoselection-attempt-timeout", "--redirect-warnings", "--report-dir", "--report-directory",
		"--report-filename", "--report-signal", "--secure-heap", "--secure-heap-min", "--snapshot-blob", "--tls-cipher-list", "--tls-keylog",
		"--trace-event-categories", "--trace-event-file-pattern", "--trace-require-module", "--unhandled-rejections", "--use-largepages", "--v8-pool-size",
		"--watch-kill-signal",
		// These also work without "--test".
		"--experimental-test-isolation", "--test-concurrency", "--test-coverage-branches", "--test-coverage-exclude", "--test-coverage-functions",
		"--test-coverage-include", "--test-coverage-lines", "--test-name-pattern", "--test-reporter", "--test-reporter-destination", "--test-shard",
		"--test-skip-pattern", "--test-timeout"},
		noFile: []string{"-e", "--eval", "-p", "--print", "-pe", "-i", "--interactive", "--run", "--test"}, commands: []string{"inspect"}},
	"deno": {values: []string{"-c", "--config", "--import-map", "--cert", "--location", "--seed", "-L", "--log-level", "--ext", "--port", "--host"},
		commands: []string{"run", "serve"}, endings: javaScript},
	"bun": {values: []string{"-r", "--preload", "--cwd", "-c", "--config", "--env-file", "-d", "--define", "-l", "--loader", "--port", "--conditions", "--tsconfig-override"},
		noFile: []string{"-e", "--eval", "-p", "--print"}, commands: []string{"run"}, endings: javaScript},
	"python": {values: []string{"--check-hash-based-pycs"}, letters: "WX", noFileLetters: "cm"},
	"ruby":   {letters: "rICE", attached: "0FiKlTWx", noFileLetters: "e"},
	"perl":   {letters: "I", attached: "0CDFMilmxV", noFileLetters: "eE"},
	"php": {values: []string{"-c", "--php-ini", "-d", "--define", "-z", "--zend-extension", "-S", "--server", "-t", "--docroot"},
		noFile: []string{"-r", "--run", "-B", "--process-begin", "-R", "--process-code", "-E", "--process-end", "-a", "--interactive", "-m", "-i", "-v"}},
	"java": {values: []string{"-cp", "-classpath", "--class-path", "-p", "--module-path", "--upgrade-module-path", "--add-modules", "--add-reads", "--add-exports",
		"--add-opens", "--limit-modules", "--source", "--enable-native-access", "--patch-module"}, noFile: []string{"-m", "--module"}, endings: []string{".java"}},
	"osascript": {letters: "ls", noFileLetters: "e"},
	"sh":        shell, "bash": shell, "zsh": shell, "dash": shell, "ksh": shell, "ash": shell,
	"fish": {values: []string{"--init-command"}, letters: "Cdo", noFileLetters: "c", noFile: []string{"--command"}},
}

// scriptOf finds the file that Node.js, Python, PowerShell and others run. command has the program and
// its arguments. It gives "" if the program isn't one of these, or if there is no file, like in
// "python -m http.server" or "sh -c …". A script without a folder stays like that.
func scriptOf(command []string) string {
	command = withoutEnv(command)
	if len(command) == 0 {
		return ""
	}
	args := command[1:]
	switch name := runnerName(command[0]); name {
	case "wscript", "cscript":
		for _, a := range args {
			if !strings.HasPrefix(a, "//") {
				return a
			}
		}
	case "powershell", "pwsh":
		return powerShellScript(args)
	default:
		if o, ok := runners[name]; ok {
			return o.script(name, args)
		}
	}
	return ""
}

// runnerName is "python" for /usr/bin/python3.12 and "node" for node.exe.
func runnerName(program string) string {
	name := strings.TrimRight(strings.TrimSuffix(strings.ToLower(baseName(program)), ".exe"), "0123456789.")
	switch name {
	case "nodejs":
		return "node"
	case "pythonw", "py", "pyw":
		return "python"
	case "javaw":
		return "java"
	}
	return name
}

// withoutEnv leaves out what comes before the program, like in "/usr/bin/env -S LANG=C node a.js".
func withoutEnv(command []string) []string {
	env := false
	for len(command) > 0 {
		first := command[0]
		switch {
		case env && slices.Contains([]string{"-u", "--unset", "-C", "--chdir"}, first):
			command = command[min(2, len(command)):]
		case env && strings.HasPrefix(first, "-"), isSetting(first), first == "exec", path.Base(first) == "nohup":
			command = command[1:]
		case path.Base(first) == "env":
			env, command = true, command[1:]
		default:
			return command
		}
	}
	return nil
}

// isSetting says whether a word is like NODE_ENV=production.
func isSetting(word string) bool {
	name, _, ok := strings.Cut(word, "=")
	return ok && name != "" && !strings.ContainsFunc(name, func(r rune) bool {
		return r != '_' && (r < '0' || r > '9') && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z')
	})
}

func (o options) script(name string, args []string) string {
	jar, began := false, false
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--":
			if i+1 < len(args) {
				return o.file(args[i+1], jar)
			}
			return ""
		case a == "-", slices.Contains(o.noFile, a):
			return "" // "-" is a script that another program sends
		case name == "php" && (a == "-f" || a == "--file"), name == "php" && (a == "-F" || a == "--process-file"):
			if i+1 < len(args) {
				return args[i+1]
			}
			return ""
		case name == "java" && a == "-jar":
			jar = true
		case slices.Contains(o.values, a):
			i++
		case strings.HasPrefix(a, "--"):
		case len(a) > 1 && (a[0] == '-' || a[0] == '+'):
			next, none := o.short(a[1:])
			if none {
				return ""
			}
			if next {
				i++
			}
		case !began && slices.Contains(o.commands, a):
			began = true
		default:
			return o.file(a, jar)
		}
	}
	return ""
}

// short reads a word like "-uc". next says whether its value is the next word, and none whether there is
// no script after it.
func (o options) short(letters string) (next, none bool) {
	for i, c := range letters {
		switch {
		case strings.ContainsRune(o.noFileLetters, c):
			return false, true
		case strings.ContainsRune(o.letters, c):
			return i == len(letters)-1, false
		case strings.ContainsRune(o.attached, c):
			return false, false
		}
	}
	return false, false
}

// file leaves out words that aren't a file, like "dev" in "bun run dev" or the class in "java shop.Main".
func (o options) file(word string, jar bool) string {
	if len(o.endings) > 0 && !jar && !slices.Contains(o.endings, strings.ToLower(path.Ext(word))) {
		return ""
	}
	return word
}

// powerShellScript reads the options of PowerShell. They can be shortened, and don't care about capital
// letters: -f, -Fi and /File are all -File.
func powerShellScript(args []string) string {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-" {
			return ""
		}
		if a == "" || a[0] != '-' && !(a[0] == '/' && !strings.Contains(a[1:], "/") && !isPowerShellFile(a)) {
			if isPowerShellFile(a) {
				return a
			}
			return "" // a command
		}
		option, value, joined := strings.Cut(strings.TrimLeft(a, "-/"), ":")
		option = strings.ToLower(option)
		is := func(long string, shortest int, others ...string) bool {
			return len(option) >= shortest && strings.HasPrefix(long, option) || slices.Contains(others, option)
		}
		switch {
		case is("file", 1):
			if joined && value != "" {
				return value
			}
			if i+1 < len(args) && args[i+1] != "-" {
				return args[i+1]
			}
			return ""
		case is("command", 1), is("commandwithargs", 8, "cwa"), is("encodedcommand", 1, "ec"):
			return ""
		case joined:
		case is("executionpolicy", 2, "ep"), is("windowstyle", 1), is("version", 1), is("inputformat", 2, "if"), is("outputformat", 1, "of"),
			is("workingdirectory", 2, "wd"), is("configurationname", 4), is("configurationfile", 14), is("custompipename", 2),
			is("psconsolefile", 1), is("settingsfile", 2):
			i++
		}
	}
	return ""
}

func isPowerShellFile(word string) bool { return strings.EqualFold(path.Ext(word), ".ps1") }

// runsScripts says whether scriptOf knows how this program reads its arguments.
func runsScripts(program string) bool {
	name := runnerName(program)
	_, ok := runners[name]
	return ok || slices.Contains([]string{"wscript", "cscript", "powershell", "pwsh"}, name)
}

// windowsCommand splits a command of Windows. The path of the program often has spaces, see programOf.
func windowsCommand(command string) []string {
	command = strings.TrimSpace(command)
	program := programOf(command)
	if program == "" {
		return nil
	}
	// In "node C:\a.js", the ending belongs to the script and not to the program. After a folder, this is only
	// sure if another path begins: "C:\Python 3\app.exe" is one path, because it has no second ":".
	for i := range program {
		if first := program[:i]; program[i] == ' ' && !strings.HasPrefix(command, `"`) && runsScripts(first) &&
			(!strings.ContainsAny(first, `\/`) || strings.ContainsAny(program[i:], `:"`)) {
			program = first
			break
		}
	}
	rest := strings.TrimPrefix(strings.TrimPrefix(command, `"`)[len(program):], `"`)
	return append([]string{program}, windowsArguments(rest)...)
}

// windowsArguments splits the arguments of a Windows program. There, \ is a part of a path, and only " can hold
// a word with spaces together.
func windowsArguments(text string) []string {
	var out []string
	var word strings.Builder
	quoted, open := false, false
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch {
		case c == '\\' && i+1 < len(text) && text[i+1] == '"':
			i++
			word.WriteByte('"')
			open = true
		case c == '"':
			quoted, open = !quoted, true
		case !quoted && (c == ' ' || c == '\t'):
			if open {
				out = append(out, word.String())
				word.Reset()
				open = false
			}
		default:
			word.WriteByte(c)
			open = true
		}
	}
	if open {
		out = append(out, word.String())
	}
	return out
}

// scriptIn is scriptOf for a command of a shell, as cron has it, or of systemd and a desktop file.
func scriptIn(command string) string {
	w := words(command)
	for i, one := range w { // up to where the next command begins, or where the output goes to a file
		if one != "" && strings.Contains("|&<>;", one[:1]) {
			w = w[:i]
			break
		}
		if before, ok := strings.CutSuffix(one, ";"); ok {
			w = append(w[:i], before)
			break
		}
	}
	return scriptOf(w)
}

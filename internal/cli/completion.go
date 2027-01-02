package cli

import (
	"errors"
	"fmt"
	"io"
	"path"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// commands are all commands with their own options, for the Tab key.
var commands = map[string][]string{
	"explain": {"--json", "--follow", "--clipboard"}, "cause": {"--json", "--clipboard"}, "check": {"--json", "--online", "--staged", "--since", "--fix", "--dry-run", "--force", "--sarif", "--no-cache", "--plugin", "--look"}, "watch": {"--json", "--docker"}, "dashboard": {"--app"},
	"packages": {"--json", "--offline-db", "--download-db"}, "run": {"--json", "--log", "--watch"}, "redact": {"--keep", "--output"}, "doctor": {"--json", "--markdown", "--offline"}, "list": {"--json"}, "changes": {"--json"}, "guard": {"--json", "--file", "--scan", "--quarantine", "--restore", "--yes", "--opened", "--protection", "--trust", "--trust-folder", "--untrust-folder", "--trusted-folders", "--watch", "--connections", "--ports"}, "ports": {"--json", "--stop", "--pause", "--resume", "--yes", "--pid", "--force", "--look"}, "scam": {"--json", "--clipboard"}, "malware": {"--json"}, "mcp": {"--computer"}, "lsp": {"--exclude"}, "show": {"--json", "--open"}, "update": {"--install"}, "status": nil, "scan": nil, "serve": nil,
	"completion": nil, "help": {"--all"}, "version": nil,
	"hook": nil,
}

// completionScripts connect the Tab key of a shell with "oopsdex __complete", which gets the
// words after "oopsdex" up to the cursor and prints what the last one can become. If it prints
// nothing, the shell completes file names. So the scripts contain no names that can get old.
var completionScripts = map[string]string{
	// macOS still has Bash 3.2, so this uses nothing newer. IFS stays as it is, because
	// with another one, that version joins the words.
	"bash": `_oopsdex() {
  COMPREPLY=($(oopsdex __complete "${COMP_WORDS[@]:1:COMP_CWORD}" 2>/dev/null))
}
complete -o default -F _oopsdex oopsdex
`,
	"zsh": `(( $+functions[compdef] )) || { autoload -Uz compinit && compinit }
_oopsdex() {
  local -a found
  found=(${(f)"$(oopsdex __complete "${(@)words[2,CURRENT]}" 2>/dev/null)"})
  if (( $#found )); then compadd -a found; else _files; fi
}
compdef _oopsdex oopsdex
`,
	"fish": `function __oopsdex_complete
  set -l words (commandline -opc)
  set -e words[1]
  set -l word (commandline -ct)
  set -l found (oopsdex __complete $words "$word" 2>/dev/null)
  if set -q found[1]
    printf '%s\n' $found
  else
    __fish_complete_path "$word"
  end
end
complete -c oopsdex -f -a '(__oopsdex_complete)'
`,
	// Windows PowerShell leaves out an empty argument, but turns '""' into one.
	"powershell": `Register-ArgumentCompleter -Native -CommandName oopsdex, oopsdex.exe -ScriptBlock {
  param($word, $line, $cursor)
  $words = @($line.CommandElements | Select-Object -Skip 1 |
    Where-Object { $_.Extent.EndOffset -le $cursor } | ForEach-Object { "$_" })
  if (-not $word) { $words += '""' }
  oopsdex __complete @words 2>$null | ForEach-Object {
    [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
  }
}
`,
}

func runCompletion(args []string, stdout io.Writer) (int, error) {
	if len(args) != 1 {
		return 0, errors.New("name your shell, like: oopsdex completion bash. It knows bash, zsh, fish and powershell")
	}
	script, ok := completionScripts[args[0]]
	if !ok {
		return 0, fmt.Errorf("there is no completion for %q. Oopsdex knows bash, zsh, fish and powershell", args[0])
	}
	fmt.Fprint(stdout, script)
	return exitOK, nil
}

// complete returns what the last word can become. ids are all entries of the handbook.
func complete(words, ids []string) []string {
	if len(words) == 0 {
		return nil
	}
	before, word := words[:len(words)-1], words[len(words)-1]
	if word == `""` { // from newer versions of PowerShell
		word = ""
	}
	var all []string
	switch {
	case slices.Contains(before, "--"): // the command after "watch --"
	case len(before) == 0 && strings.HasPrefix(word, "-"):
		all = []string{"--help", "--version"}
	case len(before) == 0:
		for name := range commands {
			all = append(all, name)
		}
	case strings.HasPrefix(word, "-"):
		all = append([]string{"--help"}, commands[before[0]]...)
		if before[0] == "check" || before[0] == "watch" || before[0] == "dashboard" || before[0] == "doctor" || before[0] == "changes" || before[0] == "guard" {
			all = append(all, "--exclude")
		}
	case before[0] == "guard" && before[len(before)-1] == "--opened":
		all = append(all, handbook.GuideOther)
		for _, kind := range handbook.FamilyKinds {
			all = append(all, kind.ID)
		}
	case before[0] == "guard" && before[len(before)-1] == "--protection":
		all = append(all, handbook.GuideThings...)
	case before[0] == "redact" && before[len(before)-1] == "--keep":
		// The word can be a list, like "ips,em".
		done := word[:strings.LastIndex(word, ",")+1]
		for _, kind := range kinds {
			if !slices.Contains(strings.Split(done, ","), kind) {
				all = append(all, done+kind)
			}
		}
	case len(before) > 1 && !(before[0] == "show" && !slices.ContainsFunc(before[1:], func(s string) bool { return !strings.HasPrefix(s, "-") })) &&
		!(before[0] == "list" && len(before) == 2 && before[1] == "--json"):
		// these commands take one name, even with options first
	case before[0] == "show":
		all = append(all, ids...)
		if word != "" { // otherwise every entry would be there twice
			all = append(all, shortNames(ids)...)
		}
	case before[0] == "list":
		all = stacks(ids, strings.Contains(word, "/"))
	case before[0] == "help":
		for name := range commands {
			all = append(all, name)
		}
	case before[0] == "hook":
		all = []string{"bash", "zsh", "fish"}
	case before[0] == "completion":
		for shell := range completionScripts {
			all = append(all, shell)
		}
	}
	all = slices.DeleteFunc(all, func(s string) bool { return !strings.HasPrefix(s, word) })
	slices.Sort(all)
	return slices.Compact(all)
}

// shortNames returns the last part of each ID, if "oopsdex show" knows which entry it means.
func shortNames(ids []string) []string {
	count := map[string]int{}
	for _, id := range ids {
		count[path.Base(id)]++
	}
	var names []string
	for name, n := range count {
		if n == 1 {
			names = append(names, name)
		}
	}
	return names
}

// stacks returns the folders of the entries: "php" and "laravel", or as paths "php/laravel".
func stacks(ids []string, asPaths bool) []string {
	var out []string
	for _, id := range ids {
		for dir := path.Dir(id); dir != "."; dir = path.Dir(dir) {
			if asPaths {
				out = append(out, dir)
			} else {
				// The update in laravel-13 belongs to laravel, and "oopsdex list" knows that.
				out = append(out, strings.TrimSuffix(updateNumber.ReplaceAllString(path.Base(dir)+"/", ""), "/"))
			}
		}
	}
	return out
}

// Package hook remembers the output of the last command that failed, so that "oopsdex explain"
// can explain it. Oopsdex runs between the terminal and the shell, like the program "script":
// everything goes through it unchanged. So a command still writes to a real terminal, with its
// colors, and programs like vim work as before.
//
// The shell says where the output of a command starts and ends, with marks in what it writes.
// A mark looks like the ones that terminals know for their title, and contains a secret word, so
// the text of a file can't pretend to be one. Oopsdex takes the marks out again.
package hook

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	// FileEnv is the variable with the name of the file for this terminal.
	FileEnv = "OOPSDEX_HOOK_FILE"
	// ttyEnv is the terminal that this file is for. A program like tmux gives the variables to
	// shells in other terminals, and those need their own file.
	ttyEnv = "OOPSDEX_HOOK_TTY"
	// markEnv is the secret word. The shell takes it out of its variables, so that the commands
	// don't get it.
	markEnv = "OOPSDEX_HOOK_MARK"
	// offEnv leaves the hook out, if it isn't empty. Start sets it when it can't open a terminal of
	// its own, and somebody can set it to get a shell without the hook.
	offEnv = "OOPSDEX_HOOK_OFF"
	// Keep is how long the output of a failed command stays on the disk.
	Keep = time.Hour
)

// Failed is a command that failed, with the end of what it printed.
type Failed struct {
	Command string    `json:"command"` // empty if the shell didn't say it
	Code    int       `json:"code"`
	Time    time.Time `json:"time"`
	Output  string    `json:"output"`
}

// ErrNoHook means that this terminal has no hook.
var ErrNoHook = errors.New("this shell has no hook")

// Last returns the last command that failed in this terminal, or nil if there is none.
func Last() (*Failed, error) {
	name := os.Getenv(FileEnv)
	if name == "" {
		return nil, ErrNoHook
	}
	data, err := os.ReadFile(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var f Failed
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, errors.New("the saved output of the last command can't be read. Run the command again")
	}
	if time.Since(f.Time) > Keep {
		return nil, nil
	}
	return &f, nil
}

// save writes the file, readable only by its owner. The folder is private too.
func (f Failed) save(name string) error {
	data, err := json.Marshal(f)
	if err != nil {
		return err
	}
	// A new file that then gets the name, so that nobody reads half of it.
	tmp, err := os.CreateTemp(filepath.Dir(name), "new-*") // only the owner can read it
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // fails after the rename, which is fine
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Close()); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), name)
}

// Script returns what the start file of a shell runs, or false for a shell that has no hook.
//
// The first time, it starts the same shell again, inside of Oopsdex. That one reads the start
// file too, and then has the variables, so it only sets up the marks. If Oopsdex can't open a
// terminal of its own, nothing changes.
//
// A mistake here could take the terminal away from somebody. So a shell with the secret word never
// starts another one, whatever it thinks about its terminal.
func Script(shell string) (string, bool) {
	script, ok := scripts[shell]
	return strings.TrimPrefix(script, "\n"), ok
}

var scripts = map[string]string{
	"zsh": `
if [[ -o interactive && -t 0 && -t 1 && -z $VSCODE_INJECTION && -z $OOPSDEX_HOOK_OFF ]]; then
  if [[ -n $OOPSDEX_HOOK_MARK ]]; then
    typeset -g _oopsdex_mark=$OOPSDEX_HOOK_MARK _oopsdex_runs=
    unset OOPSDEX_HOOK_MARK
    _oopsdex_preexec() {
      _oopsdex_runs=1
      print -rn -- $'\e]oopsdex;'"$_oopsdex_mark;start;${${1[1,200]}//[[:cntrl:]]/ }"$'\a' >/dev/tty
    }
    _oopsdex_precmd() {
      local code=$?
      [[ -n $_oopsdex_runs ]] || code=0
      _oopsdex_runs=
      print -rn -- $'\e]oopsdex;'"$_oopsdex_mark;end;$code;$PWD"$'\a' >/dev/tty
    }
    preexec_functions=(_oopsdex_preexec $preexec_functions)
    precmd_functions=(_oopsdex_precmd $precmd_functions)
  elif [[ -z $OOPSDEX_HOOK_FILE || $OOPSDEX_HOOK_TTY != $TTY ]]; then
    oopsdex hook --ready 2>/dev/null && exec oopsdex hook --start zsh
  fi
fi
`,
	// Bash can only say that a command starts since version 4.4, with PS0. macOS has 3.2, so there
	// it's the DEBUG trap, if nobody else uses it.
	"bash": `
if [[ $- == *i* && -t 0 && -t 1 && -z $VSCODE_INJECTION && -z $OOPSDEX_HOOK_OFF ]]; then
  if [[ -n $OOPSDEX_HOOK_MARK ]]; then
    _oopsdex_mark=$OOPSDEX_HOOK_MARK
    unset OOPSDEX_HOOK_MARK
    _oopsdex_start() {
      local text=$1
      text=${text:0:200}
      printf '\e]oopsdex;%s;start;%s\a' "$_oopsdex_mark" "${text//[[:cntrl:]]/ }" >/dev/tty
    }
    _oopsdex_end() {
      local code=$?
      printf '\e]oopsdex;%s;end;%s;%s\a' "$_oopsdex_mark" "$code" "$PWD" >/dev/tty
      return $code
    }
    if (( BASH_VERSINFO[0] * 100 + BASH_VERSINFO[1] >= 404 )); then
      _oopsdex_last() {
        local text
        text=$(HISTTIMEFORMAT= builtin history 1)
        [[ $text =~ ^\ *[0-9]+\*?\ *(.*)$ ]] && text=${BASH_REMATCH[1]}
        _oopsdex_start "$text"
      }
      PS0='$(_oopsdex_last)'"$PS0"
      PROMPT_COMMAND="_oopsdex_end${PROMPT_COMMAND:+; $PROMPT_COMMAND}"
    elif [[ -z $(trap -p DEBUG) ]]; then
      _oopsdex_debug() {
        [[ -n $_oopsdex_ready && -z $COMP_LINE && $1 != _oopsdex_ready=1 ]] || return 0
        _oopsdex_ready=
        _oopsdex_start "$1"
      }
      trap '_oopsdex_debug "$BASH_COMMAND"' DEBUG
      PROMPT_COMMAND="_oopsdex_end${PROMPT_COMMAND:+; $PROMPT_COMMAND}; _oopsdex_ready=1"
    fi
  elif [[ -z $OOPSDEX_HOOK_FILE || $OOPSDEX_HOOK_TTY != "$(tty)" ]]; then
    oopsdex hook --ready 2>/dev/null && exec oopsdex hook --start "$BASH" $(shopt -q login_shell && echo --login)
  fi
fi
`,
	// In fish, the script comes through a pipe, so that is where its programs would read from.
	"fish": `
if status is-interactive; and isatty stdout; and not set -q VSCODE_INJECTION; and test -z "$OOPSDEX_HOOK_OFF"
  if set -q OOPSDEX_HOOK_MARK
    set -g _oopsdex_mark $OOPSDEX_HOOK_MARK
    set -e OOPSDEX_HOOK_MARK
    function _oopsdex_preexec --on-event fish_preexec
      set -l text (string sub -l 200 -- "$argv[1]" | string join ' ' | string replace -ra '[[:cntrl:]]' ' ')
      printf '\e]oopsdex;%s;start;%s\a' $_oopsdex_mark "$text" >/dev/tty
    end
    function _oopsdex_postexec --on-event fish_postexec
      set -l code $status
      printf '\e]oopsdex;%s;end;%s;%s\a' $_oopsdex_mark $code $PWD >/dev/tty
    end
  else if not set -q OOPSDEX_HOOK_FILE; or test "$OOPSDEX_HOOK_TTY" != "$(tty <&2)"
    oopsdex hook --ready </dev/tty 2>/dev/null; and exec oopsdex hook --start (status fish-path) </dev/tty
  end
end
`,
}

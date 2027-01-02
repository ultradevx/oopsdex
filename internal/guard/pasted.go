package guard

import (
	"regexp"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
)

// MostPasted is how long a command can be that Pasted looks at, in letters. Windows takes at most 260 in the window of
// Windows and R, and 32,767 in a terminal. A longer text is a log or a file.
const MostPasted = 32_767

const mostPastedLines = 5 // more of them are a script or an article

// launcher is how a command begins that somebody should paste into Windows. An article about such a command, or a
// chat, begins with something else.
var launcher = regexp.MustCompile(`^["']?([a-z]:\\\S*\\|%\w+%\\\S*\\|\\\\\S+\\)?(powershell|pwsh|cmd|mshta|msiexec|rundll32|regsvr32|wscript|cscript|conhost|curl|wget|ssh|finger|nslookup|start|iex|irm|iwr|invoke-expression|explorer|forfiles|pcalua|bitsadmin|certutil|%comspec%)(\.exe)?([\s"'/(,;]|$)`)

// What a command can have in it so that nobody recognizes it, and that Windows ignores.
var ignored = strings.NewReplacer("^", "", "`", "", "\u200b", "", "\u200c", "", "\u200d", "", "\u2060", "", "\ufeff", "", "\u00a0", " ")

// Pasted says which signs a copied text has, if it is a command that a website can want somebody to paste. It only
// looks at the text, and keeps nothing of it.
func Pasted(text string, signs []handbook.Sign) []handbook.Sign {
	if len(text) > MostPasted {
		return nil
	}
	lines := strings.FieldsFunc(text, func(r rune) bool { return r == '\n' || r == '\r' })
	if len(lines) > mostPastedLines {
		return nil
	}
	command := strings.Join(strings.Fields(ignored.Replace(strings.Join(lines, " "))), " ")
	if !launcher.MatchString(strings.ToLower(command)) {
		return nil
	}
	var found []handbook.Sign
	for i := range signs {
		if signs[i].About == handbook.SignPaste && signs[i].Finds(command) {
			found = append(found, signs[i])
		}
	}
	return found
}

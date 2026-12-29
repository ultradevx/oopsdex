package hide

import (
	"regexp"
	"slices"
	"strings"
)

// argument is a value in a command line, with or without quotes.
const argument = `("[^"]*(?:"|$)|'[^']*(?:'|$)|[^\s"'\x60]+)`

const curlUser = `(\bcurl(?:\.exe)?\b[^|\n]*?[ \t](?:-[A-Za-z]*[uU]|--user|--proxy-user)[ \t=]*`

var (
	// longFlag is a name after "--" and the word after it: --password Winter2024
	longFlag = regexp.MustCompile(`(?i)((?:^|[\s"'\[(,])--?(?:[\w-]*-)?(?:` + looseNames() + `|pass)[ \t]+)` + argument)

	// listFlag is the same in a list, as Python and Docker print a command:
	// ['app', '--password', 'Winter2024']
	listFlag = regexp.MustCompile(`(?i)(["']--?(?:[\w-]*-)?(?:` + looseNames() + `|pass)["'],?[ \t]*["'])([^\s"']+)`)

	// shortFlag is a password after -p, for programs where -p isn't a port.
	shortFlag = regexp.MustCompile(`(\b(?:sshpass|(?:docker|podman|nerdctl|helm|buildah|skopeo|oras|az)\b[^|;&\n]*? login|mongo(?:sh|dump|restore|export|import)?)\b(?:[^|;&\n]*?)[ \t]-p[ \t=]*)` + argument)

	// mysqlFlag has no space: "mysql -p shop" asks for the password, and shop is the database.
	mysqlFlag = regexp.MustCompile(`(\b(?:mysql|mariadb)[\w-]*["']?,?[ \t](?:[^|;&\n]*?[ \t])?["']?-p)` + argument)
	redisFlag = regexp.MustCompile(`(\bredis-cli\b[^|;&\n]*?[ \t]-a[ \t]+)` + argument)

	// userFlags are the login of curl: -u ana:Winter2024
	userFlags = []*regexp.Regexp{
		regexp.MustCompile(curlUser + `"[^":]*:)([^"]+)`),
		regexp.MustCompile(curlUser + `'[^':]*:)([^']+)`),
		regexp.MustCompile(curlUser + `[^\s"':]*:)([^\s"'\x60]+)`),
	}

	curlCookie = regexp.MustCompile(`(\bcurl(?:\.exe)?\b[^|\n]*?[ \t](?:-b|--cookie)[ \t=]*\^?["']?)([^\s"'=;]+=[^"'\n]*)`)

	// encoded is a name and its value in the body of a form that was encoded once more:
	// user%3Dana%26password%3DWinter2024
	encoded = regexp.MustCompile(`(?i)((?:[\w.-]|%5B|%5D)*(?:` + looseNames() + `|(?:\b|_|%26)pass)(?:[\w.-]|%5B|%5D)*(?:%22)?(?:%3D|%3A)(?:%20)?(?:%22)?)` +
		`((?:[^\s"'&<>%]|%(?:[013-9a-f][0-9a-f]|2[013-57-9a-f]))+)`)

	// noSecret is an argument that isn't a real one: $TOKEN, <password>, ***, PASSWORD, another
	// flag, or the id of a secret for "docker build".
	noSecret = regexp.MustCompile(`^["']?(?:\$[({]|\$\w+["':]?$|<[^>]*>|[*]+["']?$|[A-Z_]+["'\])]*$|-|id=|type=|\[|\{|[.,:;)]+$)`)

	nameOnly  = regexp.MustCompile(`^[A-Za-z_.-]+[:=]$`)
	nameStart = regexp.MustCompile(`^[\w.-]+[:=]`)

	nextFlag = regexp.MustCompile(`^[ \t]+--?[a-z]`)
)

// commands hides passwords in command lines, where no "=" or ":" is after the name.
func (h *Hider) commands(text string) string {
	if strings.Contains(text, "%3") {
		text = replace(encoded, text, h.argument)
	}
	if !strings.Contains(text, "-") {
		return text // most lines, and the patterns below are slow
	}
	text = replaceFrom(longFlag, text, func(at []int) (string, int) {
		value := text[at[4]:at[5]]
		word := strings.TrimRight(value, ".,:;)")
		switch {
		case noArgument(value), nothing(word), strings.HasPrefix(value, "("),
			path.MatchString(word) && !looksRandom(word):
			return "", 0
		case lowercase.MatchString(word) && len(word) < 12 && (len(word) < 5 || !nextFlag.MatchString(text[at[5]:])):
			// "use --token to log in" and "--password is required" are about the flag.
			return "", 0
		}
		h.rememberPassword(strings.Trim(value, `"'`))
		return Hidden, at[5]
	})
	text = replace(listFlag, text, h.argument)
	if strings.Contains(text, "-p") {
		text = replace(shortFlag, text, h.argument)
		text = replace(mysqlFlag, text, func(m []string) string {
			if slices.Contains([]string{"ort", "rotocol", "lugin-dir"}, strings.SplitN(m[2], "=", 2)[0]) {
				return m[0] // -port, as some programs write it
			}
			return h.argument(m)
		})
	}
	if strings.Contains(text, "redis-cli") {
		text = replace(redisFlag, text, h.argument)
	}
	if strings.Contains(text, "curl") {
		for _, flag := range userFlags {
			text = replace(flag, text, h.argument)
		}
		text = replace(curlCookie, text, func(m []string) string {
			safe, read := h.cookies(m[2], false)
			return m[1] + safe + m[2][read:]
		})
	}
	return text
}

// noArgument also finds the name of a secret that comes later, as in
// "-cookie Authorization: token ...".
func noArgument(value string) bool {
	return noSecret.MatchString(value) || nameOnly.MatchString(value) || hasSecretName(plainName(nameStart.FindString(value)))
}

// argument hides the second group of a match, a password in a command line.
func (h *Hider) argument(m []string) string {
	if noArgument(m[2]) || nothing(m[2]) {
		return m[0]
	}
	h.rememberPassword(strings.Trim(m[2], `"'`))
	return m[1] + Hidden
}

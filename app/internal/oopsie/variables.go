package oopsie

import (
	"os"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/hide"
)

// Variables gives the environment variables, like os.Environ has them, without what looks like a secret. secrets are the names of those.
func Variables(all []string, clean func(string) string) (rows []Row, secrets []string) {
	for _, one := range all {
		name, value, ok := strings.Cut(one, "=")
		if !ok || name == "" { // Windows keeps the folder of each drive in a variable that begins with =
			continue
		}
		if value != "" && secret(name) {
			rows, secrets = append(rows, Row{clean(name), hide.Hidden}), append(secrets, clean(name))
			continue
		}
		if separator := string(os.PathListSeparator); strings.Contains(strings.ToUpper(name), "PATH") && strings.Contains(value, separator) {
			value = strings.ReplaceAll(strings.Trim(value, separator), separator, "\n")
		}
		var lines []string
		for _, line := range strings.Split(value, "\n") {
			safe := clean(name + "=" + line) // the name says what the value is
			if _, after, ok := strings.Cut(safe, "="); ok {
				safe = after
			}
			lines = append(lines, safe)
		}
		safe := strings.Join(lines, "\n")
		if strings.Contains(safe, hide.Hidden) {
			secrets = append(secrets, clean(name))
		}
		rows = append(rows, Row{clean(name), safe})
	}
	slices.SortFunc(rows, func(a, b Row) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	slices.Sort(secrets)
	return rows, secrets
}

func secret(name string) bool {
	upper := strings.ToUpper(name)
	if upper == "PWD" || upper == "OLDPWD" {
		return false // the folder, and not a password
	}
	return hide.IsSecret(name) || strings.HasSuffix(upper, "_KEY") || strings.HasSuffix(upper, "_PASS") || strings.HasSuffix(upper, "_AUTH")
}

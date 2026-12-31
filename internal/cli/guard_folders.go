package cli

import (
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/ultradevx/oopsdex/internal/guard"
)

// folderChange is one of the options about trusted folders.
type folderChange struct{ option, folder string }

// takeFolders takes --trust-folder, --untrust-folder or --trusted-folders out of the arguments.
func takeFolders(args []string) (rest []string, change *folderChange, err error) {
	for i := 0; i < len(args); i++ {
		option, value, has := strings.Cut(args[i], "=")
		switch option {
		case "--trusted-folders":
		case "--trust-folder", "--untrust-folder":
			if !has && i+1 < len(args) {
				i++
				value = args[i]
			}
			if value == "" {
				return nil, nil, errors.New(option + " needs a folder, like: oopsdex guard " + option + " code")
			}
		default:
			rest = append(rest, args[i])
			continue
		}
		if change != nil {
			return nil, nil, errors.New("use one of --trust-folder, --untrust-folder and --trusted-folders")
		}
		change = &folderChange{option, value}
	}
	return rest, change, nil
}

func (c *folderChange) run(w io.Writer, folders *guard.Folders) error {
	switch c.option {
	case "--trust-folder":
		real, err := folders.Add(c.folder)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "Oopsdex now trusts %s: a missing signature or the place alone is no reason for a warning there.\n", printable(real))
		fmt.Fprintln(w, "A program that starts by itself, a known sign and a file from the internet are still shown.")
	case "--untrust-folder":
		if err := folders.Remove(c.folder); err != nil {
			return err
		}
		fmt.Fprintf(w, "Oopsdex doesn't trust %s anymore.\n", printable(c.folder))
	default:
		if len(folders.List()) == 0 {
			fmt.Fprintln(w, "You trust no folder.")
			return nil
		}
		fmt.Fprintln(w, "You trust these folders:")
		for _, folder := range folders.List() {
			fmt.Fprintf(w, "   %s\n", printable(folder))
		}
	}
	return nil
}

// trustedPrograms gives the programs that get no warning because of a trusted folder: their file → the folder.
func trustedPrograms(list []guard.Connection, folders *guard.Folders) map[string]string {
	out := map[string]string{}
	for _, c := range list {
		if len(c.Judge()) == 0 {
			continue
		}
		if folder, ok := folders.Trusts(c.Program); ok {
			out[c.Program] = folder
		}
	}
	return out
}

// printLeftOut says what guard --watch didn't show because of a trusted folder.
func printLeftOut(w io.Writer, left map[string]int) {
	for _, folder := range slices.Sorted(maps.Keys(left)) {
		fmt.Fprintf(w, "\nIt left out %s in %s, a folder that you trust.\n", count(left[folder], "program", "programs"), printable(folder))
	}
}

package handbook

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"
)

// document is one handbook file: a header between two "---" lines, then "## "
// sections. Errors, security checks and services use the same format with other keys.
type document struct {
	header   map[string][]string
	sections map[string]string
}

// format says what a kind of handbook file contains.
type format struct {
	keys     []string // allowed header keys besides title and links
	quoted   []string // keys whose values must be in 'single quotes'
	blocks   []string // keys whose value is the indented lines below them, read by the caller
	texts    []string // keys whose values can also be several lines, after "|"
	sections []string // required sections; without any, the file is only a header
	more     []string // sections that can be there too, after the required ones
}

// load reads every file in a handbook folder. It reports all broken files at
// once, so a contributor doesn't have to fix them one run at a time.
func load[T any](files fs.FS, dir string, parse func(id, text string) (T, error)) ([]T, error) {
	var list []T
	var problems []error
	err := fs.WalkDir(files, dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || strings.HasPrefix(d.Name(), "_") {
			return nil
		}
		if path.Ext(name) != ".md" {
			// Only report files that look like a misnamed entry, such as my-error.md.txt
			// or my-error.MD. Stray files like .gitkeep or README.txt are ignored.
			if strings.Contains(strings.ToLower(name), ".md") {
				problems = append(problems, fmt.Errorf(`%s: the file name must end with .md in lowercase`, name))
			}
			return nil
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		item, err := parse(strings.TrimSuffix(strings.TrimPrefix(name, dir+"/"), ".md"), string(data))
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", name, err))
			return nil
		}
		list = append(list, item)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return list, errors.Join(problems...)
}

func (f format) parse(text string) (document, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimPrefix(text, "\ufeff")
	first, rest, ok := strings.Cut(text, "\n")
	if !ok || strings.TrimRight(first, " \t") != "---" {
		return document{}, errors.New(`the file must start with a "---" line`)
	}
	lines := strings.Split(rest, "\n")
	var header, body string
	ok = false
	for i, line := range lines {
		if strings.TrimRight(line, " \t") == "---" {
			header = strings.Join(lines[:i], "\n")
			body = strings.Join(lines[i+1:], "\n")
			ok = true
			break
		}
	}
	if !ok {
		return document{}, errors.New(`the header must end with a "---" line`)
	}
	var d document
	var err error
	if d.header, err = f.parseHeader(header); err != nil {
		return document{}, err
	}
	if d.sections, err = f.parseSections(body); err != nil {
		return document{}, err
	}
	return d, nil
}

// parseHeader reads the small part of YAML that the handbook uses:
// "key: value", and "key:" followed by "  - value" lines. A value of some keys can be "|",
// followed by the lines of a text.
func (f format) parseHeader(header string) (map[string][]string, error) {
	allowed := append([]string{"title"}, append(f.keys, "links")...)
	values := map[string][]string{}
	key := ""
	lines := strings.Split(header, "\n")
	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		block := slices.Contains(f.blocks, key)
		if block && (line[0] == ' ' || line[0] == '\t') {
			values[key] = append(values[key], line) // indented, so it belongs to the block
			continue
		}
		value, isItem := strings.CutPrefix(trimmed, "- ")
		if isItem {
			if key == "" || key == "title" || block {
				return nil, fmt.Errorf("unexpected list item %q", trimmed)
			}
		} else {
			var ok bool
			key, value, ok = strings.Cut(trimmed, ":")
			if !ok {
				return nil, fmt.Errorf("can't read header line %q", trimmed)
			}
			if !slices.Contains(allowed, key) {
				return nil, fmt.Errorf("unknown key %q (use %s)", key, strings.Join(allowed, ", "))
			}
			if _, seen := values[key]; seen {
				return nil, fmt.Errorf("%q is there twice; put several values in a list", key)
			}
			values[key] = nil
			if strings.TrimSpace(value) == "" {
				continue // the values follow as a list
			}
			if slices.Contains(f.blocks, key) {
				return nil, fmt.Errorf("%s: write its keys on the lines below, with spaces in front", key)
			}
		}
		value = strings.TrimSpace(value)
		if key == "title" && strings.HasPrefix(value, `"`) {
			return nil, errors.New(`title can't be in "double quotes": the quotes would be shown to everybody`)
		}
		if value == "|" && slices.Contains(f.texts, key) {
			text, size := textBelow(line, lines[i+1:])
			if text == "" {
				return nil, fmt.Errorf(`%s: write the text on the lines below the "|", with more spaces in front`, key)
			}
			values[key] = append(values[key], text)
			i += size
			continue
		}
		if slices.Contains(f.quoted, key) {
			inner, err := singleQuoted(value)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", key, err)
			}
			value = inner
		}
		values[key] = append(values[key], value)
	}

	if len(values["title"]) == 0 {
		return nil, errors.New("title is missing")
	}
	for _, key := range allowed {
		if !slices.Contains(f.quoted, key) && !slices.Contains(f.blocks, key) && strings.Contains(strings.Join(values[key], "\n"), ": ") {
			return nil, fmt.Errorf(`%s can't contain ": " (GitHub can't show the file then)`, key)
		}
	}
	for _, link := range values["links"] {
		if !strings.HasPrefix(link, "https://") {
			return nil, fmt.Errorf("link %q must start with https://", link)
		}
	}
	return values, nil
}

// textBelow returns the lines that have more spaces in front than line, without those spaces,
// and how many there are.
func textBelow(line string, below []string) (text string, size int) {
	indent := func(s string) int { return len(s) - len(strings.TrimLeft(s, " ")) }
	most := indent(line)
	var lines []string
	for _, l := range below {
		if strings.TrimSpace(l) == "" {
			lines = append(lines, "")
			continue
		}
		if indent(l) <= indent(line) {
			break
		}
		if most == indent(line) {
			most = indent(l)
		}
		lines = append(lines, l[min(most, indent(l)):])
	}
	return strings.TrimSpace(strings.Join(lines, "\n")), len(lines)
}

func (f format) parseSections(body string) (map[string]string, error) {
	var names []string
	known := slices.Concat(f.sections, f.more)
	for _, s := range known {
		names = append(names, `"## `+s+`"`)
	}
	section := ""
	lines := map[string][]string{}
	inCode := false
	for _, line := range strings.Split(body, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inCode = !inCode
		}
		if heading, ok := strings.CutPrefix(line, "## "); ok && !inCode {
			section = strings.TrimSpace(heading)
			if !slices.Contains(known, section) {
				return nil, fmt.Errorf(`unknown section "## %s" (use %s)`, section, strings.Join(names, " and "))
			}
			if lines[section] != nil {
				return nil, fmt.Errorf(`section "## %s" is there twice`, section)
			}
			lines[section] = []string{}
			continue
		}
		if section == "" {
			if strings.TrimSpace(line) != "" {
				if len(names) == 0 {
					return nil, fmt.Errorf("text after the header: %q", line)
				}
				return nil, fmt.Errorf("text before %s: %q", names[0], line)
			}
			continue
		}
		lines[section] = append(lines[section], line)
	}
	if inCode {
		return nil, errors.New("a ``` code block is never closed")
	}
	sections := map[string]string{}
	for i, s := range known {
		if i >= len(f.sections) && lines[s] == nil {
			continue
		}
		sections[s] = strings.TrimSpace(strings.Join(lines[s], "\n"))
		if sections[s] == "" {
			return nil, fmt.Errorf("the %s section is missing or empty", names[i])
		}
	}
	return sections, nil
}

// singleQuoted removes the quotes from a YAML 'single-quoted' value, where a
// quote inside the text is written twice. Backslashes need no escaping there,
// which is why the handbook uses it for patterns.
func singleQuoted(s string) (string, error) {
	if len(s) < 2 || s[0] != '\'' || s[len(s)-1] != '\'' {
		return "", fmt.Errorf("put the value in 'single quotes': %s", s)
	}
	inner := s[1 : len(s)-1]
	if strings.Contains(strings.ReplaceAll(inner, "''", ""), "'") {
		return "", fmt.Errorf("write a quote inside the value twice (''): %s", s)
	}
	inner = strings.ReplaceAll(inner, "''", "'")
	if strings.TrimSpace(inner) == "" {
		return "", errors.New("the value is empty")
	}
	return inner, nil
}

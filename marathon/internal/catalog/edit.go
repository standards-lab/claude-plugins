package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Edit is a change to one line of a file, File, that leaves every other byte
// as it is. Line is the 1-based number of the line it changes. Old is the
// line it removes there, empty when it removes none; New is the line it puts
// there, empty when it adds none.
type Edit struct {
	File string
	Line int
	Old  string
	New  string
}

// Apply writes the edit to its file. It fails, changing nothing, when the
// line it removes is no longer at its number.
func (e Edit) Apply() error {
	content, err := os.ReadFile(e.File)
	if err != nil {
		return err
	}
	lines := splitLines(string(content))
	i := e.Line - 1
	if i < 0 || i > len(lines) || (e.Old != "" && (i == len(lines) || lines[i].text != e.Old)) {
		return fmt.Errorf("%s changed at line %d since it was read; run again", e.File, e.Line)
	}
	switch {
	case e.Old == "":
		ending := "\n"
		if i > 0 {
			if lines[i-1].ending == "" {
				lines[i-1].ending = "\n"
			} else {
				ending = lines[i-1].ending
			}
		}
		lines = append(lines[:i], append([]fileLine{{e.New, ending}}, lines[i:]...)...)
	case e.New == "":
		lines = append(lines[:i], lines[i+1:]...)
	default:
		lines[i].text = e.New
	}
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l.text)
		b.WriteString(l.ending)
	}
	return os.WriteFile(e.File, []byte(b.String()), 0o644)
}

type fileLine struct {
	text   string
	ending string
}

func splitLines(content string) []fileLine {
	var lines []fileLine
	for raw := range strings.Lines(content) {
		text, ending := raw, ""
		for _, e := range []string{"\r\n", "\n"} {
			if t, ok := strings.CutSuffix(raw, e); ok {
				text, ending = t, e
				break
			}
		}
		lines = append(lines, fileLine{text, ending})
	}
	return lines
}

func readLines(name string) ([]string, error) {
	content, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	var texts []string
	for _, l := range splitLines(string(content)) {
		texts = append(texts, l.text)
	}
	return texts, nil
}

const archivedKey = "archived"

var archivedFalse = regexp.MustCompile(`^(\s*(?:archived|"archived"|'archived')\s*=\s*)false(\s*(?:#.*)?)$`)

// MarkArchived returns the edit that sets archived = true in key's
// [repos.<key>] table of references.toml: it turns archived = false to true,
// or else adds the line after the table's last line that isn't blank or a
// comment, with its = aligned to the table's last key's. It returns no edit
// when archived is already true.
func (c Coordinator) MarkArchived(key string) ([]Edit, error) {
	name := filepath.Join(c.Dir, referencesFile)
	var parsed struct {
		Repos map[string]map[string]any `toml:"repos"`
	}
	if _, err := decode(name, &parsed); err != nil {
		return nil, err
	}
	entry, listed := parsed.Repos[key]
	if !listed {
		return nil, fmt.Errorf("%s has no [repos.%s] table; add one", name, key)
	}
	if entry[archivedKey] == true {
		return nil, nil
	}
	lines, err := readLines(name)
	if err != nil {
		return nil, err
	}
	header, end, ok := table(lines, []string{"repos", key})
	if !ok {
		return nil, oneLineError(name, "[repos."+key+"]", "set archived = true in it")
	}
	if _, set := entry[archivedKey]; set {
		for i := header + 1; i < end; i++ {
			if k, _ := keyOf(lines[i]); k == archivedKey {
				m := archivedFalse.FindStringSubmatch(lines[i])
				if m == nil {
					break
				}
				return []Edit{{File: name, Line: i + 1, Old: lines[i], New: m[1] + "true" + m[2]}}, nil
			}
		}
		return nil, oneLineError(name, "archived in [repos."+key+"]", "set it to true")
	}
	last, align := header, ""
	for i := header + 1; i < end; i++ {
		trimmed := strings.TrimSpace(lines[i])
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		last = i
		if k, eq := keyOf(lines[i]); k != "" {
			indent := lines[i][:len(lines[i])-len(strings.TrimLeft(lines[i], " \t"))]
			align = indent + archivedKey + strings.Repeat(" ", max(1, eq-len(indent)-len(archivedKey)))
		}
	}
	if align == "" {
		align = archivedKey + " "
	}
	return []Edit{{File: name, Line: last + 2, New: align + "= true"}}, nil
}

// DropLocalPath returns the edit that deletes key's line from the [repos]
// table of references.local.toml. It returns no edit when the file or the
// line is missing.
func (c Coordinator) DropLocalPath(key string) ([]Edit, error) {
	return dropKey(filepath.Join(c.Dir, localFile), []string{"repos"}, key)
}

// DropWorkspacePath returns the edit that deletes key's entry from the
// [workspace.paths] table of .claude/marathon.toml. It returns no edit when
// the entry is missing.
func (c Coordinator) DropWorkspacePath(key string) ([]Edit, error) {
	return dropKey(filepath.Join(c.Dir, configuration), []string{"workspace", "paths"}, key)
}

func dropKey(name string, path []string, key string) ([]Edit, error) {
	var parsed map[string]any
	found, err := decode(name, &parsed)
	if err != nil || !found {
		return nil, err
	}
	var node any = parsed
	for _, segment := range append(path, key) {
		t, isTable := node.(map[string]any)
		if !isTable {
			return nil, nil
		}
		if node, found = t[segment]; !found {
			return nil, nil
		}
	}
	lines, err := readLines(name)
	if err != nil {
		return nil, err
	}
	header, end, ok := table(lines, path)
	if ok {
		for i := header + 1; i < end; i++ {
			if k, _ := keyOf(lines[i]); k == key {
				return []Edit{{File: name, Line: i + 1, Old: lines[i]}}, nil
			}
		}
	}
	return nil, oneLineError(name, key+" in ["+strings.Join(path, ".")+"]", "delete it")
}

func oneLineError(name, what, fix string) error {
	return fmt.Errorf("%s holds %s in a form other than one line of its table; %s by hand", name, what, fix)
}

func table(lines []string, path []string) (int, int, bool) {
	header := -1
	for i, l := range lines {
		segments, isHeader := headerOf(l)
		if !isHeader {
			continue
		}
		if header >= 0 {
			return header, i, true
		}
		if slices.Equal(segments, path) {
			header = i
		}
	}
	return header, len(lines), header >= 0
}

func headerOf(line string) ([]string, bool) {
	s := strings.TrimSpace(line)
	open, close := "[", "]"
	if strings.HasPrefix(s, "[[") {
		open, close = "[[", "]]"
	}
	rest, ok := strings.CutPrefix(s, open)
	if !ok {
		return nil, false
	}
	var segments []string
	for {
		segment, after, ok := cutKey(strings.TrimLeft(rest, " \t"))
		if !ok {
			return nil, false
		}
		segments = append(segments, segment)
		after = strings.TrimLeft(after, " \t")
		if next, dotted := strings.CutPrefix(after, "."); dotted {
			rest = next
			continue
		}
		tail, closed := strings.CutPrefix(after, close)
		tail = strings.TrimSpace(tail)
		if !closed || (tail != "" && !strings.HasPrefix(tail, "#")) {
			return nil, false
		}
		if open == "[[" {
			return nil, true
		}
		return segments, true
	}
}

func keyOf(line string) (string, int) {
	trimmed := strings.TrimLeft(line, " \t")
	key, after, ok := cutKey(trimmed)
	if !ok {
		return "", 0
	}
	rest := strings.TrimLeft(after, " \t")
	if !strings.HasPrefix(rest, "=") {
		return "", 0
	}
	return key, len(line) - len(rest)
}

func cutKey(s string) (string, string, bool) {
	if s == "" {
		return "", "", false
	}
	if quote := s[0]; quote == '"' || quote == '\'' {
		end := strings.IndexByte(s[1:], quote)
		if end < 0 {
			return "", "", false
		}
		return s[1 : end+1], s[end+2:], true
	}
	end := strings.IndexFunc(s, func(r rune) bool { return !isBareKeyRune(r) })
	if end == 0 {
		return "", "", false
	}
	if end < 0 {
		end = len(s)
	}
	return s[:end], s[end:], true
}

func isBareKeyRune(r rune) bool {
	return r == '_' || r == '-' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z'
}

package archive

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const maxFileLines = 2000

type entry struct {
	name    string
	url     string
	date    string
	path    string
	summary string
}

func (e entry) line() string {
	return fmt.Sprintf("- [%s](%s) · %s · `%s` · %s", e.name, e.url, e.date, e.path, e.summary)
}

type line struct {
	text  string
	added bool
}

type section struct {
	level    int
	title    string
	heading  line
	body     []line
	children []*section
}

type fileEdit struct {
	rel       string
	created   bool
	lines     []line
	largestH2 string
	recorded  bool
}

func (f fileEdit) content() string {
	var b strings.Builder
	for _, l := range f.lines {
		b.WriteString(l.text)
		b.WriteByte('\n')
	}
	return b.String()
}

func (s store) edit(category string, e entry) (fileEdit, error) {
	segments := strings.Split(category, "/")
	f := fileEdit{rel: segments[0] + ".md", created: true}
	content := ""
	if s.exists {
		files, err := os.ReadDir(s.dir)
		if err != nil {
			return f, err
		}
		for _, file := range files {
			if !file.IsDir() && strings.EqualFold(file.Name(), f.rel) {
				f.rel, f.created = file.Name(), false
				break
			}
		}
	}
	if !f.created {
		data, err := os.ReadFile(filepath.Join(s.dir, f.rel))
		if err != nil {
			return f, err
		}
		content = string(data)
	}
	root := parseSections(content)
	f.recorded = root.insert(segments, e)
	f.lines = root.render(nil)
	largest := 0
	root.walk(func(s *section) {
		if size := s.size(); s.level == 2 && size > largest {
			largest, f.largestH2 = size, s.heading.text
		}
	})
	return f, nil
}

func parseSections(content string) *section {
	root := &section{}
	stack := []*section{root}
	if content == "" {
		return root
	}
	for text := range strings.SplitSeq(strings.TrimSuffix(content, "\n"), "\n") {
		level, title, ok := heading(text)
		if !ok {
			top := stack[len(stack)-1]
			top.body = append(top.body, line{text: text})
			continue
		}
		for stack[len(stack)-1].level >= level {
			stack = stack[:len(stack)-1]
		}
		s := &section{level: level, title: title, heading: line{text: text}}
		parent := stack[len(stack)-1]
		parent.children = append(parent.children, s)
		stack = append(stack, s)
	}
	return root
}

func heading(text string) (int, string, bool) {
	level := len(text) - len(strings.TrimLeft(text, "#"))
	if level == 0 || level > 6 || !strings.HasPrefix(text[level:], " ") {
		return 0, "", false
	}
	return level, strings.TrimSpace(text[level:]), true
}

func (s *section) insert(segments []string, e entry) bool {
	container := s
	if i := slices.IndexFunc(s.children, func(c *section) bool { return c.level == 1 }); i >= 0 {
		container = s.children[i]
	} else if len(s.children) == 0 && !slices.ContainsFunc(s.body, func(l line) bool { return l.text != "" }) {
		container = s.child(1, segments[0])
	}
	for i, segment := range segments[1:] {
		container = container.child(i+2, segment)
	}
	if slices.ContainsFunc(container.body, func(l line) bool { return entryURL(l.text) == e.url }) {
		return true
	}
	container.insertEntry(e)
	return false
}

func (s *section) child(level int, title string) *section {
	for _, c := range s.children {
		if c.level == level && strings.EqualFold(c.title, title) {
			return c
		}
	}
	c := &section{
		level:   level,
		title:   title,
		heading: line{text: strings.Repeat("#", level) + " " + title, added: true},
	}
	at := slices.IndexFunc(s.children, func(sibling *section) bool { return sortsBefore(title, sibling.title) })
	if at < 0 {
		at = len(s.children)
	}
	s.children = slices.Insert(s.children, at, c)
	return c
}

func (s *section) insertEntry(e entry) {
	at, last := -1, -1
	for i, l := range s.body {
		if name, ok := entryName(l.text); ok {
			last = i
			if at < 0 && sortsBefore(e.name, name) {
				at = i
			}
		}
	}
	switch {
	case at >= 0:
	case last >= 0:
		at = last + 1
	default:
		at = len(s.body)
		for at > 0 && s.body[at-1].text == "" {
			at--
		}
	}
	lines := []line{{text: e.line(), added: true}}
	if at == 0 || s.body[at-1].text != "" && !isEntry(s.body[at-1].text) {
		lines = append([]line{{added: true}}, lines...)
	}
	s.body = slices.Insert(s.body, at, lines...)
}

func (s *section) render(out []line) []line {
	if s.level > 0 {
		if n := len(out); n > 0 && out[n-1].text != "" && (s.heading.added || out[n-1].added) {
			out = append(out, line{added: true})
		}
		out = append(out, s.heading)
	}
	out = append(out, s.body...)
	for _, c := range s.children {
		out = c.render(out)
	}
	return out
}

func (s *section) walk(visit func(*section)) {
	visit(s)
	for _, c := range s.children {
		c.walk(visit)
	}
}

func (s *section) size() int {
	n := 1 + len(s.body)
	for _, c := range s.children {
		n += c.size()
	}
	return n
}

func entryName(text string) (string, bool) {
	rest, ok := strings.CutPrefix(text, "- [")
	if !ok {
		return "", false
	}
	name, _, ok := strings.Cut(rest, "](")
	return name, ok
}

func entryURL(text string) string {
	if _, ok := entryName(text); !ok {
		return ""
	}
	_, rest, _ := strings.Cut(text, "](")
	url, _, ok := strings.Cut(rest, ")")
	if !ok {
		return ""
	}
	return url
}

func isEntry(text string) bool {
	_, ok := entryName(text)
	return ok
}

func sortsBefore(a, b string) bool {
	if la, lb := strings.ToLower(a), strings.ToLower(b); la != lb {
		return la < lb
	}
	return a < b
}

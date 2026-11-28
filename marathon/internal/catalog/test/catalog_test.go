package catalog_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/standards-lab/claude-plugins/marathon/internal/catalog"
)

func newCoordinator(t *testing.T) catalog.Coordinator {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "coordinator")
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("testdata", "coordinator"))); err != nil {
		t.Fatal(err)
	}
	c, err := catalog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func read(t *testing.T, c catalog.Coordinator, rel string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(c.Dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func write(t *testing.T, dir, rel, content string) {
	t.Helper()
	name := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func applyAll(t *testing.T, edits []catalog.Edit) {
	t.Helper()
	for _, e := range edits {
		if err := e.Apply(); err != nil {
			t.Fatal(err)
		}
	}
}

func assertEdits(t *testing.T, got []catalog.Edit, err error, want ...catalog.Edit) {
	t.Helper()
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got (%+v, %v), want (%+v, nil)", got, err, want)
	}
}

func TestOpenRefusesADirectoryThatIsNotACoordinator(t *testing.T) {
	for name, config := range map[string]string{
		"no configuration": "",
		"no workspace":     "[project]\nkind = \"code\"\n",
		"another role":     "[workspace]\nrole = \"member\"\n",
	} {
		dir := t.TempDir()
		if config != "" {
			write(t, dir, ".claude/marathon.toml", config)
		}
		if _, err := catalog.Open(dir); !errors.Is(err, catalog.ErrNotCoordinator) {
			t.Errorf("%s: got %v, want ErrNotCoordinator", name, err)
		}
	}
}

func TestOpenFailsOnAConfigurationThatDoesNotParse(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".claude/marathon.toml", "[workspace\n")
	_, err := catalog.Open(dir)
	if err == nil || errors.Is(err, catalog.ErrNotCoordinator) || !strings.Contains(err.Error(), "does not parse") {
		t.Errorf("got %v, want a parse error", err)
	}
}

func TestLookupMatchesSSHAndHTTPSFormsAndTheGitSuffix(t *testing.T) {
	c := newCoordinator(t)
	for remote, want := range map[string]string{
		"https://github.com/example/plugins.git":     "plugins",
		"https://github.com/example/plugins":         "plugins",
		"git@github.com:example/plugins.git":         "plugins",
		"ssh://git@github.com/example/plugins.git":   "plugins",
		"https://github.com/example/old-tool":        "old-tool",
		"git@github.com:example/spike-driver.git":    "spike-driver",
		"https://github.com/Example/Go-Core.git":     "go-core",
		"https://github.com/example/go-core.git/":    "go-core",
		"https://github.com/example/unknown.git":     "",
		"https://github.com/example/architecture":    "",
		"https://gitlab.com/example/plugins.git":     "",
		"https://github.com/example/plugins-old.git": "",
	} {
		key, found, err := c.Lookup(remote)
		if err != nil || key != want || found != (want != "") {
			t.Errorf("%s: got (%q, %t, %v), want %q", remote, key, found, err, want)
		}
	}
}

func TestLookupOfACoordinatorWithoutReferencesFindsNothing(t *testing.T) {
	c := newCoordinator(t)
	if err := os.Remove(filepath.Join(c.Dir, "references.toml")); err != nil {
		t.Fatal(err)
	}
	if key, found, err := c.Lookup("https://github.com/example/plugins.git"); found || err != nil {
		t.Errorf("got (%q, %t, %v), want nothing", key, found, err)
	}
}

func TestMembershipNamesWhereTheKeyIsListed(t *testing.T) {
	c := newCoordinator(t)
	for key, want := range map[string][]string{
		"plugins":        {".claude/marathon.toml [workspace] order", "roadmap/layout.toml root", "roadmap/layout.toml repos"},
		"sqlate":         {".claude/marathon.toml [workspace] order"},
		"web-tooling":    {".claude/marathon.toml [workspace] order"},
		"capstone-alpha": {"roadmap/layout.toml repos"},
		"spike-driver":   {"roadmap/experiment/driver.toml root"},
		"old-tool":       nil,
		"archive":        nil,
	} {
		got, err := c.Membership(key)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("%s: got (%q, %v), want %q", key, got, err, want)
		}
	}
}

func TestMembershipWithoutARoadmapReadsTheOrderOnly(t *testing.T) {
	c := newCoordinator(t)
	if err := os.RemoveAll(filepath.Join(c.Dir, "roadmap")); err != nil {
		t.Fatal(err)
	}
	got, err := c.Membership("plugins")
	if err != nil || !slices.Equal(got, []string{".claude/marathon.toml [workspace] order"}) {
		t.Errorf("got (%q, %v)", got, err)
	}
}

func TestMarkArchivedAddsTheLineAfterTheTablesLastLineAligned(t *testing.T) {
	for _, tc := range []struct {
		key, after, line string
	}{
		{"plugins", "remote = \"https://github.com/example/plugins.git\"\n", "archived = true\n"},
		{"old-tool", "standard = \"go-elemental\"\n", "archived = true\n"},
		{"capstone-alpha", "description = \"The first capstone\"\n", "archived    = true\n"},
	} {
		c := newCoordinator(t)
		before := read(t, c, "references.toml")
		edits, err := c.MarkArchived(tc.key)
		if err != nil || len(edits) != 1 {
			t.Fatalf("%s: got (%+v, %v)", tc.key, edits, err)
		}
		applyAll(t, edits)
		table := "[repos." + tc.key + "]\n"
		at := strings.Index(before, table)
		end := strings.Index(before[at:], tc.after) + at + len(tc.after)
		want := before[:end] + tc.line + before[end:]
		if got := read(t, c, "references.toml"); got != want {
			t.Errorf("%s:\ngot:\n%s\nwant:\n%s", tc.key, got, want)
		}
		if line := strings.Count(want[:end], "\n") + 1; edits[0].Line != line || edits[0].Old != "" {
			t.Errorf("%s: got %+v, want an added line %d", tc.key, edits[0], line)
		}
	}
}

func TestMarkArchivedTurnsFalseToTrueKeepingTheComment(t *testing.T) {
	c := newCoordinator(t)
	before := read(t, c, "references.toml")
	edits, err := c.MarkArchived("spike-driver")
	name := filepath.Join(c.Dir, "references.toml")
	assertEdits(t, edits, err, catalog.Edit{File: name, Line: 22,
		Old: "archived = false # until the spike's findings land",
		New: "archived = true # until the spike's findings land"})
	applyAll(t, edits)
	want := strings.Replace(before, "archived = false #", "archived = true #", 1)
	if got := read(t, c, "references.toml"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestMarkArchivedLeavesAnArchivedEntryAlone(t *testing.T) {
	c := newCoordinator(t)
	edits, err := c.MarkArchived("legacy")
	assertEdits(t, edits, err)
}

func TestMarkArchivedFailsForAKeyNotInTheCatalog(t *testing.T) {
	c := newCoordinator(t)
	if _, err := c.MarkArchived("go-elemental"); err == nil {
		t.Error("got no error for a key with no [repos.<key>] table")
	}
}

func TestMarkArchivedFailsForATableItCannotEditByLine(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".claude/marathon.toml", "[workspace]\nrole = \"coordinator\"\n")
	write(t, dir, "references.toml", "repos.inline = { remote = \"https://github.com/example/inline\" }\n")
	c, err := catalog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.MarkArchived("inline"); err == nil || !strings.Contains(err.Error(), "by hand") {
		t.Errorf("got %v, want an error asking for a hand edit", err)
	}
}

func TestDropLocalPathDeletesTheKeysLine(t *testing.T) {
	c := newCoordinator(t)
	before := read(t, c, "references.local.toml")
	edits, err := c.DropLocalPath("old-tool")
	assertEdits(t, edits, err, catalog.Edit{File: filepath.Join(c.Dir, "references.local.toml"), Line: 9,
		Old: `old-tool       = "~/tools/old-tool"`})
	applyAll(t, edits)
	want := strings.Replace(before, "old-tool       = \"~/tools/old-tool\"\n", "", 1)
	if got := read(t, c, "references.local.toml"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDropLocalPathWithoutTheLineOrTheFileMakesNoEdit(t *testing.T) {
	c := newCoordinator(t)
	edits, err := c.DropLocalPath("legacy")
	assertEdits(t, edits, err)
	if err := os.Remove(filepath.Join(c.Dir, "references.local.toml")); err != nil {
		t.Fatal(err)
	}
	edits, err = c.DropLocalPath("old-tool")
	assertEdits(t, edits, err)
	if _, err := os.Stat(filepath.Join(c.Dir, "references.local.toml")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the local file was created: %v", err)
	}
}

func TestDropWorkspacePathDeletesTheEntry(t *testing.T) {
	c := newCoordinator(t)
	before := read(t, c, ".claude/marathon.toml")
	line := `spike-driver   = "~/experiments/spike-driver"   # a spike outside the workspace`
	edits, err := c.DropWorkspacePath("spike-driver")
	assertEdits(t, edits, err, catalog.Edit{File: filepath.Join(c.Dir, ".claude/marathon.toml"), Line: 24, Old: line})
	applyAll(t, edits)
	want := strings.Replace(before, line+"\n", "", 1)
	if got := read(t, c, ".claude/marathon.toml"); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestDropWorkspacePathWithoutTheEntryMakesNoEdit(t *testing.T) {
	c := newCoordinator(t)
	for _, key := range []string{"plugins", "path", "role"} {
		edits, err := c.DropWorkspacePath(key)
		assertEdits(t, edits, err)
	}
}

func TestApplyKeepsCRLFLineEndings(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, ".claude/marathon.toml", "[workspace]\r\nrole = \"coordinator\"\r\n")
	write(t, dir, "references.toml", "[repos.a]\r\nremote = \"https://github.com/example/a\"\r\n\r\n[repos.b]\r\nremote = \"x\"\r\n")
	c, err := catalog.Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	edits, err := c.MarkArchived("a")
	if err != nil {
		t.Fatal(err)
	}
	applyAll(t, edits)
	want := "[repos.a]\r\nremote = \"https://github.com/example/a\"\r\narchived = true\r\n\r\n[repos.b]\r\nremote = \"x\"\r\n"
	if got := read(t, c, "references.toml"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestApplyFailsWhenTheLineMovedAndChangesNothing(t *testing.T) {
	c := newCoordinator(t)
	edits, err := c.DropLocalPath("old-tool")
	if err != nil || len(edits) != 1 {
		t.Fatalf("got (%+v, %v)", edits, err)
	}
	moved := "# A new first line.\n" + read(t, c, "references.local.toml")
	write(t, c.Dir, "references.local.toml", moved)
	if err := edits[0].Apply(); err == nil {
		t.Error("got no error for a line that moved")
	}
	if got := read(t, c, "references.local.toml"); got != moved {
		t.Errorf("the file changed:\n%s", got)
	}
}

package archive_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	workspaceConfig = `# The workspace coordinator.

[project]
kind = "context"

[workspace]
role = "coordinator"
order = [
  [
    "plugins",
    "go-core",
  ],
  "web-tooling",
]

[workspace.paths]
repo    = "~/elsewhere/repo"   # outside the workspace
go-core = "~/work/go-core"
`
	catalogFile = `# Repository references: each key's canonical remote.

[standards.go-elemental]
description = "The Go implementation"

[repos.go-core]
remote   = "https://github.com/example/go-core.git"
standard = "go-elemental"

[repos.repo]
remote   = "REMOTE"
standard = "go-elemental"
# Kept for its history.

[repos.web-tooling]
remote = "https://github.com/example/web-tooling.git"
`
	localFile = `# Local directory map, per machine.

[repos]
go-core     = "~/work/go-core"
repo        = "~/work/repo"
web-tooling = "~/work/web-tooling"
`
	goalFile = `name = "One layout"
repos = [
  "go-core",
]
root = "go-core"

[tasks.core]
repos = ["go-core"]
`
	workspacePathLine = `repo    = "~/elsewhere/repo"   # outside the workspace`
	localLine         = `repo        = "~/work/repo"`
)

type coordinator struct {
	c     clone
	dir   string
	files map[string]string
}

func (c clone) newCoordinator() coordinator {
	c.t.Helper()
	w := coordinator{c: c, dir: filepath.Join(c.Parent, "coordinator"), files: map[string]string{
		".claude/marathon.toml": workspaceConfig,
		"references.toml":       strings.Replace(catalogFile, "REMOTE", strings.TrimSuffix(c.remote, ".git"), 1),
		"references.local.toml": localFile,
		"roadmap/layout.toml":   goalFile,
		".gitignore":            "references.local.toml\n",
	}}
	for rel, content := range w.files {
		c.WriteBeside(filepath.Join("coordinator", rel), content)
	}
	c.Git("init", "-q", "-b", "main", w.dir)
	c.Git("-C", w.dir, "add", ".")
	c.Git("-C", w.dir, "commit", "-q", "-m", "Start")
	return w
}

func (w coordinator) path(rel string) string {
	return filepath.Join(w.dir, rel)
}

func (w coordinator) change(rel, old, replacement string) {
	w.c.t.Helper()
	content := w.files[rel]
	if !strings.Contains(content, old) {
		w.c.t.Fatalf("%s holds no %q", rel, old)
	}
	w.files[rel] = strings.Replace(content, old, replacement, 1)
	w.c.WriteBeside(filepath.Join("coordinator", rel), w.files[rel])
	w.c.Git("-C", w.dir, "commit", "-q", "-a", "--allow-empty", "-m", "Change "+rel)
}

func (w coordinator) assertFile(rel, want string) {
	w.c.t.Helper()
	got, err := os.ReadFile(w.path(rel))
	if err != nil {
		w.c.t.Fatal(err)
	}
	if string(got) != want {
		w.c.t.Errorf("%s:\ngot:\n%s\nwant:\n%s", rel, got, want)
	}
}

func (w coordinator) assertUnchanged() {
	w.c.t.Helper()
	for rel, content := range w.files {
		w.assertFile(rel, content)
	}
}

func (w coordinator) archived() string {
	return strings.Replace(w.files["references.toml"], "standard = \"go-elemental\"\n# Kept",
		"standard = \"go-elemental\"\narchived = true\n# Kept", 1)
}

func (w coordinator) edits(step string) []string {
	return []string{
		step + " " + w.path("references.toml"),
		"  13 + archived = true",
		step + " " + w.path("references.local.toml"),
		"  5 - " + localLine,
		step + " " + w.path(".claude/marathon.toml"),
		"  17 - " + workspacePathLine,
	}
}

func (c clone) memberOf(coordinator string) {
	c.t.Helper()
	c.commit(".claude/marathon.toml", "[project]\ncoordinator = \""+coordinator+"\"\n")
	c.Git("push", "-q")
}

func (c clone) catalogued(w coordinator, flags ...string) {
	c.t.Helper()
	want := slices.Concat([]string{c.dryRun(), c.passes()}, c.newArchivePlan(), w.edits("would change"))
	c.AssertResult(c.command(flags...), 0, want...)
	w.assertUnchanged()
	c.assertCloneKept()
}

func TestTheCoordinatorIsFoundFromTheClonesKey(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	c.memberOf("../coordinator")
	c.catalogued(w)
}

func TestTheCoordinatorIsFoundFromTheWorkspaceFlag(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	c.catalogued(w, "--workspace", w.dir)
}

func TestTheWorkspaceFlagWinsOverTheKey(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	c.memberOf(t.TempDir())
	c.catalogued(w, "--workspace="+w.dir)
}

func TestADirectoryThatIsNotACoordinatorRefuses(t *testing.T) {
	notCoordinator := func(dir string) string {
		return "refused: " + dir + ` is not a workspace coordinator: it has no .claude/marathon.toml with ` +
			`[workspace] role = "coordinator"; fix: `
	}
	c := newClone(t)
	other := t.TempDir()
	c.AssertResult(c.command("--workspace", other), 1, c.dryRun(),
		notCoordinator(other)+"pass --workspace with the coordinator's directory",
		c.Root+" fails 1 check")

	c = newClone(t)
	missing := filepath.Join(c.Parent, "missing")
	c.memberOf(missing)
	c.AssertResult(c.command(), 1, c.dryRun(),
		notCoordinator(missing)+"point [project] coordinator in "+filepath.Join(c.Root, ".claude/marathon.toml")+
			" at the coordinator's directory, or pass --workspace with it",
		c.Root+" fails 1 check")
}

func TestAMemberOfTheWorkspaceOrderRefuses(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	w.change(".claude/marathon.toml", `"web-tooling",`, `"web-tooling",
  [
    "repo",
  ],`)
	c.AssertResult(c.command("--apply", "--workspace", w.dir), 1, c.applied(),
		"refused: repo is a workspace member, listed in .claude/marathon.toml [workspace] order; "+
			"fix: remove it from each of those lists in "+w.dir,
		c.Root+" fails 1 check")
	w.assertUnchanged()
	c.assertCloneKept()
}

func TestAMemberOfARoadmapGoalRefuses(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	w.change("roadmap/layout.toml", `"go-core",
]`, `"go-core",
  "repo",
]`)
	w.files["roadmap/experiment/spike.toml"] = "name = \"A spike\"\nrepos = []\nroot = \"repo\"\n"
	c.WriteBeside("coordinator/roadmap/experiment/spike.toml", w.files["roadmap/experiment/spike.toml"])
	c.AssertResult(c.command("--apply", "--workspace", w.dir), 1, c.applied(),
		"refused: repo is a workspace member, listed in roadmap/experiment/spike.toml root, "+
			"roadmap/layout.toml repos; fix: remove it from each of those lists in "+w.dir,
		c.Root+" fails 1 check")
	w.assertUnchanged()
	c.assertCloneKept()
}

func TestApplyMakesTheThreeEditsAndCommitsNone(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	a := c.archiveDir()
	c.AssertResult(c.command("--apply", "--workspace", w.dir), 0, slices.Concat([]string{c.applied(), c.passes(),
		"created " + a + " with git init",
		"created " + c.archivePath(".gitignore"),
		"  1 + .stash/",
		"created " + c.archivePath("tools.md"),
		"  1 + # tools",
		"  2 +",
		"  3 + ## go",
		"  4 +",
		"  5 + " + c.entry(),
		"committed .gitignore, tools.md in " + a + ": Archive repo as " + category,
		"warning: " + a + " has no remote; the record lives only on this disk",
		"removed " + c.Root,
	}, w.edits("changed"))...)
	c.assertCloneGone()
	w.assertFile("references.toml", w.archived())
	w.assertFile("references.local.toml", strings.Replace(localFile, localLine+"\n", "", 1))
	w.assertFile(".claude/marathon.toml", strings.Replace(workspaceConfig, workspacePathLine+"\n", "", 1))
	w.assertFile("roadmap/layout.toml", goalFile)
	if got := c.gitOutput(w.dir, "status", "--porcelain"); got != "M .claude/marathon.toml\n M references.toml" {
		t.Errorf("coordinator status: got %q, want the two tracked files modified", got)
	}
	if got := c.gitOutput(w.dir, "log", "--format=%s"); got != "Start" {
		t.Errorf("coordinator log: got %q, want only the first commit", got)
	}
}

func TestAnEntryAlreadyArchivedKeepsItsTable(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	w.change("references.toml", "# Kept", "archived = true\n# Kept")
	code, lines, stderr := c.Run(c.command("--apply", "--workspace", w.dir))
	if code != 0 || stderr != "" {
		t.Fatalf("got (%d, %q, %q)", code, lines, stderr)
	}
	if edits := w.edits("changed"); !slices.Equal(lines[len(lines)-4:], edits[2:]) {
		t.Errorf("got %q, want the last lines %q", lines, edits[2:])
	}
	w.assertFile("references.toml", w.files["references.toml"])
}

func TestACatalogThatAlreadyRecordsTheArchiveSaysSo(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	w.change("references.toml", "# Kept", "archived = true\n# Kept")
	w.change(".claude/marathon.toml", workspacePathLine+"\n", "")
	w.files["references.local.toml"] = strings.Replace(localFile, localLine+"\n", "", 1)
	c.WriteBeside("coordinator/references.local.toml", w.files["references.local.toml"])
	code, lines, stderr := c.Run(c.command("--apply", "--workspace", w.dir))
	want := "the catalog of " + w.dir + " already records repo as archived"
	if code != 0 || stderr != "" || lines[len(lines)-1] != want || lines[len(lines)-2] != "removed "+c.Root {
		t.Errorf("got (%d, %q, %q), want the last lines the removal and %q", code, lines, stderr, want)
	}
	w.assertUnchanged()
}

func TestAMissingLocalFileOrLineIsNoError(t *testing.T) {
	for name, prepare := range map[string]func(w coordinator){
		"file": func(w coordinator) {
			delete(w.files, "references.local.toml")
			if err := os.Remove(w.path("references.local.toml")); err != nil {
				t.Fatal(err)
			}
		},
		"line": func(w coordinator) {
			w.files["references.local.toml"] = strings.Replace(localFile, localLine+"\n", "", 1)
			w.c.WriteBeside("coordinator/references.local.toml", w.files["references.local.toml"])
		},
	} {
		c := newClone(t)
		w := c.newCoordinator()
		prepare(w)
		code, lines, stderr := c.Run(c.command("--apply", "--workspace", w.dir))
		edits := w.edits("changed")
		want := slices.Concat(edits[:2], edits[4:])
		if code != 0 || stderr != "" || !slices.Equal(lines[len(lines)-4:], want) {
			t.Errorf("%s: got (%d, %q, %q), want the last lines %q", name, code, lines, stderr, want)
		}
		if local, kept := w.files["references.local.toml"]; kept {
			w.assertFile("references.local.toml", local)
		} else if _, err := os.Stat(w.path("references.local.toml")); err == nil {
			t.Errorf("%s: the local file was created", name)
		}
		w.assertFile("references.toml", w.archived())
	}
}

func TestAnUncataloguedCloneLeavesTheCatalogAlone(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	w.change("references.toml", "/remote\"", "/elsewhere\"")
	want := slices.Concat([]string{c.dryRun(), c.passes()}, c.newArchivePlan(),
		[]string{"the clone's remote is not in the catalog of " + w.dir + ", which stays as it is"})
	c.AssertResult(c.command("--workspace", w.dir), 0, want...)
	w.assertUnchanged()
}

func TestAFailedPushLeavesTheCatalogAlone(t *testing.T) {
	c := newClone(t)
	w := c.newCoordinator()
	c.initArchive(nil)
	bare := c.addArchiveRemote()
	if err := os.WriteFile(filepath.Join(bare, "hooks", "pre-receive"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, _, stderr := c.Run(c.command("--apply", "--workspace", w.dir))
	if code != 1 || !strings.Contains(stderr, "push failed") {
		t.Errorf("got (%d, %q), want the failed push", code, stderr)
	}
	c.assertCloneKept()
	w.assertUnchanged()
}

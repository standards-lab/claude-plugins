package archive_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/standards-lab/claude-plugins/marathon/internal/archive"
)

func (c clone) applied() string {
	return "archive-clone: " + c.Root + " as " + category + " into " + c.archiveDir()
}

func (c clone) archivePath(rel string) string {
	return filepath.Join(c.archiveDir(), rel)
}

func (c clone) initArchive(files map[string]string) {
	c.t.Helper()
	c.Git("init", "-q", "-b", "main", c.archiveDir())
	if len(files) == 0 {
		return
	}
	for rel, content := range files {
		c.WriteBeside(filepath.Join("archive", rel), content)
	}
	c.Git("-C", c.archiveDir(), "add", ".")
	c.Git("-C", c.archiveDir(), "commit", "-q", "-m", "Start")
}

func (c clone) addArchiveRemote() string {
	c.t.Helper()
	bare := filepath.Join(c.Parent, "archive-remote.git")
	c.Git("init", "-q", "--bare", "-b", "main", bare)
	c.Git("-C", c.archiveDir(), "remote", "add", "origin", bare)
	return bare
}

func (c clone) gitOutput(dir string, args ...string) string {
	c.t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	if err != nil {
		c.t.Fatalf("git %v in %s: %v", args, dir, err)
	}
	return strings.TrimSpace(string(out))
}

func (c clone) assertFile(rel, want string) {
	c.t.Helper()
	got, err := os.ReadFile(c.archivePath(rel))
	if err != nil {
		c.t.Fatal(err)
	}
	if string(got) != want {
		c.t.Errorf("%s:\ngot:\n%s\nwant:\n%s", rel, got, want)
	}
}

func (c clone) assertCloneGone() {
	c.t.Helper()
	if _, err := os.Stat(c.Root); !errors.Is(err, os.ErrNotExist) {
		c.t.Errorf("the clone %s is still there: %v", c.Root, err)
	}
}

func (c clone) assertCloneKept() {
	c.t.Helper()
	if _, err := os.Stat(filepath.Join(c.Root, "README.md")); err != nil {
		c.t.Errorf("the clone changed: %v", err)
	}
}

func TestADryRunListsEveryStepAndChangesNothing(t *testing.T) {
	c := newClone(t)
	c.assertPasses()
	c.assertCloneKept()
	if _, err := os.Stat(c.archiveDir()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the dry run created the archive: %v", err)
	}
}

func TestADryRunOfAnExistingArchiveListsTheLinesItAdds(t *testing.T) {
	c := newClone(t)
	c.initArchive(map[string]string{"tools.md": "# tools\n\n## go\n\n- [zed](z) · d · `p` · s\n"})
	c.AssertResult(c.command(), 0, c.dryRun(), noCoordinator, c.passes(),
		"would change "+c.archivePath("tools.md"),
		"  5 + "+c.entry(),
		"would commit tools.md in "+c.archiveDir()+": Archive repo as "+category,
		"warning: "+c.archiveDir()+" has no remote; the record lives only on this disk",
		"would remove "+c.Root)
	c.assertFile("tools.md", "# tools\n\n## go\n\n- [zed](z) · d · `p` · s\n")
	if status := c.gitOutput(c.archiveDir(), "status", "--porcelain"); status != "" {
		t.Errorf("the dry run changed the archive: %s", status)
	}
	c.assertCloneKept()
}

func TestApplyCreatesTheArchiveAndWarnsItHasNoRemote(t *testing.T) {
	c := newClone(t)
	a := c.archiveDir()
	c.AssertResult(c.command("--apply"), 0, c.applied(), noCoordinator, c.passes(),
		"created "+a+" with git init",
		"created "+c.archivePath(".gitignore"),
		"  1 + .stash/",
		"created "+c.archivePath("tools.md"),
		"  1 + # tools",
		"  2 +",
		"  3 + ## go",
		"  4 +",
		"  5 + "+c.entry(),
		"committed .gitignore, tools.md in "+a+": Archive repo as "+category,
		"warning: "+a+" has no remote; the record lives only on this disk",
		"removed "+c.Root)
	c.assertFile(".gitignore", ".stash/\n")
	c.assertFile("tools.md", "# tools\n\n## go\n\n"+c.entry()+"\n")
	if got := c.gitOutput(a, "log", "--format=%s"); got != "Archive repo as "+category {
		t.Errorf("archive log: got %q", got)
	}
	if got := c.gitOutput(a, "status", "--porcelain"); got != "" {
		t.Errorf("archive status: got %q, want it clean", got)
	}
	c.assertCloneGone()
}

func TestTheEntryGoesUnderExistingHeadingsMatchedWithoutCaseInSortedOrder(t *testing.T) {
	const before = "# Tools\n\nNotes.\n\n## Alpha\n\n- [a](u) · d · `p` · s\n\n" +
		"## GO\n\n- [Aaa](u) · d · `p` · s\n- [zed](u) · d · `p` · s\n\n## Rust\n"
	c := newClone(t)
	c.initArchive(map[string]string{"Tools.md": before})
	c.AssertResult(c.commandWith(archiver, "TOOLS/go", "--apply"), 0,
		"archive-clone: "+c.Root+" as TOOLS/go into "+c.archiveDir(), noCoordinator, c.passes(),
		"changed "+c.archivePath("Tools.md"),
		"  12 + "+c.entry(),
		"committed Tools.md in "+c.archiveDir()+": Archive repo as TOOLS/go",
		"warning: "+c.archiveDir()+" has no remote; the record lives only on this disk",
		"removed "+c.Root)
	c.assertFile("Tools.md", "# Tools\n\nNotes.\n\n## Alpha\n\n- [a](u) · d · `p` · s\n\n"+
		"## GO\n\n- [Aaa](u) · d · `p` · s\n"+c.entry()+"\n- [zed](u) · d · `p` · s\n\n## Rust\n")
	if _, err := os.Stat(c.archivePath("tools.md")); err == nil {
		t.Error("a second file tools.md was written beside Tools.md")
	}
}

func TestNewHeadingsAndEntriesAreInsertedInSortedOrder(t *testing.T) {
	c := newClone(t)
	c.initArchive(map[string]string{"tools.md": "# tools\n\n## alpha\n\n- [a](u) · d · `p` · s\n\n## rust\n\n### z\n"})
	c.AssertResult(c.commandWith(archiver, "tools/Java/web", "--apply"), 0,
		"archive-clone: "+c.Root+" as tools/Java/web into "+c.archiveDir(), noCoordinator, c.passes(),
		"changed "+c.archivePath("tools.md"),
		"  7 + ## Java",
		"  8 +",
		"  9 + ### web",
		"  10 +",
		"  11 + "+c.entry(),
		"  12 +",
		"committed tools.md in "+c.archiveDir()+": Archive repo as tools/Java/web",
		"warning: "+c.archiveDir()+" has no remote; the record lives only on this disk",
		"removed "+c.Root)
	c.assertFile("tools.md", "# tools\n\n## alpha\n\n- [a](u) · d · `p` · s\n\n"+
		"## Java\n\n### web\n\n"+c.entry()+"\n\n## rust\n\n### z\n")
}

func TestACategoryOfOneToFourSegmentsIsAFileAndHeadingsAtLevelsTwoToFour(t *testing.T) {
	for cat, headings := range map[string]string{
		"a":       "",
		"a/b":     "## b\n\n",
		"a/b/c":   "## b\n\n### c\n\n",
		"a/b/c/d": "## b\n\n### c\n\n#### d\n\n",
	} {
		c := newClone(t)
		code, _, stderr := c.Run(c.commandWith(archiver, cat, "--apply"))
		if code != 0 || stderr != "" {
			t.Fatalf("%s: got (%d, %q)", cat, code, stderr)
		}
		c.assertFile("a.md", "# a\n\n"+headings+c.entry()+"\n")
		if files := c.gitOutput(c.archiveDir(), "ls-files"); files != ".gitignore\na.md" {
			t.Errorf("%s: archive files: got %q", cat, files)
		}
	}
}

func TestSummaryOverridesTheDescription(t *testing.T) {
	c := newClone(t)
	a := archive.Archiver{
		Describe: func(string) (string, error) { t.Error("the description was read"); return "", nil },
		Now:      archiver.Now,
	}
	code, _, stderr := c.Run(c.commandWith(a, category, "--apply", "--summary", "Own\n  words."))
	if code != 0 || stderr != "" {
		t.Fatalf("got (%d, %q)", code, stderr)
	}
	c.assertFile("tools.md", "# tools\n\n## go\n\n"+
		strings.Replace(c.entry(), description, "Own words.", 1)+"\n")
}

func TestTheDescriptionIsReadFromTheRemotesURL(t *testing.T) {
	c := newClone(t)
	var asked []string
	a := archive.Archiver{
		Describe: func(remote string) (string, error) { asked = append(asked, remote); return description, nil },
		Now:      archiver.Now,
	}
	c.Run(c.commandWith(a, category))
	if len(asked) != 1 || asked[0] != c.remote {
		t.Errorf("Describe got %q, want [%q]", asked, c.remote)
	}
}

func TestAGitHubSSHRemoteIsLinkedByItsHTTPSURL(t *testing.T) {
	c := newClone(t)
	hosted := filepath.Join(c.Parent, "hosted")
	c.Git("clone", "-q", "--bare", c.remote, filepath.Join(hosted, "owner", "repo.git"))
	ssh := filepath.Join(c.Parent, "fake-ssh")
	c.WriteBeside("fake-ssh", "#!/bin/sh\nfor last; do :; done\ncd '"+hosted+"' && eval \"$last\"\n")
	if err := os.Chmod(ssh, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_SSH_COMMAND", ssh)
	c.Git("remote", "set-url", "origin", "git@github.com:owner/repo.git")
	c.Git("fetch", "-q", "origin")
	var asked []string
	a := archive.Archiver{
		Describe: func(remote string) (string, error) { asked = append(asked, remote); return description, nil },
		Now:      archiver.Now,
	}
	code, _, stderr := c.Run(c.commandWith(a, category, "--apply"))
	if code != 0 || stderr != "" {
		t.Fatalf("got (%d, %q)", code, stderr)
	}
	const url = "https://github.com/owner/repo"
	if len(asked) != 1 || asked[0] != url {
		t.Errorf("Describe got %q, want [%q]", asked, url)
	}
	c.assertFile("tools.md", "# tools\n\n## go\n\n"+strings.Replace(c.entry(), c.remote, url, 1)+"\n")
}

func TestNoSummaryRefuses(t *testing.T) {
	for _, tc := range []struct {
		describe func(string) (string, error)
		reason   string
	}{
		{func(string) (string, error) { return "", errors.New("not a GitHub\nremote") }, "not a GitHub remote"},
		{func(string) (string, error) { return " \n", nil }, "%s has no description"},
	} {
		c := newClone(t)
		a := archive.Archiver{Describe: tc.describe, Now: archiver.Now}
		reason := strings.ReplaceAll(tc.reason, "%s", c.remote)
		c.AssertResult(c.commandWith(a, category, "--apply"), 1, c.applied(), noCoordinator,
			`refused: no summary: `+reason+`; fix: pass --summary "<text>"`, c.Root+" fails 1 check")
		c.assertCloneKept()
	}
}

func TestAnEntryPastTwoThousandLinesRefusesNamingTheLargestSecondLevelHeading(t *testing.T) {
	for _, tc := range []struct {
		big  int
		code int
	}{
		{1991, 0},
		{1992, 1},
	} {
		c := newClone(t)
		var b strings.Builder
		b.WriteString("# tools\n\n## Big\n\n")
		for i := range tc.big {
			b.WriteString("- [n" + strings.Repeat("x", i%7) + "](u) · d · `p` · s\n")
		}
		b.WriteString("\n## go\n\n- [a](u) · d · `p` · s\n")
		c.initArchive(map[string]string{"tools.md": b.String()})
		code, lines, stderr := c.Run(c.command())
		if code != tc.code || stderr != "" {
			t.Fatalf("%d entries: got (%d, %q, %q), want exit %d", tc.big, code, lines, stderr, tc.code)
		}
		refusal := "refused: tools.md would have 2001 lines, past the 2000-line limit; " +
			`fix: move "## Big" into a file of its own`
		if tc.code == 1 && (len(lines) != 4 || lines[2] != refusal) {
			t.Errorf("got %q, want the refusal %q", lines, refusal)
		}
	}
}

func TestApplyCommitsThenPushesThenRemovesTheClone(t *testing.T) {
	c := newClone(t)
	c.initArchive(nil)
	bare := c.addArchiveRemote()
	c.AssertResult(c.command("--apply"), 0, c.applied(), noCoordinator, c.passes(),
		"created "+c.archivePath("tools.md"),
		"  1 + # tools",
		"  2 +",
		"  3 + ## go",
		"  4 +",
		"  5 + "+c.entry(),
		"committed tools.md in "+c.archiveDir()+": Archive repo as "+category,
		"pushed "+c.archiveDir()+" to origin",
		"removed "+c.Root)
	if got := c.gitOutput(bare, "log", "--format=%s", "main"); got != "Archive repo as "+category {
		t.Errorf("the archive's remote holds %q", got)
	}
	c.assertCloneGone()
}

func TestAFailedPushKeepsTheClone(t *testing.T) {
	c := newClone(t)
	c.initArchive(nil)
	bare := c.addArchiveRemote()
	if err := os.WriteFile(filepath.Join(bare, "hooks", "pre-receive"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, lines, stderr := c.Run(c.command("--apply"))
	want := "archive-clone: the entry is committed in " + c.archiveDir() + ", but its push failed, so " +
		c.Root + " stays: "
	if code != 1 || !strings.HasPrefix(stderr, want) {
		t.Errorf("got (%d, %q), want exit 1 and stderr starting %q", code, stderr, want)
	}
	if last := lines[len(lines)-1]; !strings.HasPrefix(last, "committed tools.md") {
		t.Errorf("the last step was %q, want the commit", last)
	}
	if got := c.gitOutput(c.archiveDir(), "log", "--format=%s"); got != "Archive repo as "+category {
		t.Errorf("archive log: got %q", got)
	}
	c.assertCloneKept()
}

func (c clone) failPush() string {
	c.t.Helper()
	c.initArchive(nil)
	bare := c.addArchiveRemote()
	hook := filepath.Join(bare, "hooks", "pre-receive")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		c.t.Fatal(err)
	}
	if code, _, _ := c.Run(c.command("--apply")); code != 1 {
		c.t.Fatalf("the first run got exit %d, want the failed push", code)
	}
	if err := os.Remove(hook); err != nil {
		c.t.Fatal(err)
	}
	return bare
}

func (c clone) alreadyRecorded() string {
	return c.archivePath("tools.md") + " already records " + c.remote + ", so no entry is written or committed"
}

func TestARerunAfterAFailedPushPushesTheEntryAndRemovesTheClone(t *testing.T) {
	c := newClone(t)
	bare := c.failPush()
	c.AssertResult(c.command("--apply"), 0, c.applied(), noCoordinator, c.passes(),
		c.alreadyRecorded(),
		"pushed "+c.archiveDir()+" to origin",
		"removed "+c.Root)
	c.assertFile("tools.md", "# tools\n\n## go\n\n"+c.entry()+"\n")
	if got := c.gitOutput(bare, "log", "--format=%s", "main"); got != "Archive repo as "+category {
		t.Errorf("the archive's remote holds %q", got)
	}
	c.assertCloneGone()
}

func TestADryRunOfARerunAfterAFailedPushWritesNoEntry(t *testing.T) {
	c := newClone(t)
	c.failPush()
	c.AssertResult(c.command(), 0, c.dryRun(), noCoordinator, c.passes(),
		c.alreadyRecorded(),
		"would push "+c.archiveDir()+" to origin",
		"would remove "+c.Root)
	c.assertFile("tools.md", "# tools\n\n## go\n\n"+c.entry()+"\n")
	c.assertCloneKept()
}

func TestTheSameRemoteUnderAnotherHeadingIsANewEntry(t *testing.T) {
	c := newClone(t)
	other := "- [repo](" + c.remote + ") · 2026-01-01 · `p` · s"
	c.initArchive(map[string]string{"tools.md": "# tools\n\n## rust\n\n" + other + "\n"})
	c.AssertResult(c.command("--apply"), 0, c.applied(), noCoordinator, c.passes(),
		"changed "+c.archivePath("tools.md"),
		"  3 + ## go",
		"  4 +",
		"  5 + "+c.entry(),
		"  6 +",
		"committed tools.md in "+c.archiveDir()+": Archive repo as "+category,
		"warning: "+c.archiveDir()+" has no remote; the record lives only on this disk",
		"removed "+c.Root)
	c.assertFile("tools.md", "# tools\n\n## go\n\n"+c.entry()+"\n\n## rust\n\n"+other+"\n")
}

func TestAnArchiveWithUncommittedChangesRefuses(t *testing.T) {
	c := newClone(t)
	c.initArchive(map[string]string{"tools.md": "# tools\n"})
	c.WriteBeside("archive/tools.md", "# tools\n\nmine\n")
	c.WriteBeside("archive/notes.txt", "notes\n")
	c.AssertResult(c.command("--apply"), 1, c.applied(), noCoordinator,
		"refused: uncommitted changes in the archive: tools.md, notes.txt; fix: commit or discard them in "+
			c.archiveDir(),
		c.Root+" fails 1 check")
	c.assertCloneKept()
}

func TestAnArchiveThatIsNotAGitRepositoryRefuses(t *testing.T) {
	c := newClone(t)
	c.WriteBeside("archive/tools.md", "# tools\n")
	c.AssertResult(c.command("--apply"), 1, c.applied(), noCoordinator,
		"refused: the archive "+c.archiveDir()+" is not a git repository's top-level directory; "+
			"fix: run git init in it, or pass another <archive>",
		c.Root+" fails 1 check")
	c.assertCloneKept()
}

func TestAnArchiveOnADetachedHeadRefuses(t *testing.T) {
	c := newClone(t)
	c.initArchive(map[string]string{"tools.md": "# tools\n"})
	c.Git("-C", c.archiveDir(), "switch", "-q", "--detach")
	c.AssertResult(c.command("--apply"), 1, c.applied(), noCoordinator,
		"refused: the archive is on a detached HEAD; fix: switch it to a branch", c.Root+" fails 1 check")
	c.assertCloneKept()
}

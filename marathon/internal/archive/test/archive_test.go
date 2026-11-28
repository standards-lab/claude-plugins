package archive_test

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/standards-lab/claude-plugins/marathon/internal/archive"
	"github.com/standards-lab/claude-plugins/marathon/internal/repotest"
)

const (
	category      = "tools/go"
	description   = "A test repository."
	noCoordinator = "no coordinator: no [project] coordinator key or --workspace, so the catalog is skipped"
)

var archiver = archive.Archiver{
	Describe: func(string) (string, error) { return description, nil },
	Now:      func() time.Time { return time.Date(2026, 3, 4, 12, 0, 0, 0, time.Local) },
}

func isolateGit(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, role := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+role+"_NAME", "Test")
		t.Setenv("GIT_"+role+"_EMAIL", "test@example.com")
	}
}

type clone struct {
	*repotest.Repo
	t      *testing.T
	remote string
}

func newClone(t *testing.T) clone {
	t.Helper()
	isolateGit(t)
	c := clone{Repo: repotest.New(t), t: t}
	c.remote = filepath.Join(c.Parent, "remote.git")
	c.Git("init", "-q", "-b", "main")
	c.Git("init", "-q", "--bare", "-b", "main", c.remote)
	c.Git("remote", "add", "origin", c.remote)
	c.commit("README.md", "# Repo\n")
	c.Git("push", "-q", "-u", "origin", "main")
	return c
}

func newCloneWithoutRemote(t *testing.T) clone {
	t.Helper()
	isolateGit(t)
	c := clone{Repo: repotest.New(t), t: t}
	c.Git("init", "-q", "-b", "main")
	c.commit("README.md", "# Repo\n")
	return c
}

func (c clone) gitAs(args ...string) {
	c.t.Helper()
	c.Git(append([]string{"-c", "user.name=Test", "-c", "user.email=test@example.com",
		"-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)...)
}

func (c clone) commit(rel, content string) {
	c.t.Helper()
	c.Write(rel, content)
	c.Git("add", rel)
	c.gitAs("commit", "-q", "-m", "Change "+rel)
}

func (c clone) archiveDir() string {
	return filepath.Join(c.Parent, "archive")
}

func (c clone) command(flags ...string) repotest.Command {
	return c.commandWith(archiver, category, flags...)
}

func (c clone) commandWith(a archive.Archiver, cat string, flags ...string) repotest.Command {
	return func(dir string, stdout, stderr io.Writer) int {
		return a.Run(append(flags, dir, cat, c.archiveDir()), stdout, stderr)
	}
}

func (c clone) entry() string {
	return "- [repo](" + c.remote + ") · 2026-03-04 · `" + c.Root + "` · " + description
}

func (c clone) newArchivePlan() []string {
	a := c.archiveDir()
	return []string{
		"would create " + a + " with git init",
		"would create " + filepath.Join(a, ".gitignore"),
		"  1 + .stash/",
		"would create " + filepath.Join(a, "tools.md"),
		"  1 + # tools",
		"  2 +",
		"  3 + ## go",
		"  4 +",
		"  5 + " + c.entry(),
		"would commit .gitignore, tools.md in " + a + ": Archive repo as " + category,
		"warning: " + a + " has no remote; the record lives only on this disk",
		"would remove " + c.Root,
	}
}

func (c clone) assertPasses(ignored ...string) {
	c.t.Helper()
	want := append(append(append([]string{c.dryRun(), noCoordinator}, ignored...), c.passes()), c.newArchivePlan()...)
	c.AssertResult(c.command(), 0, want...)
}

func (c clone) dryRun() string {
	return "archive-clone: dry run of " + c.Root + " as " + category + " into " + c.archiveDir() +
		"; nothing changes"
}

func (c clone) passes() string {
	return c.Root + " passes its checks"
}

func (c clone) assertRefused(refusal string) {
	c.t.Helper()
	c.AssertResult(c.command(), 1, c.dryRun(), noCoordinator, "refused: "+refusal, c.Root+" fails 1 check")
}

func run(args ...string) (int, string, string) {
	var stdout, stderr bytes.Buffer
	code := archiver.Run(args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestACleanClonePassesItsDryRun(t *testing.T) {
	c := newClone(t)
	c.assertPasses()
}

func TestTheArchiveDefaultsToMarathonArchiveInHome(t *testing.T) {
	c := newClone(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	code, stdout, stderr := run(c.Root, category)
	archiveDir := filepath.Join(home, ".marathon", "archive")
	want := "archive-clone: dry run of " + c.Root + " as " + category + " into " + archiveDir +
		"; nothing changes\n" + noCoordinator + "\n" + c.passes() + "\n" +
		strings.Join(c.newArchivePlan(), "\n") + "\n"
	want = strings.ReplaceAll(want, c.archiveDir(), archiveDir)
	if code != 0 || stdout != want || stderr != "" {
		t.Errorf("got (%d, %q, %q), want (0, %q, \"\")", code, stdout, stderr, want)
	}
}

func TestAnUnstagedChangeRefuses(t *testing.T) {
	c := newClone(t)
	c.Write("README.md", "# Changed\n")
	c.assertRefused("uncommitted changes: README.md; fix: commit and push them, or discard them")
}

func TestAStagedChangeRefuses(t *testing.T) {
	c := newClone(t)
	c.Write("new.txt", "new\n")
	c.Git("add", "new.txt")
	c.assertRefused("uncommitted changes: new.txt; fix: commit and push them, or discard them")
}

func TestAStagedRenameRefusesNamingTheNewPath(t *testing.T) {
	c := newClone(t)
	c.Git("mv", "README.md", "GUIDE.md")
	c.assertRefused("uncommitted changes: GUIDE.md; fix: commit and push them, or discard them")
}

func TestAnUntrackedFileRefuses(t *testing.T) {
	c := newClone(t)
	c.Write("notes/todo.txt", "todo\n")
	c.assertRefused("untracked files: notes/todo.txt; fix: commit and push them, ignore them, or delete them")
}

func TestAStashRefuses(t *testing.T) {
	c := newClone(t)
	c.Write("README.md", "# Stashed\n")
	c.gitAs("stash", "-q")
	c.assertRefused("1 stash; fix: apply, commit and push them, or drop them with git stash drop")
}

func TestAnUnpushedCommitRefusesNamingItsBranch(t *testing.T) {
	c := newClone(t)
	c.commit("a.txt", "a\n")
	c.assertRefused("commits on no remote-tracking ref, on main; fix: push them to a remote")
}

func TestAnUnpushedCommitOnAnotherBranchRefuses(t *testing.T) {
	c := newClone(t)
	c.Git("switch", "-q", "-c", "feature")
	c.commit("a.txt", "a\n")
	c.Git("switch", "-q", "main")
	c.assertRefused("commits on no remote-tracking ref, on feature; fix: push them to a remote")
}

func TestAnUnpushedCommitOnADetachedHeadRefuses(t *testing.T) {
	c := newClone(t)
	c.Git("switch", "-q", "--detach")
	c.commit("a.txt", "a\n")
	c.assertRefused("commits on no remote-tracking ref, on HEAD; fix: push them to a remote")
}

func TestTheFetchFindsCommitsPushedFromElsewhere(t *testing.T) {
	c := newClone(t)
	other := filepath.Join(c.Parent, "other")
	c.Git("clone", "-q", c.remote, other)
	c.gitAs("-C", other, "commit", "-q", "--allow-empty", "-m", "Elsewhere")
	c.Git("-C", other, "push", "-q", "origin", "main")
	c.Git("fetch", "-q", c.remote, "main:feature")
	c.assertPasses()
}

func TestTheFetchPrunesARemoteBranchDeletedElsewhere(t *testing.T) {
	c := newClone(t)
	c.Git("switch", "-q", "-c", "feature")
	c.commit("a.txt", "a\n")
	c.Git("push", "-q", "-u", "origin", "feature")
	c.Git("switch", "-q", "main")
	c.Git("-C", c.remote, "branch", "-q", "-D", "feature")
	c.assertRefused("commits on no remote-tracking ref, on feature; fix: push them to a remote")
}

func TestALinkedWorktreeRefuses(t *testing.T) {
	c := newClone(t)
	worktree := filepath.Join(c.Parent, "linked")
	c.Git("worktree", "add", "-q", "--detach", worktree)
	resolved, err := filepath.EvalSymlinks(worktree)
	if err != nil {
		t.Fatal(err)
	}
	c.assertRefused("linked worktrees: " + resolved +
		"; fix: push their work, then remove each with git worktree remove")
}

func TestALocalTagMissingFromTheRemoteRefuses(t *testing.T) {
	c := newClone(t)
	c.gitAs("tag", "v1")
	c.assertRefused("local tags missing from the remote: v1; " +
		"fix: push each with git push <remote> <tag>, or delete it with git tag -d <tag>")
}

func TestATagThatDiffersFromTheRemotesRefuses(t *testing.T) {
	c := newClone(t)
	c.gitAs("tag", "v1")
	c.Git("push", "-q", "origin", "v1")
	c.gitAs("tag", "-f", "-a", "-m", "Moved", "v1")
	c.assertRefused("local tags missing from the remote: v1; " +
		"fix: push each with git push <remote> <tag>, or delete it with git tag -d <tag>")
}

func TestAPushedTagPasses(t *testing.T) {
	c := newClone(t)
	c.gitAs("tag", "-a", "-m", "One", "v1")
	c.Git("push", "-q", "origin", "v1")
	c.assertPasses()
}

func TestNoRemoteRefuses(t *testing.T) {
	c := newCloneWithoutRemote(t)
	c.AssertResult(c.command(), 1, c.dryRun(), noCoordinator,
		"refused: commits on no remote-tracking ref, on main; fix: push them to a remote",
		"refused: no remote; fix: add a remote and push",
		c.Root+" fails 2 checks")
}

func TestEveryRefusalThatAppliesIsReported(t *testing.T) {
	c := newClone(t)
	c.Write("README.md", "# Stashed\n")
	c.gitAs("stash", "-q")
	c.commit("a.txt", "a\n")
	c.gitAs("tag", "v1")
	c.Write("a.txt", "changed\n")
	c.Write("b.txt", "b\n")
	c.AssertResult(c.command(), 1, c.dryRun(), noCoordinator,
		"refused: uncommitted changes: a.txt; fix: commit and push them, or discard them",
		"refused: untracked files: b.txt; fix: commit and push them, ignore them, or delete them",
		"refused: 1 stash; fix: apply, commit and push them, or drop them with git stash drop",
		"refused: commits on no remote-tracking ref, on main; fix: push them to a remote",
		"refused: local tags missing from the remote: v1; "+
			"fix: push each with git push <remote> <tag>, or delete it with git tag -d <tag>",
		c.Root+" fails 5 checks")
}

func TestIgnoredFilesAreListedAndDoNotRefuse(t *testing.T) {
	c := newClone(t)
	c.commit(".gitignore", "build/\n*.log\n")
	c.Git("push", "-q")
	c.Write("build/out/bin", "binary\n")
	c.Write("run.log", "log\n")
	c.assertPasses("ignored: build/", "ignored: run.log")
}

func TestIgnoredFilesAreListedAfterTheRefusals(t *testing.T) {
	c := newClone(t)
	c.commit(".gitignore", "*.log\n")
	c.Write("run.log", "log\n")
	c.AssertResult(c.command(), 1, c.dryRun(), noCoordinator,
		"refused: commits on no remote-tracking ref, on main; fix: push them to a remote",
		"ignored: run.log", c.Root+" fails 1 check")
}

func TestADirectoryThatIsNotACloneFails(t *testing.T) {
	c := newClone(t)
	for _, dir := range []string{t.TempDir(), filepath.Join(c.Root, "sub"), filepath.Join(c.Parent, "missing")} {
		c.Write("sub/file.txt", "x\n")
		code, _, stderr := run(dir, category, c.archiveDir())
		want := "archive-clone: " + dir + " is not a clone's top-level directory; pass the directory of a git clone\n"
		if code != 1 || stderr != want {
			t.Errorf("%s: got (%d, %q), want (1, %q)", dir, code, stderr, want)
		}
	}
}

func TestALinkedWorktreeIsNotAClone(t *testing.T) {
	c := newClone(t)
	worktree := filepath.Join(c.Parent, "linked")
	c.Git("worktree", "add", "-q", "--detach", worktree)
	code, _, stderr := run(worktree, category, c.archiveDir())
	want := "archive-clone: " + worktree + " is a linked worktree; pass the main clone's directory\n"
	if code != 1 || stderr != want {
		t.Errorf("got (%d, %q), want (1, %q)", code, stderr, want)
	}
}

func TestArgumentErrorsExitTwoWithTheUsage(t *testing.T) {
	const usage = "usage: archive-clone [--apply] [--keep-ignored] [--summary <text>] [--workspace <dir>] <repo> <category> [<archive>]\n"
	for _, tc := range []struct {
		args   []string
		reason string
	}{
		{nil, "missing <repo> or <category>"},
		{[]string{"repo"}, "missing <repo> or <category>"},
		{[]string{"--apply", "repo"}, "missing <repo> or <category>"},
		{[]string{"repo", ""}, `category "" has an empty segment`},
		{[]string{"repo", "a//b"}, `category "a//b" has an empty segment`},
		{[]string{"repo", "a/"}, `category "a/" has an empty segment`},
		{[]string{"repo", "a/b/c/d/e"}, `category "a/b/c/d/e" has 5 segments; use one to 4`},
		{[]string{"repo", "a", "archive", "extra"}, "unexpected argument extra"},
		{[]string{"--keep", "repo", "a"}, "unknown flag --keep"},
		{[]string{"repo", "a", "--summary"}, "--summary needs a value"},
		{[]string{"--summary", " ", "repo", "a"}, "--summary is empty"},
		{[]string{"--summary=", "repo", "a"}, "--summary is empty"},
		{[]string{"repo", "a", "--workspace"}, "--workspace needs a value"},
	} {
		code, stdout, stderr := run(tc.args...)
		want := "archive-clone: " + tc.reason + "\n" + usage
		if code != 2 || stdout != "" || stderr != want {
			t.Errorf("%q: got (%d, %q, %q), want (2, \"\", %q)", tc.args, code, stdout, stderr, want)
		}
	}
}

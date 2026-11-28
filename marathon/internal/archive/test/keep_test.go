package archive_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func (c clone) stashDir() string {
	return c.archivePath(filepath.Join(".stash", "tools", "go", "repo"))
}

func (c clone) ignore(patterns string) {
	c.t.Helper()
	c.commit(".gitignore", patterns)
	c.Git("push", "-q")
}

func (c clone) symlink(target, rel string) {
	c.t.Helper()
	if err := os.Symlink(target, filepath.Join(c.Root, rel)); err != nil {
		c.t.Fatal(err)
	}
}

func (c clone) keepIgnored() {
	c.t.Helper()
	code, lines, stderr := c.Run(c.command("--apply", "--keep-ignored"))
	if code != 0 || stderr != "" {
		c.t.Fatalf("got (%d, %q, %q), want exit 0", code, lines, stderr)
	}
}

func (c clone) stashed() []string {
	c.t.Helper()
	var paths []string
	err := filepath.WalkDir(c.stashDir(), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(c.stashDir(), path)
		paths = append(paths, filepath.ToSlash(rel))
		return err
	})
	if err != nil {
		c.t.Fatal(err)
	}
	return paths
}

func (c clone) assertStashed(want ...string) {
	c.t.Helper()
	if got := c.stashed(); !slices.Equal(got, want) {
		c.t.Errorf("stashed: got %q, want %q", got, want)
	}
}

func (c clone) assertNoStash() {
	c.t.Helper()
	if _, err := os.Lstat(c.archivePath(".stash")); !errors.Is(err, fs.ErrNotExist) {
		c.t.Errorf("the archive holds a stash: %v", err)
	}
}

func TestKeepIgnoredLeavesOutEachExcludedDirectoryAtAnyDepth(t *testing.T) {
	c := newClone(t)
	c.ignore("build/\n*.o\nnode_modules/\n")
	for _, rel := range []string{
		"build/app.o", "build/bin", "build/x/node_modules/m.js", "build/x/bin/tool",
		"build/x/y/dist/d.js", "build/x/y/z/.build/b", "node_modules/top.js",
		"src/bin/main.o", "src/dist/lib.o", "src/.build/cache.o", "src/keep.o",
	} {
		c.Write(rel, rel+"\n")
	}
	c.keepIgnored()
	c.assertStashed("build/app.o", "build/bin", "src/keep.o")
}

func TestKeepIgnoredCopiesAFullyIgnoredDirectoryKeepingPathsAndModes(t *testing.T) {
	c := newClone(t)
	c.ignore("cache/\n")
	c.Write("cache/run.sh", "#!/bin/sh\n")
	c.Write("cache/deep/secret", "secret\n")
	for rel, mode := range map[string]fs.FileMode{"cache/run.sh": 0o755, "cache/deep/secret": 0o600} {
		if err := os.Chmod(filepath.Join(c.Root, rel), mode); err != nil {
			t.Fatal(err)
		}
	}
	c.keepIgnored()
	c.assertStashed("cache/deep/secret", "cache/run.sh")
	for rel, mode := range map[string]fs.FileMode{"cache/run.sh": 0o755, "cache/deep/secret": 0o600} {
		path := filepath.Join(c.stashDir(), rel)
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			t.Errorf("%s: mode %v, want %v", rel, info.Mode().Perm(), mode)
		}
		if data, err := os.ReadFile(path); err != nil || len(data) == 0 {
			t.Errorf("%s: got %q, %v", rel, data, err)
		}
	}
}

func TestKeepIgnoredNeverCopiesGit(t *testing.T) {
	c := newClone(t)
	c.ignore("vendor/\n")
	c.Write("vendor/lib/lib.go", "package lib\n")
	c.Git("init", "-q", filepath.Join(c.Root, "vendor", "lib"))
	c.Write("vendor/linked/.git", "gitdir: elsewhere\n")
	c.Write("vendor/linked/file.txt", "file\n")
	c.keepIgnored()
	c.assertStashed("vendor/lib/lib.go", "vendor/linked/file.txt")
}

func TestKeepIgnoredCopiesSymlinksAsLinks(t *testing.T) {
	c := newClone(t)
	c.ignore("links/\n")
	c.Write("links/dir/inside.txt", "inside\n")
	c.symlink("../README.md", "links/readme")
	c.symlink("dir", "links/dirlink")
	c.keepIgnored()
	c.assertStashed("links/dir/inside.txt", "links/dirlink", "links/readme")
	for rel, want := range map[string]string{"links/readme": "../README.md", "links/dirlink": "dir"} {
		path := filepath.Join(c.stashDir(), rel)
		info, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode()&fs.ModeSymlink == 0 {
			t.Errorf("%s is not a symlink: %v", rel, info.Mode())
			continue
		}
		if got, err := os.Readlink(path); err != nil || got != want {
			t.Errorf("%s: links to %q, %v; want %q", rel, got, err, want)
		}
	}
}

func TestKeepIgnoredDryRunListsTheCopyAndCopiesNothing(t *testing.T) {
	c := newClone(t)
	c.ignore("build/\n*.log\n")
	c.Write("build/a.o", "a\n")
	c.Write("build/sub/b.o", "b\n")
	c.Write("build/bin/tool", "tool\n")
	c.Write("run.log", "log\n")
	c.Write("one/x.log", "x\n")
	plan := c.newArchivePlan()
	last := len(plan) - 3
	want := slices.Concat(
		[]string{c.dryRun(), noCoordinator, "ignored: build/", "ignored: one/", "ignored: run.log", c.passes()},
		plan[:last],
		[]string{
			"would copy 4 ignored files to " + c.stashDir(),
			"  build/ (2 files)",
			"  one/ (1 file)",
			"  run.log",
		},
		plan[last:])
	c.AssertResult(c.command("--keep-ignored"), 0, want...)
	c.assertCloneKept()
	if _, err := os.Stat(c.archiveDir()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("the dry run created the archive: %v", err)
	}
}

func TestKeepIgnoredCopiesBeforeTheCommitAndCommitsNoStashPath(t *testing.T) {
	c := newClone(t)
	c.initArchive(map[string]string{".gitignore": ".stash/\n", "tools.md": "# tools\n"})
	c.ignore("*.log\n")
	c.Write("run.log", "log\n")
	c.AssertResult(c.command("--apply", "--keep-ignored"), 0, c.applied(), noCoordinator, "ignored: run.log", c.passes(),
		"changed "+c.archivePath("tools.md"),
		"  2 +",
		"  3 + ## go",
		"  4 +",
		"  5 + "+c.entry(),
		"copied 1 ignored file to "+c.stashDir(),
		"  run.log",
		"committed tools.md in "+c.archiveDir()+": Archive repo as "+category,
		"warning: "+c.archiveDir()+" has no remote; the record lives only on this disk",
		"removed "+c.Root)
	c.assertStashed("run.log")
	if got := c.gitOutput(c.archiveDir(), "status", "--porcelain", "--untracked-files=all"); got != "" {
		t.Errorf("archive status: got %q, want it clean", got)
	}
	if got := c.gitOutput(c.archiveDir(), "show", "--name-only", "--format=", "HEAD"); got != "tools.md" {
		t.Errorf("the archive's commit holds %q, want tools.md", got)
	}
	c.assertCloneGone()
}

func TestKeepIgnoredIntoANewArchiveLeavesItClean(t *testing.T) {
	c := newClone(t)
	c.ignore("*.log\n")
	c.Write("run.log", "log\n")
	c.keepIgnored()
	c.assertStashed("run.log")
	if got := c.gitOutput(c.archiveDir(), "status", "--porcelain", "--untracked-files=all"); got != "" {
		t.Errorf("archive status: got %q, want it clean", got)
	}
	if got := c.gitOutput(c.archiveDir(), "ls-tree", "-r", "--name-only", "HEAD"); got != ".gitignore\ntools.md" {
		t.Errorf("the archive's commit holds %q", got)
	}
}

func TestKeepIgnoredRefusesAnExistingStash(t *testing.T) {
	c := newClone(t)
	c.initArchive(map[string]string{".gitignore": ".stash/\n"})
	c.WriteBeside("archive/.stash/tools/go/repo/old.log", "old\n")
	c.ignore("*.log\n")
	c.Write("run.log", "log\n")
	c.AssertResult(c.command("--apply", "--keep-ignored"), 1, c.applied(), noCoordinator,
		"refused: the stash "+c.stashDir()+" already exists; fix: move or delete it",
		"ignored: run.log", c.Root+" fails 1 check")
	c.assertStashed("old.log")
	c.assertCloneKept()
}

func TestKeepIgnoredRefusesAnArchiveThatDoesNotIgnoreTheStash(t *testing.T) {
	for _, files := range []map[string]string{
		{"tools.md": "# tools\n"},
		{".gitignore": ".stashed/\n"},
	} {
		c := newClone(t)
		c.initArchive(files)
		c.AssertResult(c.command("--apply", "--keep-ignored"), 1, c.applied(), noCoordinator,
			"refused: the archive's .gitignore does not list .stash/, so the kept files could be committed; "+
				"fix: add .stash/ to "+c.archivePath(".gitignore")+" and commit it",
			c.Root+" fails 1 check")
		c.assertNoStash()
		c.assertCloneKept()
	}
}

func TestWithoutKeepIgnoredNothingIsStashed(t *testing.T) {
	c := newClone(t)
	c.initArchive(map[string]string{"tools.md": "# tools\n"})
	c.ignore("*.log\n")
	c.Write("run.log", "log\n")
	code, lines, stderr := c.Run(c.command("--apply"))
	if code != 0 || stderr != "" || !slices.Contains(lines, "ignored: run.log") {
		t.Fatalf("got (%d, %q, %q)", code, lines, stderr)
	}
	c.assertNoStash()
	c.assertCloneGone()
}

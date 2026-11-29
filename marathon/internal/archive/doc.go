// Package archive records a local clone in an archive repository and removes
// it: archive-clone [--apply] [--keep-ignored] [--summary <text>] [--workspace
// <dir>] <repo> <category> [<archive>].
//
// <repo> is a clone's top-level directory, not a linked worktree. <category>
// is one to four '/'-separated non-empty segments. <archive> defaults to
// ~/.marathon/archive, a git repository of its own. Without --apply the run is
// a dry run: it prints what it would do and changes nothing.
//
// After git fetch --all --prune in the clone, the run refuses a clone that has
// uncommitted changes, staged or unstaged; untracked files; stashes; commits
// on no remote-tracking ref, named by the local branches, or HEAD when
// detached, that hold them; linked worktrees; local tags that no remote holds
// with the same name and object; or no remote. It also refuses an archive that
// is not a git repository's top-level directory, has uncommitted changes, or
// is on a detached HEAD; an entry with no summary; and an entry that would
// take its category file past 2,000 lines, naming the second-level heading to
// move into a file of its own. With --keep-ignored it also refuses an archive
// whose .gitignore doesn't list .stash/, and a stash directory that already
// exists. It prints every refusal that applies, each naming its fix, then
// lists the clone's ignored files, which don't refuse it, and the verdict.
//
// The entry goes in the archive file named for the category's first segment,
// under nested headings at levels two to four for the rest, each matched
// without regard to case and inserted in sorted order. It links the clone's
// directory name to its remote and gives the archive date, the clone's path,
// and the summary: --summary, or else the remote's description. A passing
// run then prints, or with --apply takes, its steps in order: create a
// missing archive with git init and a .gitignore that lists .stash/, with
// every line it adds; write the entry, with every line it adds; with
// --keep-ignored, copy the clone's ignored files into the archive's ignored
// .stash/<category>/<repo>/, listing each ignored file or each ignored
// directory with its file count; commit only the archive's files; push the
// archive when it has a remote, or else warn that the record lives only on
// this disk; and remove the clone. A failed push stops before the removal.
// When the deepest heading already holds an entry linking the same remote,
// as after a failed push, the run says the archive already records it,
// writes and commits no entry, and goes on to the push, the removal and the
// catalog.
//
// The workspace coordinator is --workspace, or else the directory the clone's
// [project] coordinator key names in its .claude/marathon.toml, read as
// lint-references reads it. A directory named either way that isn't a
// coordinator is refused; with neither, the run says so in one line and skips the catalog. When the
// clone's remote is catalogued in the coordinator's references.toml, the run
// refuses while the repository's key is a workspace member, naming each list
// that holds it. Otherwise, after removing the clone, it sets archived = true
// in the key's references.toml table, deletes its references.local.toml
// line, and deletes its [workspace.paths] entry, listing each file and line;
// it commits none of these edits. A failed push leaves the catalog as it is.
//
// The copy keeps relative paths and file modes, copies symlinks as links, and
// leaves out .git and every node_modules/, bin/, dist/ and .build/ directory.
// Without --keep-ignored, the ignored files go with the clone.
//
// The package exports:
//
//   - [Archiver], which runs archive-clone with a replaceable description
//     lookup and clock
//   - [Run], which runs archive-clone with gh repo view and the current time
package archive

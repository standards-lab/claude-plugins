// Package archive checks a local clone before archive-clone records and
// removes it: archive-clone [--apply] <repo> <category> [<archive>].
//
// <repo> is a clone's top-level directory, not a linked worktree. <category>
// is one to four '/'-separated non-empty segments. <archive> defaults to
// ~/.marathon/archive. Without --apply the run is a dry run and changes
// nothing; with --apply it changes nothing yet either.
//
// After git fetch --all --prune in the clone, the run refuses a clone that has
// uncommitted changes, staged or unstaged; untracked files; stashes; commits
// on no remote-tracking ref, named by the local branches, or HEAD when
// detached, that hold them; linked worktrees; local tags that no remote holds
// with the same name and object; or no remote. It prints every refusal that
// applies, each naming its fix, then lists the clone's ignored files, which
// don't refuse it, and ends with the verdict.
//
// The package exports:
//
//   - [Run], which checks a clone and returns the command's exit status
package archive

// Command archive-clone records a local clone in an archive repository and
// removes it: archive-clone [--apply] [--keep-ignored] [--summary <text>]
// [--workspace <dir>] <repo> <category> [<archive>]. It prints every refusal,
// the clone's ignored files, and each step, including the edits to the
// workspace coordinator's catalog, and it changes nothing without --apply. It
// exits 1 if the clone is refused or a step fails, and 2 on a usage error. The
// archive package holds the logic.
package main

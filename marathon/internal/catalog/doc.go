// Package catalog reads and edits a workspace coordinator's catalog of
// repositories.
//
// A coordinator is a directory whose .claude/marathon.toml has [workspace]
// role = "coordinator". Its references.toml catalogs each repository in a
// [repos.<key>] table with the repository's remote; its [standards.*] tables
// have none. Its gitignored references.local.toml maps keys to local paths in
// a [repos] table, and its .claude/marathon.toml may map them in
// [workspace.paths]. A repository is a workspace member while its key is in
// the [workspace] order, which nests arrays of keys, or in the root or repos
// of any goal file under roadmap/, at any depth.
//
// A remote matches a catalog entry's after both drop their scheme, user, and
// .git suffix, so an ssh and an https URL of one repository match. Every edit
// changes one line and keeps every other byte, including comments, key
// order, and alignment; the TOML parser reads the files but never writes
// them.
//
// The package exports:
//
//   - [Coordinator], a coordinator's directory, whose methods look a remote
//     up, list a key's memberships, and make the three edits: mark an entry
//     archived, drop its local path, and drop its [workspace.paths] entry
//   - [Open], which opens a directory as a Coordinator
//   - [ErrNotCoordinator], the error Open wraps for a directory that isn't one
//   - [Edit], a one-line change to a file, which applies itself
package catalog

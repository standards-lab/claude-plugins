# goal · harness.layout

- **State:** building
- **Task:** archive
- **Branch:** archive

## Tasks

1. [x] lint-references
2. [x] standards
3. [x] marathon-layout
4. [ ] archive
5. [ ] templates
6. [ ] capstones
7. [ ] core
8. [ ] docproc
9. [ ] libraries
10. [ ] go-ai
11. [ ] messaging
12. [ ] docinfer
13. [ ] web
14. [ ] webappgen
15. [ ] service
16. [ ] tools

## Task brief · archive

**Problem**

Clones pile up on this machine. Spikes archived on GitHub still sit on disk and are still mapped
in the catalog's local paths. An ad-hoc archive directory records nothing about what it holds.
Deleting a clone by hand risks losing work that exists only on this disk, and leaves no record of
what the repository was or where it lived. The goal's one marathon release is also due, and it
carries the Unreleased work of lint-references and marathon-layout.

**Behaviors**
1. `archive-clone <repo> <category> [<archive>]` is a marathon tool on a session's PATH beside
   the others, built, shimmed, cross-built and released with them. `<repo>` is a clone's
   directory. `<category>` is one to four `/`-separated segments. `<archive>` defaults to
   `~/.marathon/archive`. Several archives can exist side by side, each its own git repository,
   such as a work archive and a personal one.
2. By default it runs as a dry run: it prints every refusal, then every file and line it would
   create, change or delete, every commit and push, and the removal, and changes nothing.
   `--apply` makes it act.
3. After `git fetch --all --prune`, it refuses a clone that has uncommitted changes, untracked
   files, stashes, commits on no remote-tracking ref, linked worktrees, local tags missing from
   the remote, or no remote (fix: add a remote and push). It reports every refusal that applies,
   and each message names its fix.
4. It lists the clone's ignored files and proceeds. With `--keep-ignored` it copies them into the
   archive's ignored `.stash/<category>/<repo>/`, leaving out `node_modules/`, `bin/`, `dist/` and
   `.build/`. The dry run lists what it would copy.
5. The archive holds one markdown file per top-level category segment. The remaining segments
   become nested headings inside it, at levels two to four. Files and headings match without
   regard to case, and new ones are inserted in sorted order. It writes no `index.md`.
6. Every entry has one shape: the name linked to its remote, the archive date, the former local
   path, and a one-line summary, sorted by name under its deepest heading. The summary comes from
   `--summary "<text>"`, or else from the remote's description that `gh repo view` reports. With
   neither, the command refuses and asks for `--summary`. The entry names no workspace.
7. It refuses an entry that would take a category file past 2,000 lines, and names the
   second-level heading to move into its own file.
8. When the archive doesn't exist, `--apply` creates it with `git init` and an ignore file that
   lists `.stash/`. The dry run says it would.
9. With `--apply`, the steps run in order: every check passes, the entry is written and
   committed, the archive is pushed when it has a remote, and the clone is removed. A failed push
   stops before the removal. With no remote, the archive commits locally, and the output warns
   that the record lives only on this disk.
10. It finds the coordinator from the clone's `[project] coordinator` key, or else from
    `--workspace <dir>`. A clone whose remote URL matches a `references.toml` entry is catalogued.
    For a catalogued clone, the command:
    - refuses while the repository is in `[workspace] order` or any roadmap goal's `root` or
      `repos`, and names where it is listed;
    - sets `archived = true`, deletes its `references.local.toml` line, and deletes its
      `[workspace.paths]` entry, each as a line-level edit that keeps comments and order;
    - writes those edits but never commits them, and names each changed file.

    With no coordinator, it skips the catalog and the member refusal, and the dry run says so.
11. It touches no remote except to push the archive and read the description, and it never
    archives a GitHub repository.
12. The catalog logic sits in its own package, apart from the archive logic.
13. marathon releases as 0.25.0. Every place that states the plugin's version says 0.25.0, the
    CHANGELOG's Unreleased section gains an `archive-clone` Added entry and becomes `v0.25.0`, and
    the plugin README lists the tool.

**Test seams**
- The tool's `Run(args, stdout, stderr)`, run against temporary repositories with bare remotes:
  each refusal, the dry-run output, the archive's files and commits, the stop after a failed
  push, `--keep-ignored`, and the catalog edits against a temporary coordinator.
- The release cross-build test, which counts five commands.
- The consistency script, plus a read of the README and CHANGELOG for coherence.

**Slices**
1. **The tool and its refusals.** Arguments, fetch, every refusal and the ignored-file list in a
   dry run, the shim, and five commands in the build and cross-build. Done when the refusal tests
   and the check pass.
2. **The archive's record.** The dry run shows the entry. `--apply` creates a missing archive,
   writes the entry under sorted headings, enforces the 2,000-line cap, commits, pushes and
   removes the clone in that order, and requires a summary. Done when the record tests, the
   failed-push test and the check pass.
3. **Keeping ignored files.** `--keep-ignored` copies into `.stash/` with the exclusions. Done
   when its tests and the check pass.
4. **The catalog.** Its own package finds the coordinator, matches the remote, refuses workspace
   members, and makes the three uncommitted line-level edits. Done when its tests against a
   temporary coordinator and the check pass.
5. **The release.** The README row, the CHANGELOG cut to `v0.25.0`, and every version string at
   0.25.0. Done when the check passes and the CHANGELOG reads coherently.

**Out of scope**

Archiving GitHub remotes (`intake` does that for spikes). Archiving the clones already on disk.
Dropping claude-plugins' `.claude/briefs/` ignore line. Committing or publishing the catalog
edits. Bundles for clones with no remote. Rewriting this task's roadmap summary, which is a
coordinator pending edit.

**Door**

One-way for the pushed `marathon/v0.25.0` tag, which reaches every installed consumer. The tool
is two-way until the tag is pushed. Each archive it writes afterwards is the architect's own
repository.

**Release**

`marathon/v0.25.0`

## Progress

slices 0/5 committed · standards — · spec — · editor —

## Decisions

- plan: rejected `_agent/` for the agent area: Go and the web tools treat both alike, and only the
  dot form is hidden, as `.claude/`, `.state/` and `.build/` are.
- plan: an existing `.state/` becomes the ignored `.agent/state/`.
- plan: building the Go `examples/` modules and the web examples is the `examples` backlog goal,
  not this goal's.
- plan: each migration takes its repositories' currency; go-web-service adapts go-core v0.13's
  `EventKind.Raise` at its 12 calls. Only the templates and claude-plugins release; library and
  web moves ride their next feature release.
- plan: `capstones` runs while the architect pauses the capstone goals.
- lint-references: marathon releases once, at `archive`, after the goal's plugin tasks;
  lint-references and marathon-layout leave Unreleased entries.
- standards: this goal's architecture pages run ahead of the code: its criteria commit every
  repository to the layout, and each migration's standards review checks against the pages.
  Rejected writing them after `tools`: every migration would be reviewed against pages that
  forbid it.
- marathon-layout: no layout lint during the migrations; review holds the layout.
- archive: `archive-clone <repo> <category> [<archive>]` is a Go tool in marathon's module; its
  catalog logic is its own package, the first piece `v1.harness.references` takes over. Rejected a
  prose skill command and a separate extension plugin.
- archive: an archive is its own git repository (default `~/.marathon/archive`), several coexist so
  ownership stays apart, and an archive knows nothing of any workspace. Rejected the coordinator
  and per-parent `index.md` files.
- archive: one file per top-level category, up to three more segments as sorted headings, no
  index, a 2,000-line cap per file.
- archive: local clones only; archiving remotes stays with `intake`. No backfill.
- archive: held claude-plugins' `.claude/briefs/` ignore line until the first claude-plugins
  session on an installed marathon 0.25.0, which drops it: 0.24.1 still writes `.claude/briefs/`.

## Pending edits

- coordinator · roadmap/harness.layout.toml: drop "Releases marathon." from the
  lint-references and marathon-layout summaries; `archive` keeps the goal's one marathon release.
- coordinator · roadmap/harness.layout.toml: end the goal's summary with "The architecture's
  agent-separation principle and the Go and Web Elemental standards state the layout." in place
  of "The goal record's Decisions hold the layout."
- coordinator · roadmap/harness.layout.toml: task `web`'s summary adds that a package's `demo/`
  becomes `examples/` (web-components and web-foundation have a `demo/`).
- coordinator · roadmap/harness.layout.toml: add task `architecture` (the architecture repository
  takes the layout: ignore lines, `mise.agent.toml`, settings `env`; repos = ["architecture"])
  after `archive` in `order`; the record's Tasks gains it at the same position.
- coordinator · roadmap/harness.layout.toml: rewrite `[tasks.archive]`'s summary to the
  `archive-clone` design, and in the goal summary replace "`archive` into an `index.md`" with
  "`archive-clone` into a sharded archive repository".
- coordinator · roadmap: a backlog goal for a layout lint, after `tools`: the ignore lines,
  `mise.agent.toml`, the settings `env`, and Go test placement.

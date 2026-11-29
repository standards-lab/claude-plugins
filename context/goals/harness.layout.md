# goal · harness.layout

- **State:** idle
- **Task:** none
- **Branch:** none

## Tasks

1. [x] lint-references
2. [x] standards
3. [x] marathon-layout
4. [x] archive
5. [x] templates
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

## Decisions

- plan: building the Go `examples/` modules and the web examples is the `examples` backlog goal,
  not this goal's.
- plan: each migration takes its repositories' currency. Only the templates release; library and
  web moves ride their next feature release.
- standards: this goal's architecture pages run ahead of the code: its criteria commit every
  repository to the layout, and each migration's standards review checks against the pages.
  Rejected writing them after `tools`: every migration would be reviewed against pages that
  forbid it.
- marathon-layout: no layout lint during the migrations; review holds the layout.
- archive: held claude-plugins' `.claude/briefs/` ignore line until the first claude-plugins
  session on an installed marathon 0.25.0, which drops it: 0.24.1 still writes `.claude/briefs/`.
- templates: a `gonew` template's tasks are all one-line inline tasks running step scripts
  through `bash`, with the agent tasks inline in the `agent` profile's configuration, because
  `gonew` drops executable bits and mise skips a file task that isn't executable. Rejected: file
  tasks with a mise `postinstall` chmod hook, which writes to the tree on every install and is
  untested under mise-action. webappgen's starter templates follow the same rule if their copy
  also drops the bits.
- templates: a template's generated subtree ships its own Claude settings holding only
  `MISE_ENV=agent` in `env`.
- templates: a repository no active goal is rooted in swaps the `.claude/briefs/` ignore line for
  `.agent/state/` when it takes the layout. claude-plugins keeps its hold.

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
- coordinator · roadmap/harness.layout.toml: in the goal summary, replace "`archive` into an
  `index.md`" with "`archive-clone` into archive repositories of their own", and replace
  `[tasks.archive]`'s summary with: "`archive-clone <repo> <category> [<archive>]` records a
  local clone in an archive git repository, `~/.marathon/archive` by default, and removes the
  clone. Each top-level category is one markdown file of at most 2,000 lines. It refuses a clone
  with uncommitted changes, untracked files, stashes, commits on no remote-tracking ref, linked
  worktrees, local tags the remote lacks, or no remote. It changes nothing unless given
  `--apply`, and `--keep-ignored` keeps the clone's ignored files in the archive. For a
  catalogued repository it sets `archived = true` and drops its local paths, leaving those edits
  uncommitted. Releases marathon."
- coordinator · roadmap/v1.harness.toml: in `[tasks.references]`'s summary, replace
  "`harness.layout`'s `archive` command, which updates the catalog, its first piece" with
  "marathon's `catalog` package, which `archive-clone` edits the catalog through, its first
  piece".
- coordinator · roadmap: a backlog goal for a layout lint, after `tools`: the ignore lines,
  `mise.agent.toml`, the settings `env`, and Go test placement.
- architecture · `principles/agent-separation.md`, "Tasks and the agent profile": a template
  copied by `gonew` defines its agent tasks as one-line inline tasks in the `agent` profile's
  configuration and runs its step scripts through `bash`, because `gonew` drops executable bits
  and mise skips a file task that isn't executable.
- coordinator · roadmap/template-upgrade-action-pins.toml: create a backlog goal for a bug: the
  Go templates' `upgrade` task (`scripts/upgrade.sh`) doesn't move the workflows' action pins,
  though `release-and-ci.md`, "Currency and upgrade", says `mise run upgrade` does
  (repos = ["go-web-sdk-template", "go-cli-sdk-template"]); roadmap/index.toml: add it to
  `backlog`.

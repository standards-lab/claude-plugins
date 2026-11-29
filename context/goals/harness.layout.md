# goal · harness.layout

- **State:** building
- **Task:** libraries
- **Branch:** libraries

## Tasks

1. [x] lint-references
2. [x] standards
3. [x] marathon-layout
4. [x] archive
5. [x] templates
6. [x] architecture
7. [x] capstones
8. [x] core
9. [x] docproc
10. [ ] libraries
11. [ ] go-ai
12. [ ] messaging
13. [ ] docinfer
14. [ ] web
15. [ ] webappgen
16. [ ] service
17. [ ] tools

## Task brief · libraries

**Problem**

go-database, go-observability, go-storage, go-cli-sdk and go-web-sdk mix what a person reads with
what an agent uses:
- The check's parts and every multi-line task sit inline in the configuration a person sees.
- There is no agent profile or `MISE_ENV=agent`, and the ignore lines name `.claude/briefs/`.
- Every unit test sits beside its source.

On currency:
- go-observability, go-storage and go-cli-sdk run currency scripts whose `upgrade` moves no action
  pins and honors no holds.
- All five trail on marathon and mise-action, four on go-core, and go-storage on its S3 SDK and
  SeaweedFS.

The architecture pages require the layout, and this task's review checks against them.

**Behaviors**
1. In each repository the ignore lines list `.agent/state/` in place of `.claude/briefs/`, and
   still list `bin/` and `mise.local.toml`.
2. The Claude settings set `MISE_ENV=agent` in `env`. The agent profile includes the human and
   agent task directories, and no other mise profile ships.
3. Without `MISE_ENV`, `mise tasks` lists only a person's tasks:
   - go-database: `check`, `currency`, `upgrade`, `fmt`, `tidy`, `integration`, `acceptance`,
     `db:up`, `db:down`.
   - go-storage: `check`, `currency`, `upgrade`, `fmt`, `tidy`, `up`, `down`, `acceptance`,
     `acceptance:s3`, `acceptance:azureblob`.
   - go-observability, go-cli-sdk and go-web-sdk: `check`, `currency`, `upgrade`, `fmt`, `tidy`.

   With `MISE_ENV=agent`, each adds `check:go`, `check:lints`, `test`, `vet` and `lint`. No
   repository keeps `build`, since none ships a command.
4. Every multi-line task is a file task; one-line tasks stay inline.
5. The check runs step scripts: the Go gates per module, then lint-context and lint-references,
   which both run even when one fails. go-database's Go step vets, fixes and lints with
   `-tags integration`.
6. `mise run check` exits 0 and leaves `git status` clean.
7. `currency` and `upgrade` run the shared currency script, unchanged, in its report and upgrade
   modes. `upgrade` moves action pins, image tags and Dockerfile pins, skipping a held one.
   go-web-sdk's `currency` also runs a separate draft-revision script that reports when a later
   resumable-upload draft exists, and exits non-zero then; `upgrade` doesn't run it.
8. `mise run currency` exits 0, or reports only held items, in every repository.
9. In every module, each package's tests sit in its `test/` directory as an external test
   package, with fixtures in `test/testdata/`:
   - The root package's tests go in the root `test/`.
   - Helper packages and the tagged and environment-gated suites are included.
   - Test names are unchanged, with and without `-tags integration`.
10. The only `export_test.go` files are go-database's `admin` probe and clock hooks and `sweep`
    clock hooks (`SetClock`, `Handle`). Only the tests that use a hook sit beside them, and the
    fixtures both of a package's test packages share sit in a module-internal package.
11. `mise run acceptance` in go-database and go-storage runs every live test from its new place.
12. CI runs the check, never under `MISE_ENV=agent`, and go-storage's acceptance job; CI passes.
13. Each repository's merge waits on CI through `[remote] checks`, not inside `merge`.
14. Documentation and changelogs:
    - STANDARDS.md points to the agent-separation principle.
    - READMEs describe the tasks, the profile and test placement.
    - Each module's changelog records the layout move under Unreleased, and the go-core v0.14.0
      requirement as breaking for importers.

**Test seams**
- `mise tasks` with and without `MISE_ENV=agent`.
- `mise run check` followed by `git status`.
- `go test -list` before and after each move.
- `mise run currency` and `mise run acceptance`.
- The CI run.

**Slices**
1. Upgrade go-database: marathon 0.25.0, go-core v0.14.0, mise-action v5.4.0, and the `checks`
   key. Done when currency exits 0 or reports only held items, with the check passing.
2. Upgrade go-web-sdk: marathon 0.25.0, mise-action v5.4.0, and go-web-sdk v0.20.0 in
   `middleware/rate-limit`. The shared currency script, with the draft-revision script beside it.
   Same done condition.
3. Upgrade go-observability: the shared currency script, go-core v0.14.0, marathon 0.25.0,
   mise-action v5.4.0, and the `checks` key. Same done condition.
4. Upgrade go-storage: the shared currency script, go-core v0.14.0, the S3 SDK patches, SeaweedFS
   4.55, marathon 0.25.0, mise-action v5.4.0, and the `checks` key. Same done condition.
5. Upgrade go-cli-sdk: the shared currency script, go-core v0.14.0, marathon 0.25.0, mise-action
   v5.4.0, and the `checks` key. Same done condition.
6. The agent area and the check's steps in all five repositories, in coordinator order:
   - ignore lines, settings, profile, step scripts and agent tasks;
   - file tasks, with the inline `build`, `test`, `vet` and `lint` dropped;
   - the STANDARDS pointer.
7. go-database's tests into `test/`:
   - The hook tests stay beside `export_test.go`.
   - `admin`'s and `sweep`'s shared fixtures go into module-internal packages.
   - The pgvector live tests and postgres's `TestMain` move.
8. go-web-sdk's tests into `test/`, with `upload`'s fixtures.
9. go-observability's, go-storage's and go-cli-sdk's tests into `test/`; the docs and changelogs
   in all five.

**Out of scope**
- Building `examples/` modules (the `examples` goal).
- Renaming go-storage's `up` and `down`.
- Changing the shared currency script, go-core, or sqlate.
- Adopting go-core's raise options.
- Any tag.

**Door**

Two-way: no exported API changes and no tag. The moves and upgrades ride each module's next
feature release (Decisions).

## Progress

slices 9/9 committed · standards ✓ · spec ✓ · editor ✓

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
- templates: a `gonew` template's tasks are all one-line inline tasks running step scripts
  through `bash`, with the agent tasks inline in the `agent` profile's configuration, because
  `gonew` drops executable bits and mise skips a file task that isn't executable. Rejected: file
  tasks with a mise `postinstall` chmod hook, which writes to the tree on every install and is
  untested under mise-action. webappgen's starter templates follow the same rule if their copy
  also drops the bits.
- templates: a template's generated subtree ships its own Claude settings holding only
  `MISE_ENV=agent` in `env`; webappgen's starter templates follow it.
- templates: a repository no active goal is rooted in swaps the `.claude/briefs/` ignore line for
  `.agent/state/` when it takes the layout.
- capstones: an active goal's root makes the same swap when its `.claude/briefs/` is empty.
- capstones: a migrated goal's sessions pause by staying unstarted, not by leaving `active`; the
  repository lock holds their roots from the branch's creation to its merge. Rejected: moving
  them out of `active`, which costs two coordinator pull requests and gains nothing.
- capstones: a project with its own toolchain embedded in a repository, such as mikoshi's `web/`,
  keeps its own `.agent/` and `mise.agent.toml`, which its own tools check; later migrations
  follow it. Rejected: pointing its tools at the root `.agent/` through `../`.
- capstones: the git-ignored `bin/` holds Go Elemental's build output; a repository with no
  build, such as capstone-data-intelligence, may track person-facing commands in `bin/`.
- docproc: a package whose tests reach unexported adapters through `export_test.go` moves the
  adapters into a module-internal package the tests drive. Rejected: testing through the public
  entry point, which loses cases no stand-in produces, and exporting them publicly, which is
  test-only API.
- docproc: a system tool's git-ignored build output stays in its `.state/`, apart from
  `.agent/state/`.
- docproc: CI runs the check's step scripts directly, never under `MISE_ENV=agent`.
- docproc: a test that reads another package's fixtures after the move to `test/` names them
  through a helper that resolves from the module root and fails on a missing file, as docproc's
  `internal/tooltest.Testdata` does, never through a `../` path.
- docproc: each Go module's changelog records the layout move under Unreleased, even with no API
  change, as core's did; a changelog scoped to an output contract, such as a system tool's, and
  the marathon pin take no entry.
- libraries: go-web-sdk's draft-revision check is a separate script its `currency` task runs after
  the shared `scripts/currency.sh`, which stays identical across repositories. Rejected: forking
  the shared script.
- libraries: go-database `sweep`'s `Handle` stays in `export_test.go` as a clock hook: the
  exported `Start` path ticks only on real time. Rejected: moving the cycle into a module-internal
  package.

## Pending edits

- coordinator · roadmap/harness.layout.toml: drop "Releases marathon." from the
  lint-references and marathon-layout summaries; `archive` keeps the goal's one marathon release.
- coordinator · roadmap/harness.layout.toml: end the goal's summary with "The architecture's
  agent-separation principle and the Go and Web Elemental standards state the layout." in place
  of "The goal record's Decisions hold the layout."
- coordinator · roadmap/harness.layout.toml: task `web`'s summary adds that a package's `demo/`
  becomes `examples/` (web-components and web-foundation have a `demo/`).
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
- architecture · `principles/agent-separation.md`, "The agent area": a project with its own
  toolchain embedded in a repository, such as a service's web client, keeps its own `.agent/` and
  agent profile, which its own tools check; the root's `.agent/` serves the rest of the
  repository.
- coordinator · `context/naming.md`, "Capstones": add that a capstone's `.claude/marathon.toml`
  names the coordinator, `coordinator = "~/architecture/standards-lab"` under `[project]`.
- coordinator · roadmap/sqlate-test-tier.toml: drop the check's missing `-tags integration` on
  vet, fix, and lint from its summary; task `core` fixed it.
- coordinator · roadmap: a backlog goal for go-core's sleep-based tests
  (`reactor/test/wake_test.go`'s `settle()`, `lifecycle/test/monitored_test.go`,
  `reactor/test/reactor_test.go`), which wait with fixed sleeps where tests-and-docs.md,
  "Integration toolkits and harness rules", says a stall is a finding, never a sleep;
  roadmap/index.toml: add it to `backlog`.
- architecture · the system-tools page: a non-Go system tool's git-ignored publish and pack
  output goes in `.state/`, apart from an agent's `.agent/state/`.
- coordinator · roadmap: backlog notes: `go test -cover` breaks docproc's tooltest stand-ins;
  docproc's tools/ooxml currency reports the root's marathon pin as its own; claude-plugins ships
  `mise.ci.toml`, a second mise profile; go-core and sqlate still wait on CI inside
  `[remote] merge`, not through marathon 0.23.0's `[remote] checks` key; go-storage's container
  tasks `up` and `down` take no group, unlike release-and-ci.md's `db:up` and `db:down`.

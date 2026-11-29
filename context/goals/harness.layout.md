# goal · harness.layout

- **State:** building
- **Task:** docproc
- **Branch:** docproc

## Tasks

1. [x] lint-references
2. [x] standards
3. [x] marathon-layout
4. [x] archive
5. [x] templates
6. [x] architecture
7. [x] capstones
8. [x] core
9. [ ] docproc
10. [ ] libraries
11. [ ] go-ai
12. [ ] messaging
13. [ ] docinfer
14. [ ] web
15. [ ] webappgen
16. [ ] service
17. [ ] tools

## Task brief · docproc

**Problem**

docproc mixes what a person reads with what an agent uses: no tests sit in a package's `test/`,
the check's parts are tasks a person sees, there is no agent profile, the ignore lines name
`.claude/briefs/`, and the mail tool ships a second mise profile. Two `export_test.go` files
expose unexported code where the standard allows only a clock or probe hook. The check leaves an
untracked `go.work.sum`, and marathon trails at 0.24.1. The architecture pages require the layout,
and this task's review checks against them.

**Behaviors**
1. The ignore lines list `.agent/state/` in place of `.claude/briefs/`, and still list `bin/` and
   `mise.local.toml`.
2. The Claude settings set `MISE_ENV=agent` in `env`. The agent profile includes the human and
   agent task directories, and no other mise profile ships anywhere in the repository.
3. Without `MISE_ENV`, `mise tasks` at the root lists only a person's tasks: `check`, `currency`,
   `upgrade`, `build`, `fmt`, `tidy`, `integration`, `integration:postgres`,
   `integration:storage`, and `test:integration`. With `MISE_ENV=agent` it adds `check:go`,
   `check:sqlint`, `check:tools`, `check:lints`, `test`, `vet`, and `lint`.
4. Every multi-line task, at the root and in each system tool, is a file task in its own task
   directory; one-line tasks stay inline.
5. The check runs step scripts: Go gates per module, then sqlint, then each tool's check and
   notices, then the lints last (shellcheck, actionlint, the tag-routing test, lint-context,
   lint-references). The lints all run even when one fails, and shellcheck covers the file tasks.
6. `mise run check` exits 0 and leaves `git status` clean, with no `go.work.sum`.
7. `mise run build` writes the `docproc` command into `bin/`, and `git status` stays clean.
8. The stage adapters and the failure classification live in a module-internal package the tests
   drive through its exported API; `stages`' exported identifiers are unchanged.
9. The Go copy of the media-name writer is gone; the shared media-name cases still pass through
   `ResolveMedium`.
10. The only `export_test.go` left is the command's birth-time probe hook, with the one test file
    that uses it beside it.
11. In every module, each package's tests sit in its `test/` directory as an external test
    package, fixtures in its `test/testdata/`, including the tagged integration suites. The
    command's integration package stays in place. Test names are unchanged.
12. A test that reads the tools' goldens still skips, naming what is missing, when that tree is
    absent.
13. `mise run test:integration` passes with the tools built from the checkout.
14. In each system tool, `check`, `currency`, and `upgrade` behave as before, with and without
    `MISE_ENV=agent`; build output stays in the tool's `.state/`; the mail fixtures regenerate
    from the generator directory's own mise configuration.
15. CI jobs run the step scripts; the path filters include the task and step-script directories;
    CI passes.
16. `mise run currency` exits 0 or reports only held items.
17. STANDARDS.md points to the agent-separation principle. The docs describe the tasks, the
    profile, test placement, and the module-internal adapters. Each module's changelog records
    the change under Unreleased.

**Test seams**
- `mise tasks` with and without `MISE_ENV=agent`; `mise run check` followed by `git status`;
  `go doc` of `stages`' exported identifiers; the CI run.

**Slices**
1. Upgrade docproc: marathon 0.25.0 and htmd 0.7.0; done when currency exits 0 or reports only
   held items, with the check passing.
2. The agent area and the check's steps: ignore lines, settings, profile, step scripts, agent
   tasks, root file tasks, `build`, a clean-tree check, CI on the step scripts, the STANDARDS
   pointer.
3. The system tools' tasks as file tasks, with the mail generator's own configuration.
4. Narrow the exports: the stage adapters and classification into the module-internal package;
   the Go media-name writer goes.
5. The base module's tests into `test/`.
6. The tests of `storage`, `postgres`, and `cmd/docproc` into `test/`, with the docs and
   changelogs.

**Out of scope**

Building `examples/` modules (the `examples` goal). Renaming the tools' `.state/`. Renaming
integration tasks. Making the tools' check parts agent tasks. Fixing coverage instrumentation for
stand-ins. Any tag.

**Door**

Two-way: no public API change and no tag; the moves ride each module's next feature release
(Decisions).

## Progress

slices 6/6 committed · standards ✓ · spec ✓ (1 gap round) · editor ✓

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
- core: go-cli-sdk and go-observability take the shared `scripts/currency.sh`, which moves action
  pins and honors `HOLDS`, in `libraries`.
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
  `mise.ci.toml`, a second mise profile.

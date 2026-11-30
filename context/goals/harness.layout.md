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
6. [x] architecture
7. [x] capstones
8. [x] core
9. [x] docproc
10. [x] libraries
11. [x] go-ai
12. [x] messaging
13. [x] docinfer
14. [x] web
15. [x] webappgen
16. [x] service
17. [ ] tools

## Decisions

- plan: building the Go `examples/` modules and the web examples is the `examples` backlog goal,
  not this goal's.
- plan: each migration takes its repositories' currency. Only the templates and webappgen release,
  as the projects they write change shape; library and web moves ride their next feature release.
- standards: this goal's architecture pages run ahead of the code: its criteria commit every
  repository to the layout, and each migration's standards review checks against the pages.
  Rejected writing them after `tools`: every migration would be reviewed against pages that
  forbid it.
- marathon-layout: no layout lint during the migrations; review holds the layout.
- templates: a `gonew` template's tasks are all one-line inline tasks running step scripts
  through `bash`, with the agent tasks inline in the `agent` profile's configuration, because
  `gonew` drops executable bits and mise skips a file task that isn't executable. Rejected: file
  tasks with a mise `postinstall` chmod hook, which writes to the tree on every install and is
  untested under mise-action.
- templates: a template's generated subtree ships its own Claude settings holding only
  `MISE_ENV=agent` in `env`.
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
- docproc: CI that skips jobs by path runs the check's step scripts as its steps, never under
  `MISE_ENV=agent`; CI that skips nothing keeps its one `mise run check` job (go-ai).
- docproc: a test that reads another package's fixtures after the move to `test/` names them
  through a helper that resolves from the module root and fails on a missing file, as docproc's
  `internal/tooltest.Testdata` does, never through a `../` path.
- docproc: each Go module's changelog records the layout move under Unreleased, even with no API
  change, as core's did; a changelog scoped to an output contract, such as a system tool's, and
  the marathon pin take no entry.
- libraries: go-web-sdk's draft-revision check is a separate script its `currency` task runs after
  the shared `scripts/currency.sh`, which stays identical across repositories. Rejected: forking
  the shared script.
- go-ai: a step script given gate names, as the agent's `test`, `vet`, and `lint` tasks give
  `scripts/check/go.sh`, runs only those gates and skips a repository's own pre-gate, such as
  go-ai's go-core-only requirement check, which the full step always runs.
- messaging: go-messaging `memory`'s `AppendRaw` and `LoseExtension` stay in `export_test.go`
  beside its clock hooks: each injects a fault a real broker produces that no public call can.
  Rejected: a module-internal broker package, which splits the provider for two hooks, and
  public test-only API.
- messaging: an `examples/` module puts each scenario in its own `main` package directory, as
  blobfs's `examples/azureblob`, never at the module root.
- messaging: the Go step's `build` gate runs `go build -o /dev/null ./...` in a repository with
  an `examples` module of one scenario: there `./...` matches one `main` package, and `go build`
  writes its binary into the module, where the name collides with the scenario's directory.
- docinfer: `build` builds only the commands a repository publishes; a recipe module that builds
  its own tools into its run directories, such as docinfer's `acceptance`, is left out.
- docinfer: a module's integration package, over live endpoints or the built command, stays in
  place; only unit tests and provider modules' tagged suites move to `test/`, as go-ai's and
  docproc's did.

- web: a web repository's `check` is a file task running one step script per tool in order,
  stopping at the first failure; each step has a `check:<step>` agent task, and a step that reads
  the build depends on `build` (capstone-mikoshi `web/` precedent). Rejected: the parallel depends
  list, which shows every sub-step in a person's task list.
- web: no hidden `preflight` task; each step script and person's task runs the preflight script,
  which names `mise run install` when a tool is missing.
- web: a person's `build` task runs the preflight script first, as a run array
  `["scripts/preflight.sh", <build>]`; a reader task that depends on `build` gets the preflight
  through it.
- web: a person-facing message, such as a test tier's setup error, names a person's task, never an
  agent sub-step.

- webappgen: a generator that sets its own file modes, as webappgen does, ships file tasks; only a
  copy that drops executable bits, such as gonew's, keeps its tasks inline.
- webappgen: a written project's Claude settings, holding `MISE_ENV=agent`, sit only at its
  repository's root: a standalone project has its own, and a service-app client inherits the
  service's.
- webappgen: `inject service-app` is all-or-nothing: on a service that differs from the template
  anywhere it writes, it writes nothing, prints every edit with its file, and exits 1. It replaces
  v0.2.x's file-by-file rule, because the client step, `scripts/dev.sh`, and the agent profile's
  dependency on `client:build` link edits across files.

- service: a module-root helper for a test that reads a shipped file lives in that test package,
  as go-web-service's `moduleRoot` in `internal/config/test`, until a second package needs it.
  Rejected: a module-internal package, such as `internal/roottest`, for one user.
- service: an agent file task forwards its arguments as plain `"$@"`, as go-messaging's and
  go-ai's do. Rejected: webappgen's `${1+"$@"}` form, which stays a backlog note.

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
  and mise skips a file task that isn't executable; a generator that writes its own file modes,
  such as webappgen, ships file tasks.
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
  `mise.ci.toml`, a second mise profile; go-core and sqlate still wait on CI inside `[remote]
  merge`, not through marathon 0.23.0's `[remote] checks` key; go-storage's container tasks `up`
  and `down` take no group, unlike release-and-ci.md's `db:up` and `db:down`; go-ai's
  `tools/infer/integration/harness.go` and docinfer's `cmd/docinfer/integration/run_test.go` each
  read the root module's `integration/testdata` through `../../../`, across modules, and fail when
  the tree is absent, where tests-and-docs.md, "The unit tier", says such a test skips.
- architecture · tests-and-docs.md, the `export_test.go` exception: it also admits a hook that
  injects a fault the API can't produce, beside a clock or a probe.
- coordinator · roadmap: backlog notes: the shared `scripts/currency.sh` doesn't report Go tool
  modules such as `sqlate/sqlint`, nor the retracted `github.com/pierrec/lz4/v4 v4.1.28` that
  go-web-service's root `go.mod` requires indirectly, as it moves only direct requirements;
  go-web-service keeps stale remote branches `origin/adopt` and `origin/architecture`;
  go-messaging's compose tasks `up` and `down` take no group; go-messaging `memory/test`'s
  `TestLateOutcomeIgnored` waits a fixed 200ms before asserting no third call, where
  tests-and-docs.md says a stall is a finding, never a sleep.
- architecture · release-and-ci.md, "One check per repository": the build gate is
  `go build -o /dev/null ./...`, in place of "`go build ./...` matches several packages, so it
  writes no binary", which is false for a module whose `./...` matches one `main` package.
- architecture · topology-and-naming.md, "Module layout per tier": each scenario of an
  `examples/` module sits in its own `main` package directory, `examples/<scenario>`, never at
  the module root.
- architecture · `standards/web-elemental/principles/layout.md`: the browser tier's browser runs
  in a network namespace of its own, with only loopback up, as web-tooling v0.2.0's `launch()`
  does, so a change to the machine's network never aborts a page's requests; a repository's CI
  allows unprivileged user namespaces before its check.
- coordinator · roadmap: backlog notes: on the architect's machine, `/usr/bin/node` (v26.12.0)
  precedes mise's pinned node (26.13.1) on PATH under `mise run`, so local checks don't run on
  the pinned Node; webappgen has no `upgrade` task, which release-and-ci.md, "Tasks", lists among
  a person's tasks.
- architecture · `standards/web-elemental/principles/layout.md`, a section "The check": a
  person's `check` runs the step scripts in a fixed order and stops at the first that fails; the
  agent's `check:<step>` task for a step that reads the build depends on `build`; no task is a
  hidden `preflight`: each step script runs the preflight script, and the `build` task runs it
  first.
- coordinator · roadmap: backlog notes on macOS's bash: capstone-mikoshi `web/`'s shell check
  step uses `mapfile`, which bash 3.2 lacks (if mikoshi supports macOS development).
  Several repositories' agent file tasks end in `exec scripts/check/<step>.sh "$@"` under
  `set -euo pipefail`; under bash older than 4.1, a run with no arguments may fail with "unbound
  variable". webappgen's tasks drop `"$@"` where a step takes no arguments and use `${1+"$@"}`
  where it does. Unverified on bash 3.2 itself.

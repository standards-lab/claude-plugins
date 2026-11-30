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
17. [x] tools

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
- capstones: a migrated goal's sessions pause by staying unstarted, not by leaving `active`; the
  repository lock holds their roots from the branch's creation to its merge. Rejected: moving
  them out of `active`, which costs two coordinator pull requests and gains nothing.
- docproc: a system tool's git-ignored build output stays in its `.state/`, apart from
  `.agent/state/`.
- web: a person-facing message, such as a test tier's setup error, names a person's task, never an
  agent sub-step.
- service: a module-root helper for a test that reads a shipped file lives in that test package,
  as go-web-service's `moduleRoot` in `internal/config/test`, until a second package needs it.
  Rejected: a module-internal package, such as `internal/roottest`, for one user.
- tools: ai-hosting's gateway state, the running stack's override and its Azure Foundry key,
  stays in `.state/gateway/`, apart from `.agent/state/`: it is a tool's runtime state, not an
  agent's. Rejected: moving it, which forces gb10-2 to re-render and restart the stack.
- tools: ai-hosting's bench output stays in `.state/bench/`, as the output of a person's
  measurement tool; the findings' recorded commands name those paths as they ran. Rejected:
  moving it, which rewrites 57 lines in 18 files and leaves every clone to move its data by hand.
- tools: ai-hosting keeps `mise.bench.toml`, a second mise profile, under the backlog note on
  claude-plugins' `mise.ci.toml`; the layout lint, once built, allows both until that note
  settles. Rejected: folding the bench tools into `mise.toml`, where CI installs them.
- tools: soxr 1.2.0 enters ai-hosting's audio image without a comparison. The audio row never
  calls soxr: Gemma 4 uses vLLM v0.34.0's default torchaudio resampler, and the bench's 16 kHz
  clips need no resampling.
- tools: a context repository with a Go module, such as docs-corpus, takes the shared currency
  script unchanged and runs its check through mise, since both read mise's environment.
  Rejected: architecture's mise-only currency script, which misses the `go.mod` pins.

## Pending edits

- coordinator · roadmap/harness.layout.toml: drop "Releases marathon." from the
  lint-references and marathon-layout summaries; `archive` keeps the goal's one marathon release.
- coordinator · roadmap/harness.layout.toml: end the goal's summary with "The architecture's
  agent-separation principle and the Go and Web Elemental standards state the layout." in place
  of "The goal record's Decisions hold the layout."
- coordinator · roadmap/harness.layout.toml: task `web`'s summary adds that a package's `demo/`
  becomes `examples/`, as in web-components and web-foundation.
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
- coordinator · roadmap/harness.layout.toml: `[tasks.tools]`'s summary replaces "whose `.state/`
  becomes `.agent/state/`" with: ai-hosting's agent survey reports move from `.state/upgrades/` to
  `.agent/state/upgrades/`, and its gateway state and bench output stay in `.state/` as tool
  output.
- coordinator · roadmap/v1.harness.toml: in `[tasks.references]`'s summary, replace
  "`harness.layout`'s `archive` command, which updates the catalog, its first piece" with
  "marathon's `catalog` package, which `archive-clone` edits the catalog through, its first
  piece".
- coordinator · roadmap: a backlog goal for a layout lint, after `tools`: the ignore lines,
  `mise.agent.toml`, the settings `env`, and Go test placement. Until the backlog note on second
  mise profiles settles, the lint allows a tool's `.state/` beside `.agent/state/`, and
  claude-plugins' `mise.ci.toml` and ai-hosting's `mise.bench.toml`.
- coordinator · roadmap/template-upgrade-action-pins.toml: a backlog goal (repos =
  ["go-web-sdk-template", "go-cli-sdk-template"]) for a bug: the templates' `upgrade` task
  leaves the workflows' action pins, which release-and-ci.md, "Currency and upgrade", says it
  moves; roadmap/index.toml: add it to `backlog`.
- coordinator · roadmap/sqlate-test-tier.toml: drop the check's missing `-tags integration` on
  vet, fix, and lint from its summary; task `core` fixed it.
- coordinator · roadmap: a backlog goal for go-core's fixed-sleep waits
  (`reactor/test/wake_test.go`'s `settle()`, `lifecycle/test/monitored_test.go`,
  `reactor/test/reactor_test.go`), which tests-and-docs.md, "Integration toolkits and harness
  rules", forbids; roadmap/index.toml: add it to `backlog`.
- coordinator · roadmap: backlog notes:
  - `go test -cover` breaks docproc's tooltest stand-ins.
  - docproc's tools/ooxml currency reports the root's marathon pin as its own.
  - claude-plugins ships `mise.ci.toml` and ai-hosting `mise.bench.toml`, each a second mise
    profile.
  - go-core and sqlate wait on CI inside `[remote] merge`, not through marathon 0.23.0's
    `[remote] checks` key.
  - go-storage's container tasks and go-messaging's compose tasks, `up` and `down`, take no
    group, unlike release-and-ci.md's `db:up` and `db:down`.
  - go-ai's `tools/infer/integration/harness.go` and docinfer's
    `cmd/docinfer/integration/run_test.go` read the root module's `integration/testdata` through
    `../../../`, across modules, and fail when it is absent; tests-and-docs.md, "The unit tier",
    says such a test skips.
  - The shared `scripts/currency.sh` reads only direct requirements, missing Go tool modules such
    as `sqlate/sqlint` and go-web-service's indirect, retracted `github.com/pierrec/lz4/v4
    v4.1.28`.
  - go-web-service has stale remote branches `origin/adopt` and `origin/architecture`.
  - go-messaging `memory/test`'s `TestLateOutcomeIgnored` waits a fixed 200ms, which
    tests-and-docs.md forbids.
  - On the architect's machine, `/usr/bin/node` (v26.12.0) precedes mise's pinned 26.13.1 on
    PATH under `mise run`.
  - webappgen lacks the person's `upgrade` task that release-and-ci.md, "Tasks", lists.
  - macOS's bash 3.2 lacks `mapfile`, which capstone-mikoshi `web/`'s shell step uses (if
    mikoshi supports macOS). Under bash before 4.1, an agent file task's `exec <step script>
    "$@"` under `set -u` may fail with "unbound variable" given no arguments; webappgen's tasks
    use `${1+"$@"}`, or no `"$@"`. Unverified on bash 3.2.
  - docs-corpus `email/generated/manifest.json`'s `note` says the generator runs as
    `MISE_ENV=fixtures mise run fixtures`, but docs-corpus has no `fixtures` profile or task.
  - docs-corpus's probe minimums (`tools/coverage/probe`) restate the mise pins by hand, so a
    `mise run upgrade` that moves a conda tool or ImageMagick fails
    `TestMinimumsAreTheVersionsMisePins` until they're edited.
- coordinator · `context/naming.md`, "Capstones": add that a capstone's `.claude/marathon.toml`
  names the coordinator, `coordinator = "~/architecture/standards-lab"` under `[project]`.
- coordinator · `context/ai-hosting.md:132` and `docs/ai-hosting.md:61`: replace
  `.state/upgrades/` with `.agent/state/upgrades/`.
- architecture · `principles/agent-separation.md`: in "Tasks and the agent profile", a template
  `gonew` copies defines its agent tasks inline in the `agent` profile, running step scripts
  through `bash`, because `gonew` drops executable bits and mise skips a non-executable file
  task; a generator that sets file modes, such as webappgen, ships file tasks. In "The agent
  area", a project with its own toolchain inside a repository, such as a service's web client,
  keeps its own `.agent/` and agent profile; the root's `.agent/` serves the rest.
- architecture · the system-tools page: a non-Go system tool's git-ignored publish and pack
  output, and a tool's runtime state and measurement output, such as ai-hosting's
  `.state/gateway/` and `.state/bench/`, go in `.state/`, apart from an agent's `.agent/state/`.
- architecture · tests-and-docs.md, the `export_test.go` exception: it also admits a hook that
  injects a fault the API can't produce, beside a clock or a probe.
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
- architecture · `standards/web-elemental/principles/layout.md`, a section "The check": `check`
  runs the step scripts in order, stopping at the first failure; a `check:<step>` agent task whose
  step reads the build depends on `build`; each step script and `build` run the preflight script;
  no task is a hidden `preflight`.

# Changelog

All notable changes to the marathon-architecture plugin are documented here. Versions follow
[Semantic Versioning](https://semver.org/spec/v2.0.0.html); dates and release links live on the
GitHub releases the tags cut.

## Unreleased

### Changed

- **The floor is marathon 0.28.0**, where a team runs a goal by default. The extension declares no
  hook that the release changed.

## v0.4.1

### Changed

- **A spike's pointer is relative to the architecture repository**
  (`references/architecture-layer.md`). A spike outside the workspace directory writes its
  `STANDARDS.md` pointer as `principles/<page>.md`.
- **A page's claims hold regardless of any other repository's current state**
  (`references/architecture-layer.md`). What belongs in the layer now includes the
  self-containment rule: a page may link a repository or tool as an example, but never asserts
  its current behavior, version, or adoption.
- **A page task belongs to a goal rooted in the architecture repository**
  (`references/architecture-layer.md`, "How a page arrives"). In a workspace, the task that
  writes a page is a task of a goal whose root is the architecture repository, in place of a goal
  that locks it, since marathon's staging now reserves only a goal's root.
- **The README links to the layer reference.** Its section on what the layer holds is now a link
  to `references/architecture-layer.md`, the one place that says it.

## v0.4.0

### Changed

- **Requires marathon ≥ 0.19.0.** The extension declares the minimum marathon version it
  requires in place of the version it targets, as the extension contract in marathon's
  `references/extensions.md`, Compatibility, defines from 0.19.0.
- **`mechanics/pipeline.md` loads through a link.** SKILL.md's `@`-include line was never
  expanded; it now links the file and says to read it when the extension loads.
- **The README's configuration examples carry no comments.** The prose around them now says
  where a standalone project keeps the layer and what `.claude/marathon-architecture.toml`'s
  `repo` names.

## v0.3.0

### Changed

- **Targets marathon 0.16.** The extension declares only `on-start`, which finds the layer,
  creates or adopts it, and gives the session its location for the standards-reviewer and
  `retro`.
- **Repositories point to the layer from `STANDARDS.md`.** A repository's `STANDARDS.md` lists
  the pages that apply to it; only the standards-reviewer reads them.
- **A page arrives only from validated code.** When the same principle is expressed in more than
  one repository's merged code, `retro` proposes it and the architect's tick makes it a task. A
  principle no code follows stays a note.

### Removed

- **Promotion through the hooks.** `on-reset` and `on-close`, and promoting a validated
  `context/` note at closeout, are gone, along with the **Promoted** disposition.

## v0.2.2

### Changed

- **Targets marathon 0.15.** During a wave, a lane's closeout lands no promotion. It records each
  one in its lane's Disposition, and the session that folds the wave lands and commits them all.

## v0.2.1

### Changed

- **Targets marathon 0.14.** A note is promoted once two things hold: the work it describes is
  built and validated, as a closeout's **Validated** entry records, and its knowledge applies
  beyond its repository. Notes no longer state that they are settled.
- **The prose is rewritten for clarity**, with the rules unchanged.

## v0.2.0

### Changed

- **Targets marathon 0.13** and its flat `context/`: the promotion path reads a concept note, the
  same note once it states itself settled, and a page once the knowledge generalizes. A
  workspace landing is a concept note in the architecture repository's `context/`.
- **Trimmed**: `on-start` layers in `references/architecture-layer.md` instead of restating it,
  and the skill's files are about 40% shorter.

## v0.1.0

### Added

- **The architecture layer as a marathon extension**, on the marathon 0.12 extension contract.
  The layer marathon core carried as a mandatory tier through 0.11 is now a convention a project
  opts into: a top-level `architecture/` directory on a standalone project, or the one member
  repository this extension's own `.claude/marathon-architecture.toml` names, at the coordinator.
  A project whose knowledge never generalizes past itself enables nothing and scaffolds nothing.
- **Hook connections** — `on-start` layers the conventions in, bootstraps a standalone project's
  directory, adopts a layer that already exists, and adds the two promotion checks to a `review`
  session's drift scan; `on-reset` lands a design note that has generalized and records the
  landing in the session record, holding off on a handoff; `on-close` commits the landing where it
  landed, riding the closeout commit in the same repository or taking its own **Cross-repo**
  commit in the architecture repository.
- **Skill tiers mirroring marathon's** — `mechanics/pipeline.md` maps marathon's firing points to
  the extension's hook instructions (`on-start.md`, `on-reset.md`, `on-close.md`) and states how
  the layer resolves in each shape; `references/architecture-layer.md` is what the layer holds,
  what it refuses, how a repository cites it, the promotion sequence that fills it, the rule that
  a page states only current truth, and the bootstrap index.

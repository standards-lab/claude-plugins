---
name: marathon
argument-hint: "[init | plan | start | experiment | intake | status | retro | reset] [goal]"
description: >
  A workflow for long-running development run as a software factory. One person, the architect,
  decides what gets built and judges the result: they approve a goal once and try what was built at
  each checkpoint. A team of agents does the work in between, and reviews it internally. Goals and
  tasks in a roadmap manifest are the units of work, and active goals run side by side. Use
  this skill whenever the architect sets up a project from a planning concept; plans, stages, or
  reorders goals; starts, resumes, or ships a task; spikes an idea; asks what is running; reviews
  past work; or hands off because the context window is filling. Typical requests include "start
  factory", "what's the status", "plan the next goal", "take in the experiment", "resume where I
  left off", "run a retro", "hand off", "initialize this project", and "set up marathon here".
  Prefer this skill for any structured, multi-session work on a marathon repository, even when the
  architect doesn't name it.
---

# Marathon

Version: 0.29.0

One person, the architect, decides what gets built and judges the result. A team of agents does the
work in between and reviews it: the agent that reviews a piece never built it. On a supervised goal,
the architect approves and accepts every task. Every task keeps the project's written context, the
top-level `context/`, current. The repository is the source of truth, not an issue tracker or the
conversation.

Each session starts by reading its command's playbook (Commands, below).

When a team runs the goal, `start` writes no text before, between, or after its tool calls, not even
what it found or does next, until something needs the architect (`mechanics/team.md`, "What the
architect hears").

## Behavior

- [`behavior/planning.md`](./behavior/planning.md): how a session decides its scope, in plan
  rounds with the architect.
- [`behavior/delegation.md`](./behavior/delegation.md): the subagent profiles, and what each
  delegate may do.

## Mechanics

- [`mechanics/pipeline.md`](./mechanics/pipeline.md): the session pipeline, which applies to every
  command.
- [`mechanics/team.md`](./mechanics/team.md): how a team runs a goal, the default.

The pipeline refers to these files where it needs them:

- [`mechanics/goals.md`](./mechanics/goals.md): goals and tasks, the active, planned, and backlog
  states, the repository lock, and sync.
- [`mechanics/goal-record.md`](./mechanics/goal-record.md): the goal record, where it lives, its
  schema, and its State values.
- [`mechanics/configuration.md`](./mechanics/configuration.md): the layout of
  `.claude/marathon.toml`.
- [`mechanics/hooks.md`](./mechanics/hooks.md): how extension hooks resolve and fire.
- [`mechanics/resume.md`](./mechanics/resume.md): 3R · RESUME, read when LOCATE routes a goal to it.
- [`mechanics/releasing.md`](./mechanics/releasing.md): SHIP's release tagging, read when the task
  brief has a Release line, or to resume a release.

## Commands

The first argument names the command. Each command's playbook supplies the content of the
pipeline's stages. Read the playbook for the command being run first. Its Read first list names
the files to read before acting; read every other file it cites when its subject comes up.

| Command | When to use it | Playbook |
|---------|----------------|----------|
| `init` | Once, to set up marathon on a repository from a planning concept | [`commands/init.md`](./commands/init.md) |
| `plan` | To define goals and make them ready: create goals and tasks, set up their repositories and records, stage, order, and write notes and next briefs | [`commands/plan.md`](./commands/plan.md) |
| `start` | To run an active goal up to its next checkpoint, or one task of a supervised goal, and sync on the last task | [`commands/start.md`](./commands/start.md) |
| `experiment` | Once per topic, to create an `experiment.<topic>` goal, its `intake` task, and its planned spikes; `plan` sets up each spike | [`commands/experiment.md`](./commands/experiment.md) |
| `intake` | Once per experiment, after every spike has synced: to decide what the served goals build from the answers, close the experiment, and archive its spikes | [`commands/intake.md`](./commands/intake.md) |
| `status` | To print one row per active goal, with what needs the architect first; with a goal, its tasks | [`commands/status.md`](./commands/status.md) |
| `retro` | To turn comments on past work into checks, standards, skill changes, or notes | [`commands/retro.md`](./commands/retro.md) |
| `reset` | To hand off a task partway; runs on its own when the context fills | [`commands/reset.md`](./commands/reset.md) |

## References

Read each reference when its subject comes up:

- [`references/context-engineering.md`](./references/context-engineering.md): writing and
  maintaining the notes in `context/`.
- [`references/handbook.md`](./references/handbook.md): what a team reads before it may work alone,
  how it gets that, and the test that it is ready.
- [`references/build.md`](./references/build.md): checks, slices, the build loop, escalation,
  and handoff.
- [`references/briefs.md`](./references/briefs.md) and
  [`references/briefs/`](./references/briefs/): every format the architect reads.
- [`references/workspace-coordination.md`](./references/workspace-coordination.md): the
  coordinator, the dependency order, and steps that span repositories.
- [`references/manifest.md`](./references/manifest.md): the roadmap index and goal files. Read it
  before editing or creating either.
- [`references/extensions.md`](./references/extensions.md): the extension system.
- [`references/interface.md`](./references/interface.md): a task that changes a
  screen, and the drawing that settles it.

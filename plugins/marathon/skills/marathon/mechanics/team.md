# A team runs a goal

By default a team of agents runs a goal: the architect approves the goal once, and then tries what
was built at each checkpoint. A goal whose file says `supervised = true` (`references/manifest.md`)
keeps the architect in every task, as `mechanics/pipeline.md` tells it. This file says what differs
for a team. Everything it doesn't name stays as the pipeline has it.

A task that is already under way in a record with no Goal brief finishes supervised.

## The team

- **The lead** is the session. It plans, briefs, reads every account, merges, and answers for the
  result. It alone writes the goal record. It reviews nothing that it built itself.
- **Builders** each build one slice, in the worktree of its task. Three tasks at most are under way
  at once.
- **Reviewers** have built none of what they review.

## The first start

A goal with no Goal brief in its record gets one first, in `plan` or in its first `start`:

1. Settle the goal in plan rounds, headed with the goal alone. The planner drafts the goal brief
   (`references/briefs/goal-brief.md`) and, when the root has no `context/handbook.md`, the handbook
   (`references/handbook.md`). The plan file holds both drafts.
2. A fresh agent takes the handbook's readiness test on the drafts. Mend what it had to guess.
3. Present the goal brief through ExitPlanMode. Approving it approves the handbook too.
4. Land the handbook on a `handbook-<goal>` branch, with the goal brief as its pull request's body.
   Then create the goal record with the Goal brief, push it, and delete the plan file. When the
   default branch refuses that push, tell the architect before any task starts.

In `start`, the first task then begins.

When the handbook can't be made ready yet, recommend that `plan` set `supervised = true`, and that a
later `plan` take it out again.

## From one task to the next

The lead takes the tasks in `order` without waiting for the architect in between. It starts a second
or third beside the first when neither needs the other's result nor changes the same code. A task
that comes after the next checkpoint merges only once that is accepted.

**PLAN** has no plan mode, rounds, or plan file. The planner checks what trails
(`mechanics/pipeline.md`, 3 · PLAN, step 2) and drafts the task brief, and the lead approves it in
the architect's place, within the goal brief. Before it settles anything that a person will see or
use, it looks for what the architect has decided about it: in the handbook, the notes, and the
Decisions. An open question gets the lead's own answer, and the work goes on by it. A new major
version of a dependency waits for the next checkpoint.

**BUILD** happens in a worktree in each repository that the task touches, on the task's branch from
the fetched default branch: `.agent/worktrees/<slug>/<repository>` in the root, so that the
repositories of one task stand side by side as in the workspace. Link in any other repository that
the build needs. First write `*` into `.agent/worktrees/.gitignore`, and into
`.agent/state/.gitignore` where the root doesn't ignore that folder. The main checkouts stay on
their default branches, so the goal holds no repository, and after LOCATE it waits for none, except
to release or to sync. Every brief gives the worktree's full path. No two worktrees share a folder
for build output.

**Review** goes in this order:

1. The builders commit the slices.
2. The standards-reviewer commits its fixes.
3. The editor edits the notes and prose, and returns its lines for the goal record instead of
   writing them. The lead commits its edits.
4. The lead publishes the branch, with the task brief as its body. CI runs the whole check, or
   without CI the lead runs `marathon check` in the worktree, while the spec-reviewer reads the same
   commit, and accepts it by its id.
5. A builder mends each gap and each failing check. The spec-reviewer reads what changed since.

**SHIP** merges a branch when the spec-reviewer has accepted its newest commit and the whole check
passes. When another task has merged in the meantime, first merge the fetched default branch into
this one, never rebase, and push: step 5 holds for the result. Fire `on-ship` before the merge.
Afterwards the lead removes the task's worktrees, once `git status --ignored` shows nothing in them
but build output and their newest commit is the one that merged, and then the local branch. It
removes only worktrees that this goal made.

## What is committed where

| What | Where | When |
|------|-------|------|
| The goal record | The root's default branch, by the lead: pulled before, pushed after | As a task starts or merges, and before a wait |
| A task | Its own branch and pull request | As above |
| Ticked retro findings, a line for the handbook | A `retro-<topic>` branch, in a worktree | Before the next task, or before the sync |
| A ticked finding that changes code | A new task; at the last checkpoint, a proposed goal | With the checkpoint's answer |
| A new task, `supervised` | The goal's file, on a `plan-<goal>` branch | Before the task starts |

The record lists every task that is under way, each with its Task brief. State stays `building` from
the first task to the checkpoint, and Task names each one that is open. Progress keeps each task's
Verify results, escalations, and decisions made without the architect until the checkpoint is
accepted. While another session holds the root, the lead commits the record from a detached worktree
of `origin/<default>` and pushes it to `<default>`.

## Checkpoints

A checkpoint is a point that the goal brief names, after one of the tasks. The goal's last task
always ends in one. When that task and every one before it in `order` have merged:

1. In a detached worktree of each fetched default branch that changed since the last checkpoint, run
   `marathon check` and make a build that the architect can run, in the root's
   `.agent/state/builds/`, where no later work writes over it. A task that builds nothing, such as a
   drawing, shows what it made.
2. Run a retro on the tasks since the last checkpoint (`commands/retro.md`).
3. Write one session brief for those tasks (`references/briefs/session-brief.md`), set State to
   `brief ready`, show it, and send its notification ("What the architect hears").
   Builders finish what they are on. Nothing merges until the architect answers.

On **accept**, clear Progress of what has merged, set State to `building`, and go on in each open
task's worktree, or with the next task. After the last checkpoint, and only then, sync. A
**redirect** sets State to `building` and becomes the next task: nothing else merges before it, and
the checkpoint is shown again after it. One that changes the goal brief is settled in a plan round
first.

## What the architect hears

Between the architect's answers, the lead works without writing to them: no text before, between, or
after its tool calls, unless the harness asks for it, and then one line. An obstacle that it can work
around is no reason to write, and neither is a subagent's report that wakes it. What it would have
said goes into Progress, and so does what another page says to tell the architect while the work goes
on.

It writes for one of four events, and sends the harness's notification with each, such as Claude
Code's PushNotification:

| Event | When | The notification |
|-------|------|------------------|
| review | A checkpoint waits | `<goal>: checkpoint 2 is ready to try` |
| decision | Something that only the architect can settle ("What the team stops for") | `<goal>: may approvals change the database?` |
| problem | Work has stopped and the team can't mend it, or the session hands off | `<goal>: stopped, the model gateway is down` |
| done | The goal has synced | `<goal>: finished and synced` |

- A message stands alone: what happened, what the architect has to do, and what goes on meanwhile.
  It never points to earlier output.
- A merged task, a failing check that the team is mending, and a decision that the team made itself
  are no events. They wait for the checkpoint.
- While other work goes on, a decision waits for the open builders and reviewers to report, so that
  related ones arrive together.
- A question that the architect asks is answered, and then the work goes on quietly.

The notification has one line under 200 characters, with no secret in it. A harness without one
gets the message alone.

## What the team stops for

BUILD's escalations hold (`references/build.md`, "Escalation"), with the goal brief in the task
brief's place: a one-way door that it doesn't name, a decision that its limits leave to the
architect, and scope beyond the goal. The team also stops when something on the list of what must
never fail would lose a test that guards it. Only the task that the question concerns waits.

A release is within the limits only when the goal brief names its tag. Its task starts once a
checkpoint has accepted what it releases, and nothing else merges or is committed there until the
tag is out.

## When the context fills

Where the harness summarizes a full context and goes on, the session goes on as well, from the goal
record. Otherwise it hands off (`commands/reset.md`): it stops the builders, makes a WIP commit in
each worktree, and commits the record on the default branch. While a checkpoint waits, State stays
`brief ready` instead of `handoff`. RESUME goes on in each open task's worktree, which `git worktree
list` names. With none open, it takes the next task.

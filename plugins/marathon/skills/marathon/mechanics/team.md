# A team runs a goal

A goal runs in one of two ways. By default a team of agents runs it: the architect approves the goal
once, and then tries what was built at each checkpoint. A goal whose file says `supervised = true`
(`references/manifest.md`) keeps the architect in every task, as `mechanics/pipeline.md` tells it: a
task brief to approve and a session brief to accept. This file says what differs when a team runs
the goal. Everything it doesn't name stays as the pipeline has it.

## The team

- **The lead** is the session. It plans, briefs, reads every account, merges, and answers for the
  result. It alone writes the goal record. It reviews nothing that it built itself.
- **Builders** work side by side, three at most, each on one task in worktrees of its own. More of
  them wait for each other's builds and for the lead's attention.
- **Reviewers** have built none of what they review. The spec-reviewer comes last, so no commit
  merges that only its author has read, one of the standards-reviewer's included.

`behavior/delegation.md` says what each profile does.

## The goal brief

The team starts when the architect approves the goal brief (`references/briefs/goal-brief.md`): the
outcome, the checkpoints, the limits, and what must never fail. Plan rounds settle it, in `plan` or
in the goal's first `start`, which runs them in place of the task's. It is presented through
ExitPlanMode, and the goal record keeps it. Before that, the goal's handbook passes its readiness
test (`references/handbook.md`): a team that has to guess isn't ready to work alone. When the
handbook can't be made ready yet, recommend `supervised = true` for the goal's first tasks.

## From one task to the next

The lead takes the tasks in `order` without waiting for the architect in between, and starts a
second or third beside the first when neither needs the other's result nor changes the same files.

- **PLAN.** The planner drafts the task brief, and the lead approves it in the architect's place,
  within the goal brief. Before it settles anything that a person will see or use, it looks for what
  the architect has decided about it: in the handbook, the notes, and the Decisions. A question that
  is still open gets the lead's own answer, the work goes on by it, and the next session brief lists
  it under Decided without you.
- **BUILD.** Each task gets a worktree in each repository that it touches, on the task's branch from
  the fetched default branch: `git worktree add .agent/worktrees/<slug> -b <slug> origin/<default>`.
  The main checkouts stay on their default branches, so the goal holds no repository. Every brief
  gives the worktree's full path. Two worktrees never share a folder for build output.
- **Review.** When the last slice is committed, the lead publishes the branch with the task brief as
  its body, so that CI runs while the reviewers read. A reviewer accepts one commit, by its id. A
  later commit goes back to the reviewer it concerns, who reads what changed since.
- **SHIP.** A branch merges when the spec-reviewer has accepted its newest commit and `marathon
  checks` passes. Then the lead removes the task's worktrees with their build output, once `git
  status` in each shows nothing uncommitted, deletes the local branch, and goes on. It removes no
  worktree that it didn't make.

The goal record changes on the root's default branch alone, as bookkeeping, and no task's branch
touches it. It lists every task that is under way, each with its Task brief and its line of
Progress. The editor returns its lines for Decisions and Pending edits to the lead. RESUME finds the
open tasks' worktrees with `git worktree list`.

## Checkpoints

A checkpoint is a point that the goal brief names, after one of the tasks. The goal's last task
always ends in one. When its task has merged:

1. Run `marathon check` on each default branch that changed since the last checkpoint, and make a
   build that the architect can run. Put it where no later work writes over it.
2. Run a retro on the tasks since the last checkpoint (`commands/retro.md`).
3. Write one session brief for those tasks (`references/briefs/session-brief.md`), set State to
   `brief ready`, show it, and tell the architect that it waits, by the harness's notification where
   it has one. Nothing merges until the architect answers.

On **accept**, the team goes on to the next checkpoint, or syncs after the last task. A **redirect**
becomes the next task. One that changes the goal brief is settled in a plan round first.

## What the team stops for

BUILD's escalations hold (`references/build.md`, "Escalation"), with the goal brief in the task
brief's place: a one-way door that it doesn't name, a decision that its limits leave to the
architect, and scope beyond the goal. A Release line is within the limits only when the goal brief
names the tag. The team also stops when something on the list of what must never fail would lose a
test that guards it. Only the task that the question concerns waits. The others go on.

## When the context fills

The lead's context fills long before a goal ends, so it brings the record up to date after each
merge and before each wait. Where the harness summarizes a full context and goes on, the session
goes on as well, from the goal record. Otherwise it hands off (`commands/reset.md`).

# Interface design rules

These rules apply to a task that changes a client's interface: a screen that a person reads in a web
or terminal client. A CLI's line output or an API doesn't count.

## Drawing before building

A question about how a screen looks or behaves is settled on a drawing that the architect can try: a
small web page of its own. It is one HTML file in `.agent/state/drawings/` in the goal's root, which
has to ignore `.agent/state/`, or a private artifact where the harness has them and the architect
has allowed it, for a team in the goal brief's limits. An artifact may be two files, the page and
the app it frames. A drawing is no change to the project. What a settled principle or the handbook
already decides needs none. On a supervised goal, a changed screen without a drawing gets a short
sketch in text in round 1.

A drawing has:

- **One question,** with about four answers to it, switched by a button.
- **The product's own look:** its colors, type, and sizes, with made-up content.
- **The cases where the answers differ:** a wide, a middle, and a narrow width, in light and dark,
  with a long name, an empty list, something that failed, and something that waits.
- **What moves, moving.** A button that matters to the question can be pressed.
- **A recommendation,** with what each answer costs.

1. Read the code for what the screen does today, so that the drawing leaves nothing out.
2. The session engages the planner and draws before it enters plan mode, and looks at every answer
   at each width for what overflows.
3. Have a fresh agent say, from the code, whether it promises something that can't be built.
4. Ask the question as the plan round does (`references/briefs/plan-round.md`). It still stands on
   its own, and the link adds to it. On a goal that a team runs, the work goes on by the
   recommendation, and what the architect chooses otherwise is changed. A direction for the whole
   product is an escalation.
5. Write the choice into the notes, on the task's branch.

For a terminal client, the drawing shows the terminal's own grid.

## Captures that overflow

The task brief's slices name checks of captures taken with overflowing fixtures, such as a long
list, against the project's interface principles at the widths they name. Validate
(`references/build.md`, "The loop") runs them and lists them in Verify.

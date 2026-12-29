# Interface design rules

These rules apply to a task that changes a client's interface: a screen that a person reads in a web
or terminal client. A CLI's line output or an API doesn't count.

## Drawing before building

A question about how a screen looks or behaves is settled on a drawing that the architect can try: a
small web page of its own, made as an artifact where the harness has them, and otherwise as one HTML
file. What a settled principle or the handbook already decides needs no drawing.

A drawing has:

- **One question,** with about four answers to it, switched by a button.
- **The product's own look:** its colors, type, and sizes, with made-up content.
- **The cases where the answers differ:** a wide, a middle, and a narrow width, in light and dark,
  with a long name, an empty list, something that failed, and something that waits.
- **What moves, moving.** A button that matters to the question can be pressed.
- **A recommendation,** with what each answer costs.
- **Three questions at most,** at its end.

1. Read the code for what the screen does today, so that the drawing leaves nothing out.
2. Draw it, and look at every answer at each width for what overflows.
3. Have a builder say whether it promises something that can't be built.
4. Show it as the plan round presents a question (`references/briefs/plan-round.md`), with its link.
   On a goal that a team runs, the work goes on by the recommendation, and what the architect chooses
   otherwise is changed. A direction for the whole product waits for the answer.
5. Write the choice into the project's design notes, and take the questions off the drawing.

For a terminal client, the drawing shows the terminal's own grid.

## Captures that overflow

The task brief's slices name checks of captures taken with overflowing fixtures, such as a long list,
against the project's interface principles at the widths they name. Validate (`references/build.md`,
"The loop") runs them and lists them in Verify.

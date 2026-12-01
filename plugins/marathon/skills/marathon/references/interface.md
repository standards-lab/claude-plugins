# Interfaces

These rules apply to a task that changes a client's interface: one that changes a screen a person
reads in a web or terminal client. A CLI's line output or an API doesn't count.

- **Layout.** Round 1 of the task's plan adds **Layout** after **Currency**
  ([`references/briefs/plan-round.md`](./briefs/plan-round.md)): a fenced ASCII sketch of each
  changed screen's regions, toolbars, and scroll areas, at a wide and a narrow width. Code fences
  may surround these sketches as well as code ([`references/briefs.md`](./briefs.md)).
- **Overflowing captures.** The task brief's slices name checks of captures taken with
  overflowing fixtures, such as a long list, against the project's interface principles at the
  widths they name. Validate ([`references/build.md`](./build.md), "The loop") runs them and lists
  them in Verify.

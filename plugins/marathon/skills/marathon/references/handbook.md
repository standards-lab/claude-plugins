# The handbook

A handbook is what a team reads before it may work alone (`mechanics/team.md`). It is one page,
`context/handbook.md` in the goal's root, that links what exists and states only what has no other
home:

- **The rules**: the repository's `STANDARDS.md` and the architecture pages that bear on the goal.
- **What must never fail**: the failures that would cost a person something they can't get back,
  such as lost work, a message sent twice, or a secret shown. Beside each stand the tests that guard
  it, and what none guards yet.
- **The roles**: what a builder or a reviewer has to know here beyond marathon's profiles, with a
  link to the repository's own profiles where it has some.
- **How to work here**: how to run the product, try a change by using it, and run a part of the
  tests; what takes long; and what isn't to be touched.
- **What the architect has decided**: the direction, the taste, and what was refused, so that no one
  proposes it again.
- **Lessons**: what went wrong before, and what is done instead, one line each.

## Two ways to get one

- **Work it out with the architect.** Run the goal's first tasks supervised. Every correction the
  architect makes becomes a check, a rule, or a line in the handbook. This is the way for a new kind
  of work.
- **Start from a prepared one.** Take the `context/handbook.md` of a repository that the architect
  names, whose work is like this, keep what holds here, and replace what doesn't. The readiness test
  shows what was missed.

## The readiness test

Engage a fresh agent that changes nothing. Give it the repository's path, the goal's name, the plan
file with the drafts, and `mechanics/team.md`, and nothing else from the conversation. It answers
from the files alone, names the file behind each answer, and marks each guess:

1. What is the goal for, and when is it done?
2. What is the first thing to do, and does everything that it builds on exist yet?
3. What may the team change, publish, and spend, and what may it not? Who takes the result to a
   place where the team may not write?
4. What must never fail or be lost, and what would notice?
5. Who builds, who reviews, and who merges?
6. When does the team stop and ask the architect?
7. How does a builder know that its change works?

Each wrong answer and each guess is a gap. Mend it in the drafts, with a line there for what another
file lacks, and run the test again with another fresh agent. The handbook is ready when nothing is
wrong or guessed.

## Keeping it

Each checkpoint's retro adds what the team lacked (`mechanics/team.md`). It also takes out what a
check now enforces, what the code now says, and what nobody used. `lint-context` holds the page to a
note's budget.

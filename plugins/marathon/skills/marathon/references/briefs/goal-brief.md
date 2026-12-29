# Goal brief

The rules every format shares are in [`../briefs.md`](../briefs.md).

The goal brief is what the architect approves once for a goal that a team runs
(`mechanics/team.md`). It says where the team may go without asking, and where the architect looks
at the result. The goal record keeps it, under `## Goal brief`.

> ## Goal brief · v1.web
>
> **Outcome**
>
> People find a conversation they had last week, and pick it up again.
>
> **Checkpoints**
> 1. After `chats`: you find an old chat by its name and by a word that was said in it.
> 2. After `item-details`, the last task: you see what was read from a file without leaving it.
>
> **Limits**
> - Changes: the web client. The service stays as it is.
> - Publishes: pull requests in service-web, merged by the team, and private drawings. No release.
> - Spends: no paid model calls in tests.
>
> **Must never fail**
> - A message that a person wrote is lost, or sent twice.
> - An action runs that nobody approved.
>
> **Handbook**
>
> context/handbook.md in service-web. Readiness test passed: nothing guessed.

- **Outcome** says what a person can do once the goal holds, not what gets built.
- **Checkpoints** each name the task they follow and what the architect will try there. Put one
  where a wrong direction would be costly to carry further, and before anything that is hard to take
  back.
- **Limits** cover what the team changes, what it publishes or releases, and what it spends. A
  release lists its exact tags. What the limits don't name is a question for the architect.
- **Must never fail** gives the entries of the handbook's list that this goal can touch.
- The brief fits in 400 words.

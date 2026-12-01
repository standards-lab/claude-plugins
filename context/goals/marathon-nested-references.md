# goal · marathon-nested-references

- **State:** building
- **Task:** nested-references
- **Branch:** nested-references

## Tasks

1. [ ] nested-references

## Task brief · marathon-nested-references · nested-references

**Problem**

marathon v0.25.0's lint-references resolves every reference in a comment from the repository
root, and reads a reference that starts with `../` as pointing beside the repository. A web client
in a subdirectory usually cites the repository's docs by a path relative to the file, such as
`../../docs/chat.md`. Those references are skipped, so nothing checks them. capstone-mikoshi's
`web/` has 19 such skips, and the `lint-references-nested-package` eval fails, which holds
marathon's next release at the gate.

The chat-client retro also added interface design rules (layout sketches and overflow captures)
to the core plan-round format, the brief rules, the build loop and the planner profile. Every
session reads those files, but the rules apply only to a task that changes a client's interface.
The Unreleased changes then ship as marathon v0.26.0.

**Behaviors**

1. **The interface reference.** One reference in the marathon skill holds every interface design
   rule, and nothing else in the skill states one:
   - Plan round 1 of an interface task adds **Layout** after **Currency**: a fenced ASCII sketch
     of each changed screen's regions, toolbars and scroll areas, at a wide and a narrow width.
   - Code fences may surround those sketches.
   - Validate checks captures taken with overflowing fixtures, such as a long list, against the
     project's interface principles at the widths they name, and lists those checks in Verify.
   - The reference opens with its condition: a task changes a client's interface when it changes
     a screen a person reads in a web or terminal client. A CLI's line output or an API doesn't
     count.
2. **Pointers to it.**
   - The skill's index of references lists the interface reference with that condition.
   - The planner profile reads it only when the task meets the condition. It then sketches each
     screen in round 1 and writes the overflow-capture checks into the brief's slices and Verify.
   - The plan-round format, the shared brief rules and the build loop contain no interface rule
     and no pointer. The shared brief rules again allow code fences only around code.
3. **Resolving a `../` reference.** lint-references first tries the referencing file's own
   directory. If the first directory the reference names exists there, inside the repository, the
   reference resolves there. Otherwise it resolves beside the repository, as before.
4. **A missing page fails.** A `../` reference that resolves from the file's directory to a
   missing page prints the existing line `<file>:<line>: reference <path> does not resolve; fix
   the path or remove the reference`, and the run exits 1.
5. **Other references are unchanged.** A reference that doesn't start with `../` (one segment,
   `./`, or a first segment found at the root, beside the repository, or through the coordinator)
   resolves exactly as in v0.25.0. A `../` reference whose first directory isn't present from the
   file's directory keeps its current result: it resolves beside the repository, or is skipped
   with the same note.
6. **Results on real repositories.**
   - On the `lint-references-nested-package` fixture: no skip line, no line for the two existing
     pages, and the line for `web/src/notices.ts:2` reporting `../../docs/retired.md` as not
     resolving.
   - On capstone-mikoshi: no skip line in `web/`.
   - On claude-plugins: no new failure.
7. **Docs.** The command's documentation and marathon's configuration reference describe the
   resolution rule in Behaviors 3 to 5.
8. **Release v0.26.0.**
   - Every statement of marathon's version reads 0.26.0.
   - The changelog's Unreleased section becomes v0.26.0, with a summary paragraph and no empty
     Unreleased left behind. Its entries name the interface reference where they named the core
     files, and it gains an entry for nested-reference resolution.
   - No entry is marked as an extension contract change, so marathon-architecture's minimum stays
     0.19.0.
   - The release gate passes for `marathon/v0.26.0`.

**Test seams**
- lint-references' `Run`, called on temporary git repositories: its printed lines and exit status.
- The `lint-references-nested-package` eval, run by the release gate.
- The repository check (plugin consistency, word budgets and citations) for the prose slices.

**Slices**
1. **Upgrade claude-plugins.** claude-code 2.1.332 → 2.1.333 and node 26.13.1 → 26.14.0, nothing
   to adapt. Done when the currency command exits 0 and the check passes.
2. **The interface reference.** Moves the Layout sketch rule, the fenced-sketch exception and the
   overflow-capture check into one new reference with its condition (Behavior 1); adds the skill
   index entry and the planner profile's conditional read, replacing its sketch line (Behavior 2);
   removes the rules from the core files; lowers any word budget left more than a hundred words
   above its file. Check passes; a coherence read confirms no core playbook or profile states an
   interface rule.
3. **Resolving nested references.** `../` references resolve from the file's directory first
   (Behaviors 3–6). New tests: nested reference resolving from one and two directories down; a
   nested missing page failing with the existing line; a nested `../` reference still resolving
   beside the repository when its directory isn't present locally. Existing tests pass unchanged.
   Docs restate the rule (Behavior 7). Check passes; a run on capstone-mikoshi shows no skip line
   in `web/`.
4. **Cut v0.26.0.** Every version statement (plugin manifest, skill, configuration pin example,
   five command shims); Unreleased → v0.26.0 with summary, updated citations, the lint-references
   entry (Behavior 8). Check passes, and the release gate for `marathon/v0.26.0` passes, including
   the eval.

**Out of scope**
- Resolving references that don't start with `../` from the file's directory.
- Detecting nested packages by `package.json` or `go.mod`.
- Checking `#anchor`s.
- Changing capstone-mikoshi; moving its pin to v0.26.0 is its own task.
- The skip lines the eval fixtures' heredocs produce in claude-plugins' own run.
- Enforcing line width in the check.
- Defining a project's interface principles beyond where the interface reference says they are read.

**Door**

The prose and code changes are two-way. Pushing the `marathon/v0.26.0` tag is one-way: the
release reaches every consumer that installs marathon, and a released tag is never re-cut.

**Release**

`marathon/v0.26.0`

## Progress

slices 0/4 committed · standards — · spec — · editor —

## Decisions

- nested-references: interface design rules (Layout sketch, fenced sketches, overflow-capture
  checks) live only in the interface reference outside the briefs directory; core files keep none.
- nested-references: a task changes a client's interface when it changes a screen a person reads
  in a web or terminal client; a CLI's line output or an API doesn't count.
- nested-references: the skill's reference index and the planner profile point to the interface
  reference; the planner carries its checks into the brief's slices and Verify.
- nested-references: lint-references resolves a `../` reference from the file's directory when its
  first directory exists there inside the repository, otherwise beside the repository; no
  package-manifest detection.
- nested-references: a `../` reference that resolves from the file's directory to a missing page
  fails the run with the existing "does not resolve" line.

## Pending edits

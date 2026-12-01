# goal · marathon-nested-references

- **State:** idle
- **Task:** none
- **Branch:** none

## Tasks

1. [x] nested-references

## Decisions

- nested-references: lint-references doesn't detect nested packages by `package.json` or
  `go.mod`; a `../` reference resolves by the file's directory alone.
- nested-references: the gated marathon suite holds no case that grants Bash while eval's sandbox
  denies Bash writes and git; such cases live in `plugins/marathon/evals-bash/`, run by hand.

## Pending edits

- coordinator · roadmap/eval-bash-cases.toml: create the goal (return
  `lint-references-nested-package` to marathon's gated suite once `claude plugin eval` lets a
  run's Bash write its cwd and run git; today neither works, reproduced with a bare one-case plugin
  on Claude Code 2.1.333, and git is mapped to a null device by design); roadmap/index.toml: add it
  to `backlog`.

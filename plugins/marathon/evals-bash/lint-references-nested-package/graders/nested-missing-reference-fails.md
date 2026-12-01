---
type: regex
target:
  source: file
  path: lint-references.out
match: contains
flags: m
---
^web/src/notices\.ts:2: reference \.\./\.\./docs/retired\.md does not resolve

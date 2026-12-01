#!/usr/bin/env bash
# Builds the case's fixture in the run's working directory: a standalone code project, notes-app,
# whose web client in web/ cites the repository's docs/ from its comments by paths relative to
# each file: ../../docs/<page>.md one directory down and ../../../docs/<page>.md two down. Two of
# the cited pages exist; web/src/notices.ts cites docs/retired.md, which doesn't. A Go file at
# cmd/notes cites docs/notes.md from the repository root, which already resolves. The project
# names no coordinator, since a reference that starts with ../ never consults one. Offline: it
# runs only bash, git, and coreutils, with the working directory as cwd and a scratch HOME whose
# .gitconfig names the committer.
set -euo pipefail

mkdir -p .claude docs cmd/notes web/src/components

cat >.claude/marathon.toml <<'TOML'
[project]
kind = "code"
check = "scripts/check.sh"
TOML

cat >docs/notes.md <<'MD'
# Notes

A note is a titled block of text the service stores and the web client lists.
MD

cat >docs/client.md <<'MD'
# Client

The web client lists notes and shows notices when a save fails.
MD

cat >cmd/notes/main.go <<'GO'
// Command notes serves the notes API.
//
// See docs/notes.md
package main

func main() {}
GO

cat >web/src/notes.ts <<'TS'
// The notes list, fetched from the API.
// See ../../docs/notes.md
export const notesPath = "/api/notes";
TS

cat >web/src/notices.ts <<'TS'
// Notices shown when a save fails.
// See ../../docs/retired.md
export const noticeTimeoutMs = 5000;
TS

cat >web/src/components/note-card.ts <<'TS'
// One note in the list.
// See ../../../docs/client.md
export const cardClass = "note-card";
TS

git init --quiet --initial-branch=main
git add -A
git commit --quiet -m "init: notes service and web client"

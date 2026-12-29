---
feature: layout-migrate
infix: LAYOUT_MIGRATE
status: ACTIVE
resolved: '2026-12-29'
---

# Story : A throwaway tool that moves one project into the `vanadium/` layout

## Story

As Nicolas, I want a deterministic tool that moves one project from the former layout to `vanadium/` and rewrites the paths that name the old places, so that projects-migration runs the same command on every project of `sky.yaml` the same day, without an agent rewriting anything by hand.

## Context & goal

The epic gathers every Vanadium file of a project under `vanadium/`, with no compatibility with the former layout. Nine projects carry a root `features/` (4 to 26 epics, archives included), most a root `ubiquitous-language.md` and a `rooftop.yaml` whose `features` and `context.ubiquitousLanguage` keys name the old paths. In the plugin repository alone, 839 lines inside `features/` carry a `features/` path.

The tool lives in `go/cmd/layout-migrate` and runs with `go run`. The build compiles only `./cmd/vanadium` and `./cmd/launch`, so it never reaches `go/bin` nor the distribution. It runs on one working tree, moves with `git mv` so the history follows, and never commits: Nicolas reviews the diff and commits.

A `vanadium/` folder may already exist: in this repository, vanadium-ul writes `vanadium/ddd/domains.md` and `vanadium/ubiquitous-language/vanadium.ul.md` before the migration. Those files are kept byte for byte, and their presence never means "already migrated": a project is migrated when nothing is left to move nor rewrite.

This story covers the tool and its tests, proved on a fixture project of this repository. Running it on the projects, their open worktrees included, then deleting the tool, is projects-migration.

## What moves

- `features/` → `vanadium/features/`, `__done/`, `__cancelled/`, `__future/` and untracked epics included
- `ubiquitous-language.md` → `vanadium/ubiquitous-language/<project>.ul.md`, the project name given to the tool, and `vanadium/ddd/domains.md` written when absent, listing that single domain in the format of OQ-DOMAIN_UL-1 (`features/vanadium-folder/domain-ul/domain-ul.story.md`); an existing `domains.md` is left as is
- `vanadium.yaml` → `vanadium/vanadium.yaml`, when present
- in `rooftop.yaml`: `features` and `context.ubiquitousLanguage` rewritten to the new paths
- in every tracked text file, code included (`Design: features/…` headers, a bare `features/` in another product's code such as Skyscraper's): the paths that start at the project root and name a file or folder the move actually moved, and the relative links a move breaks; binary files are skipped; each rewrite outside Markdown and YAML is listed on its own in the report

Refused, nothing written: a working tree with modified or staged tracked files, or a move whose destination exists (`vanadium/features/`, `vanadium/vanadium.yaml`, the `.ul.md` when a root UL is there to move). Untracked files do not block, those under `features/` (the untracked epic `beta-release`) move with the rest.

## Acceptance Criteria

- AC-LAYOUT_MIGRATE-1 : Given a project in the former layout, When Nicolas runs the tool on it, Then its features, archives, UL and configuration sit under `vanadium/` as listed above, `git log --follow` on a moved story shows its history, and nothing is committed.
- AC-LAYOUT_MIGRATE-2 : Given documents and files that name a moved place by a path from the project root (`features/<epic>/…`, `ubiquitous-language.md`), When the tool runs, Then each such path names the new place; a relative link from a moved document to a file outside the moved tree, or from an unmoved document into the moved tree (`../features/<epic>/…`), still resolves; a path already under `vanadium/` stays as it is.
- AC-LAYOUT_MIGRATE-3 : Given a `rooftop.yaml` whose two keys name the old paths, When the tool runs, Then both name the new paths and every other line of the file is unchanged; a `rooftop.yaml` without the two keys is left unchanged, and a project without `rooftop.yaml` runs without error.
- AC-LAYOUT_MIGRATE-4 : Given two copies of the same project, When the tool runs on each, Then both results are byte for byte identical; run again on a migrated project, it changes nothing and says so.
- AC-LAYOUT_MIGRATE-5 : Given the fixture project of this repository (epics, archives, an untracked epic, a root UL, a `rooftop.yaml`, Go and Markdown files naming `features/` paths), When `go test ./...` runs in `go/`, Then a test migrates a throwaway git copy of it and compares the result to the expected tree; no other repository is read or written.
- AC-LAYOUT_MIGRATE-6 : Given the plugin build, When it runs, Then it produces no `layout-migrate` executable, in `go/bin` or elsewhere.
- AC-LAYOUT_MIGRATE-7 : Given the business edge cases, When they are replayed, Then a modified or staged tracked file, or a move whose destination exists, makes the tool refuse, name the cause and write nothing; a project such as this repository, with `vanadium/ddd/domains.md` and a `.ul.md` already there and no root UL, has its `features/` moved, both files left byte for byte, and is not reported as already migrated; an untracked epic under `features/` moves with the rest and is listed; in a worktree whose folder is not named after the project, the UL file takes the given project name; `src/features/`, the plugin glossary `skills/routine/references/ubiquitous-language.md` and a fixture path naming an epic the project does not have stay as they are; a `rooftop.yaml` key holding another value than the old path is left and reported; a project without root UL gets neither `.ul.md` nor `domains.md`.

## Boundaries

```likec4
specification {
  element package
  element external
  tag new
}
model {
  layoutMigrate = package 'cmd/layout-migrate' {
    #new
  }
  user = external 'Nicolas at a CLI'
  git = external 'git'
  user -> layoutMigrate 'CLI'
  layoutMigrate -> git 'CLI'
}
```

- CLI API of package `cmd/layout-migrate` in module `go` — new

```
go run ./cmd/layout-migrate <project dir> <project name>
  moves, rewrites, prints what it moved, rewrote (code rewrites listed apart), listed and left; commits nothing
  refuses, writing nothing, on modified or staged tracked files or a move whose destination exists
```

Client code: Nicolas, during projects-migration. No API of the plugin changes.

## Documentation updates

- change the package list of `go/go.archi.md` to add `cmd/layout-migrate`, maintainer tooling run with `go run`, never built — why: the package exists until projects-migration deletes it

---
feature: layout-migrate
infix: LAYOUT_MIGRATE
status: SUBMITTED
statusDate: '2026-12-29'
commit: 'b67add4'
resolved: '2026-12-29'
---

# Story : A throwaway tool that moves one project into the `vanadium/` layout

## Story

As Nicolas, I want a deterministic tool that moves one project from the former layout to `vanadium/` and rewrites the paths that name the old places, so that projects-migration runs the same command on every project of `sky.yaml` the same day, without an agent rewriting anything by hand.

## Context & goal

`go/cmd/layout-migrate`, run with `go run` and never built, moves `vanadium/features/`, the root UL and `vanadium.yaml` under `vanadium/` with `git mv`, writes `vanadium/ddd/domains.md` when absent, rewrites the paths the moves broke and the two keys of `rooftop.yaml`, and commits nothing. It is proved on a fixture project of this repository; running it on the projects, then deleting it, is projects-migration.

## Delivered

### Requirements

- R-LAYOUT_MIGRATE-01: Two positional arguments; `<project dir>` resolved through symlinks must equal `git rev-parse --show-toplevel` run in it; `<project name>` matches `^[a-z0-9][a-z0-9-]*$`. Otherwise exit 2, usage on stderr, nothing written.
- R-LAYOUT_MIGRATE-02: `git status --porcelain=v1 -z --untracked-files=no` lists any tracked file → each is a `modified` or `staged` cause (a file both modified and staged gives both). Untracked and ignored files never refuse.
- R-LAYOUT_MIGRATE-03: A destination that exists while its source exists is a `destination exists` cause: `vanadium/features` for `vanadium/features/`, `vanadium/vanadium.yaml` for `vanadium.yaml`, `vanadium/ubiquitous-language/<name>.ul.md` for `ubiquitous-language.md`. An existing `vanadium/ddd/domains.md` is never a cause.
- R-LAYOUT_MIGRATE-04: Any cause → exit 1, all causes on stderr, stdout empty, nothing written.
- R-LAYOUT_MIGRATE-21: `vanadium/features/` moves to `vanadium/features/` in one `git mv` of the folder, archives (`__done/`, `__cancelled/`, `__future/`), untracked and ignored files included. Before the move, `git ls-files --others --exclude-standard --directory -z vanadium/features/` gives the `untracked` lines, printed at their new path.
- R-LAYOUT_MIGRATE-22: The root `ubiquitous-language.md` moves to `vanadium/ubiquitous-language/<name>.ul.md`.
- R-LAYOUT_MIGRATE-23: When the root UL moved and `vanadium/ddd/domains.md` is absent, the tool writes it, LF endings, exactly: `# Domains`, a blank line, `- <name> — the whole project — [<name>.ul.md](../ubiquitous-language/<name>.ul.md)` (format of OQ-DOMAIN_UL-1; the description `the whole project` is fixed, the same for every project, rewritten later by hand or by simplified-ddd). When it exists it is printed `kept`. A project without root UL gets neither `.ul.md` nor `domains.md`.
- R-LAYOUT_MIGRATE-24: The root `vanadium.yaml`, when present, moves to `vanadium/vanadium.yaml`.
- R-LAYOUT_MIGRATE-25: Every file already under `vanadium/` before the run is left byte for byte and never rewritten; the existing `.ul.md` and `domains.md` are printed `kept`.
- R-LAYOUT_MIGRATE-41: The moved-path map holds `features` → `vanadium/features`, `vanadium/features/<e>` → `vanadium/features/<e>` for each entry `e` of `vanadium/features/` before the move (epic, archive folder, file, untracked included), and the root UL and `vanadium.yaml` when they moved. A path maps when it equals a key or lies under one; nothing else maps.
- R-LAYOUT_MIGRATE-42: The rewrite phase runs only when at least one move happened in the run. Its files: the tracked files after the moves, plus the untracked files moved under `vanadium/features/`, which stay untracked; minus binaries, symlinks, submodules, files that were under `vanadium/` before the run, and the root `rooftop.yaml` (R-LAYOUT_MIGRATE-61).
- R-LAYOUT_MIGRATE-43: Root-anchored token: `vanadium/features/`, `ubiquitous-language.md` or `vanadium.yaml` at the start of a line or after a byte outside `[A-Za-z0-9_.~/-]`, optionally preceded by `./` itself at such a place. `../features/`, `src/features/`, `vanadium/features/` and `skills/routine/references/ubiquitous-language.md` are therefore never tokens.
- R-LAYOUT_MIGRATE-44: A `vanadium/features/` token is rewritten to `vanadium/features/` when its first segment (bytes up to the next `/` or a byte among whitespace, quotes, backtick, `)`, `]`, `>`, `<`, `,`, `;`, `*`) is empty (bare `vanadium/features/`, `vanadium/features/<epic>`) or names an entry of the map; `./` is kept in front. `ubiquitous-language.md` and `vanadium.yaml` tokens are rewritten to their new path only when that file moved in the run.
- R-LAYOUT_MIGRATE-45: In `.md` files, the destinations of inline links and images (`](dest)`, `](<dest>)`) and of reference definitions (`[label]: dest` at line start) follow the relative rule instead of R-LAYOUT_MIGRATE-43: a destination that is not absolute, not a URL and not a bare `#fragment` is resolved from the old folder of its file; when the file moved or the resolved path maps, it is recomputed from the new folder of the file to the mapped target, fragment, query, title and trailing `/` kept; it is rewritten only when it differs. A destination resolving outside the project is left.
- R-LAYOUT_MIGRATE-46: A rewrite replaces only the token bytes: line endings, encoding, the other bytes of the line and the file mode are unchanged.
- R-LAYOUT_MIGRATE-47: `left` lines, only during a run that moved `vanadium/features/`: a `vanadium/features/` token whose first segment names no entry of the map (an epic the project does not have, a glob), and, outside `.md` and YAML files, a quoted literal `"features"` or `'features'`.
- R-LAYOUT_MIGRATE-48: A rewrite in a file whose extension is neither `.md`, `.yaml` nor `.yml` is printed as one `code` line per occurrence; the file gets no `rewritten` line.
- R-LAYOUT_MIGRATE-61: The root `rooftop.yaml` is edited line by line, never parsed and re-serialised. The `features` key at column 0, and the `ubiquitousLanguage` key indented inside the column-0 `context:` block (until the next non-blank, non-comment line at column 0), are rewritten when their value, quoted or not, is an old path: `features`, `vanadium/features/`, `./features`, `./vanadium/features/` → the same with `vanadium/` after the optional `./`; `ubiquitous-language.md`, `./ubiquitous-language.md` → `[./]vanadium/ubiquitous-language/<name>.ul.md`. Quotes, trailing comment and indentation are kept; every other line is unchanged.
- R-LAYOUT_MIGRATE-62: A key absent, or holding its new path, gives no line. A key holding another value, or an old path whose move did not happen in the run, is left and printed `left rooftop.yaml <key>: <value>`. No `rooftop.yaml` is not an error.
- R-LAYOUT_MIGRATE-81: stdout follows the format of §Boundaries; paths relative to `<project dir>`, `/` separators, no absolute path, no time, no colour.
- R-LAYOUT_MIGRATE-82: Nothing to move (no `vanadium/features/`, no root UL, no root `vanadium.yaml`) → exit 0, the single line `already migrated: nothing to move nor rewrite`, nothing written, whatever `vanadium/` holds.
- R-LAYOUT_MIGRATE-83: A write failure after the first write → exit 3, `layout-migrate: <step>: <error>` on stderr; no rollback.
- R-LAYOUT_MIGRATE-101: Package `main` in `go/cmd/layout-migrate`, standard library only; its entry file carries the `Design:` header to this document and the requirement IDs; no former name of the plugin in its sources nor its fixture.
- R-LAYOUT_MIGRATE-102: Fixture `go/cmd/layout-migrate/testdata/project/` (input) and `testdata/expected/` (result tree, `.git` excluded). Its epic names exist in no `vanadium/features/` of this repository. It carries: two epics, one under each of `__done/` and `__future/`, one epic left out of `git add` by the test, a root UL, a `rooftop.yaml` with both keys, Markdown with root-anchored paths and relative links both ways, a Go file with a `Design: features/…` header and a bare `"vanadium/features/"`, and the look-alikes of AC-LAYOUT_MIGRATE-7.
- R-LAYOUT_MIGRATE-103: Each test copies the fixture into `t.TempDir()`, in a folder not named after the project, runs `git init`, commits with an identity passed through the environment, then calls `run`. No test reads or writes outside its temp folder and `testdata/`; a test skips only when `git` is absent.
- R-LAYOUT_MIGRATE-104: `cmd/build` is not changed: its steps compile `./cmd/vanadium` and `./cmd/launch` only, which `TestBuildWritesSevenFilesThenTheFingerprintLast` already pins; `go/bin` is rebuilt for the new fingerprint.

### Acceptance Criteria

- AC-LAYOUT_MIGRATE-1 : Given a project in the former layout, When Nicolas runs the tool on it, Then its features, archives, UL and configuration sit under `vanadium/` as listed above, `git log --follow` on a moved story shows its history, and nothing is committed.
- AC-LAYOUT_MIGRATE-2 : Given documents and files that name a moved place by a path from the project root (`vanadium/features/<epic>/…`, `ubiquitous-language.md`), When the tool runs, Then each such path names the new place; a relative link from a moved document to a file outside the moved tree, or from an unmoved document into the moved tree (`../features/<epic>/…`), still resolves; a path already under `vanadium/` stays as it is.
- AC-LAYOUT_MIGRATE-3 : Given a `rooftop.yaml` whose two keys name the old paths, When the tool runs, Then both name the new paths and every other line of the file is unchanged; a `rooftop.yaml` without the two keys is left unchanged, and a project without `rooftop.yaml` runs without error.
- AC-LAYOUT_MIGRATE-4 : Given two copies of the same project, When the tool runs on each, Then both results are byte for byte identical; run again on a migrated project, it changes nothing and says so.
- AC-LAYOUT_MIGRATE-5 : Given the fixture project of this repository (epics, archives, an untracked epic, a root UL, a `rooftop.yaml`, Go and Markdown files naming `vanadium/features/` paths), When `go test ./...` runs in `go/`, Then a test migrates a throwaway git copy of it and compares the result to the expected tree; no other repository is read or written.
- AC-LAYOUT_MIGRATE-6 : Given the plugin build, When it runs, Then it produces no `layout-migrate` executable, in `go/bin` or elsewhere.
- AC-LAYOUT_MIGRATE-7 : Given the business edge cases, When they are replayed, Then a modified or staged tracked file, or a move whose destination exists, makes the tool refuse, name the cause and write nothing; a project such as this repository, with `vanadium/ddd/domains.md` and a `.ul.md` already there and no root UL, has its `vanadium/features/` moved, both files left byte for byte, and is not reported as already migrated; an untracked epic under `vanadium/features/` moves with the rest and is listed; in a worktree whose folder is not named after the project, the UL file takes the given project name; `src/features/`, the plugin glossary `skills/routine/references/ubiquitous-language.md` and a fixture path naming an epic the project does not have stay as they are; a `rooftop.yaml` key holding another value than the old path is left and reported; a project without root UL gets neither `.ul.md` nor `domains.md`.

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

## Decisions

- 2026-12-29 — Files already under `vanadium/` are kept byte for byte; the tool refuses only when the destination of a moved file or folder exists. Why: this repository gets vanadium-ul before its own migration. Ref: Gap-LAYOUT_MIGRATE-1
- 2026-12-29 — A bare `vanadium/features/` in code is rewritten like any moved path, each rewrite outside Markdown and YAML listed apart in the report. Why: Skyscraper's code names it. Ref: OQ-LAYOUT_MIGRATE-2
- 2026-12-29 — The exit-3 path of R-LAYOUT_MIGRATE-83 ships without a test. Why: a write failure after the first write is hard to provoke in a throwaway tool run once by projects-migration.

## Documentation updates

- added `cmd/layout-migrate/` to the `## Sources` list of `go/README.md`
- added `cmd/layout-migrate` to the package list of `go/go.archi.md` (commit 9b62168)

## Dependencies

- Blocks: projects-migration, which runs the tool on every project and worktree, then deletes the package (and its `go/README.md` bullet) and rebuilds `go/bin`.

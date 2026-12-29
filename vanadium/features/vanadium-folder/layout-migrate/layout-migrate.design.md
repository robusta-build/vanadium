---
feature: layout-migrate
infix: LAYOUT_MIGRATE
status: IMPLEMENTED
statusDate: '2026-12-29'
commit: 'b67add4'
sources: '[story](layout-migrate.story.md), [brainstorm](layout-migrate.brainstorm.md), [epic](../vanadium-folder.epic.md)'
---

# Design: A throwaway tool that moves one project into the `vanadium/` layout

Status note: validated by boss atw

## Goal

A new package `cmd/layout-migrate` in module `go`, run with `go run`, never built: it checks a working tree, moves `vanadium/features/`, the root UL and `vanadium.yaml` under `vanadium/` with `git mv`, writes `vanadium/ddd/domains.md` when absent, rewrites the paths the moves broke and the two keys of `rooftop.yaml`, prints a report and commits nothing. Why and scope: [story](layout-migrate.story.md).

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
cd go && go run ./cmd/layout-migrate <project dir> <project name>

<project dir>    top level of a git working tree (main or linked worktree)
<project name>   ^[a-z0-9][a-z0-9-]*$, names the domain: vanadium/ubiquitous-language/<name>.ul.md

exit 0   moved and rewrote, or nothing to move ("already migrated"); nothing committed
exit 1   refused: modified or staged tracked file, or a move destination exists; nothing written
exit 2   usage: wrong arguments, invalid name, directory not the top level of a working tree; nothing written
exit 3   write failure after the first write; the tree is partial, stderr names the failed step

stdout (exit 0), one line per item, sections in this order, items sorted by path:
  moved      <old> -> <new>
  written    vanadium/ddd/domains.md
  kept       <path under vanadium/ already there>
  untracked  <new path>                          untracked file or folder moved with vanadium/features/
  rewritten  <path> <count>                      Markdown and YAML files
  code       <path>:<line> <old> -> <new>        one line per rewrite in any other file
  rooftop    <key>: <old> -> <new>
  left       <path>:<line> <token>               look-alike not rewritten (see R-LAYOUT_MIGRATE-47)
  left       rooftop.yaml <key>: <value>
  then exactly one of:
  done: <n> moved, <m> files rewritten, nothing committed
  already migrated: nothing to move nor rewrite

stderr (exit 1): one line per cause, all causes listed
  layout-migrate: refused: modified <path> | staged <path> | destination exists <path>
```

Client code: Nicolas, during projects-migration. The package imports the Go standard library only, no package of module `go`, so it is deleted alone. No API of the plugin changes.

Guarantees:

- Every check runs before the first write; a refusal or a usage error leaves the tree byte for byte.
- Reads and writes only inside `<project dir>`; calls no process but `git`; never runs `git commit`, `git add` or `git push`.
- The same input tree gives the same output tree and the same stdout, whatever the folder name of `<project dir>`.

## Technical Constraints

- Go 1.23 (`go/go.mod`), standard library only; `git` called as a process with `-C <project dir>` and `-z` on every listing; paths sorted by byte order (`sort.Strings`).
- `git mv features vanadium/features` renames the folder whole, untracked and ignored files included; it needs `vanadium/` to exist first, and `vanadium/ubiquitous-language/` before the UL move. A `vanadium/features/` holding no tracked file is renamed with `os.Rename`, same for an untracked root UL or `vanadium.yaml`.
- `git log --follow` finds a moved story when its content stays above git's 50 % similarity after the rewrites; the rewrites change a few lines per document.
- Binary detection: a NUL byte in the first 8000 bytes, the probe git uses. The probe of `internal/formernames` lives in a `_test.go` file and is not importable; the package carries its own.
- `cmd/build` fingerprints every non-test, non-Markdown file under `go/` outside `testdata/`: adding `cmd/layout-migrate/*.go` changes the sources fingerprint, so `go/bin` is rebuilt with the branch, in the rebuild layout-executable already needs, and `go run ./cmd/build check` exits 0 at submit. `cmd/build` gets no exclusion for the package: it would outlive the deleted tool; projects-migration rebuilds once more after the deletion.
- `.gitattributes` sets `go/** text eol=lf`: the binary fixture file is written by the test into its throwaway copy, never committed under `testdata/`.
- The tests call the CLI in-process through a `run(args []string, stdout, stderr io.Writer) int` seam of package `main`, as `cmd/build` does; `main` only calls `os.Exit(run(...))`.
- On this repository, projects-migration makes the tool rewrite its own sources and fixture (a bare `vanadium/features/` in the fixture becomes `vanadium/features/`). Harmless: `go run` has compiled them and the tool is deleted right after.

## Requirements

### Preconditions

- R-LAYOUT_MIGRATE-01: Two positional arguments; `<project dir>` resolved through symlinks must equal `git rev-parse --show-toplevel` run in it; `<project name>` matches `^[a-z0-9][a-z0-9-]*$`. Otherwise exit 2, usage on stderr, nothing written.
- R-LAYOUT_MIGRATE-02: `git status --porcelain=v1 -z --untracked-files=no` lists any tracked file → each is a `modified` or `staged` cause (a file both modified and staged gives both). Untracked and ignored files never refuse.
- R-LAYOUT_MIGRATE-03: A destination that exists while its source exists is a `destination exists` cause: `vanadium/features` for `vanadium/features/`, `vanadium/vanadium.yaml` for `vanadium.yaml`, `vanadium/ubiquitous-language/<name>.ul.md` for `ubiquitous-language.md`. An existing `vanadium/ddd/domains.md` is never a cause.
- R-LAYOUT_MIGRATE-04: Any cause → exit 1, all causes on stderr, stdout empty, nothing written.

### Moves

- R-LAYOUT_MIGRATE-21: `vanadium/features/` moves to `vanadium/features/` in one `git mv` of the folder, archives (`__done/`, `__cancelled/`, `__future/`), untracked and ignored files included. Before the move, `git ls-files --others --exclude-standard --directory -z vanadium/features/` gives the `untracked` lines, printed at their new path.
- R-LAYOUT_MIGRATE-22: The root `ubiquitous-language.md` moves to `vanadium/ubiquitous-language/<name>.ul.md`.
- R-LAYOUT_MIGRATE-23: When the root UL moved and `vanadium/ddd/domains.md` is absent, the tool writes it, LF endings, exactly: `# Domains`, a blank line, `- <name> — the whole project — [<name>.ul.md](../ubiquitous-language/<name>.ul.md)` (format of OQ-DOMAIN_UL-1; the description `the whole project` is fixed, the same for every project, rewritten later by hand or by simplified-ddd). When it exists it is printed `kept`. A project without root UL gets neither `.ul.md` nor `domains.md`.
- R-LAYOUT_MIGRATE-24: The root `vanadium.yaml`, when present, moves to `vanadium/vanadium.yaml`.
- R-LAYOUT_MIGRATE-25: Every file already under `vanadium/` before the run is left byte for byte and never rewritten; the existing `.ul.md` and `domains.md` are printed `kept`.

### Path rewrites

- R-LAYOUT_MIGRATE-41: The moved-path map holds `features` → `vanadium/features`, `vanadium/features/<e>` → `vanadium/features/<e>` for each entry `e` of `vanadium/features/` before the move (epic, archive folder, file, untracked included), and the root UL and `vanadium.yaml` when they moved. A path maps when it equals a key or lies under one; nothing else maps.
- R-LAYOUT_MIGRATE-42: The rewrite phase runs only when at least one move happened in the run. Its files: the tracked files after the moves, plus the untracked files moved under `vanadium/features/`, which stay untracked; minus binaries, symlinks, submodules, files that were under `vanadium/` before the run, and the root `rooftop.yaml` (R-LAYOUT_MIGRATE-61).
- R-LAYOUT_MIGRATE-43: Root-anchored token: `vanadium/features/`, `ubiquitous-language.md` or `vanadium.yaml` at the start of a line or after a byte outside `[A-Za-z0-9_.~/-]`, optionally preceded by `./` itself at such a place. `../features/`, `src/features/`, `vanadium/features/` and `skills/routine/references/ubiquitous-language.md` are therefore never tokens.
- R-LAYOUT_MIGRATE-44: A `vanadium/features/` token is rewritten to `vanadium/features/` when its first segment (bytes up to the next `/` or a byte among whitespace, quotes, backtick, `)`, `]`, `>`, `<`, `,`, `;`, `*`) is empty (bare `vanadium/features/`, `vanadium/features/<epic>`) or names an entry of the map; `./` is kept in front. `ubiquitous-language.md` and `vanadium.yaml` tokens are rewritten to their new path only when that file moved in the run.
- R-LAYOUT_MIGRATE-45: In `.md` files, the destinations of inline links and images (`](dest)`, `](<dest>)`) and of reference definitions (`[label]: dest` at line start) follow the relative rule instead of R-LAYOUT_MIGRATE-43: a destination that is not absolute, not a URL and not a bare `#fragment` is resolved from the old folder of its file; when the file moved or the resolved path maps, it is recomputed from the new folder of the file to the mapped target, fragment, query, title and trailing `/` kept; it is rewritten only when it differs. A destination resolving outside the project is left.
- R-LAYOUT_MIGRATE-46: A rewrite replaces only the token bytes: line endings, encoding, the other bytes of the line and the file mode are unchanged.
- R-LAYOUT_MIGRATE-47: `left` lines, only during a run that moved `vanadium/features/`: a `vanadium/features/` token whose first segment names no entry of the map (an epic the project does not have, a glob), and, outside `.md` and YAML files, a quoted literal `"features"` or `'features'`.
- R-LAYOUT_MIGRATE-48: A rewrite in a file whose extension is neither `.md`, `.yaml` nor `.yml` is printed as one `code` line per occurrence; the file gets no `rewritten` line.

### `rooftop.yaml`

- R-LAYOUT_MIGRATE-61: The root `rooftop.yaml` is edited line by line, never parsed and re-serialised. The `features` key at column 0, and the `ubiquitousLanguage` key indented inside the column-0 `context:` block (until the next non-blank, non-comment line at column 0), are rewritten when their value, quoted or not, is an old path: `features`, `vanadium/features/`, `./features`, `./vanadium/features/` → the same with `vanadium/` after the optional `./`; `ubiquitous-language.md`, `./ubiquitous-language.md` → `[./]vanadium/ubiquitous-language/<name>.ul.md`. Quotes, trailing comment and indentation are kept; every other line is unchanged.
- R-LAYOUT_MIGRATE-62: A key absent, or holding its new path, gives no line. A key holding another value, or an old path whose move did not happen in the run, is left and printed `left rooftop.yaml <key>: <value>`. No `rooftop.yaml` is not an error.

### Report and exit

- R-LAYOUT_MIGRATE-81: stdout follows the format of §Boundaries; paths relative to `<project dir>`, `/` separators, no absolute path, no time, no colour.
- R-LAYOUT_MIGRATE-82: Nothing to move (no `vanadium/features/`, no root UL, no root `vanadium.yaml`) → exit 0, the single line `already migrated: nothing to move nor rewrite`, nothing written, whatever `vanadium/` holds.
- R-LAYOUT_MIGRATE-83: A write failure after the first write → exit 3, `layout-migrate: <step>: <error>` on stderr; no rollback.

### Package, fixture, build

- R-LAYOUT_MIGRATE-101: Package `main` in `go/cmd/layout-migrate`, standard library only; its entry file carries the `Design:` header to this document and the requirement IDs; no former name of the plugin in its sources nor its fixture.
- R-LAYOUT_MIGRATE-102: Fixture `go/cmd/layout-migrate/testdata/project/` (input) and `testdata/expected/` (result tree, `.git` excluded). Its epic names exist in no `vanadium/features/` of this repository. It carries: two epics, one under each of `__done/` and `__future/`, one epic left out of `git add` by the test, a root UL, a `rooftop.yaml` with both keys, Markdown with root-anchored paths and relative links both ways, a Go file with a `Design: features/…` header and a bare `"vanadium/features/"`, and the look-alikes of AC-LAYOUT_MIGRATE-7.
- R-LAYOUT_MIGRATE-103: Each test copies the fixture into `t.TempDir()`, in a folder not named after the project, runs `git init`, commits with an identity passed through the environment, then calls `run`. No test reads or writes outside its temp folder and `testdata/`; a test skips only when `git` is absent.
- R-LAYOUT_MIGRATE-104: `cmd/build` is not changed: its steps compile `./cmd/vanadium` and `./cmd/launch` only, which `TestBuildWritesSevenFilesThenTheFingerprintLast` already pins; `go/bin` is rebuilt for the new fingerprint.

## Acceptance Criteria

- AC-LAYOUT_MIGRATE-1 : Given a project in the former layout, When Nicolas runs the tool on it, Then its features, archives, UL and configuration sit under `vanadium/` as listed above, `git log --follow` on a moved story shows its history, and nothing is committed.
- AC-LAYOUT_MIGRATE-2 : Given documents and files that name a moved place by a path from the project root (`vanadium/features/<epic>/…`, `ubiquitous-language.md`), When the tool runs, Then each such path names the new place; a relative link from a moved document to a file outside the moved tree, or from an unmoved document into the moved tree (`../features/<epic>/…`), still resolves; a path already under `vanadium/` stays as it is.
- AC-LAYOUT_MIGRATE-3 : Given a `rooftop.yaml` whose two keys name the old paths, When the tool runs, Then both name the new paths and every other line of the file is unchanged; a `rooftop.yaml` without the two keys is left unchanged, and a project without `rooftop.yaml` runs without error.
- AC-LAYOUT_MIGRATE-4 : Given two copies of the same project, When the tool runs on each, Then both results are byte for byte identical; run again on a migrated project, it changes nothing and says so.
- AC-LAYOUT_MIGRATE-5 : Given the fixture project of this repository (epics, archives, an untracked epic, a root UL, a `rooftop.yaml`, Go and Markdown files naming `vanadium/features/` paths), When `go test ./...` runs in `go/`, Then a test migrates a throwaway git copy of it and compares the result to the expected tree; no other repository is read or written.
- AC-LAYOUT_MIGRATE-6 : Given the plugin build, When it runs, Then it produces no `layout-migrate` executable, in `go/bin` or elsewhere.
- AC-LAYOUT_MIGRATE-7 : Given the business edge cases, When they are replayed, Then a modified or staged tracked file, or a move whose destination exists, makes the tool refuse, name the cause and write nothing; a project such as this repository, with `vanadium/ddd/domains.md` and a `.ul.md` already there and no root UL, has its `vanadium/features/` moved, both files left byte for byte, and is not reported as already migrated; an untracked epic under `vanadium/features/` moves with the rest and is listed; in a worktree whose folder is not named after the project, the UL file takes the given project name; `src/features/`, the plugin glossary `skills/routine/references/ubiquitous-language.md` and a fixture path naming an epic the project does not have stay as they are; a `rooftop.yaml` key holding another value than the old path is left and reported; a project without root UL gets neither `.ul.md` nor `domains.md`.

Edge cases to test:

- A modified tracked file, a staged one, and an existing `vanadium/features/`: one run lists the three causes, exit 1, tree unchanged.
- This repository's shape: `vanadium/ddd/domains.md` and `vanadium/ubiquitous-language/<name>.ul.md` committed, no root UL: `vanadium/features/` moves, both files `kept` and byte for byte, no `already migrated` line.
- An untracked epic under `vanadium/features/`: moved, printed `untracked`, its root-anchored paths rewritten, still untracked.
- A copy folder named `<project>-wt-branch`: the UL lands at `<name>.ul.md` from the argument.
- An unmoved `docs/guide.md` linking `../features/<epic>/x.story.md`, and a moved story linking `../../README.md`: both links resolve after the run.
- `vanadium/features/<epic>/…`, `src/features/…`, `../features/…` in prose, `skills/routine/references/ubiquitous-language.md`, `vanadium/features/<epic absent>/…`: unchanged; the last one printed `left`.
- A bare `"vanadium/features/"` and a `Design: vanadium/features/<epic>/…` header in a Go file: rewritten, each printed as a `code` line.
- `rooftop.yaml` with both old keys, without them, with `features: docs/stories`, and absent: rewritten, unchanged, left and reported, no error.
- A binary file holding `vanadium/features/` bytes after a NUL: unchanged.
- Second run on the migrated copy: `already migrated`, tree unchanged; two copies migrated: identical trees and stdout.

## Dependencies

- Depends on: the `domains.md` format fixed by domain-ul (epic decision, Ref OQ-DOMAIN_UL-1); the files written by vanadium-ul, kept by this tool.
- Blocks: projects-migration, which runs the tool on every project and worktree, runs `go test ./...` in `go/` after this repository's run, then deletes the package and rebuilds `go/bin`.

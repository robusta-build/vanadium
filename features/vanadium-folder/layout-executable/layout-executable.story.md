---
feature: layout-executable
infix: LAYOUT_EXECUTABLE
status: SUBMITTED
statusDate: '2026-12-29'
commit: '3d4a4e0'
resolved: '2026-12-29'
dependsOn: layout-docs
---

# Story : The executable reads and writes the project under `vanadium/`

## Story

As Nicolas, I want the `vanadium` executable to find the epics, stories, bulks and configuration of a project under its `vanadium/` folder, so that the agents rewritten by layout-docs and the executable they call agree on one layout.

## Context & goal

The epic moves every Vanadium file of a project under `vanadium/`, with no compatibility with the former layout. Package `config` now names the `vanadium/` folder once and exposes the features folder beside the configuration file; `harness` and `hook` call it, and every fixture of `go/` builds its project under `vanadium/`. The UL files, the agents and docs, and this repository's own `features/` move with domain-ul, layout-docs and layout-migrate.

## Delivered

### Requirements

- R-LAYOUT_EXECUTABLE-01: `config.Path(root)` returns `<root>/vanadium/vanadium.yaml`; `Load` and `Init` read and write that path only.
- R-LAYOUT_EXECUTABLE-02: `config.FeaturesDir(root)` returns `<root>/vanadium/features`; no other code of `config`, `harness` or `hook` joins a `features` folder.
- R-LAYOUT_EXECUTABLE-03: `Load` never reads `<root>/vanadium.yaml`; an invalid `vanadium/vanadium.yaml` returns its error whatever the root holds.
- R-LAYOUT_EXECUTABLE-04: `Init` creates `<root>/vanadium/` when absent, creates only the file when the folder exists, and returns `ErrExists` without writing when the file exists.
- R-LAYOUT_EXECUTABLE-05: `File` stays `vanadium.yaml`: the `Source` label of `config show`, the `ErrExists` message and the `Line` prefix are unchanged.
- R-LAYOUT_EXECUTABLE-06: the doc comments of `Load` and `Init` name `<root>/vanadium/vanadium.yaml`.
- R-LAYOUT_EXECUTABLE-21: target resolution, epic folders, story index and status sync read `config.FeaturesDir(root)`; `excludedFolders` (`__done`, `__cancelled`, `__future`, `__chore`) are skipped as before.
- R-LAYOUT_EXECUTABLE-22: `.harness-state.json` and `.harness-denied.jsonl` stay at the worktree root.
- R-LAYOUT_EXECUTABLE-41: `featureFolders` searches `vanadium/features/<slug>` and `vanadium/features/*/<slug>` of the project, nothing at the root.
- R-LAYOUT_EXECUTABLE-42: `welcomeMessage` reads "An optional vanadium/vanadium.yaml sets agent levels and harness defaults; vanadium config init writes its template.", the rest unchanged.
- R-LAYOUT_EXECUTABLE-43: a project in the former layout gets no notice: no new message, no new warning.
- R-LAYOUT_EXECUTABLE-61: no code change; the `groupOf` comment shows `vanadium/features/x/better-bulkman.design.md`.
- R-LAYOUT_EXECUTABLE-62: the corpus, golden and synthetic testdata place their epics under `vanadium/features/`; the source paths of the golden reports and dry runs carry `vanadium/features/…`.
- R-LAYOUT_EXECUTABLE-81: every fixture of `cmd/vanadium`, `internal/config`, `internal/harness`, `internal/hook`, `internal/bulker` and `internal/frontmattercmd` builds its project under `vanadium/`.
- R-LAYOUT_EXECUTABLE-82: a fixture that builds a root `features/` or a root `vanadium.yaml` exists only to prove the former layout is ignored, and its test name says so (`FormerLayout`).
- R-LAYOUT_EXECUTABLE-83: the former-names guard and its test (`internal/formernames`) are out of this story.

### Acceptance Criteria

- AC-LAYOUT_EXECUTABLE-1 : Given a project whose stories live under `vanadium/features/`, When a harness run targets a story or an epic, Then it finds its stories, archives included, and syncs their statuses as before.
- AC-LAYOUT_EXECUTABLE-2 : Given an epic under `vanadium/features/`, When `vanadium bulker` gathers or resolves it, Then the bulk is written beside the epic and the answers reach their source documents, as before.
- AC-LAYOUT_EXECUTABLE-3 : Given a project with `vanadium/vanadium.yaml`, When a command or the SessionStart hook reads the configuration, Then the agent levels, the harness defaults and the audit come from that file, and the welcome message names `vanadium/vanadium.yaml`.
- AC-LAYOUT_EXECUTABLE-4 : Given a project with no `vanadium/` folder, When `vanadium config init` runs, Then it creates `vanadium/vanadium.yaml`, the folder included; with a `vanadium/` folder already present, it creates only the file and leaves the folder's content untouched; an existing file is still refused.
- AC-LAYOUT_EXECUTABLE-5 : Given a hook event naming a feature slug, When the audit looks for its folder, Then it searches `vanadium/features/<slug>` and `vanadium/features/*/<slug>`.
- AC-LAYOUT_EXECUTABLE-6 : Given the business edge cases, When they are replayed, Then a project still in the former layout behaves as a project with no story and no configuration, with no notice; a linked worktree still in the former layout while its main checkout is migrated reads its own root and finds no story and no configuration, with no notice; a root `vanadium.yaml` is ignored, and an invalid `vanadium/vanadium.yaml` beside a valid root one reports the error of `vanadium/vanadium.yaml`, never falling back; a slug present only in a root `features/` of the project's own code is not found; a `vanadium/` folder without `features/` is a project with no story; a replay at a ref older than the migration finds no story; the archive folders (`__done`, `__cancelled`, `__future`, `__chore`) stay skipped under `vanadium/features/`.
- AC-LAYOUT_EXECUTABLE-7 : Given the tests and testdata of `go/`, When `go test ./...` runs, Then every fixture builds its project under `vanadium/`, and no test builds a root `features/` or a root `vanadium.yaml`, except the fixtures of the former-layout edge cases of AC-LAYOUT_EXECUTABLE-6, named as such in their test.

## Boundaries

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  vanadium = app 'Vanadium'
  go = module {
    #modified
  }
  user = external 'Nicolas at a CLI'
  vanadium -> go 'CLI'
  user -> go 'CLI'
}
```

- CLI API of module `go` — modified

```
vanadium harness …            stories and epics read under <root>/vanadium/features/
vanadium bulker <epic> …      unchanged: epic path given by the caller, now under vanadium/features/; bulk beside the epic
vanadium config get|show|init <root>/vanadium/vanadium.yaml; init creates vanadium/ when absent
vanadium hook …               configuration from <root>/vanadium/vanadium.yaml; audit folders under vanadium/features/
```

Invocations, exit codes and stdout formats unchanged; no new command, no new flag.

- library API of package `config` in module `go` — modified: the single owner of the layout; `harness` and `hook` already import it, no new dependency.

```ts
type Config // already known

interface ProjectFiles {
  /** <root>/vanadium/vanadium.yaml */
  Path(root);
  /** <root>/vanadium/features: the single place the features folder is named */
  FeaturesDir(root);
  /** reads Path(root); absent file: empty Config */
  Load(root);
  /** creates vanadium/ when absent, refuses an existing file */
  Init(root, content);
}
```

- library API of packages `harness` and `hook` in module `go` — modified: same functions; the features folder comes from `config`.

## Decisions

- 2026-12-29 — No compatibility with the former layout: a root `features/` or `vanadium.yaml` is ignored, with no notice. Why: layout-migrate moves the projects the same day.
- 2026-12-29 — `.harness-state.json` and `.harness-denied.jsonl` stay at the project root. Why: untracked runtime files; a later story moves them if wanted.
- 2026-12-29 — The bulker code does not change, only its testdata and the `groupOf` comment. Why: it reads only the epic path its caller gives. Ref: Gap-LAYOUT_EXECUTABLE-1

## Documentation updates

- changed the package doc of `go/internal/config`
- created the `internal/config/` entry, owner of the project layout, in `go/README.md`
- changed the `--target` paths in `go/internal/harness/README.md`
- change the `features/` paths in `go/go.archi.md` (lines 181-182), `go/cmd/vanadium/vanadium.archi.md` (line 58) and `go/internal/harness/harness.archi.md` (lines 53, 217, 218) — why: they still name the former layout; archi files are outside docman's scope

## Dependencies

- layout-docs: lifted

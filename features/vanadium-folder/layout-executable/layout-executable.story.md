---
feature: layout-executable
infix: LAYOUT_EXECUTABLE
status: ACTIVE
resolved: '2026-12-29'
dependsOn: layout-docs
---

# Story : The executable reads and writes the project under `vanadium/`

## Story

As Nicolas, I want the `vanadium` executable to find the epics, stories, bulks and configuration of a project under its `vanadium/` folder, so that the agents rewritten by layout-docs and the executable they call agree on one layout.

## Context & goal

The epic moves every Vanadium file of a project under `vanadium/`, with no compatibility with the former layout. In `go/` the old paths are two hard-coded joins on `features` (`featuresDir` of the harness, `featureFolders` of the audit hook) and the `config.File` join of `vanadium.yaml` to the project root, plus about 320 lines of tests and testdata that build a `features/` tree or a root `vanadium.yaml`. The bulker joins no `features` folder: it resolves the epic path its caller gives, so its work is its testdata and the `groupOf` comment.

The `vanadium/` folder is named once, in package `config`, which exposes the features folder beside the configuration file; `harness` and `hook` call it.

layout-docs, this story and domain-ul run in that order on one branch and reach `develop` together; this repository and the other projects of `sky.yaml` are migrated afterwards by layout-migrate, the same day. Until then nothing reads the new binary: the agents call the one built on the main checkout.

Out of this story: the UL files (domain-ul), the agents and docs (layout-docs), the `Design:` header comments and the former-names guard of this repository, which point at this repository's own `features/` and move with its migration. The harness runtime files `.harness-state.json` and `.harness-denied.jsonl` stay at the project root, untracked and git-excluded; a later story moves them if wanted. A harness replay at a ref older than the migration finds no story: harness-tuning replays refs taken after projects-migration, and the replay gets no compatibility code.

## Acceptance Criteria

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
  file(root);
  /** <root>/vanadium/features: the single place the features folder is named */
  featuresDir(root);
  /** reads file(root); absent file: empty Config */
  load(root);
  /** creates vanadium/ when absent, refuses an existing file */
  init(root);
}
```

- library API of packages `harness` and `hook` in module `go` — modified: same functions; the features folder comes from `config`.

## Documentation updates

- change the paths of `features/` and `vanadium.yaml` in `go/README.md`, `go/go.archi.md` and `go/cmd/vanadium/vanadium.archi.md` — why: they describe where the executable reads the project.
- change the package doc of `go/internal/config` — why: it places `vanadium.yaml` at the project root.

## Dependencies

- layout-docs: first of the three stories on the shared branch; the agents name the new paths before the executable reads them.

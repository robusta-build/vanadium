---
feature: layout-executable
infix: LAYOUT_EXECUTABLE
status: IMPLEMENTED
statusDate: '2026-12-29'
commit: '3d4a4e0'
sources: '[story](layout-executable.story.md), [brainstorm](layout-executable.brainstorm.md), [epic](../vanadium-folder.epic.md)'
---

# Design: The executable reads and writes the project under `vanadium/`

Status note: validated by boss atw

## Goal

Package `config` of module `go` becomes the single owner of the project layout: it joins `<root>/vanadium/vanadium.yaml` and `<root>/vanadium/features`, and `harness` and `hook` take the features folder from it. The bulker code does not move; its testdata and every fixture of `go/` move under `vanadium/`. Why: [story](layout-executable.story.md).

## Boundaries

Zoom: packages of module `go`.

```likec4
specification {
  element package
  tag modified
}
model {
  vanadiumCmd = package 'cmd/vanadium' {
    #modified
  }
  harness = package {
    #modified
  }
  hook = package {
    #modified
  }
  config = package {
    #modified
  }
  bulker = package
  vanadiumCmd -> harness 'library'
  vanadiumCmd -> hook 'library'
  vanadiumCmd -> config 'library'
  vanadiumCmd -> bulker 'library'
  harness -> config 'library'
  hook -> config 'library'
}
```

- CLI API of module `go` — modified: paths only

```
vanadium harness …             stories and epics under <root>/vanadium/features/, archives included
vanadium bulker [show|resolve] unchanged code; the caller passes vanadium/features/…; bulk beside the epic
vanadium config check|show|get reads <root>/vanadium/vanadium.yaml
vanadium config init           creates <root>/vanadium/ when absent, then vanadium/vanadium.yaml; prints its path
                               exit 1 "vanadium.yaml exists: <root>/vanadium/vanadium.yaml" on stderr when the file exists
vanadium hook …                configuration from <root>/vanadium/vanadium.yaml; audit folders under vanadium/features/
```

Invocations, exit codes and stdout formats unchanged. The `Source` label of `config show` and the prefix of an error line stay `vanadium.yaml`: `config show` still prints `agents.bsman.model vanadium.yaml opus`.

- library API of package `config` in module `go` — modified

Types:

```ts
type Config, Value, KeyError // already known
const File = "vanadium.yaml"; // unchanged: file name, Source label, error prefix
```

Interfaces:

```ts
interface ProjectFiles {
  /** <root>/vanadium/vanadium.yaml */
  Path(root: string): string;
  /** <root>/vanadium/features; the only join of the features folder in module go */
  FeaturesDir(root: string): string;
  /** reads Path(root); absent, empty or comments-only: empty Config; invalid: *KeyError or ErrUnreadable; never reads <root>/vanadium.yaml */
  Load(root: string): [Config, error];
  /** creates <root>/vanadium/ when absent, then Path(root) exclusively; returns Path(root);
      ErrExists writes nothing; a failed write removes the file, never the folder */
  Init(root: string, content: string): [string, error];
  Root(dir: string): string; // unchanged
  Line(err: error): string;  // unchanged
}
```

Errors of `Init`: `ErrExists` when `Path(root)` exists; the `os` error when `<root>/vanadium` exists and is not a folder, or cannot be created.

Client code, in package `harness`:

```ts
import { config } from 'internal/config';

for (const f of scanStories(config.FeaturesDir(root), false)) { … }
```

- library API of package `harness` in module `go` — modified: same exported functions; the unexported `featuresDir` is deleted, its four callers (`resolveTarget`, `epicFolders`, `indexStories`, `listRunStories`) call `config.FeaturesDir`; `syncStories` follows through `indexStories`. `replayBudget` reads the clone through `config.Load`, so a replay at a ref older than the migration reads no configuration and finds no story.
- library API of package `hook` in module `go` — modified: same exported functions; `featureFolders(project, slug)` globs `config.FeaturesDir(project)/<slug>` and `config.FeaturesDir(project)/*/<slug>`; `welcomeMessage` names `vanadium/vanadium.yaml`.

Package `bulker` keeps its API and its code; only the `groupOf` comment and its testdata change.

## Technical Constraints

- Paths are built with `filepath.Join`: the Windows binaries keep working. No string concatenation with `/`.
- `config` imports neither `harness` nor `hook`: the two edges already exist, no cycle, no new import.
- `config.Root` is `git rev-parse --show-toplevel`: a linked worktree reads its own root, never its main checkout. The hook's `AuditConfig` keeps its root (nearest `.git` ancestor, no git call).
- `Init` creates the folder with `os.MkdirAll(…, 0o755)`, then the file with `O_CREATE|O_EXCL`, as today: an existing `vanadium/` and its content are never touched.
- The welcome message shows once per plugin data folder (`welcome-shown` marker): an install that already saw it never sees the new wording.

## Requirements

### Package config

- R-LAYOUT_EXECUTABLE-01: `config.Path(root)` returns `<root>/vanadium/vanadium.yaml`; `Load` and `Init` read and write that path only.
- R-LAYOUT_EXECUTABLE-02: `config.FeaturesDir(root)` returns `<root>/vanadium/features`; no other code of `config`, `harness` or `hook` joins a `features` folder.
- R-LAYOUT_EXECUTABLE-03: `Load` never reads `<root>/vanadium.yaml`; an invalid `vanadium/vanadium.yaml` returns its error whatever the root holds.
- R-LAYOUT_EXECUTABLE-04: `Init` creates `<root>/vanadium/` when absent, creates only the file when the folder exists, and returns `ErrExists` without writing when the file exists.
- R-LAYOUT_EXECUTABLE-05: `File` stays `vanadium.yaml`: the `Source` label of `config show`, the `ErrExists` message and the `Line` prefix are unchanged.
- R-LAYOUT_EXECUTABLE-06: the doc comments of `Load` and `Init` name `<root>/vanadium/vanadium.yaml`.

### Package harness

- R-LAYOUT_EXECUTABLE-21: target resolution, epic folders, story index and status sync read `config.FeaturesDir(root)`; `excludedFolders` (`__done`, `__cancelled`, `__future`, `__chore`) are skipped as before.
- R-LAYOUT_EXECUTABLE-22: `.harness-state.json` and `.harness-denied.jsonl` stay at the worktree root.

### Package hook

- R-LAYOUT_EXECUTABLE-41: `featureFolders` searches `vanadium/features/<slug>` and `vanadium/features/*/<slug>` of the project, nothing at the root.
- R-LAYOUT_EXECUTABLE-42: `welcomeMessage` reads "An optional vanadium/vanadium.yaml sets agent levels and harness defaults; vanadium config init writes its template.", the rest unchanged.
- R-LAYOUT_EXECUTABLE-43: a project in the former layout gets no notice: no new message, no new warning.

### Package bulker

- R-LAYOUT_EXECUTABLE-61: no code change; the `groupOf` comment shows `vanadium/features/x/better-bulkman.design.md`.
- R-LAYOUT_EXECUTABLE-62: the corpus, golden and synthetic testdata place their epics under `vanadium/features/`; the source paths of the golden reports and dry runs carry `vanadium/features/…`.

### Tests of module go

- R-LAYOUT_EXECUTABLE-81: every fixture of `cmd/vanadium`, `internal/config`, `internal/harness`, `internal/hook`, `internal/bulker` and `internal/frontmattercmd` builds its project under `vanadium/`.
- R-LAYOUT_EXECUTABLE-82: a fixture that builds a root `vanadium/features/` or a root `vanadium.yaml` exists only to prove the former layout is ignored, and its test name says so (`FormerLayout`).
- R-LAYOUT_EXECUTABLE-83: the former-names guard and its test (`internal/formernames`) are out of this story.

## Acceptance Criteria

- AC-LAYOUT_EXECUTABLE-1 : Given a project whose stories live under `vanadium/features/`, When a harness run targets a story or an epic, Then it finds its stories, archives included, and syncs their statuses as before.
- AC-LAYOUT_EXECUTABLE-2 : Given an epic under `vanadium/features/`, When `vanadium bulker` gathers or resolves it, Then the bulk is written beside the epic and the answers reach their source documents, as before.
- AC-LAYOUT_EXECUTABLE-3 : Given a project with `vanadium/vanadium.yaml`, When a command or the SessionStart hook reads the configuration, Then the agent levels, the harness defaults and the audit come from that file, and the welcome message names `vanadium/vanadium.yaml`.
- AC-LAYOUT_EXECUTABLE-4 : Given a project with no `vanadium/` folder, When `vanadium config init` runs, Then it creates `vanadium/vanadium.yaml`, the folder included; with a `vanadium/` folder already present, it creates only the file and leaves the folder's content untouched; an existing file is still refused.
- AC-LAYOUT_EXECUTABLE-5 : Given a hook event naming a feature slug, When the audit looks for its folder, Then it searches `vanadium/features/<slug>` and `vanadium/features/*/<slug>`.
- AC-LAYOUT_EXECUTABLE-6 : Given the business edge cases, When they are replayed, Then a project still in the former layout behaves as a project with no story and no configuration, with no notice; a linked worktree still in the former layout while its main checkout is migrated reads its own root and finds no story and no configuration, with no notice; a root `vanadium.yaml` is ignored, and an invalid `vanadium/vanadium.yaml` beside a valid root one reports the error of `vanadium/vanadium.yaml`, never falling back; a slug present only in a root `vanadium/features/` of the project's own code is not found; a `vanadium/` folder without `vanadium/features/` is a project with no story; a replay at a ref older than the migration finds no story; the archive folders (`__done`, `__cancelled`, `__future`, `__chore`) stay skipped under `vanadium/features/`.
- AC-LAYOUT_EXECUTABLE-7 : Given the tests and testdata of `go/`, When `go test ./...` runs, Then every fixture builds its project under `vanadium/`, and no test builds a root `vanadium/features/` or a root `vanadium.yaml`, except the fixtures of the former-layout edge cases of AC-LAYOUT_EXECUTABLE-6, named as such in their test.

Edge cases to test:

- A project with only a root `vanadium/features/` and a root `vanadium.yaml`: the harness reports no story or epic of the slug, `config show` prints the defaults, the SessionStart hook injects no table and no warning.
- A linked worktree in the former layout whose main checkout holds `vanadium/`: no story, no configuration, no notice.
- A valid root `vanadium.yaml` beside an invalid `vanadium/vanadium.yaml`: `config check` exits 1 with the error of `vanadium/vanadium.yaml`.
- A slug present only in a root `vanadium/features/` beside `vanadium/features/`: neither the harness nor the audit finds it.
- A `vanadium/` folder without `vanadium/features/`: the harness finds no story, with no error.
- `config init` on a project whose `vanadium/` already holds `vanadium/features/`: only the file is created, `vanadium/features/` untouched.
- A replay at a ref whose tree has only a root `vanadium/features/`: no story found, the replay budget falls back to its default.
- A story under `vanadium/features/<epic>/__done/`: found as archived; under `__cancelled`, `__future` or `__chore`: skipped.

## Dependencies

- Depends on: [layout-docs](../layout-docs/layout-docs.story.md), first on the shared branch.
- Blocks: [domain-ul](../domain-ul/domain-ul.story.md) on the same branch, then [layout-migrate](../layout-migrate/layout-migrate.story.md).

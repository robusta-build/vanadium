---
feature: layout-executable
infix: LAYOUT_EXECUTABLE
---

# Brainstorm : The executable reads and writes the project under `vanadium/`

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdict per AC of the story:

- AC-LAYOUT_EXECUTABLE-1 (harness finds stories under `vanadium/features/`): testable, sufficient, business language. The change is one join, `featuresDir` in `go/internal/harness/stories.go`; `scanStories`, `epicFolders` and `storyIndex` follow it.
- AC-LAYOUT_EXECUTABLE-2 (bulker gathers and resolves under `vanadium/features/`): testable, but it guards nothing the code hard-codes. `vanadium bulker` resolves the target it is given (`resolveTarget` in `go/internal/bulker/target.go`) inside the project found by its `CLAUDE.md` or `.claude`; it joins no `features` folder. Only a comment (`groupOf` in `render.go`), the testdata and the agents that pass the path name `vanadium/features/`. The AC holds as a regression guard; the contradiction with the story's Context is Gap-LAYOUT_EXECUTABLE-1.
- AC-LAYOUT_EXECUTABLE-3 (configuration from `vanadium/vanadium.yaml`, welcome names it): testable, sufficient. Every reader goes through `config.Load(root)` (commands, hook, harness store, harness replay), so one change of `config.File` covers them. The welcome message shows once per plugin data folder: an existing install never sees the new wording, accepted.
- AC-LAYOUT_EXECUTABLE-4 (`config init` creates the folder): testable, sufficient. Missing the case of a `vanadium/` folder already present without `vanadium.yaml`, proposed below.
- AC-LAYOUT_EXECUTABLE-5 (audit folders): testable, sufficient; one join in `featureFolders` of `go/internal/hook/audit.go`.
- AC-LAYOUT_EXECUTABLE-6 (former layout ignored, archives skipped): testable, the right business edge cases. It needs fixtures that build a root `vanadium/features/` and a root `vanadium.yaml`, which AC-LAYOUT_EXECUTABLE-7 forbids: OQ-LAYOUT_EXECUTABLE-4.
- AC-LAYOUT_EXECUTABLE-7 (fixtures under `vanadium/`): testable, a code-quality guard more than business language; acceptable for a CLI whose only user is Nicolas. Its wording conflicts with AC-LAYOUT_EXECUTABLE-6 (OQ-LAYOUT_EXECUTABLE-4).

Business edge cases the AC miss, proposed to storyman:

- Given a project whose own code has a root `vanadium/features/` folder beside `vanadium/features/`, When a harness run targets a slug present only in the root `vanadium/features/`, Then the run reports no story or epic of that slug.
- Given a linked worktree still in the former layout while its main checkout is migrated, When a harness run or the SessionStart hook runs inside the worktree, Then it reads the worktree's own root, finds no story and no configuration, and shows no notice.
- Given a project with a `vanadium/` folder (`vanadium/features/` inside) and no `vanadium.yaml`, When `vanadium config init` runs, Then it creates `vanadium/vanadium.yaml` and leaves the folder's content untouched.
- Given an invalid `vanadium/vanadium.yaml` and a valid root `vanadium.yaml`, When a command reads the configuration, Then it reports the error of `vanadium/vanadium.yaml`; the root file is never a fallback.
- Given a `vanadium harness replay` at a git ref older than the migration of the target project, When the replayed session runs the new binary, Then the clone behaves as a project with no story and no configuration (OQ-LAYOUT_EXECUTABLE-3).

---

## 1. Product Role

**Problem:** The executable and the agents must agree on one layout; the agents move to `vanadium/` in layout-docs.

**Decision (autonomous):** The story is a relocation of the paths the `vanadium` executable reads and writes, nothing else: no new command, no new flag, no compatibility reader, no migration.

**Rationale:** The epic decided no compatibility and a migration tool outside the plugin; anything more is out of the story.

---

## 2. Target Audience

**Problem:** Who meets the new paths.

**Decision (autonomous):** Two clients of the CLI: the agents of the plugin (boss, wkbot, donebot and the others through `vanadium harness`, `bulker`, `hook`), and Nicolas at a terminal (`vanadium config`). Nobody else runs Vanadium.

**Rationale:** The epic states that only Nicolas uses Vanadium, which is why the break without compatibility is acceptable.

---

## 3. Core Problem

**Problem:** After layout-docs, the agents name `vanadium/features/...` while the executable still joins `features` and `vanadium.yaml` to the project root: the harness would find no story, the audit no folder, the configuration would be silently empty.

**Decision (autonomous):** Move the three locations the executable owns (the features folder for the harness, the features folder for the audit, the configuration file) under `vanadium/`, and move the tests with them.

**Rationale:** These are the only places where the executable decides a path itself; every other path comes from its caller.

---

## 4. Unique Value Proposition

**Options considered:**
- Read both layouts for a transition period: zero downtime, but the epic rejected it and a dual reader outlives its purpose.
- Read `vanadium/` only, shipped the same day as the migration: one layout, no dead code.

**Decision (autonomous):** `vanadium/` only.

**Rationale:** Epic decision of 2026-12-29 (no compatibility); the three stories reach `develop` together and layout-migrate runs the same day.

---

## 5. Functional Scope

**Decision (autonomous):** In scope:
- `featuresDir` of the harness, `featureFolders` of the audit, `config.File` and `config.Init` (folder creation).
- The welcome message, the package doc of `internal/config`, the comment of `groupOf`.
- The tests and testdata of `go/` that build a project tree, about 320 lines.
- `go/README.md`, `go/go.archi.md`, `go/cmd/vanadium/vanadium.archi.md`.

Out of scope:
- The `Design:` header comments (about 140) and the former-names guard: they move with this repository's migration (layout-migrate).
- The harness runtime files at the project root (`.harness-state.json`, `.harness-denied.jsonl`): Gap-LAYOUT_EXECUTABLE-2.
- The UL files (domain-ul), the agents and docs (layout-docs), Skyscraper.
- `vanadium frontmatter`, which walks the path it is given and joins no `features` folder.

**Rationale:** The story's own boundary, completed by what a grep of `go/` shows.

---

## 6. Core Features

### Feature: Harness reads the stories under `vanadium/features/`

**Capability:** Target resolution, story statuses and sync of a run read `<root>/vanadium/features/`, archives included, excluded folders skipped as before.

**Acceptance Criteria:** AC-LAYOUT_EXECUTABLE-1, AC-LAYOUT_EXECUTABLE-6 (from the story)
- Proposed to storyman: Given a root `vanadium/features/` of the project's own code beside `vanadium/features/`, When a run targets a slug present only in the root folder, Then no story or epic of that slug is found.
- Proposed to storyman: Given a replay at a ref older than the migration, When the replayed session runs, Then it finds no story.

**Test Approach:** Existing harness unit tests on temporary git repositories, fixtures rebuilt under `vanadium/features/`, plus one fixture per edge case of AC-LAYOUT_EXECUTABLE-6.

---

### Feature: Bulker gathers and resolves an epic under `vanadium/features/`

**Capability:** Unchanged code path: the bulk is written beside the epic it is given, answers reach their sources, the source paths of the bulk carry `vanadium/features/...`.

**Acceptance Criteria:** AC-LAYOUT_EXECUTABLE-2 (from the story); see Gap-LAYOUT_EXECUTABLE-1.

**Test Approach:** Golden and behaviour tests of `internal/bulker` replayed with a corpus placed under `vanadium/features/`.

---

### Feature: Configuration in `vanadium/vanadium.yaml`

**Capability:** `config get|show|init`, the SessionStart hook, the harness store and the replay budget read `<root>/vanadium/vanadium.yaml`; `init` creates the folder when absent and refuses an existing file; the welcome message names the new path.

**Acceptance Criteria:** AC-LAYOUT_EXECUTABLE-3, AC-LAYOUT_EXECUTABLE-4, AC-LAYOUT_EXECUTABLE-6 (from the story)
- Proposed to storyman: Given `vanadium/` present without `vanadium.yaml`, When `config init` runs, Then only the file is created.
- Proposed to storyman: Given an invalid `vanadium/vanadium.yaml` and a valid root one, When a command reads the configuration, Then the error of `vanadium/vanadium.yaml` is reported.

**Test Approach:** Unit tests of `internal/config` and of the `config` subcommand (exit codes, stdout unchanged), hook tests on the welcome text.

---

### Feature: Audit finds feature folders under `vanadium/features/`

**Capability:** A hook event naming a slug is matched against `vanadium/features/<slug>` and `vanadium/features/*/<slug>`.

**Acceptance Criteria:** AC-LAYOUT_EXECUTABLE-5 (from the story)

**Test Approach:** Unit tests of `featureFolders` on a temporary tree, one with a root `vanadium/features/<slug>` that must not match.

---

### Feature: Test fixtures in the new layout

**Capability:** No test of `go/` builds the former layout, except the fixtures that prove it is ignored.

**Acceptance Criteria:** AC-LAYOUT_EXECUTABLE-7, reworded per OQ-LAYOUT_EXECUTABLE-4 (from the story)

**Test Approach:** `go test ./...` green, plus a grep of `go/` for root `features` or `vanadium.yaml` fixtures, the AC-LAYOUT_EXECUTABLE-6 fixtures aside.

---

## 7. Critical Edge Cases

**Decision (autonomous):** The five cases of the Acceptance Criteria challenge go to storyman. The two that matter most: a project whose code owns a root `vanadium/features/` (the new layout removes a collision, the test proves it), and a worktree migrated after its main checkout (epic decision OQ-VANADIUM_FOLDER-7: between the two, the worktree sees an empty project, silently).

**Rationale:** Both happen on the migration day in the projects of `sky.yaml`.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** No change of exit code, stdout format or performance. Paths stay built with `filepath.Join` so Windows binaries keep working. The silence on a former-layout project is deliberate (epic decision OQ-VANADIUM_FOLDER-6).

**Rationale:** The CLI contract is consumed by agents that parse its output.

---

## 9. External Dependencies

**Decision (autonomous):** layout-docs first on the shared branch; layout-migrate and projects-migration the same day after `develop`. Skyscraper reads root `vanadium/features/` bulks and breaks on migrated projects, accepted by the epic. Until the merge, agents call the binary built on the main checkout, so no binary in `go/bin/` is rebuilt mid-branch for production use.

**Rationale:** Order fixed by the epic.

---

## 10. Major Risks

- A missed join: the executable reads an empty project with no error, because absence is a normal state. Mitigation: the edge-case fixtures of AC-LAYOUT_EXECUTABLE-6 and a grep of `go/` for `"features"` and `config.File` joins at review.
- Replay of historical refs: harness-tuning replays tasks at git refs; a ref older than the migration yields an empty project (OQ-LAYOUT_EXECUTABLE-3).
- The harness runtime files stay at the root while the epic promises no scattered Vanadium file (Gap-LAYOUT_EXECUTABLE-2).

**Decision (autonomous):** Accept the risks above, mitigated by tests; no compatibility code.

**Rationale:** The epic traded compatibility for a single layout.

---

## 11. Boundaries

**Problem:** The `vanadium` segment of the path is decided in three packages today (`harness`, `hook`, `config`). It can live in one place or stay spread.

```
Path A: layout in package config (both clients already import it)
  harness ──→ config.FeaturesDir(root) ──→ <root>/vanadium/features
  hook    ──→ config.FeaturesDir(root) ──→ <root>/vanadium/features
  cli     ──→ config.Load / config.Init ──→ <root>/vanadium/vanadium.yaml

Path B: each package keeps its own join
  harness ──→ join(root, "vanadium", "features")
  hook    ──→ join(project, "vanadium", "features")
  config  ──→ join(root, "vanadium", "vanadium.yaml")
```

**Options considered:**
- Path A: one owner of the layout, no new dependency, `config` gains a responsibility beyond the file.
- Path B: smallest diff, three copies of the folder name to keep aligned.
- A new package `layout`: cleanest name, one more package for three constants.

**Decision (autonomous):** Path A, see OQ-LAYOUT_EXECUTABLE-5.

**Rationale:** `harness` and `hook` already depend on `config`, so the layout gets one owner without a new edge.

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

- CLI API of module `go` — modified: as in the story; invocations, exit codes and stdout unchanged, only the paths read and written move under `<root>/vanadium/`.
- library API of package `config` in module `go` — modified

```ts
type Config // already known

interface ProjectFiles {
  /** <root>/vanadium/vanadium.yaml, today the constant File joined to root */
  file(root);
  /** <root>/vanadium/features: the single place the features folder is named */
  featuresDir(root);
  /** <root>/vanadium/vanadium.yaml; absent file: empty Config */
  load(root);
  /** creates vanadium/ when absent, refuses an existing file */
  init(root);
  root(dir);
}
```

- library API of package `harness` in module `go` — modified: same functions; `featuresDir` becomes a call to `config`, the stories read from `vanadium/features/`.
- library API of package `hook` in module `go` — modified: same functions; `featureFolders` reads `vanadium/features/`, the welcome message names `vanadium/vanadium.yaml`.

Package `bulker` is unchanged (Gap-LAYOUT_EXECUTABLE-1). Dependencies go one way: `cmd/vanadium` → `harness`, `hook`, `bulker`, `config`; `harness`, `hook` → `config`; `config` depends on none of them.

---

## Open Questions & Gaps

## Moved questions

- Gap-LAYOUT_EXECUTABLE-1 — The story and the epic count the bulker among the hard-coded `features` joins, but the bulker reads only the target it is given; does the story keep AC-2 as a regression guard and drop the bulker from its list of joins? → story
- Gap-LAYOUT_EXECUTABLE-2 — The epic promises no scattered Vanadium file at the root, yet the harness writes `.harness-state.json` and `.harness-denied.jsonl` there; do they stay at the root? → story
- OQ-LAYOUT_EXECUTABLE-3 — A harness replay at a git ref older than the migration finds no story with the new binary; is that accepted for harness-tuning? → story
- OQ-LAYOUT_EXECUTABLE-4 — The fixtures that prove the former layout is ignored build a root `vanadium/features/` and a root `vanadium.yaml`, which the test AC forbids; how is that AC worded? → story
- OQ-LAYOUT_EXECUTABLE-5 — Where is the `vanadium/` folder named in the executable: once in package `config`, or in each package that builds a path? → story

## Next Steps

- Arbitrate Gap-LAYOUT_EXECUTABLE-1, Gap-LAYOUT_EXECUTABLE-2, OQ-LAYOUT_EXECUTABLE-3 and OQ-LAYOUT_EXECUTABLE-5.
- `storyman update layout-executable with brainstorm`: carry the answers, the five edge cases and the AC-LAYOUT_EXECUTABLE-7 wording into the story.
- designman: deepen the Boundaries at full zoom, after layout-docs is written on the shared branch.

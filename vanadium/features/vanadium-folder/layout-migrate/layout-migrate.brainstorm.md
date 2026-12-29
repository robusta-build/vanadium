---
feature: layout-migrate
infix: LAYOUT_MIGRATE
---

# Brainstorm : A throwaway tool that moves one project into the `vanadium/` layout

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdict per AC:

- AC-LAYOUT_MIGRATE-1: testable and in business language. Sufficient for a project in the former layout, silent on a project whose `vanadium/` folder already exists, which is the case of this repository: vanadium-ul writes `vanadium/ddd/domains.md` and `vanadium/ubiquitous-language/vanadium.ul.md` before the migration (D3 of the epic register). See Gap-LAYOUT_MIGRATE-1.
- AC-LAYOUT_MIGRATE-2: testable. Covers a link from a moved document to an unmoved file, not a relative link from an unmoved file into the moved tree (`docs/x.md` → `../features/a/a.story.md`), nor a path already under `vanadium/`, which must not become `vanadium/vanadium/…`.
- AC-LAYOUT_MIGRATE-3: testable. Misses a `rooftop.yaml` that exists without the two keys: this repository's `rooftop.yaml` carries only `name`, `infix` and `modules`.
- AC-LAYOUT_MIGRATE-4: testable. "Changes nothing" on a migrated project needs a definition of "migrated" that does not rest on the presence of `vanadium/`, since this repository has one before its migration (Gap-LAYOUT_MIGRATE-1).
- AC-LAYOUT_MIGRATE-5: testable, the strongest AC: a golden tree compared after a migration of a throwaway git copy.
- AC-LAYOUT_MIGRATE-6: testable by reading the build steps of `go/cmd/build`, which compile only `./cmd/vanadium` and `./cmd/launch`.
- AC-LAYOUT_MIGRATE-7: testable, business edge cases well chosen. Silent on a bare `vanadium/features/` written in the code of another product, Skyscraper's `state_model` in rooftop (OQ-LAYOUT_MIGRATE-2).

Business edge cases proposed to storyman:

- Given this repository, where `vanadium/ddd/domains.md` and `vanadium/ubiquitous-language/vanadium.ul.md` exist and no root UL does, When the tool runs, Then `vanadium/features/` and the other moved places land under `vanadium/`, both files are left byte for byte, and the run is not taken for an already migrated project.
- Given a project whose `vanadium/` already holds a place the tool would write (`vanadium/features/`, `vanadium/vanadium.yaml`, the `.ul.md` or `domains.md`), When the tool runs, Then it refuses, names the place and writes nothing.
- Given an unmoved document linking a story through a relative path (`../features/<epic>/…`), When the tool runs, Then the link names the new place.
- Given a file that already names `vanadium/features/<epic>/…`, When the tool runs, Then the path stays as it is.
- Given a `rooftop.yaml` without `features` nor `context.ubiquitousLanguage`, When the tool runs, Then the file is unchanged and the run goes on without error.
- Given a worktree of an open branch, run right after its main branch (decision of the epic on OQ-VANADIUM_FOLDER-7), When the tool runs in it, Then the result has the same shape as on the main branch, with the epics only that branch carries.

---

## 1. Product Role

**Problem:** what the tool is and is not.

**Decision (autonomous):** a one-shot maintainer tool in `go/cmd/layout-migrate`, run with `go run` on one working tree at a time; it moves, rewrites and reports, never commits, never runs on several projects at once. It is not a plugin command, not a migration by an agent, not a compatibility layer.

**Rationale:** the epic decided a deterministic tool outside the plugin, deleted after projects-migration.

---

## 2. Target Audience

**Problem:** who runs it.

**Decision (autonomous):** Nicolas alone, at a CLI, on the nine projects of `sky.yaml` and their open worktrees, reviewing each diff before his own commit.

**Rationale:** only Nicolas uses Vanadium; the diff review is the safety net, so the output must make that review fast.

---

## 3. Core Problem

**Problem:** moving the layout by hand or by an agent on nine projects, with about 839 `vanadium/features/` lines in this repository alone, gives nine slightly different results and missed paths.

**Decision (autonomous):** one deterministic command whose result is identical on two copies of a project and empty on a second run.

**Rationale:** determinism is what lets one test on a fixture vouch for nine real projects.

---

## 4. Unique Value Proposition

**Options considered:**

- A shell script of `git mv` and `sed`: fast to write, but path anchoring, binary detection and the `rooftop.yaml` keys become regex guesswork, untested.
- An agent rewriting each project: refused by the epic.
- A Go command tested on a fixture: same language as the plugin executable, `go test` already in place.

**Decision (autonomous):** the Go command.

**Rationale:** the only option with a test that proves the edge cases before the real run.

---

## 5. Functional Scope

**Decision (autonomous):**

- In: the moves and rewrites listed in the story, the refusal on a dirty tree, the report, the fixture and its test, the line in `go/go.archi.md`.
- Out: running it on the projects, the worktrees and the deletion of the tool (projects-migration); repairing Skyscraper; splitting a UL; any `aggregates.md`; any change to the agents or the executable (layout-docs, layout-executable, domain-ul).

**Rationale:** the story already draws this line; the brainstorm keeps it.

---

## 6. Core Features

### Feature: Precondition check

**Capability:** refuses a working tree with modified or staged tracked files, or a destination already taken under `vanadium/`; writes nothing when it refuses.

**Acceptance Criteria:** AC-LAYOUT_MIGRATE-7 (dirty tree), Gap-LAYOUT_MIGRATE-1 (destination taken)
- Proposed to storyman: Given a project whose `vanadium/` already holds a place the tool would write, When the tool runs, Then it refuses, names the place and writes nothing.

**Test Approach:** fixture variants in throwaway git copies, asserting an untouched tree and a non-zero exit.

### Feature: Move

**Capability:** moves `vanadium/features/` (archives and untracked epics included), the root UL to `vanadium/ubiquitous-language/<project>.ul.md` with `vanadium/ddd/domains.md` in the format domain-ul fixed, and `vanadium.yaml` when present; tracked files with `git mv` so history follows.

**Acceptance Criteria:** AC-LAYOUT_MIGRATE-1, AC-LAYOUT_MIGRATE-7 (worktree name, no root UL)
- Proposed to storyman: Given this repository with its `vanadium/` files from vanadium-ul and no root UL, When the tool runs, Then the two files are left byte for byte and `vanadium/features/` moves.

**Test Approach:** golden tree comparison on the fixture; `git log --follow` on one moved story in the test.

### Feature: Path rewrite

**Capability:** in every tracked text file, rewrites the paths anchored at the project root that name a moved place, and the relative links a move breaks; leaves `src/features/`, the plugin glossary, paths already under `vanadium/` and paths naming an epic the project lacks; skips binaries.

**Acceptance Criteria:** AC-LAYOUT_MIGRATE-2, AC-LAYOUT_MIGRATE-7
- Proposed to storyman: Given an unmoved document linking `../features/<epic>/…`, When the tool runs, Then the link names the new place.
- Proposed to storyman: Given a file naming `vanadium/features/<epic>/…`, When the tool runs, Then the path stays.

**Test Approach:** fixture Markdown and Go files with each look-alike path, compared to the expected tree.

### Feature: `rooftop.yaml` keys

**Capability:** rewrites `features` and `context.ubiquitousLanguage` when they hold the old paths, leaves every other line, reports a key holding another value.

**Acceptance Criteria:** AC-LAYOUT_MIGRATE-3, AC-LAYOUT_MIGRATE-7
- Proposed to storyman: Given a `rooftop.yaml` without the two keys, When the tool runs, Then the file is unchanged and the run goes on.

**Test Approach:** line-by-line comparison of the fixture's `rooftop.yaml` with its expected copy, plus one variant without the keys.

### Feature: Report and idempotence

**Capability:** prints what it moved, rewrote, listed and left; a second run finds nothing to move nor rewrite and says so.

**Acceptance Criteria:** AC-LAYOUT_MIGRATE-4
- Proposed to storyman: Given this repository, When the tool runs the first time, Then the presence of `vanadium/` does not make it report "already migrated".

**Test Approach:** run twice on one copy, once each on two copies; compare trees byte for byte and check the second report.

### Feature: Kept out of the distribution

**Capability:** the tool exists as a package of module `go` only, never as a built executable.

**Acceptance Criteria:** AC-LAYOUT_MIGRATE-6

**Test Approach:** the existing build check of `go/cmd/build` run once; no new test needed beyond asserting the build steps list.

---

## 7. Critical Edge Cases

**Decision (autonomous):** the edge cases proposed above, gathered:

- A `vanadium/` folder already present (this repository): kept, never a sign of migration; a taken destination refuses the run.
- A relative link from an unmoved file into the moved tree: rewritten.
- A path already under `vanadium/`: left, which also guarantees the second run is empty.
- A `rooftop.yaml` without the keys: unchanged.
- A bare `vanadium/features/` in the code of another product (Skyscraper in rooftop): OQ-LAYOUT_MIGRATE-2.
- Ignored files under `vanadium/features/`: they move with the folder, since the folder moves whole; this repository has no `.gitignore`.

**Rationale:** each comes from a real project of `sky.yaml` or from the order of the epic, not from input validation.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**

- Determinism: sorted walks, no time, no randomness in what is written.
- Safety: all checks before the first write; never commits, never pushes, never reads outside the given directory.
- Performance: a project of a few hundred tracked files is migrated in seconds; no target set.
- Binary detection: the NUL-byte probe git uses, already written in `go/internal/formernames`.

**Rationale:** the diff review is the only gate, so a partial write on refusal would be the worst failure.

---

## 9. External Dependencies

**Decision (autonomous):** `git` as a process (`status`, `ls-files`, `mv`), the Go standard library, and the YAML library already in `go.mod` only if a line edit of `rooftop.yaml` is not enough. Nothing new in `go.mod`.

**Rationale:** a line edit of two keys keeps every other line byte for byte, which a YAML round trip would not.

---

## 10. Major Risks

- Over-rewrite: a path the tool takes for root-anchored is not (a fixture, an example). Mitigation: anchoring on what actually moved, the "left" list in the report, the diff review.
- Order inside this repository: layout-executable rewrites the Go tests and testdata first; the tool must leave their `vanadium/features/` paths alone, and a testdata corpus naming an existing epic under the old path would be rewritten and break a test. Mitigation: `go test ./...` in `go/` after the run on this repository, before the commit.
- Self-rewrite: on this repository the tool rewrites its own sources and fixture; harmless since `go run` has compiled them and projects-migration deletes the tool right after.
- Skyscraper breaks on every migrated project: accepted by the epic.

---

## 11. Boundaries

No API of the plugin changes; the tool adds one CLI in module `go`, with git as the only process it calls.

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
  exit 0   moved and rewrote, or nothing to do ("already migrated")
  exit 1   refused: dirty tracked files or a destination taken under vanadium/; nothing written
  stdout   sections moved / rewritten / listed (untracked) / left (look-alike paths, foreign rooftop.yaml values)
```

Client code: Nicolas, during projects-migration. The package imports no other package of module `go`: it is deleted alone.

---

## Open Questions & Gaps

## Moved questions

- Gap-LAYOUT_MIGRATE-1 — The story ignores a `vanadium/` folder already present, as in this repository after vanadium-ul. Keep it and refuse only a taken destination? → story
- OQ-LAYOUT_MIGRATE-2 — A bare `vanadium/features/` in another product's code, like Skyscraper's in rooftop: rewrite it like any path, or leave and report it? → story

## Next Steps

- `storyman update layout-migrate with brainstorm`: carry the proposed edge cases and the two entries' answers into the story.
- designman: path anchoring rule, relative link rewrite, report format and fixture layout.
- Order check in projects-migration: run `go test ./...` in `go/` after migrating this repository, before the commit.

---
feature: former-names-purge
infix: FORMER_NAMES_PURGE
---

# Brainstorm : No former name left outside vanadium/features/

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

The Need and the Reversed decisions are Nicolas's decisions of 2026-12-27; they are not challenged here.

- AC-FORMER_NAMES_PURGE-1: testable, business language. Sufficient for text files. For binary files (`go/bin`, `assets/agents.png`) "no former name in any case" cannot hold byte for byte: a three-letter sequence like `rbc` turns up by chance in megabytes of compressed or machine code. See OQ-FORMER_NAMES_PURGE-1.
- AC-FORMER_NAMES_PURGE-2: testable, sufficient.
- AC-FORMER_NAMES_PURGE-3: testable. It does not say what `vanadium frontmatter check` reports on a document that carries only the former version key (edge case 1).
- AC-FORMER_NAMES_PURGE-4: testable by hand only (reinstall), the manifests part is covered by AC-1. Sufficient.
- AC-FORMER_NAMES_PURGE-5: testable. The CSV data rows carry no former name today, only the header column `compoundAgentsUSD`; the AC holds as written.
- AC-FORMER_NAMES_PURGE-6: testable, sufficient.
- AC-FORMER_NAMES_PURGE-7: testable. Missing: the regression corpora under `go/internal/bulker/testdata`, copied from `vanadium/features/` documents, carry the former names in their text (edge case 2).

Business edge cases proposed to storyman:

1. Given a document whose frontmatter carries only the former version key, When `vanadium frontmatter check` runs, Then it is reported exactly like a document with no version key, the former key never named.
2. Given a test corpus copied from a `vanadium/features/` document, When its former names are replaced by neutral text, Then the bulker tests pass unchanged on the rewritten corpus, `vanadium/features/` itself untouched.
3. Given an agent whose type starts with the former plugin prefix (an old plugin still installed next to Vanadium), When it starts, Then the Vanadium hooks treat it as an agent foreign to Vanadium, with no special pass.
4. Given an audit journal line written by the former plugin in a user project, When Vanadium reads or appends to the journal, Then the line stays as written and is not counted as a Vanadium agent.

---

## 1. Product Role

**Decision (autonomous):** A cleanup story with no new capability: it deletes the compatibility bridges of the four earlier stories and the former names from code, tests and docs. It is not a rename of `vanadium/features/` nor of the GitHub repository (renamed after the purge, out of this story).

**Rationale:** The story's scope says so.

---

## 2. Target Audience

**Decision (autonomous):** Nicolas, sole user, who reinstalls by hand; future readers of the code and README.

**Rationale:** No other installation to protect.

---

## 3. Core Problem

**Problem:** The product ships under two names; bridges (`RBC-` licenses, `rbc` version key, `rbc.yaml`, `renames`, allowed places of the guard) keep the former one alive.

**Decision (autonomous):** Remove every bridge, then forbid the former names outside `vanadium/features/` with a guard test.

**Rationale:** A guard makes the purge durable; without it a later copy-paste brings a name back.

---

## 4. Unique Value Proposition

**Decision (autonomous):** One name, Vanadium, independent of any former product or of rooftop's history.

**Rationale:** The story's Need.

---

## 5. Functional Scope

**Decision (autonomous):** In: every tracked file outside `vanadium/features/` (about 40 files plus `go/bin`), testdata corpora included, file names included. Out: `vanadium/features/` content and folders, git history, the GitHub repository rename, users' own `rbc.yaml` or journals (left untouched, ignored).

**Rationale:** Matches the story; history stays readable.

---

## 6. Core Features

### Feature: License prefix VAN only

**Capability:** A license number is valid only with `VAN-`; `RBC-` is refused like any wrong prefix.

**Acceptance Criteria:** AC-FORMER_NAMES_PURGE-2

**Test Approach:** Hook golden cases (the refused-prefix golden rewritten), unit tests of the license check.

### Feature: Former formats unknown

**Capability:** `rbc.yaml` and the former version key are neither read nor named, in config, frontmatter and YAML bulk; the welcome message drops "formerly named rbc".

**Acceptance Criteria:** AC-FORMER_NAMES_PURGE-3, AC-FORMER_NAMES_PURGE-4
- Proposed to storyman: edge cases 1, 3 and 4 above.

**Test Approach:** Unit tests of `config`, `version`, `frontmatter`, `bulker` and `hook`, each with a former-name fixture built by code, not as a literal.

### Feature: Manifests and docs

**Capability:** No `renames` entry; README, `vanadium.archi.md`, `plugin.json`, `BULK-FORMAT.md`, routine references, `agents/boss.md`, `docs/optimization` carry Vanadium names only; `rooftop.yaml` reads `name: vanadium`, infix `VANADIUM`.

**Acceptance Criteria:** AC-FORMER_NAMES_PURGE-4, AC-FORMER_NAMES_PURGE-5, AC-FORMER_NAMES_PURGE-6, AC-FORMER_NAMES_PURGE-7
- Proposed to storyman: edge case 2 above.

**Test Approach:** Covered by the guard test; `measure.py` run once on the committed data; manual reinstall for AC-4.

### Feature: Guard test without allowed places

**Capability:** One test scans every tracked file outside `vanadium/features/` and fails on any former name, in any case, with no allowed place, and holds no former name as a literal.

**Acceptance Criteria:** AC-FORMER_NAMES_PURGE-1

**Test Approach:** The existing package `formernames` in module `go`, reduced to one pattern list and no place list; its own self-test feeds it synthetic hits built by code.

### Feature: Release check on the purged head

**Capability:** The release check passes with `go/bin` rebuilt from the purged sources.

**Acceptance Criteria:** AC-FORMER_NAMES_PURGE-6

**Test Approach:** Run the release check (R-RENAME_RELEASE-22) on the committed head.

---

## 7. Critical Edge Cases

**Decision (autonomous):** The four edge cases of the Acceptance Criteria challenge; the binary-file case goes to OQ-FORMER_NAMES_PURGE-1.

**Rationale:** They are the only domain situations the AC leave open.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** The guard runs in the normal `go test` suite and stays fast (a single pass over the tracked files). Matching is a case-insensitive substring, decided in OQ-FORMER_NAMES_PURGE-2.

**Rationale:** A slow guard gets skipped.

---

## 9. External Dependencies

**Decision (autonomous):** Claude Code plugin install (`vanadium@robusta-build`), git for the tracked file list. No new dependency.

**Rationale:** Already in place.

---

## 10. Major Risks

- A user project with a leftover `rbc.yaml` silently loses its settings: accepted by the story, Nicolas reinstalls by hand.
- `assets/agents.png` cannot be regenerated: AC-7 already reports it without stopping the story; the guard checks its file name only (OQ-FORMER_NAMES_PURGE-1).
- Rewriting the bulker corpora changes regression fixtures: kept safe by edge case 2 (tests pass unchanged).

**Decision (autonomous):** No extra mitigation.

**Rationale:** Single user, reversible by git.

---

## 11. Boundaries

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  user = external 'Nicolas at Claude Code'
  vanadium = app 'Vanadium' {
    #modified
  }
  go = module {
    #modified
  }
  user -> vanadium 'CLI'
  vanadium -> go 'CLI'
}
```

- CLI API of app `vanadium` — modified: no `renames` in `marketplace.json`, `license_number` in `plugin.json` described as `VAN-` only

```
/plugin install vanadium@robusta-build
/plugin configure vanadium@robusta-build    license_number: VAN-… only
vanadium:<agent or skill> <request>
```

- CLI API of module `go` — modified: the former names are no longer read nor named

Client code: the hooks, agents and skills of app `vanadium`.

```
vanadium hook                     prefix list VAN only (licensePrefixes); welcome message without former name
vanadium config init | check      config.FormerFile deleted: a leftover former file is ignored
vanadium frontmatter              version.FormerKey deleted: key `vanadium` only
vanadium bulker resolve <target>  key `vanadium` only
```

The guard lives in package `formernames` of module `go`, a test-only package: internal code, no API changed.

---

## Open Questions & Gaps

## Moved questions

- OQ-FORMER_NAMES_PURGE-1 — Binary files (executables, PNG): does the guard check their file name only, or also their content, which random bytes can match? → story
- OQ-FORMER_NAMES_PURGE-2 — Does the guard match former names as substrings in any case, or only as whole words? → story

## Next Steps

- `storyman update former-names-purge with brainstorm`: carry the four edge cases and the answers.
- designman designs the purge from the updated story.

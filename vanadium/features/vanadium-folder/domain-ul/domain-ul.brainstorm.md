---
feature: domain-ul
infix: DOMAIN_UL
---

# Brainstorm : One UL file per domain, read by start, written by docman

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdict per AC:

- AC-DOMAIN_UL-1: testable on a fixture project (the Read calls of the session, the printed purpose), sufficient for the nominal case, business language. Reading "every `*.ul.md` of the folder" means start lists the folder before reading; the command today reads two fixed paths only.
- AC-DOMAIN_UL-2: testable by a docman run on a fixture with a shipped story; sufficient for a plan that names an existing domain file. Silent on a plan that names a domain file that does not exist, and on a single-domain project.
- AC-DOMAIN_UL-3: testable by reading the template; sufficient.
- AC-DOMAIN_UL-4: testable by `git grep`, but the story's inventory misses `vanadium.archi.md`: its `/vanadium:start` line names the root `ubiquitous-language.md`. layout-docs only changes the `vanadium/features/` and `vanadium.yaml` paths of that file, and docman never writes an archi file, so the grep of AC-DOMAIN_UL-4 fails unless this story's diff rewrites that line.
- AC-DOMAIN_UL-5: four edge cases in one AC, each testable on its own fixture. It does not say what start prints when `domains.md` exists but the `vanadium/ubiquitous-language/` folder does not.

Business edge cases proposed to storyman:

- Given a project of one domain, When docman runs on a shipped feature whose plan names a term without naming a domain file, Then the term is written in the only `<domain>.ul.md` of the project.
- Given a documentation plan that names `vanadium/ubiquitous-language/<domain>.ul.md` for a domain `domains.md` does not list and whose file does not exist, When docman runs, Then the term is proposed in its report, no UL file is created and `domains.md` is untouched.
- Given a story written before the migration whose plan still names the root `ubiquitous-language.md`, When docman runs, Then no root file is created and the term follows the two cases above (the only domain file, or proposed when the project has several domains).
- Given `vanadium/ddd/domains.md` present and no `vanadium/ubiquitous-language/` folder, When Nicolas runs `/vanadium:start`, Then start prints one `<path>: absent` line per UL file the list names, no line for the folder, and creates nothing.

---

## 1. Product Role

**Problem:** The project UL is one root file; the Simplified DDD workstream needs one UL per domain.

**Decision (autonomous):** domain-ul changes where the plugin reads and writes the project UL: start reads `domains.md` and the domain UL files, docman writes a term in a domain UL file, the texts that name the project UL name the new places. It is not a definition of what a domain is (simplified-ddd), not a migration (layout-migrate), not a UL splitter.

**Rationale:** The epic keeps meaning and migration in other stories; this one only moves the reader and the writer.

---

## 2. Target Audience

**Problem:** Who meets the change.

**Decision (autonomous):** Nicolas, sole user, at session start (`/vanadium:start`) and through the docman step of a delivery; indirectly the agents that load boundaries and schematic.

**Rationale:** The epic states only Nicolas uses Vanadium; no compatibility concern for third parties.

---

## 3. Core Problem

**Problem:** A single root `ubiquitous-language.md` has no place for several domains, and the root of a project carries scattered Vanadium files.

**Decision (autonomous):** Solve only the place and the shape: one `<domain>.ul.md` per domain, listed by `domains.md`, every project starting with one domain named after it.

**Rationale:** Splitting a UL in several domains is out of scope of the epic; the one-domain start makes the new shape usable from day one.

---

## 4. Unique Value Proposition

**Options considered:**
- Keep one UL file, moved to `vanadium/ubiquitous-language.md` — smallest diff, but a second change later when domains arrive.
- One file per domain plus a list — the shape simplified-ddd needs, one change now.

**Decision (autonomous):** One file per domain plus `domains.md`.

**Rationale:** Decided at epic level; the per-domain shape costs little more than a move since every project has one domain.

---

## 5. Functional Scope

**Decision (autonomous):** In scope:

- `commands/start.md`: reads `README.md`, `vanadium/ddd/domains.md`, every `vanadium/ubiquitous-language/*.ul.md`; one `absent` line per missing file.
- `agents/docman.md`: writes a term in the domain UL file the plan names; never a root `ubiquitous-language.md`, never `domains.md`.
- `agents/fixman.md`, `skills/boundaries`, `skills/schematic`, `docs/agents.md`, `docs/CLAUDE.template.md`, `vanadium.archi.md`: name the domain UL files.

Out of scope: the plugin glossary `skills/routine/references/ubiquitous-language.md`; storyman's documentation plan format; writing `domains.md` (layout-migrate, vanadium-ul, later simplified-ddd); `aggregates.md`.

**Rationale:** Every place that names the project UL changes in one diff, so the grep of AC-DOMAIN_UL-4 holds at delivery.

---

## 6. Core Features

### Feature: Start reads the domains

**Capability:** `/vanadium:start` reads `README.md`, `domains.md` and every `*.ul.md` of the folder, prints the purpose, reports each missing file, writes nothing.

**Acceptance Criteria:** AC-DOMAIN_UL-1, AC-DOMAIN_UL-5 (from the story)
- Proposed to storyman: Given `domains.md` present and no `vanadium/ubiquitous-language/` folder, When Nicolas runs `/vanadium:start`, Then one `<path>: absent` line per listed UL file, no line for the folder, nothing created.

**Test Approach:** Manual session runs on three fixture projects (new layout, former layout, a domain listed without its file plus an unlisted UL file), checking the Read calls and the printed lines.

---

### Feature: Docman writes a term in its domain file

**Capability:** Docman writes a term named by the plan in the domain UL file, in the style of its entries; anything it cannot place is proposed in its report.

**Acceptance Criteria:** AC-DOMAIN_UL-2, AC-DOMAIN_UL-5 (from the story)
- Proposed to storyman: Given a project of one domain, When the plan names a term without a domain file, Then the term is written in the only domain file.
- Proposed to storyman: Given a plan naming a domain file that does not exist, When docman runs, Then the term is proposed, no file created, `domains.md` untouched.
- Proposed to storyman: Given a plan still naming the root `ubiquitous-language.md`, When docman runs, Then no root file is created and the two cases above apply.

**Test Approach:** Docman runs on a fixture with a shipped story, one run per case, checking the diff of `vanadium/` and the report.

---

### Feature: Texts name the domain UL

**Capability:** Template, docs, archi note, boundaries, schematic and fixman name `domains.md` and the domain UL files instead of the root file.

**Acceptance Criteria:** AC-DOMAIN_UL-3, AC-DOMAIN_UL-4 (from the story)

**Test Approach:** `git grep ubiquitous-language.md` outside `vanadium/features/`, every hit naming the plugin glossary; reading of the template's mandatory list.

---

## 7. Critical Edge Cases

**Decision (autonomous):** The four business edge cases of the AC challenge, all proposed to storyman. Docman never creates a domain: neither a `<domain>.ul.md` nor a `domains.md` bullet.

**Rationale:** A domain is created by migration or by Nicolas; docman only places terms where a domain already lives.

---

## 8. Non-Functional Constraints

**Problem:** Start now reads a variable number of files at every session.

**Decision (autonomous):** No size limit in this story. Today each project has one domain and its UL is a few dozen to a few hundred lines, the size start already reads.

**Rationale:** The context cost grows only when domains split, which belongs to later epics; a limit now would be a guess.

---

## 9. External Dependencies

**Decision (autonomous):** Depends on layout-docs and layout-executable on the same branch (the `vanadium/` folder), on layout-migrate to write `domains.md` and the first `<project>.ul.md` in every project, and on the `domains.md` format already fixed (one bullet per domain linking its UL file). vanadium-ul depends on this story. Skyscraper reads `context.ubiquitousLanguage` from `rooftop.yaml`, rewritten by layout-migrate; nothing here.

**Rationale:** The epic orders these stories; this one owns the reader of the format.

---

## 10. Major Risks

- Between delivery and projects-migration, `/vanadium:start` in a non-migrated project prints `vanadium/ddd/domains.md: absent` and reads no UL. Accepted by the epic's no-compatibility decision; the window is one day.
- A plan written by storyman names no domain file: handled by the single-domain rule while every project has one domain; a multi-domain project needs storyman to name the file, left to simplified-ddd.
- A missed occurrence of the project UL breaks AC-DOMAIN_UL-4; `vanadium.archi.md` is already one.

**Decision (autonomous):** Accept the first two, fix the third in this story's diff.

**Rationale:** All three are bounded by the one-domain start and the same-day migration.

---

## 11. Boundaries

Zoom: apps and modules, as in the story. The two Markdown files are a format between layout-migrate (writer), vanadium-ul (writer), docman (writer of UL terms) and start (reader); the format is fixed in the story and is no API kind.

```likec4
specification {
  element app
  element external
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
  }
  user = external 'Nicolas at a CLI'
  user -> vanadium 'CLI'
}
```

- CLI API of app `vanadium` — modified

```
/vanadium:start      reads README.md, vanadium/ddd/domains.md,
                     vanadium/ubiquitous-language/*.ul.md
                     stdout: purpose (3 lines max), one `<file>: absent` per missing file
                     writes nothing
vanadium:docman      writes a UL term in vanadium/ubiquitous-language/<domain>.ul.md
                     never ubiquitous-language.md at the root, never domains.md
                     report: terms it could not place, as UL proposals
```

Real names: package `start` (`commands/start.md`) and package `agents` (`agents/docman.md`, `agents/fixman.md`) change; packages `boundaries` and `schematic` change text only, no API. Dependencies unchanged: Nicolas and boss call the app, the app calls nothing new.

---

## Open Questions & Gaps

## Moved questions

- Gap-DOMAIN_UL-1 — The story's Boundaries say docman writes `domains.md`, its AC never do; who writes the list of domains: only migration and Nicolas, or docman too? → story
- OQ-DOMAIN_UL-2 — A plan names a domain UL file that does not exist: does docman create it, or only propose the term? → story
- OQ-DOMAIN_UL-3 — In a project of one domain, a plan names a term without a domain file: write it in the only UL file, or only propose it? → story
- OQ-DOMAIN_UL-4 — `domains.md` present but no UL folder: does start print a line for the folder, or only for each listed file? → story
- OQ-DOMAIN_UL-5 — Does storyman's documentation plan learn to name a domain UL file in this story, or does it wait for simplified-ddd? → story

---

## Next Steps

- `vanadium:storyman update domain-ul with brainstorm`: carry the four edge cases into AC-DOMAIN_UL-2 and AC-DOMAIN_UL-5, add `vanadium.archi.md` to "Where the project UL is named today" and to the documentation updates, move Gap-DOMAIN_UL-1.
- Then designman on domain-ul.

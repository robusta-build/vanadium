---
feature: vanadium-ul
infix: VANADIUM_UL
---

# Brainstorm : This repository's UL file, opening Simplified DDD

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

- AC-VANADIUM_UL-1: testable by reading, in business language. Sufficient for this story; the sentence "its words come with the epic `simplified-ddd`" turns stale once ddd-definitions writes them, which is ddd-definitions' job to replace.
- AC-VANADIUM_UL-2: testable (one bullet, one link that resolves, one absent file), in business language. The bullet follows the format domain-ul fixes (`OQ-DOMAIN_UL-1`, decided in `vanadium/features/vanadium-folder/decisions-and-questions.md`).
- AC-VANADIUM_UL-3: in business language, weakly observable. Start prints only the purpose of the project and the `<file>: absent` lines (AC-DOMAIN_UL-1), so "reads it as the UL of the domain" is proven by the absence of an `absent` line, not by anything printed.
- AC-VANADIUM_UL-4: testable by `git grep`, in business language. Three checks in one AC, acceptable for the "business edge cases" form of storyman.

Business edge cases the AC miss, proposed to storyman:

- Given a session in this repository, When `/vanadium:start` runs after both files exist, Then it prints no `vanadium/ddd/domains.md: absent` and no `vanadium.ul.md: absent` line. Replaces the unobservable Then of AC-VANADIUM_UL-3.
- Given a pipeline term (story, RLOQ, bulk) named by a documentation plan in this repository, When docman writes it, Then it lands in the plugin glossary `skills/routine/references/ubiquitous-language.md`, never in `vanadium.ul.md`, which keeps the words of Simplified DDD.
- Given Nicolas reading `vanadium.ul.md`, When he looks for the words of the pipeline, Then the file links to the plugin glossary instead of copying it.
- Given this story delivered before layout-migrate runs on this repository, When the tool runs, Then `vanadium.ul.md` and `domains.md` stay byte for byte and the tool does not take the repository for an already migrated one. Only if `OQ-VANADIUM_UL-1` is answered "before"; otherwise the case cannot happen.

---

## 1. Product Role

**Problem:** Simplified DDD has no written home in the repository that defines it.

**Decision (autonomous):** The story creates the two places, `vanadium.ul.md` with a presentation of a few lines and `domains.md` listing the single domain `vanadium`; it writes no definition.

**Rationale:** The definitions belong to ddd-definitions; this story only gives them a file.

---

## 2. Target Audience

**Problem:** Who reads the two files.

**Decision (autonomous):** Nicolas, then the agents through `/vanadium:start` in this repository, then ddd-definitions as the next writer.

**Rationale:** Only Nicolas uses Vanadium (epic decision on layout-migrate); no outside reader to address.

---

## 3. Core Problem

**Problem:** The epic `simplified-ddd` needs a file to write in, and this repository has no project UL: its only glossary names the pipeline and ships with the plugin.

**Decision (autonomous):** A project UL separate from the plugin glossary, under the layout every project gets.

**Rationale:** The plugin glossary is read by every project; Simplified DDD as Nicolas's practice starts in this repository's own domain.

---

## 4. Unique Value Proposition

**Options considered:**
- README section: rejected by the epic (OQ-VANADIUM_FOLDER-8 decision).
- Plugin glossary: would mix pipeline words with domain words and ship them to every project.
- `vanadium.ul.md` under the new layout: dogfoods the layout domain-ul introduces.

**Decision (autonomous):** `vanadium.ul.md`, as the story states.

**Rationale:** This repository becomes the first project read by the new start, with a real domain file.

---

## 5. Functional Scope

**Decision (autonomous):** In: `vanadium/ubiquitous-language/vanadium.ul.md` (presentation, link to the plugin glossary), `vanadium/ddd/domains.md` (one bullet). Out: definitions, `aggregates.md`, README, any change to the plugin glossary, any agent or Go change.

**Rationale:** The story's Context limits it to the two files and their place.

---

## 6. Core Features

### Feature: Presentation of Simplified DDD

**Capability:** A few English lines in `vanadium.ul.md`: the notions of DDD that steer code, kept after ten years of practice, the rest dropped; its words come with the epic `simplified-ddd`; the pipeline words live in the plugin glossary, linked.

**Acceptance Criteria:** AC-VANADIUM_UL-1, AC-VANADIUM_UL-4 (from the story)
- Proposed to storyman: Given Nicolas reading `vanadium.ul.md`, When he looks for the words of the pipeline, Then the file links to the plugin glossary instead of copying it.

**Test Approach:** Manual reading; `git grep` for a copy of glossary entries and for the former name of the plugin.

---

### Feature: The domain list of this repository

**Capability:** `vanadium/ddd/domains.md` in the format of domain-ul, one bullet: `vanadium`, a one-line description (the Vanadium plugin and its Simplified DDD), the link to `../ubiquitous-language/vanadium.ul.md`.

**Acceptance Criteria:** AC-VANADIUM_UL-2 (from the story)

**Test Approach:** Manual check of the link and of the absence of `vanadium/ddd/vanadium/aggregates.md`.

---

### Feature: Read by start

**Capability:** Once domain-ul is delivered, `/vanadium:start` in this repository reads both files with no `absent` line.

**Acceptance Criteria:** AC-VANADIUM_UL-3 (from the story)
- Proposed to storyman: Given a session in this repository, When `/vanadium:start` runs after both files exist, Then it prints no `vanadium/ddd/domains.md: absent` and no `vanadium.ul.md: absent` line.
- Proposed to storyman: Given a pipeline term named by a documentation plan in this repository, When docman writes it, Then it lands in the plugin glossary, never in `vanadium.ul.md`.

**Test Approach:** One session started in this repository after delivery, its start output read.

---

## 7. Critical Edge Cases

**Decision (autonomous):** The four cases of the Acceptance Criteria challenge. The one with weight is the split of words between the two glossaries of this repository: a pipeline term written into `vanadium.ul.md` would stay invisible to every other project.

**Rationale:** The epic keeps the plugin glossary for the pipeline; the rule only needs saying where docman decides.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** English prose, no former plugin name, no hard wrap. No cost, performance or security stake.

**Rationale:** The story and the README of this repository are in English.

---

## 9. External Dependencies

**Decision (autonomous):** domain-ul (reader of `domains.md`, its format), simplified-ddd's ddd-definitions (next writer), layout-migrate (meets the `vanadium/` folder if this story lands first). No third party.

**Rationale:** All three are stories of this workstream.

---

## 10. Major Risks

- Landing order against the migration of this repository: two paths, below. Before, layout-migrate meets a `vanadium/` folder already present; its AC-LAYOUT_MIGRATE-7 already gives a project without root UL neither file, so nothing is overwritten, but its "already migrated" detection must not rest on the folder alone. After, nothing collides and the story waits for projects-migration.

```
before:  domain-ul ─→ vanadium-ul ─→ layout-migrate run ─→ vanadium/ kept
                                          └ must not see "migrated"
after:   domain-ul ─→ layout-migrate run ─→ vanadium-ul
                                          └ nothing to tolerate
```

- Two glossaries in one repository drifting apart: mitigated by the link and the docman rule proposed above.

**Decision (autonomous):** Arbitration of the order in `OQ-VANADIUM_UL-1`.

**Rationale:** The order fixes what layout-migrate has to handle and when this story can be coded.

---

## 11. Boundaries

No API touched: two Markdown files of this repository, read through the CLI API of app `vanadium` that domain-ul modifies (`/vanadium:start`). A read-only boundary is not a definition.

---

## Open Questions & Gaps

## Moved questions

- OQ-VANADIUM_UL-1 — Does this repository get its UL file after its own migration, so the migration tool meets no `vanadium/` folder, or before, which the tool must then tolerate? → story

## Next Steps

- `storyman update vanadium-ul with brainstorm`: the proposed edge cases, the observable Then of AC-VANADIUM_UL-3, `OQ-VANADIUM_UL-1` moved into the story.
- If `OQ-VANADIUM_UL-1` is answered "before": `storyman update layout-migrate` adds the case of a `vanadium/` folder already present.
- designman on vanadium-ul once domain-ul is delivered.

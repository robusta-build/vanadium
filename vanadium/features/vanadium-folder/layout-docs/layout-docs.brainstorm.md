---
feature: layout-docs
infix: LAYOUT_DOCS
---

# Brainstorm : Agents, skills and docs name the paths under `vanadium/`

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdicts:

- AC-LAYOUT_DOCS-1: testable (read the lookup and archive rules of boss, epicman, storyman, donebot), business language. Not sufficient: bulkman also resolves a bare slug to `vanadium/features/<slug>/` and looks for bulks under `vanadium/features/**`; a bulk is neither a story nor an epic, so the AC lets it slip.
- AC-LAYOUT_DOCS-2: testable, sufficient, business language.
- AC-LAYOUT_DOCS-3: testable by reading the routine description and boss's root rule. Sufficient for the text; the `SessionStart` injection itself is decided in `go/` (layout-executable), which lands on the same branch.
- AC-LAYOUT_DOCS-4: testable, sufficient.
- AC-LAYOUT_DOCS-5: testable by a `git grep`, close to technical language but acceptable for a text-only story. Not sufficient as worded: `docs/CLAUDE.template.md` says "the `./features` folder", with no trailing slash, which a search for `vanadium/features/` misses.
- AC-LAYOUT_DOCS-6: each of its five checks is testable, but "Given the business edge cases, When they are replayed" is not a Given/When/Then: five outcomes share one AC and one failure hides the other four. Proposed to storyman: split it into one AC per check.

Business edge cases proposed to storyman:

- Given a repository holding `vanadium/` and an application folder of its own named `vanadium/features/` (a feature-sliced front end), When an agent looks for a story, Then it reads only `vanadium/features/` and never lists the application folder.
- Given a fresh project with no `vanadium/` folder, When storyman or epicman creates the first story or epic, Then the document lands under `vanadium/features/`, the folder created on the way, never in a root `vanadium/features/`.
- Given a bulk of an epic, When bulkman is called with a bare slug or no argument, Then it looks for the bulk under `vanadium/features/`.
- Given a text that names the folder without a trailing slash (`./features`, "a root `features` folder"), When AC-LAYOUT_DOCS-5 is checked, Then that mention counts as a former path.
- Given a branch opened before the migration and not migrated yet, When `wk` resumes its worktree, Then wkbot reports `init: none` with the `vanadium/features/__chore/setup.sh` path, and looks nowhere else.

---

## 1. Product Role

**Problem:** The agents and docs name a root `vanadium/features/` and a root `vanadium.yaml`; once the epic moves them under `vanadium/`, every text of the plugin points to the wrong place.

**Decision (autonomous):** layout-docs is a text rewrite of the plugin: agents, skills, routine, command, evals, README, docs, glossary, CLAUDE template. It is not a migration, not a compatibility layer, not the executable.

**Rationale:** The epic splits text, executable and project migration into separate stories so each diff stays readable.

---

## 2. Target Audience

**Problem:** Who reads the rewritten texts.

**Decision (autonomous):** Two readers: the agents of the plugin, which follow the paths literally, and Nicolas reading the README and docs. Nicolas is the only Vanadium user (epic decision), so no migration guide for third parties.

**Rationale:** An agent is the strict reader: a path missed in its prompt is a file written in the wrong place.

---

## 3. Core Problem

**Problem:** About forty `vanadium/features/` occurrences in eleven agents, a few in skills, routine, command and evals, and the `vanadium.yaml` mentions of README, glossary, routine and docs, all naming the former layout.

**Decision (autonomous):** Rewrite each project path to its `vanadium/` form, leave the citations of this repository's own documents (`Design: features/...`) to layout-migrate.

**Rationale:** Those citations point to files that move only when this repository migrates; rewriting them now would break them today.

---

## 4. Unique Value Proposition

**Options considered:**

- Rewrite the paths by hand, file by file — reviewable, keeps the meaning of each sentence.
- A blind search-and-replace of `vanadium/features/` — fast, but rewrites the `Design:` citations and look-alikes (`_done/` legacy, `.doc.md` examples) wrongly.
- Teach the agents both layouts — contradicts the epic's "no compatibility" decision.

**Decision (autonomous):** Rewrite by hand, then the AC-LAYOUT_DOCS-5 search as the safety net.

**Rationale:** About forty occurrences fit a manual pass; the search catches what the pass missed.

---

## 5. Functional Scope

**Decision (autonomous):**

In:

- the project paths of `agents/` (boss, bsman, bulkman, docman, donebot, epicman, fixman, storyman, wkbot and the others that name one), `skills/routine`, `commands/start.md`, the evals;
- the `vanadium.yaml` mentions of README, `docs/boss.md`, `hooks/README.md`, the routine and the glossary;
- the layout tree and agent output folder of the README, `docs/agents.md`, `docs/CLAUDE.template.md`, `vanadium.archi.md`;
- a `vanadium/` glossary entry.

Out:

- every file under `go/`, Markdown included (layout-executable);
- the project UL `ubiquitous-language.md` mentions (domain-ul);
- `Design:` headers and epic links of this repository (layout-migrate);
- any notice for a project still in the former layout.

**Rationale:** The boundaries come straight from the story and the epic order.

---

## 6. Core Features

### Feature: Document lookup and archives under `vanadium/features/`

**Capability:** boss, epicman, storyman, bulkman and donebot find, create and archive stories, epics and bulks under `vanadium/features/`, archive folders included.

**Acceptance Criteria:** AC-LAYOUT_DOCS-1 (not sufficient, see challenge)
- Proposed to storyman: Given a bulk of an epic, When bulkman is called with a bare slug, Then it looks under `vanadium/features/<slug>/`.
- Proposed to storyman: Given a fresh project with no `vanadium/`, When the first story is created, Then it lands under `vanadium/features/`.

**Test Approach:** Review of the diff of each agent, then the AC-LAYOUT_DOCS-5 search; the eval `storyman-update-moves-pending-oq` replays a storyman run on the new layout.

---

### Feature: Worktree init script path

**Capability:** wkbot runs `vanadium/features/__chore/setup.sh` (`setup.ps1` on Windows) and names that path in its `none` and `failed` reports and in its rerun hint.

**Acceptance Criteria:** AC-LAYOUT_DOCS-2 (sufficient)
- Proposed to storyman: Given a branch not migrated yet, When `wk` resumes it, Then the report says `none` with the new path.

**Test Approach:** Diff review of the wkbot convention section, then one `wk` run on this repository after layout-migrate.

---

### Feature: Recognition of a Vanadium project

**Capability:** The routine description and boss's root rule recognise a project by `vanadium/`.

**Acceptance Criteria:** AC-LAYOUT_DOCS-3 (sufficient for the text)
- Proposed to storyman: Given a repository with an application folder `vanadium/features/` and a `vanadium/` folder, When an agent looks for a story, Then it ignores the application folder.

**Test Approach:** Diff review; the routine size check of AC-LAYOUT_DOCS-6.

---

### Feature: User-facing layout description

**Capability:** README, `docs/agents.md`, `docs/boss.md`, `hooks/README.md`, the CLAUDE template, the glossary and `vanadium.archi.md` describe `vanadium/features/` and `vanadium/vanadium.yaml`, with a `vanadium/` glossary entry.

**Acceptance Criteria:** AC-LAYOUT_DOCS-4, AC-LAYOUT_DOCS-5 (not sufficient, see challenge)
- Proposed to storyman: Given a mention without trailing slash (`./features`), When AC-LAYOUT_DOCS-5 is checked, Then it counts as a former path.

**Test Approach:** A `git grep` outside `vanadium/features/` and `go/` for `features` and `vanadium.yaml` not under `vanadium/`, each hit read by hand.

---

### Feature: Regression guards

**Capability:** The routine still fits the session start budget, the eval passes on the new layout, no former plugin name reappears.

**Acceptance Criteria:** AC-LAYOUT_DOCS-6 (five checks in one AC, see challenge)

**Test Approach:** The size check the hook already applies, the eval run, a search for the former plugin name in the diff.

---

## 7. Critical Edge Cases

**Decision (autonomous):** The five edge cases of the challenge section: an application folder named `vanadium/features/`, a fresh project, bulks, a mention without trailing slash, a non-migrated branch at `wk`.

**Rationale:** Each is a situation the rewritten texts meet on the first day after projects-migration.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** One constraint: the routine and the largest levels table stay under the 10,000 characters of the session start (AC-LAYOUT_DOCS-6). Each rewritten path grows by `vanadium/`, nine characters, over a handful of routine lines: an order of magnitude of a hundred characters.

**Rationale:** The margin is the only measurable risk of a text rewrite; the check already exists.

---

## 9. External Dependencies

**Decision (autonomous):** None outside the repository. Skyscraper reads bulks under a root `vanadium/features/` and breaks on migrated projects; the epic accepted it.

**Rationale:** Epic decision, Gap-VANADIUM_FOLDER-1 resolved.

---

## 10. Major Risks

- Wrong-direction rewrite: a `Design:` citation rewritten to `vanadium/features/...` breaks until layout-migrate. Mitigation: AC-LAYOUT_DOCS-5 names those citations as the only allowed hits.
- Split brain on the branch: the texts say `vanadium/` while the executable still reads `vanadium/features/` until layout-executable lands. Mitigation: the three stories reach `develop` together.
- Missed mention: a path without trailing slash or in prose. Mitigation: the edge case proposed for AC-LAYOUT_DOCS-5.

**Decision (autonomous):** No mitigation beyond the story's own order and checks.

**Rationale:** The risks are on one branch and never reach a project before projects-migration.

---

## 11. Boundaries

One boundary, the CLI API of app `vanadium`, as the story draws it: no new element, no new arrow.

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

- CLI API of app `vanadium` — modified: the project paths its agents, skills and commands read and write; agent names, prompts and modes do not change

```
vanadium/vanadium.yaml                                   configuration
vanadium/features/<epic>/<feature>/<feature>.story.md     story inside an epic
vanadium/features/<feature>/                              story outside any epic
vanadium/features/<epic>/*.bulk.md                        bulk of an epic
vanadium/features/**/__done/ | __cancelled/ | __future/   archives
vanadium/features/__chore/setup.sh | setup.ps1            worktree init script
```

The bulk line is added to the story's block: bulkman reads it (`agents/bulkman.md`). The `go` module's CLI (bulker, hook, harness) changes in layout-executable; this story only depends on it, in the same direction as today.

---

## Open Questions & Gaps

## Moved questions

- OQ-LAYOUT_DOCS-1 — Does the story add an eval for the new paths of wkbot, donebot and boss, or rely on diff review, the repository search and the existing eval? → story

---

## Next Steps

- `vanadium:storyman update layout-docs with brainstorm`: split AC-LAYOUT_DOCS-6, extend AC-LAYOUT_DOCS-1 to bulks and AC-LAYOUT_DOCS-5 to mentions without trailing slash, take up the proposed edge cases and the bulk line of the Boundaries block.
- designman on layout-docs, then the code pass on the same branch as layout-executable and domain-ul.

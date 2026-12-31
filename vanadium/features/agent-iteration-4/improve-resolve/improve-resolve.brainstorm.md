---
feature: improve-resolve
infix: IMPROVE_RESOLVE
---

# Brainstorm: improve-resolve, one boss resolve writes every consequence of its answers

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: vanadium/features/agent-iteration-4/improve-resolve/improve-resolve.story.md

Read: the story, the epic agent-iteration-4, the story linear-epicman (the resolve chain this story builds on), `agents/boss.md` §Resolve and §Sub-agent contract, `agents/epicman.md` Mode 2, Mode 3 and §The index, the `DONE_WITH_CONCERNS` line of the agents, `CheckClean` and `ClassifyClean` in `go/internal/harness`, the three resolve commits of 2026-12-22.

Keys start at 4: OQ-IMPROVE_RESOLVE-1 to 3 were the story's, decided in the register.

## Acceptance Criteria challenge

Verdict per AC of the story:

- AC-IMPROVE_RESOLVE-1: testable only with a fixture the repo lacks. The answer texts were never committed: the parents of 3ea7ef2, 7ca2bd8 and 6702b59 carry empty `Answer:` lines (OQ-IMPROVE_RESOLVE-9). The tree is rebuildable from git. Sufficient as the headline replay. Its item on agent-cost's decision of 2026-12-17 is blocked by a clause of AC-IMPROVE_RESOLVE-7 (Gap-IMPROVE_RESOLVE-5).
- AC-IMPROVE_RESOLVE-2: testable by reading the To do and the waiting document. One word short: a wait the answers decide can be between epics (vanadium-rename waits for linear-epicman), and it lives in the `dependsOn` of the waiting epic. Rewording proposed to storyman: "each wait the answers decide is written in the story or the epic that waits".
- AC-IMPROVE_RESOLVE-3: testable through the run journal (who wrote) and the documents. Silent on the targets the run may not write and on a consequence that implies another one (edge cases 3, 4, 5).
- AC-IMPROVE_RESOLVE-4: testable by comparing the hand-backs with the documents. Sufficient.
- AC-IMPROVE_RESOLVE-5: testable by `git log` and `git status` after the run. Sufficient with D1 and D2. Silent on a file staged by another session (edge case 8).
- AC-IMPROVE_RESOLVE-6: testable, but at odds with AC-IMPROVE_RESOLVE-3 and AC-IMPROVE_RESOLVE-4, which put what was written in the report (Gap-IMPROVE_RESOLVE-4).
- AC-IMPROVE_RESOLVE-7: testable, one scenario per clause. Silent on a source that mixes answers naming their epic with answers naming none (edge case 1), and on the report of a second run, which today would name every answer "key with no entry" (edge case 2). Its clause on an answer that contradicts a decision blocks an item AC-IMPROVE_RESOLVE-1 expects (Gap-IMPROVE_RESOLVE-5).

Business edge cases the AC miss, proposed to storyman:

1. Proposed to storyman: Given a source where some answers name their epic and others name none, When boss resolves it, Then each named answer goes to its epic and the others to the epic the main session passes, else to the epic of the last commit, else they are named as not carried.
2. Proposed to storyman: Given the same source run a second time, When boss resolves it, Then nothing is written, no commit is made, and the report says the answers are already resolved instead of naming them as not carried.
3. Proposed to storyman: Given an answer whose consequence falls on a story SUBMITTED or DONE, or on a document under `__done/` or `__cancelled/`, When the run ends, Then that document is untouched and the report names the consequence and its document.
4. Proposed to storyman: Given a consequence on an epic the run has already committed, When the epic whose answers caused it is committed, Then the change goes in that commit and the first epic gets no second commit (OQ-IMPROVE_RESOLVE-8).
5. Proposed to storyman: Given a consequence whose writing implies another one on a third epic, When the run ends, Then the third epic carries it too, and a consequence that comes back to the document it started from is named, not written again.
6. Proposed to storyman: Given `boss atw resolve <epic>` whose answers change another epic, When the run ends, Then the other epic carries the change and its own pending questions stay unanswered.
7. Proposed to storyman: Given an epic BLOCKED, When the run goes on, Then no consequence of its answers is written on another epic.
8. Proposed to storyman: Given a file another session has staged, When the run commits an epic, Then that file stays staged and out of the commit.

---

## 1. Product Role

**Decision (autonomous):** `boss resolve <source>` becomes the one run that takes the answers of a source to their end: every epic they name, every consequence written by the owner of its document, one commit per epic, a report of what is left to Nicolas. It reads no source (the main session does), writes no document body (owners do), and adds no agent and no Go command.

**Rationale:** the rules failed, not the tools: bulker, `harness check clean --classify` and the owner update modes already exist.

---

## 2. Target Audience

**Decision (autonomous):** Nicolas, who answers through the relay and launches one command; the main session, which reads the source and passes it; boss, client of epicman, storyman and designman.

**Rationale:** the story names these three; nobody else calls `boss resolve`.

---

## 3. Core Problem

**Problem:** a source answers questions of several epics, but a run resolves one epic, taken from the last commit, and each agent writes only its narrow part, so the consequences end as sentences in hand-backs. On 2026-12-22: 4 runs, 5 commits by hand, 9 follow-ups unwritten.

**Options considered:**

- Option A: one epic per run, the relaunch made cheap (boss names the next command). Runs stay small; the main session still commits and relaunches, consequences stay unwritten.
- Option B: one run per source, a loop over its epics, each with its chain, its follow-ups and its commit.

```
  A, one epic per run (today): the main session closes each loop by hand

  source ──→ boss run ──→ current epic ──→ commit ──→ report: other epics
                ↑                                        │
                └───── main session commits, relaunches ←┘

  B, one run per source (retained): one direction, no return arrow

  source ──→ epic 1 ──→ epic 2 ──→ epic 3 ──→ report: what needs Nicolas
               │          │          │
             commit     commit     commit, each with its follow-ups
```

**Decision (autonomous):** option B.

**Rationale:** AC-IMPROVE_RESOLVE-1 asks for one run; option A only automates the loop Nicolas runs by hand.

---

## 4. Unique Value Proposition

**Decision (autonomous):** answer once, run once, read only what needs a decision. Alternatives: relaunching per epic (today), a checklist written by hand, a new agent for consequences. The last would duplicate the `Resolve policy` of each owner.

**Rationale:** owners already know how to write their documents; what is missing is someone who launches them.

---

## 5. Functional Scope

In:

- `agents/boss.md` §Resolve: the epic of an answer, the loop over the epics, the follow-ups, one commit per epic, a failure that stops one epic, the report.
- `agents/epicman.md` Mode 3 and §Resolve policy: the pass of §The index and the `dependsOn` rule of Mode 2, on resolve too.
- The hand-back of the agents (storyman, bsman, designman, tddman, and epicman once linear-epicman gives it a status block): a reservation is an entry; a consequence on a document the agent may not write is a follow-up line.
- The five documentation updates of the story.

Out:

- Module `go`: `vanadium bulker resolve`, `vanadium harness check clean --classify` and `vanadium harness check doc` are used as they are.
- The relay: its question id is read, never changed; its project is out of reach.
- Who writes the stories of an epic: linear-epicman.
- The items left unwritten on 2026-12-22: they need owner updates now, not this code (Next Steps).

**Decision (autonomous):** scope as above. The resolve that opens `boss <epic>` and `boss <story>` gets the follow-ups too, since it runs the same chain.

**Rationale:** one chain, one behaviour (D3); a second rule for that resolve would leave the same follow-ups unwritten.

---

## 6. Core Features

### Feature: Every epic of the source in one run

**Capability:** boss reads the epic of each answer (OQ-IMPROVE_RESOLVE-6), groups the answers by epic and resolves the epics one after the other, in the order they first appear in the source, untracked folders included. An answer naming no epic goes to the epic of the `Epic:` line, else of the last commit, else the run is refused. Per epic: `vanadium bulker resolve`, the epicman resolve of linear-epicman, designman resolve per design it names, the follow-ups, the bulk resynced, `harness check doc`, the commit. `harness check clean --classify` runs once, every epic of the run as target: an `unsafe` line stops the run, an `other` path is named and never staged.

**Decision (autonomous):** the order of the source, not the `dependsOn` order of the epics.

**Rationale:** a consequence can point backward whatever the order (edge case 4), so ordering buys nothing.

**Acceptance Criteria:** AC-IMPROVE_RESOLVE-1, AC-IMPROVE_RESOLVE-7 (from the story)
- Proposed to storyman: edge cases 1, 2 and 7

**Test Approach:** an eval under `evals/` (a prompt that builds the tree, graders on the files and on `git log`): three epics, one tracked and modified, two untracked, a dirty file outside them; graders check three commits in source order and the dirty file untouched. Then the replay of 2026-12-22 on a disposable clone at e93920d with the fixture of OQ-IMPROVE_RESOLVE-9, one grep per item of "Left unwritten on 2026-12-22".

---

### Feature: The index follows the answers

**Capability:** epicman resolve ends with §The index applied whole, as Mode 2 does for statuses: one line per story folder, a link and a status per written story, sub-bullets dropped once the story exists or once an answer settles them, a To do line per story an answer adds, and the `dependsOn` the answers decide, in the story or the epic that waits.

**Acceptance Criteria:** AC-IMPROVE_RESOLVE-2 (from the story)
- Proposed to storyman: the rewording of the challenge, "the story or the epic that waits"

**Test Approach:** an eval: an epic with a story folder without line, a written story without link, a sub-bullet an answer settles, an answer that decides a wait; graders read the To do and the `dependsOn` of the waiting document, then run `vanadium frontmatter check`.

---

### Feature: Consequences written by their owner

**Capability:** a resolving agent (epicman, designman, storyman on a single story) returns one follow-up line per consequence on a document it may not write: the document, then the event. Boss launches its owner in the same run with the update mode it already has (`epicman update <epic> : <event>`, `storyman update <story> : <event>`, `designman update <story> : <event>`), right after the chain of the epic, and the change goes in that epic's commit (OQ-IMPROVE_RESOLVE-8). An answer that overrules a decision of another epic is carried per Gap-IMPROVE_RESOLVE-5.

**Decision (autonomous):** a follow-up only for a statement the answer makes false or a line it requires (a To do line, a `dependsOn`, a decision), never a suggestion. A follow-up of a follow-up is launched too; one that returns to the document it started from is named. A document gets one owner launch per epic pass, all its consequences in it.

**Rationale:** it bounds the cascade without leaving work the run could do.

**Acceptance Criteria:** AC-IMPROVE_RESOLVE-3 (from the story)
- Proposed to storyman: edge cases 3, 4, 5 and 6

**Test Approach:** an eval with two epics, an answer of the first changing a decision and a story of the second, a third consequence on a SUBMITTED story; graders check the second epic's documents, the SUBMITTED story byte for byte, and the owner launches in the run journal.

---

### Feature: Reservations become entries

**Capability:** the `DONE_WITH_CONCERNS` line of every agent loses "A reservation that is not an entry: … the reservation in one line of the body". A reservation is sorted by `vanadium:relevant-oq` and written as an entry of the document it concerns; on a document the agent may not write, it is a follow-up line, and its owner writes the entry or the To do line.

**Decision (autonomous):** a hand-back that still carries a reservation as a sentence goes, as an update event, to the owner of the document it concerns, which sorts and writes it. It replaces the keyless `atw` line of §Sub-agent contract.

**Rationale:** boss writes no body; the owner already turns an event into text.

**Acceptance Criteria:** AC-IMPROVE_RESOLVE-4 (from the story)

**Test Approach:** a grep on `agents/*.md`: no hand-back keeps a reservation in the body. An eval on the start-reminders case: an answer relying on a `vanadium.yaml` key that does not exist ends as a Gap of the story, its key cited by the report.

---

### Feature: One commit per epic on a dirty tree

**Capability:** each epic is committed before the next one starts, `docs(<epic>): resolve answers`, staged by explicit path with `git commit --only` as boss prepare does. A BLOCKED agent or a failed check leaves its epic uncommitted and named; the next epics go on. Its consequences on other epics are not launched.

**Acceptance Criteria:** AC-IMPROVE_RESOLVE-5, AC-IMPROVE_RESOLVE-7 (from the story)
- Proposed to storyman: edge cases 7 and 8

**Test Approach:** an eval with a modified file outside the epics, a file staged beforehand, and an epic whose agent is made to fail; graders read `git log`, `git diff --cached` and `git status` after the run.

---

### Feature: A report of what needs Nicolas

**Capability:** the pending questions with their Proposition, the answers not carried and why, the stops, the dirty files not staged; and per Gap-IMPROVE_RESOLVE-4, one line per epic written above them.

**Acceptance Criteria:** AC-IMPROVE_RESOLVE-6 (from the story)
- Proposed to storyman: edge case 2

**Test Approach:** graders on the final message of the evals above: each item it lists names a document the run could not write, a decision of Nicolas, or a stop.

---

## 7. Critical Edge Cases

**Decision (autonomous):** the eight cases of the challenge, plus Gap-IMPROVE_RESOLVE-5. A wrong `Epic:` line is not one: an answer is written only into an entry that carries its key, so a wrong epic leaves the answer named, never misplaced.

**Rationale:** they all occur in a multi-epic run; the 2026-12-22 relay already held edge cases 4 and 5.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**

- Cost: one boss run and its owner launches replace 4 runs and 5 commits by hand. A follow-up adds one owner launch per document touched, a handful per source. Boss's context grows with reports only; no bound on the number of epics.
- Safety: an `unsafe` line of `harness check clean` still stops; staging by path and `git commit --only`; nothing under `__done/` or `__cancelled/` is written.
- Size: the routine paragraph replaces text, the routine being at 9,902 of the 10,000 characters a hook may inject (epic agent-iteration-4); in `agents/boss.md` §Resolve the lines that say the opposite are replaced (the order of the current epic, "only the current epic is resolved", "A failed step … stops the run").
- Idempotence: a second run writes nothing (edge case 2).

**Rationale:** each constraint comes from the story or the epic; none needs a new tool.

---

## 9. External Dependencies

- linear-epicman (`dependsOn`): its epicman resolve is the per-epic step here. Designed in parallel, coded first.
- The relay, a tool server outside the repo: its question id `<epic>/<source>#<key>` is the only place an answer names its epic (OQ-IMPROVE_RESOLVE-6). Read by the main session, never changed here.
- Module `go`: bulker and harness unchanged; `harness check clean --classify` already classes each dirty path `target`, `epic:<slug>`, `story:<slug>` or `other`.
- git: `git commit --only`, already used by boss prepare.

**Decision (autonomous):** no new dependency.

**Rationale:** everything the run needs exists.

---

## 10. Major Risks

- Wider reach: a resolve now writes epics Nicolas did not name. Mitigated by one commit per epic, the written part of the report (Gap-IMPROVE_RESOLVE-4), and follow-ups limited to statements an answer makes false.
- Rework: coded before linear-epicman, this story is rewritten by it. Mitigated by `dependsOn`.
- Collision with the rename to Vanadium, which rewrites `agents/boss.md` and `agents/epicman.md` on its own branch (OQ-IMPROVE_RESOLVE-7).
- Cascade loops between epics: the loop guard of Feature "Consequences written by their owner".
- A replay less faithful than the real relay: the fixture is rebuilt (OQ-IMPROVE_RESOLVE-9).

**Decision (autonomous):** these mitigations; no other risk blocks the design.

**Rationale:** the risks with a cost outside the story are the two entries above.

---

## 11. Boundaries

Command names are sketches, set by designman. Real names, read in the code: `agents/boss.md` §Resolve and §Sub-agent contract, `agents/epicman.md` Mode 3 and §The index, the `DONE_WITH_CONCERNS` line of `agents/storyman.md`, `agents/bsman.md`, `agents/designman.md` and `agents/tddman.md`, `skills/routine/SKILL.md` §boss, `references/ubiquitous-language.md` (`current epic`, `integration source`).

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  session = external 'Nicolas, main session'
  routine = package 'skills/routine' {
    #modified
  }
  agents = package {
    #modified
  }
  session -> routine 'library'
  session -> agents 'library'
  agents -> routine 'library'
}
```

- library API of package `agents` in app `vanadium` — modified

Client code: Nicolas and the main session for boss, boss for epicman, storyman and designman.

```
boss resolve <source>                      every epic its answers name, in source order, untracked ones included
    epic of an answer                      the epic of its id, else Epic:, else the last commit, else refused
    per epic                               bulker resolve, epicman resolve, designman resolve, follow-ups, bulker, commit
    follow-ups                             one owner update per document touched outside the epic, same run, same commit
    commit                                 docs(<epic>): resolve answers, by path, --only; a dirty file outside is named
    failure                                that epic uncommitted and named, the next ones go on
    report                                 the epics written, then what needs Nicolas
boss resolve <epic> | <epics> | <story>    same scope; atw answers the empty entries of the named epic only
epicman resolve <epic>                     also applies §The index and the dependsOn rule
resolving agent, hand-back                 Follow-up: <document> : <event>, per consequence on a document it may not write
agent hand-back                            a reservation is an entry of the document it concerns, never a sentence alone
```

- library API of package `skills/routine` in app `vanadium` — modified

Client code: the main session.

```
SKILL.md §boss              the source passed verbatim, answer ids included; Epic: names the epic of the answers naming none, ahead of the last commit
ubiquitous-language.md      current epic, integration source: a source integrates into every epic its answers name
```

Read only, unchanged: the CLI API of module `go` (`vanadium bulker resolve`, `vanadium harness check clean --classify`, `vanadium harness check doc`) and the question id of the relay. Dependencies go one way: the main session to the routine and the agents, the agents to the routine.

---

## Open Questions & Gaps

## Moved questions

- Gap-IMPROVE_RESOLVE-4 — The report must list only what needs Nicolas, yet also what the run wrote on other epics and the reservation keys: does it keep a written part? → story
- Gap-IMPROVE_RESOLVE-5 — An answer contradicting a decision stays in its entry, yet the run must replace another epic's older decision that an answer overrules: when may it? → story
- OQ-IMPROVE_RESOLVE-6 — How does an answer name its epic: boss reads it in the relay's question id, or the main session regroups the answers under one Epic: line per epic? → story
- OQ-IMPROVE_RESOLVE-7 — The rename to Vanadium rewrites the same resolve rules of boss and epicman: does it wait for this story too, or start once linear-epicman is coded? → story
- OQ-IMPROVE_RESOLVE-8 — A consequence on an epic the run already committed: does it go in the commit of the epic whose answers caused it, or in a second commit of the first? → story
- OQ-IMPROVE_RESOLVE-9 — The answers of 2026-12-22 were never committed: is their replay run from a source rebuilt from the dated decisions that cite their keys? → story

---

## Next Steps

- `vanadium:storyman update improve-resolve with brainstorm`: carries the challenge, the eight edge cases and the entries into the story (boss, Phase 4 step 3).
- The items of "Left unwritten on 2026-12-22" are still unwritten: vanadium-rename has no `dependsOn`, the agent-cost decision of 2026-12-17 still names several epics, start-reminders has no To do line. Their answers are resolved, so no later resolve carries them: one owner update each, now (`vanadium:epicman update agent-cost : …`, `vanadium:epicman update plugin-directory : …`, `vanadium:epicman update vanadium-rename : dependsOn …` per OQ-IMPROVE_RESOLVE-7, `vanadium:storyman update start-reminders : …`).
- Design once linear-epicman's design exists, reusing the names of its chain; designman sets the follow-up line and the report.
- Proposed to storyman: if `agents/boss.md` defines follow-up as a term, a Documentation updates line for `ubiquitous-language.md`.

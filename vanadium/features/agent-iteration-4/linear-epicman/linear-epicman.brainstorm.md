---
feature: linear-epicman
infix: LINEAR_EPICMAN
---

# Brainstorm: linear-epicman, epicman writes the stories of its epic itself

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

Source: vanadium/features/agent-iteration-4/linear-epicman/linear-epicman.story.md

Read: the story, the epic agent-iteration-4, the story and design of improve-resolve, the decisions of agent-cost, `agents/epicman.md`, `agents/storyman.md`, `agents/boss.md`, `agents/bulkman.md`, `skills/routine`, and in module `go` the injection hook, the audit of agent calls, `harness check resolved` and `harness check doc`.

Keys start at 2: Gap-LINEAR_EPICMAN-1 was the story's, decided in the epic.

## Facts of the story that changed since 2026-12-22

- The order with vanadium-rename: the rename is merged, and the decision of 2026-12-27 replaced the one the story's Dependencies cite. Nothing blocks the story, and it is written with the new names.
- "98 characters are left" in the routine: no longer true. The rename shortened it; several hundred characters are left with the largest levels table counted in. The rule may be added, and a Go test of `go/internal/hook` fails when routine plus table pass the limit.
- `agents/boss.md` says the opposite in more places than the story lists: the opening rule on documents in parallel, §Pipeline Overview, Phase 5 step 0 (the resolved gate relaunches storyman), the report lines of §Resolve and §Prepare, §Mandatory updates, §Launching a sub-agent (`Mode: atw` never for epicman). §Fix run, new, calls storyman on one story at a time and does not change.
- Files that say the opposite and are missing from the story:
  - `skills/routine/references/document-access.md`: a redefinition of storyman holds "for that agent alone", which contradicts AC-LINEAR_EPICMAN-7.
  - `skills/open-question/SKILL.md` §Lifecycle: only storyman carries a brainstorm.
  - `references/storyman/story.template.md`: read by storyman only, and the `resolved` key written by storyman only.

## Acceptance Criteria challenge

Verdict per AC of the story:

- AC-LINEAR_EPICMAN-1: testable with the run journal and the files. A To do line has no `dependsOn`: the order can only come from the wait its sub-bullets or the epic's decisions name. Silent on an epic whose questions are still pending (edge case 1).
- AC-LINEAR_EPICMAN-2: testable with a planted fact that concerns two stories. Its second half opens a hole: a question moved to the epic no longer stops its stories before the code (Gap-LINEAR_EPICMAN-2). Silent on a story that already has a design (edge case 5).
- AC-LINEAR_EPICMAN-3: testable. Silent on an epic answer that one of its stories cannot absorb, and on one that names a SUBMITTED story (edge cases 2 and 3).
- AC-LINEAR_EPICMAN-4: testable with the run journal, but false as worded on a full run: storyman still appears at submit, and epicman runs once per step. Rewording proposed to storyman: "its journal shows one epicman for each step that writes stories (creation, brainstorms, answers) and storyman at submit only".
- AC-LINEAR_EPICMAN-5: testable in a real session, the injection by the Go test. Sufficient.
- AC-LINEAR_EPICMAN-6: testable with `harness check doc` on both and a section by section comparison. One word short: an entry epicman signs reads `lgtm (epicman)`. Rewording proposed to storyman: "the same template, keys, entries and checks, the signature aside".
- AC-LINEAR_EPICMAN-7: testable, one scenario per clause. Its pmf clause contradicts what a pmf run does today (Gap-LINEAR_EPICMAN-3). "Only the missing ones" needs a sign of completion (edge case 6).

Business edge cases the AC miss, proposed to storyman:

1. Proposed to storyman: Given an epic with a question still pending that touches a story to write, When Nicolas asks for the stories, Then the story is written on the Proposition and cites the key, and the report names the question.
2. Proposed to storyman: Given an answer of the epic that names three stories and contradicts a criterion of one, When the epic is resolved, Then no story carries it, the entry stays in the epic, and the report names the story and the criterion.
3. Proposed to storyman: Given an answer of the epic that names an ACTIVE story and a SUBMITTED one, When the epic is resolved, Then the ACTIVE story carries it, the epic keeps it as a dated decision, and the report names the SUBMITTED story, untouched.
4. Proposed to storyman: Given a story that cites the key of an epic question without being named in it, When the question is answered and the epic resolved, Then that story carries the answer too.
5. Proposed to storyman: Given a problem that changes a story already written and already designed, When the run ends, Then the story is corrected and the report names the design to update.
6. Proposed to storyman: Given a run cut in the middle of a story, When the next run starts, Then a story file the epic does not link yet is checked and finished first.
7. Proposed to storyman: Given several stories of an epic named by the request, not all of them, When boss or the session asks epicman for them, Then the other stories stay untouched.

---

## 1. Product Role

**Decision (autonomous):** epicman becomes the writer of the stories of its epic: it creates them, carries their brainstorms and their answers, one after the other, in one context. It is not a pipeline runner: no brainstorm, no design, no submit, no commit.

**Rationale:** the agent that has just read the epic and its code has already paid for what every storyman reads again.

---

## 2. Target Audience

**Decision (autonomous):** Nicolas, who asks for stories or answers questions; the main session and boss, which launch the agent; storyman, which shares the writing rules.

**Rationale:** these are the only callers of storyman on several stories today.

---

## 3. Core Problem

**Problem:** each story of an epic pays a full start, and no writer knows what the others found. The cost is measured (about 587,000 tokens for four stories); the quality loss shows as one doubt asked several times, or settled in two ways.

**Decision (autonomous):** treat both as one problem, context that is not shared, and accept a longer elapsed time.

**Rationale:** Nicolas said the time won by the parallel launch does not matter.

---

## 4. Unique Value Proposition

**Options considered:**
- One epicman for the stories: one start, and the epic is at hand to hold a shared question.
- One storyman for several stories: the same saving, but it may not write the epic, so a shared question has no place to go.
- Parallel storymen fed a digest of the sources: cheaper starts, still blind to one another.

**Decision (autonomous):** the first, already decided by Nicolas on 2026-12-21.

**Rationale:** it is the only option where a fact found on the third story can correct the first and reach the epic in the same run.

---

## 5. Functional Scope

**Decision (autonomous):** one rule for every caller, counted when the agent is launched: one story goes to storyman, several stories of one epic go to one epicman.

```
  stories of one epic to write, update or resolve

  ├── one story ─────────────→ storyman <story>
  │
  └── several stories ───────→ epicman <epic>, one run, one after the other
      ├── up to 8 ───────────→ all written
      └── more than 8 ───────→ 8 written, the others named in the report
                               └→ the caller launches the next epicman
```

In:
- the three requests to epicman: write the stories, carry their brainstorms, resolve the epic;
- the launches of boss and of the main session, and the texts that say the opposite;
- one reference for the writing rules, read by both agents;
- the line of each story epicman writes, in the epic, in the same run.

Out, for improve-resolve:
- several epics in one resolve, and the epic an answer belongs to;
- the To do lines an answer adds, the settled sub-bullets, the `dependsOn` an answer decides;
- consequences on another epic, reservations turned into entries, the new report of `boss resolve`.

Out for good: brainstorms and designs, which stay one agent per story in parallel; `submit`, `done` and `cancel`, which stay storyman's.

**Rationale:** the boundary with improve-resolve is who writes (here) against what an answer implies (there).

---

## 6. Core Features

### Feature: the stories written in one run

**Capability:** on request, epicman writes the To do stories without a file: in the order of their dependencies, then of the To do. For each, it writes the file, checks it with `harness check doc`, then writes its line in the epic. The line comes last and marks the story as finished, so the files alone tell the next run where to resume. A story it cannot write is named and the next one starts; boss reads that story as BLOCKED, alone.

**Acceptance Criteria:** AC-LINEAR_EPICMAN-1, AC-LINEAR_EPICMAN-7 (from the story)
- Proposed to storyman: edge cases 1, 6 and 7.

**Test Approach:** replay on a scratch copy of an epic with four stories to write, one waiting for another; the run journal gives the agents launched, `harness check doc` and the epic lines give the result. A second replay, interrupted after two stories.

---

### Feature: what one story teaches reaches the others

**Capability:** a fact met on one story that changes the criteria, the boundaries or the dependencies of another is written in both, including an ACTIVE story from an earlier run. A doubt shared by several stories is one entry of the epic, and the stories cite its key and follow its Proposition.

**Acceptance Criteria:** AC-LINEAR_EPICMAN-2 (from the story)
- Proposed to storyman: edge cases 4 and 5.

**Test Approach:** a scratch epic whose third story reveals a fact that makes the first one false, and two stories raising the same doubt; read the three files and the epic.

---

### Feature: the answers of an epic carried in one run

**Capability:** `epicman resolve <epic>` carries the answered entries of the epic, of its stories and of their brainstorms. An epic answer is checked against every story it concerns before anything is written: all of them absorb it, or the entry stays. A story is concerned when the entry names it or when it cites the key. The report has one line per story and names the designs to resolve.

**Acceptance Criteria:** AC-LINEAR_EPICMAN-3, AC-LINEAR_EPICMAN-7 (from the story)
- Proposed to storyman: edge cases 2, 3 and 4.

**Test Approach:** a scratch epic with answers at the three levels, one pending entry, one answer that contradicts a criterion, one SUBMITTED story; the diff is read entry by entry, and a second run writes nothing.

---

### Feature: boss and the main session launch one epicman

**Capability:** the steps of boss that launch one storyman per story launch one epicman. The brainstorm of a story no longer starts as soon as that story is written: all the stories are written first.

```
  boss atw <epic>, 2 to 8 stories to write

  epicman ───→ epicman ───→ bsman ───────→ epicman ─────→ designman
  writes       carries      one per story  carries the    one per story
  the stories  the answers  in parallel    brainstorms    in parallel
               boss signed
```

In atw, every epicman launch of boss carries `Mode: atw`, and epicman ends on its status and the keys of the entries it left to boss, in the epic and in the stories. The epicman launched for the stories after the eighth is a continuation, not one of the two relaunches boss allows. In the resolve chain, one epicman comes before designman and replaces both storyman and the last epicman.

**Acceptance Criteria:** AC-LINEAR_EPICMAN-4, AC-LINEAR_EPICMAN-5, AC-LINEAR_EPICMAN-7 (from the story)
- Proposed to storyman: edge case 7.

**Test Approach:** one `boss atw <epic> until brainstorm` on a scratch epic, one rloq run, and one new session asked for three stories; the agents launched are read in the audit journal. The existing Go test covers the injection limit.

---

### Feature: one place for the writing rules

**Capability:** a reference holds how a story is written, updated and resolved, and the hierarchy of the agents. Storyman and epicman read it in the modes that write the content of a story, not in the others. Neither agent file repeats it. A project that redefines storyman's `Resolve policy` is obeyed by any agent that resolves a story.

**Acceptance Criteria:** AC-LINEAR_EPICMAN-6, AC-LINEAR_EPICMAN-7 (from the story)

**Test Approach:** the eval `storyman-update-moves-pending-oq` still passes once its rules have moved; the same To do line given to both agents, the two files compared; a scratch project with a `storyman §Resolve policy` redefinition, resolved through epicman.

---

## 7. Critical Edge Cases

**Decision (autonomous):** the seven cases proposed above, in three families.

- Partial answers: 2, 3 and 4. An epic entry is carried everywhere it applies or nowhere; a SUBMITTED story is the one exception, named and never touched.
- Resume: 6. The files and the epic lines are the only memory of a run.
- Reach of a request: 1, 5 and 7.

A cycle in the waits, or a wait on a story of another epic, stops nothing: the order of the To do holds, and the story is written, since a wait concerns the code.

**Rationale:** each comes from replacing n small independent runs by one run that can stop in the middle.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**
- Cost: the criterion of success, measured after delivery with the method of `docs/optimization` against the starting point of 2026-12-21. No figure becomes an acceptance criterion.
- Injection: routine plus the largest levels table stay under the hook's limit.
- Reading: epicman loads the writing rules and the story template only in the requests that write stories; `update : <event>`, `done` and `cancel` stay as light as today.
- Level: module `go` proposes the same model and effort for storyman and epicman, so the move changes no quality setting.

**Rationale:** the story exists to cut cost; a rule that makes every epicman run heavier would give part of it back.

---

## 9. External Dependencies

**Decision (autonomous):** none outside the repository, and no Go change. Used as they are: `harness check doc`, `harness check resolved`, `vanadium bulker`, and the audit journal, which reads the epic as the target of an epicman call as long as no new verb comes first.

What this story must leave ready for improve-resolve, whose design builds on it:
- `epicman resolve <epic>` carries the epic, its stories and their brainstorms in one agent, and its report names the designs to resolve;
- epicman may write and update the stories of its epic, declared in its `Document access`;
- epicman has an atw status block;
- `storyman resolve <epic>` writes nothing;
- the chain of boss §Resolve is epicman, then designman per design, then the bulk, then the commit.

**Rationale:** these are the five points the design of improve-resolve takes from this story.

---

## 10. Major Risks

**Decision (autonomous):**
- A long context writes the last stories less well than the first. Mitigation: the limit of 8, and a check after each file. Adjusted with use.
- Questions moved to the epic stop holding the code. Mitigation: Gap-LINEAR_EPICMAN-2.
- Two sources of rules by accident, a sentence left in `agents/storyman.md` or `agents/boss.md` that says the opposite. Mitigation: the list at the top of this document, and a search for each launch of storyman at review.
- One failed epicman stops every story of a step, where one failed storyman stopped its own. Mitigation: the files already checked stay, and the next run writes the rest.
- Rework with improve-resolve, which rewrites the same sections of boss and epicman. Mitigation: coded right after, its design updated on the names set here.

**Rationale:** the saving is likely; what can be lost is quality and the stop before the code.

---

## 11. Boundaries

Command and file names are sketches, set by designman.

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
  storyTemplate = package 'references/storyman' {
    #modified
  }
  session -> routine 'library'
  session -> agents 'library'
  agents -> routine 'library'
  agents -> storyTemplate 'library'
}
```

- library API of package `agents` in app `vanadium` — modified

Client code: the main session and boss for epicman and storyman.

```
epicman <epic>                                          creates or restructures the epic, writes no story
epicman <epic> : stories [<slug>, …]                    new: writes the stories without a file (OQ-LINEAR_EPICMAN-4)
epicman update <epic> with brainstorms [: <slug>, …]    new: carries the brainstorms into their stories
epicman resolve <epic> [: <slug>, …]                    modified: the epic, its stories and their brainstorms
epicman update <epic> : <event> | done | cancel         unchanged
    slugs    narrow the run to the stories named
    report   one line per story: written, resolved, left out and why; designs to resolve; stories left for another run
    atw      status and keys, those of the epic and of its stories
storyman resolve <epic>                                 modified: writes nothing, names the epicman request
storyman <story> | update | resolve <story> | submit | done | cancel    unchanged
bulkman resolve <epic>                                  modified: its epic line names `epicman resolve <epic>`
```

epicman may launch `vanadium:storyman` and no other agent. `epicman done` keeps returning its `Launch:` line.

- library API of package `skills/routine` in app `vanadium` — modified

Client code: the main session for the routine; epicman and storyman for the writing rules; every agent for the document access.

```
SKILL.md                         one story to storyman, several stories of an epic to one epicman
references/story-rules.md        new: content of a story, answers and brainstorm carried, resolved key, check, hierarchy
references/document-access.md    modified: an agent that writes a story follows the redefinition of its owner
```

- library API of package `references/storyman` in app `vanadium` — modified

Client code: storyman, and now epicman.

```
story.template.md    same template, two readers
```

Dependencies go one way: agents read `skills/routine` and `references/storyman`, which name agents and load none. Read only, unchanged: the CLI API of module `go`.

**Decision (autonomous):** the slug list narrows each epicman request, and no new verb is created.

**Rationale:** boss works on named stories of an epic too, and the audit journal of module `go` would lose the target behind a verb it does not know.

---

## Open Questions & Gaps

## Moved questions

- Gap-LINEAR_EPICMAN-2 — A question shared by stories moves to the epic, which boss does not read before coding: does a story citing it wait for the answer? → story
- Gap-LINEAR_EPICMAN-3 — In pmf epicman must write no story, yet a pmf run first carries the answers of existing stories: does it still carry them? → story
- OQ-LINEAR_EPICMAN-4 — Does `epicman <epic>` on an existing epic also write its missing stories, or do the stories need a request of their own? → story
- OQ-LINEAR_EPICMAN-5 — Does the limit of 8 stories per run also cut a resolve, or only the runs that write stories and carry brainstorms? → story

---

## Next Steps

- `vanadium:storyman update linear-epicman with brainstorm`: the edge cases retained, the two rewordings, and the facts listed at the top (Dependencies, the "98 characters", the sections of boss, the three missing files).
- `vanadium:designman linear-epicman`: the names of the requests and of the reference, which rules leave `agents/storyman.md`, the text of each boss step.
- Then `vanadium:designman update improve-resolve : linear-epicman design: <change>`: the names set here, its figure of 9,754 characters for the routine, no longer true, and the sections of `agents/boss.md` it cites, changed by boss-fix.
- At docman time, the line of `vanadium.archi.md` on `storyman resolve <epic>` also names archiman, an agent that no longer exists.
- After delivery, measure on the next epic written this way, against the starting point of 2026-12-21; a single designman per epic waits for that result.

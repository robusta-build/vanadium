---
feature: boss-fix
infix: BOSS_FIX
---

# Brainstorm: boss runs the fix cycle of a fix entry to the end

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdicts:

- AC-BOSS_FIX-1: testable (a fix key run in a scratch repo, the `Fixed:` line, the `status` key, the commits, no push). Sufficient for the sunny path. Business language.
- AC-BOSS_FIX-2: testable; the two named entries make it concrete. Sufficient.
- AC-BOSS_FIX-3: testable, but its example is stale: `harness-mechanics.fix.md` holds seven entries today, four of them open (FIX-HARNESSMECH-2 to 5, P1 to P3). Proposed rewording to storyman: "a fix document with several open entries of different priorities".
- AC-BOSS_FIX-4: testable, the heaviest AC. It does not say where a DONE story lives once reopened (Gap-BOSS_FIX-2).
- AC-BOSS_FIX-5: testable in both modes. Sufficient.
- AC-BOSS_FIX-6: testable, but the harness cannot satisfy it as it stands: a run with no story never reads as over (Gap-BOSS_FIX-1).
- AC-BOSS_FIX-7: testable, four edge cases in one AC. Sufficient.

Business edge cases the AC miss, proposed to storyman:

- Given an entry with no `### Fix proposal` (fixman omits it when one path only was instructed), When boss runs it, Then its `### Intended fix` is the retained direction and the entry counts as settled.
- Given two fix keys named in one request, When boss runs them, Then they run in the order named, each with its own commits, and a stopped one leaves the next running.
- Given an entry whose retained fix changes a rule of a story still ACTIVE, When boss runs it, Then the story's Decisions get the dated line and its design is amended before any code, and the story is not submitted by the fix run.
- Given a fix document with an open entry carrying no priority, When boss runs the document, Then that entry runs after the prioritised ones, in document order.

---

## 1. Product Role

**Problem:** the fix cycle exists in the routine but only the main session runs it, step by step; boss runs a fix only inside an ATW story run.

**Decision (autonomous):** boss gains two targets, a fix key list and a fix document, and runs the existing fix cycle of the routine on them. It is not a new cycle, not a fixman replacement (fixman still captures), not a way to run an epic's fix document from the epic name.

**Rationale:** the cycle, its routing and its ladder are already written in `fix-loop.md`; the gap is only who drives it.

---

## 2. Target Audience

**Problem:** who launches a fix run.

**Decision (autonomous):** Nicolas, from the main session, after arbitrating an entry in the fix document; the main session itself when the routine sends it to boss instead of running the cycle by hand.

**Rationale:** the story's client code names exactly these two.

---

## 3. Core Problem

**Problem:** an arbitrated entry needs about six manual steps (routing, red test, correction, `Fixed:`, CLOSED, docman, commit), and more when the fix changes a rule of a submitted story (storyman update, designman update, approval, submit). Each step waits on the main session.

**Decision (autonomous):** the unit of work is the entry; one request carries it from arbitrated to `Fixed:` and committed.

**Rationale:** the 2026-12-23 refusal on FIX-HARNESSMECH-6 and FIX-HARNESSMECH-7 is the measured pain.

---

## 4. Unique Value Proposition

**Options considered:**

- A: boss takes fix targets and reuses its phases (story reopen, design approval, implement, submit) and the fix loop.
- B: a new agent dedicated to the fix cycle.
- C: keep the cycle in the main session, document it better.

**Decision (autonomous):** A.

**Rationale:** boss already owns the ATW protocol, the run key, the ladder and the commits; B duplicates them, C keeps the manual steps.

---

## 5. Functional Scope

**Decision (autonomous):** in scope:

- targets: one or more fix keys, a fix document path; modes rloq and atw;
- routing tddman / codebot, red test, ladder in atw, stamp, CLOSED, docman on stale lines, commits on the current branch;
- a fix that changes a story rule: storyman update (Decisions line), designman update, approval, code, storyman submit;
- resume on the same request; `run start` and `harness write` accepting the fix targets.

Out of scope: the capture of an entry (fixman), the push and the MR, `boss <epic>` running its fix document, any arbitration of the entry beyond AC-BOSS_FIX-5, done of a reopened story.

**Rationale:** the story states each of these limits; the scope of the files is the retained fix, whatever epic owns them, so the motive 5 rule of the fix loop (another epic's code) does not apply to a fix run.

---

## 6. Core Features

### Feature: Fix target resolution

**Capability:** reads `FIX-<INFIX>-<n>` keys and `*.fix.md` paths after `boss [mode]`, finds each key in exactly one fix document, refuses otherwise, reports a stamped entry or a CLOSED document as nothing to do.

**Acceptance Criteria:** AC-BOSS_FIX-7 (refusals, nothing to do), AC-BOSS_FIX-3 (document target).
- Proposed to storyman: Given two fix keys named in one request, When boss runs them, Then they run in the order named.

**Test Approach:** Go unit tests on the target check of `harness write` (key found once, twice, nowhere); scenario replay of boss on a scratch repo for the refusal lines.

---

### Feature: Entry cycle

**Capability:** for one entry: routing by test coverage, red test, correction, checkbot, `Fixed:`, CLOSED when no entry is left open, docman on stale doc lines, commits.

**Acceptance Criteria:** AC-BOSS_FIX-1, AC-BOSS_FIX-2, AC-BOSS_FIX-7 (red test impossible, ladder exhausted).
- Proposed to storyman: Given an entry with no `### Fix proposal`, When boss runs it, Then its Intended fix is the retained direction.

**Test Approach:** end-to-end replay on FIX-HARNESSMECH-6 and FIX-HARNESSMECH-7 restored to open in a scratch worktree: one codebot path, one tddman path, the commits and the CLOSED flip checked from git.

---

### Feature: Fix document ordering

**Capability:** runs the open entries of one fix document, P1 first, document order within a priority, each stopped entry leaving the next running.

**Acceptance Criteria:** AC-BOSS_FIX-3.
- Proposed to storyman: Given an open entry with no priority, When boss runs the document, Then it runs after the prioritised entries.

**Test Approach:** Go unit test on the ordering of `ReadFixDocument` output with priorities; replay with one entry forced to red test impossible, the next one fixed.

---

### Feature: Rule change through the story

**Capability:** when the retained fix changes a rule of a story, reopens the story with a dated Decisions line naming the fix key, reopens and amends the design, approves it (atw), codes from it, submits the story again with the entry stamped.

**Acceptance Criteria:** AC-BOSS_FIX-4, AC-BOSS_FIX-5.
- Proposed to storyman: Given the rule belongs to a story still ACTIVE, When boss runs the fix, Then the story and its design are amended before the code and the story is not submitted by the fix run.

**Test Approach:** replay on a scratch copy of run-trace (SUBMITTED) with FIX-HARNESSMECH-7 open: story ACTIVE then SUBMITTED, Decisions line, design APPROVED before the first code commit, all read from git log order.

---

### Feature: Fix run state and resume

**Capability:** a fix run takes the run key, keeps per-entry progress, resumes on the same request, ends so that another target starts in the worktree without `--reset`.

**Acceptance Criteria:** AC-BOSS_FIX-6.

**Test Approach:** Go unit tests on the state (run over with entries only, entry stop, finish), plus `run start` of another target after a finished fix run; replay of an interrupted fix document run.

---

## 7. Critical Edge Cases

**Decision (autonomous):** the edge cases kept are those of the AC challenge above, plus the reopened DONE story (Gap-BOSS_FIX-2) and the run with no story (Gap-BOSS_FIX-1). A fix run while a story run of another target is open in the worktree is already covered: `run start` exits 5 and boss stops, as for any target.

**Rationale:** all are domain situations; input errors (malformed key) fold into the AC-BOSS_FIX-7 refusal.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** no new constraint. The fix run inherits the ATW budgets of the state (`fixRounds` 5 by default, hook relaunches, minutes), commits on the current branch, pushes nothing. `skills/routine/SKILL.md` is at its injection limit: its change replaces text, never adds (story §Documentation updates).

**Rationale:** budgets are already configurable in the state; cost per entry stays the cost of today's manual cycle plus one boss context.

---

## 9. External Dependencies

**Decision (autonomous):** none outside the repository. Internal: the agents boss launches (tddman, codebot, checkbot, fixman, storyman, designman, docman), the `vanadium` binary of `go/bin`, the fix document format written by fixman.

**Rationale:** the fix cycle runs locally; FIX-HARNESSMECH-6 and FIX-HARNESSMECH-7 are already fixed (2026-12-24), so the run key behaviour this story relies on is in place.

---

## 10. Major Risks

- Technical: the ATW Stop hook keeps a run alive while `RunOver` is false, and `RunOver` is false for a state with no story; a fix run in atw would be relaunched until the hook budget runs out (Gap-BOSS_FIX-1).
- Product: boss misses that a retained fix changes a story rule and codes against an approved design (OQ-BOSS_FIX-3).
- Adoption: `agents/boss.md` is already long; adding targets grows it. Mitigation: the fix run reuses Phase 3 to 7 and `fix-loop.md` by reference, no copied procedure.
- Sequencing: the epic decision of 2026-12-27 puts vanadium-rename first; boss-fix written before the rename lands carries the old names. Not this story's arbitration (epic level).

---

## 11. Boundaries

Read in the code:

- `vanadium run start <target>` already stores any string as the run target (`StartRun`, `go/internal/harness/store.go`): a fix key or a fix document path works today, exit 5 included. No change.
- `harness write` refuses: `checkLaunchRequest` calls `resolveTarget`, story or epic only (`go/internal/harness/rollback.go`, `stories.go`).
- `RunOver` returns false for a state with no story and no stop (`stories.go`); the ATW hooks (`go/internal/hook/atw.go`) block the turn end and the question tool on it, and their message names "Stories still running".
- `ReadFixDocument` (`fixes.go`) reads keys and open state, not the priority.

```likec4
specification {
  element app
  element module
  tag modified
}
model {
  vanadium = app {
    #modified
  }
  go = module {
    #modified
  }
  vanadium -> go 'CLI'
}
```

- library API of package `agents` in app `vanadium` — modified

Client code: Nicolas and the main session.

```
boss [atw | rloq] <fix key>[, <fix key>…]   new: the fix cycle of each entry, in the order named
boss [atw | rloq] <fix document path>       new: its open entries, P1 first, document order within a priority
boss [atw | rloq] <epic | story>            unchanged
```

- library API of package `routine` (`skills/routine`) in app `vanadium` — modified

Client code: the main session, boss.

```
SKILL.md "Fix cycle, for a delivered bug:"   rewritten: the main session launches boss on the fix
references/fix-loop.md                       modified: entry of a fix run, scope = the retained fix
```

- CLI API of package `harness` in module `go` — modified

Client code: boss.

```
vanadium run start <fix key | fix document>                            unchanged, already accepts it
vanadium harness write --preset atw --target <fix key | fix document>  modified: accepted, the entries become run units
vanadium harness stop --fix <fix key> --motive <n> --detail "<text>"   new: stops one entry, the run goes on
vanadium harness finish                                                 unchanged: ends a fix run
```

- library API of package `harness` in module `go` — modified

Client code: package `hook` in module `go`.

```ts
type State, FixRun

interface Harness {
  /** true once every story and every fix entry of the run is no longer running */
  RunOver(state: State): boolean;
  /** open entries of a fix document with their priority, in document order */
  ReadFixDocument(text: string): FixEntry[];
}
```

Dependencies go one way: `vanadium` (agents, routine) → `go` (CLI); `hook` → `harness` inside `go`. The state shape of `FixRun` is the Proposition of Gap-BOSS_FIX-1.

---

## Open Questions & Gaps

## Moved questions

- Gap-BOSS_FIX-1 — The harness has no unit for a fix entry: a run with no story never reads as over, and one entry cannot be stopped alone. Should entries become run units of the state? → story
- Gap-BOSS_FIX-2 — A fix reopening a DONE story finds it archived under `__done/`, where boss and storyman do not pick stories. Where does the reopened story live? → story
- OQ-BOSS_FIX-3 — How does boss detect that a retained fix changes a rule of a story: by the keys the entry cites, or by also reading the design headers of the files touched? → story
- OQ-BOSS_FIX-4 — Without atw, how many corrections does a fix run try on a red entry before leaving it open? → story
- OQ-BOSS_FIX-5 — Which decision register does a fix run write to? → story

---

## Next Steps

- `vanadium:storyman update boss-fix with brainstorm`: carry the answers, the AC-BOSS_FIX-3 rewording and the four proposed edge cases, move the pending Gaps into the story.
- Arbitrate Gap-BOSS_FIX-1 and Gap-BOSS_FIX-2 (or let boss sign them in atw).
- `vanadium:designman boss-fix`: deepen Axis 11 to full zoom, state shape of a fix run, the boss.md and fix-loop.md text.

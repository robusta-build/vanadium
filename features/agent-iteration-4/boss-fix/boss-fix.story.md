---
feature: boss-fix
infix: BOSS_FIX
status: ACTIVE
---

# Story : boss runs the fix cycle of a fix entry to the end

## Story

As Nicolas, I want `boss [atw] <fix key>` to run the fix cycle of that entry to the end, and `boss [atw] <fix document>` the open entries of a fix document, so that an entry I arbitrated reaches `Fixed:` and its commits without the main session running each step by hand.

## Context & goal

On 2026-12-23 Nicolas typed `boss atw FIX-HARNESSMECH-6 puis boss atw sur FIX-HARNESSMECH-7`, two entries of `features/harness-mechanics/harness-mechanics.fix.md`. boss refused: its targets are a story, an epic or `new story`, and a fix key is a name found nowhere. Its fix loop runs only inside an ATW story run, for the bugs of that run. `rbc harness write --target` refuses the key too: it knows a story or an epic only.

So the main session runs the fix cycle of the routine by hand: read the entry and the test configuration, launch tddman behind a red test, or codebot when no test runner covers the files, stamp `Fixed:` after a green checkbot, flip the fix document to CLOSED when no entry is left open, run docman on the doc lines reported stale, propose a commit.

The two entries show the whole chain. Their retained fixes change R-RUNTRACE-62 and R-RUNTRACE-65 of run-trace (agent-iteration-3), a SUBMITTED story: `storyman update run-trace` reopened it, `designman update run-trace` set its design back to DRAFT, and an approval comes before the code. FIX-HARNESSMECH-6 touches only `agents/boss.md` (codebot), FIX-HARNESSMECH-7 `go/internal/harness` (tddman).

The scope of a fix run is the files its retained fix names, whatever epic owns them: Nicolas named the entry.

## Acceptance Criteria

- AC-BOSS_FIX-1 : Given an open entry whose retained fix changes no rule of a story, When Nicolas runs `boss atw <fix key>`, Then the entry is stamped `Fixed:`, its fix document turns CLOSED when no entry is left open, the doc lines the fix made stale are rewritten, and every step is committed on the current branch, with no command from Nicolas between the request and the report and nothing pushed.
- AC-BOSS_FIX-2 : Given an entry whose files a test runner covers (FIX-HARNESSMECH-7, Go code), When boss fixes it, Then a test reproducing the bug fails before the correction and passes after it; given an entry that touches only agent prose or documentation (FIX-HARNESSMECH-6), the correction is made without a red test and stamped once the checks are green.
- AC-BOSS_FIX-3 : Given a fix document with several open entries (harness-mechanics holds six, from P1 to P3), When Nicolas runs `boss atw <fix document>`, Then its open entries are fixed one after the other, highest priority first and in document order within a priority, each with its own commits; an entry stopped on its own leaves the next ones running.
- AC-BOSS_FIX-4 : Given an entry whose retained fix changes a rule of a submitted story, When boss runs it in atw, Then before any code the story is reopened and its design amended, boss approves the amended design itself, the code follows that design, and the story is submitted again with the entry stamped (OQ-BOSS_FIX-2).
- AC-BOSS_FIX-5 : Given an entry whose direction is not settled (several paths, none retained) or an amended design carrying a pending RLOQ, When boss runs it in atw, Then boss retains a path or an option, logs it in its decision register and goes on; without atw, it stops before the code and the report names what waits for Nicolas.
- AC-BOSS_FIX-6 : Given a fix run stopped before its end, When Nicolas runs the same request again, Then it resumes where it stopped and leaves the stamped entries as they are; once the fix run ends, a run on another target starts in the same worktree without a reset.
- AC-BOSS_FIX-7 : Given the business edge cases, When they are replayed, Then a fix key found in no fix document, or in two, is refused and named, nothing written ; an entry already stamped, or a CLOSED fix document, is reported as nothing to do, without a commit ; a red test tddman cannot write leaves the entry open and the report gives the three solutions of the fix cycle, none picked ; an entry still red after the attempts of the fix loop stays open and the report names its stop.

## Boundaries

Command names are sketches, set by designman.

```likec4
specification {
  element app
  element module
  tag modified
}
model {
  rbc = app {
    #modified
  }
  go = module {
    #modified
  }
  rbc -> go 'CLI'
}
```

- library API of package `agents` in app `rbc` — modified

Client code: Nicolas and the main session.

```
boss [atw | rloq] <fix key>         the fix cycle of one entry, to Fixed:, its docs and its commits
boss [atw | rloq] <fix document>    its open entries, highest priority first
    rule of a submitted story       story reopened, design amended and approved, code, submit again
    atw                             boss retains the path of an unsettled entry, approves the amended design
```

- CLI API of package `harness` in module `go` — modified

Client code: boss.

```
rbc run start <fix key | fix document>                            the run key of a fix run, exit 5 as for a story
rbc harness write --preset atw --target <fix key | fix document>  accepted; refused today: no story or epic
```

## Open Questions & Gaps

- OQ-BOSS_FIX-1: Which names start a fix run: a fix key and a fix document path only, or also the name of its owner, which today starts the run of its stories?
- Proposition: `boss [atw] <fix key>[, <fix key>…]` and `boss [atw] <fix document path>`; the name of an epic or a story keeps its meaning, the run of its stories, and never runs its fix document.
- Rationale: a second meaning for the owner name would change `boss <epic>` for every user; a key or a path names one document without a guess.
- Rloq: true
- Answer:

- OQ-BOSS_FIX-2: A fix that changes a rule of a submitted story: does boss reopen the story and amend its design before the code, or land it through the fix document alone?
- Proposition: reopen, as on 2026-12-23: `storyman update` sets the story ACTIVE, `designman update` its design DRAFT, boss approves it in atw, the code follows, then `storyman submit` again.
- Rationale: the story and its design stay the record of the rules, and fixman already routes a contract change to a storyman update and a designman pass; through the fix document alone, the design keeps stating the old rule.
- Rloq: true
- Answer:

## Documentation updates

- change the commands block and add the fix targets in `docs/boss.md` — why: boss takes a fix key and a fix document
- change the fix cycle paragraph in `docs/agents.md` — why: boss runs it to the end
- change the boss paragraph in `README.md` — why: a fix entry is a boss target
- change §Fix cycle and §boss in `skills/compound-routine/SKILL.md`, replacing text, never adding — why: the main session launches boss on a fix instead of running the cycle; the routine is at the injection limit

## Dependencies

- FIX-HARNESSMECH-6 and FIX-HARNESSMECH-7, open, fixed by hand through run-trace, reopened on 2026-12-23: they change how a boss run takes and frees its run key, which a fix run follows. While they are open, a fix run stops at `run start` (exit 5) when the run of another target is open in the worktree, like any boss run.
- The rename to Vanadium has not started: this story does not wait for its release.

---
feature: boss-fix
infix: BOSS_FIX
status: ACTIVE
resolved: '2026-12-29'
---

# Story : boss runs the fix cycle of a fix entry to the end

## Story

As Nicolas, I want `boss [atw] <fix key>` to run the fix cycle of that entry to the end, and `boss [atw] <fix document>` the open entries of a fix document, so that an entry I arbitrated reaches `Fixed:` and its commits without the main session running each step by hand.

## Context & goal

On 2026-12-23 Nicolas typed `boss atw FIX-HARNESSMECH-6 puis boss atw sur FIX-HARNESSMECH-7`, two entries of `vanadium/features/harness-mechanics/harness-mechanics.fix.md`. boss refused: its targets are a story, an epic or `new story`, and a fix key is a name found nowhere. Its fix loop runs only inside an ATW story run, for the bugs of that run. `vanadium harness write --target` refuses the key too: it knows a story or an epic only.

So the main session runs the fix cycle of the routine by hand: read the entry and the test configuration, launch tddman behind a red test, or codebot when no test runner covers the files, stamp `Fixed:` after a green checkbot, flip the fix document to CLOSED when no entry is left open, run docman on the doc lines reported stale, propose a commit.

The two entries show the whole chain. Their retained fixes change R-RUNTRACE-62 and R-RUNTRACE-65 of run-trace (agent-iteration-3), a SUBMITTED story: `storyman update run-trace` reopened it, `designman update run-trace` set its design back to DRAFT, and an approval comes before the code. FIX-HARNESSMECH-6 touches only `agents/boss.md` (codebot), FIX-HARNESSMECH-7 `go/internal/harness` (tddman).

The scope of a fix run is the files its retained fix names, whatever epic owns them: Nicolas named the entry.

A fix run starts on one or more fix keys, or on the path of a fix document. The name of an epic or a story keeps its meaning, the run of its stories, and never runs its fix document.

A fix that changes a rule of a story reopens that story and its design, even a DONE story: rare, but allowed. fixman keeps its work in the fix document; the rule change is written in the Decisions of the story. A retained fix changes a rule when the retained bullet or the Intended fix cites a requirement or AC key, or when a file it changes carries in its header a requirement ID of an APPROVED or IMPLEMENTED design. A reopened DONE story stays in `__done/`, read by its path: it goes ACTIVE then SUBMITTED there, and Nicolas's next `storyman done` closes it again in place.

The entries of a fix run are run units of the harness state, beside the stories: each is running, fixed or stopped, one entry stops alone, and the run is over when no entry is left running. The decisions boss takes in a fix run go to the `decisions-and-questions.md` register of the epic owning the fix document.

## Acceptance Criteria

- AC-BOSS_FIX-1 : Given an open entry whose retained fix changes no rule of a story, When Nicolas runs `boss atw <fix key>`, Then the entry is stamped `Fixed:`, its fix document turns CLOSED when no entry is left open, the doc lines the fix made stale are rewritten, and every step is committed on the current branch, with no command from Nicolas between the request and the report and nothing pushed.
- AC-BOSS_FIX-2 : Given an entry whose files a test runner covers (FIX-HARNESSMECH-7, Go code), When boss fixes it, Then a test reproducing the bug fails before the correction and passes after it; given an entry that touches only agent prose or documentation (FIX-HARNESSMECH-6), the correction is made without a red test and stamped once the checks are green.
- AC-BOSS_FIX-3 : Given a fix document with several open entries of different priorities, When Nicolas runs `boss atw <fix document>`, Then its open entries are fixed one after the other, highest priority first, in document order within a priority and the entries without priority last, each with its own commits; several fix keys named in one request run in the order named; an entry stopped on its own leaves the next ones running.
- AC-BOSS_FIX-4 : Given an entry whose retained fix changes a rule of a submitted or done story, When boss runs it in atw, Then before any code the story is reopened, a dated line of its Decisions names the fix key and the changed rule, and its design is reopened and amended; boss approves the amended design itself, the code follows that design, and the story is submitted again with the entry stamped; a reopened DONE story stays in `__done/` while it goes ACTIVE then SUBMITTED. When the rule belongs to a story still ACTIVE, the Decisions line and the amended design come before the code, and the fix run does not submit the story.
- AC-BOSS_FIX-5 : Given an entry whose direction is not settled (several paths, none retained) or an amended design carrying a pending RLOQ, When boss runs it in atw, Then boss retains a path or an option, logs it in its decision register and goes on; without atw, it stops before the code and the report names what waits for Nicolas. An entry carrying an Intended fix and no Fix proposal is settled: its Intended fix is the retained direction.
- AC-BOSS_FIX-6 : Given a fix run stopped before its end, When Nicolas runs the same request again, Then it resumes where it stopped and leaves the stamped entries as they are; once every entry is fixed or stopped, the fix run ends and a run on another target starts in the same worktree without a reset.
- AC-BOSS_FIX-7 : Given the business edge cases, When they are replayed, Then a fix key found in no fix document, or in two, is refused and named, nothing written ; an entry already stamped, or a CLOSED fix document, is reported as nothing to do, without a commit ; a red test tddman cannot write leaves the entry open and the report gives the three solutions of the fix cycle, none picked ; an entry still red after the attempts of the fix loop (without atw: one correction and two relaunches) stays open, the next entry runs, and the report names its stop.

## Boundaries

Command names are sketches, set by designman.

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
boss [atw | rloq] <fix key>[, <fix key>…]  the fix cycle of each entry, to Fixed:, its docs and its commits
boss [atw | rloq] <fix document path>      its open entries, highest priority first
boss [atw | rloq] <epic | story>           unchanged: the run of its stories, never its fix document
    rule of a submitted or done story      story reopened with a Decisions line, design reopened, amended and approved, code, submit again
    atw                             boss retains the path of an unsettled entry, approves the amended design
```

- CLI API of package `harness` in module `go` — modified

Client code: boss.

```
vanadium run start <fix key | fix document>                            the run key of a fix run, exit 5 as for a story
vanadium harness write --preset atw --target <fix key | fix document>  accepted, its open entries become run units of the state; refused today: no story or epic
vanadium harness stop --fix <fix key> --motive <n> --detail "<text>"   new: stops one entry, the run goes on
```

## Documentation updates

- change the commands block and add the fix targets in `docs/boss.md` — why: boss takes a fix key and a fix document
- change the fix cycle paragraph in `docs/agents.md` — why: boss runs it to the end
- change the boss paragraph in `README.md` — why: a fix entry is a boss target
- change the paragraph "Fix cycle, for a delivered bug:" and §boss in `skills/routine/SKILL.md`, replacing text, never adding — why: the main session launches boss on a fix instead of running the cycle; the routine is at the injection limit
- change the state schema and add `harness stop --fix` in `go/internal/harness/README.md` — why: a run state carries fix entries, and one entry can stop while the run goes on
- change State and RunOver in `go/internal/harness/harness.archi.md` — why: the state and the end of a run account for fix entries
- add `harness stop` and `harness write --target` in `go/cmd/vanadium/vanadium.archi.md` — why: the CLI gains the stop of one fix entry and the fix target of a write

## Dependencies

- FIX-HARNESSMECH-6 and FIX-HARNESSMECH-7, fixed on 2026-12-24 through run-trace: they set how a boss run takes and frees its run key, which a fix run follows.

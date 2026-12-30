---
feature: boss-fix
infix: BOSS_FIX
status: SUBMITTED
statusDate: '2026-12-29'
commit: '814f304'
resolved: '2026-12-29'
---

# Story : boss runs the fix cycle of a fix entry to the end

## Story

As Nicolas, I want `boss [atw] <fix key>` to run the fix cycle of that entry to the end, and `boss [atw] <fix document>` the open entries of a fix document, so that an entry I arbitrated reaches `Fixed:` and its commits without the main session running each step by hand.

## Context & goal

boss refused a fix key as target (FIX-HARNESSMECH-6 and -7, 2026-12-23), so the main session ran the fix cycle by hand. boss now takes fix keys and fix documents, runs each open entry through red test or codebot, `Fixed:`, docs and commit, reopens a story whose rule the fix changes, and the harness state counts fix entries as run units.

## Delivered

### Requirements

- R-BOSS_FIX-01: boss reads as a fix target, right after the mode word, one or more fix keys (`FIX-<INFIX>-<n>`, separated by `, `) or one path ending in `.fix.md`; a request mixing a fix target with a story or an epic, or carrying `until` or `new story`, is refused with nothing written.
- R-BOSS_FIX-02: Target resolves each key to the one fix document holding its head line (lookup of §Boundaries); a key in none, in two, or a path that is no fix document is refused and named, nothing written.
- R-BOSS_FIX-03: an entry already stamped, or a CLOSED fix document, is reported as nothing to do; when no entry of the request is open the run ends at Target: no `run start`, no state, no commit.
- R-BOSS_FIX-04: entries run one after the other: keys in the order named; a fix document's open entries P0 first, document order within a priority, entries without priority last.
- R-BOSS_FIX-05: an epic or a story target keeps its run and never runs its fix document.
- R-BOSS_FIX-06: the same target string goes to `harness check clean --target`, `run start` and, in atw, `harness write`: keys joined by `,` without space, or the document path as written; `check clean --target` receives the owner file of each fix document (its `owner` key, in the fix document's folder).
- R-BOSS_FIX-21: an entry is settled when its Fix proposal carries a retained bullet (`Retained` / `Retenu`) or an arbitration bullet, or when it has an Intended fix and no Fix proposal; the retained bullets, else the Intended fix, are its retained direction.
- R-BOSS_FIX-22: an unsettled entry, in atw: boss retains a path, writes its `D<n>` line, goes on; in rloq: it stops before the code and the report names what waits for Nicolas; the next entry runs.
- R-BOSS_FIX-23: routing, red test and correction follow `fix-loop.md` §Rules: tddman behind a red test when a test runner covers the files, codebot otherwise; in atw the ladder with `harness attempt --bug <key>`; in rloq one correction and two relaunches.
- R-BOSS_FIX-24: the scope of an entry is the files its retained fix names, whatever epic owns them: motive 5 never applies in a fix run.
- R-BOSS_FIX-25: a red test tddman cannot write, or an entry still red at the end of its attempts, leaves the entry open; atw writes `harness stop --fix <key> --motive 7 --detail "<key>: <cause>"`; the report gives the three solutions of `fix-loop.md` for a red test impossible, none picked; the next entry runs.
- R-BOSS_FIX-26: on green, `Fixed:` is stamped (tddman, or boss after codebot's green checkbot), the fix document turns CLOSED when no entry is left open, docman rewrites the `path:line` the agent reported stale, then one commit `fix(<owner slug>): <key> <title>` holds code, tests, fix document and doc lines, staged by explicit path, on the current branch, never pushed.
- R-BOSS_FIX-27: the `D<n>` lines of a fix run go to `decisions-and-questions.md` of the epic owning the fix document (its folder, else the nearest folder above holding a `*.epic.md`), origin `atw <key>` with the fix key or the entry key of an RLOQ, file the base name of the document the decision concerns.
- R-BOSS_FIX-41: before any code, a retained fix changes a rule when its retained direction cites an `R-<INFIX>-<n>` or `AC-<INFIX>-<n>` key, or when a file it changes carries a `Requirements:` header naming a requirement of a design APPROVED or IMPLEMENTED; the story is the one whose `infix` is that INFIX, `__done/` included, its design the `Design:` path of the header.
- R-BOSS_FIX-42: story SUBMITTED, LANDED or DONE: `vanadium:storyman update <story path>` with the `Fix:` line reopens it ACTIVE with the dated Decisions line; a story under `__done/` stays there, read by its path.
- R-BOSS_FIX-43: then `vanadium:designman update <story> : story reopened: <key> changes <rule key>` brings the design to DRAFT, and Phase 5 steps 2 to 5 run: in atw boss approves it; in rloq a pending RLOQ stops the entry before the code.
- R-BOSS_FIX-44: the correction launch carries the line `Design: <design path>`; after the entry's commit, `vanadium:storyman submit <story path>` with the user validation line and boss's closing commit; never `storyman done`.
- R-BOSS_FIX-45: story still ACTIVE: the same storyman call writes the Decisions line without a status change, the design is amended and approved before the code, and the fix run does not submit the story.
- R-BOSS_FIX-46: storyman reads a `Fix: <key> changes <rule key>: <new rule>` line of an update prompt in any status, per §Boundaries.
- R-BOSS_FIX-61: `harness write --preset atw` accepts a fix target and lists its entries as `fixes` run units; pmf on a fix target is refused as for a story.
- R-BOSS_FIX-62: the state carries `fixes`, one `FixRun` per entry, status `running`, `fixed` or `stopped`, `schemaVersion` 5; a version 4 file reads with `fixes` empty.
- R-BOSS_FIX-63: `Sync` reads `fixed` from a filled `Fixed:`, over a stop too, and adds to a document target the open entries written during the run, in the order of R-BOSS_FIX-04.
- R-BOSS_FIX-64: `RunOver` is true on finished, a valid run stop, or at least one story or entry and none running; `Running` lists running stories, then running fix keys.
- R-BOSS_FIX-65: `StopFix` and `harness stop --fix <key>` stop one entry on motive 4 or 7; the run goes on; the errors of §Boundaries leave the file unchanged.
- R-BOSS_FIX-66: the ATW turn-end and question reasons name the running fix keys with the stories and give the `harness stop --fix <key>` command beside `--story`.
- R-BOSS_FIX-67: a resume keeps the statuses, `--reset` restarts the open entries; boss runs `harness finish` when every entry is fixed; with an entry stopped the run key stays and reads over, so `run start` of another target closes it without `--reset`.
- R-BOSS_FIX-81: `agents/boss.md` carries the fix targets in §Input and Phase 2 Target, a `## Fix run` section (order of a run, entry cycle, rule change, register), `harness stop --fix` and the finish condition in §Pipeline Overview, the entry stop in §Stop list §Rules, and the per-entry lines in Phase 8.
- R-BOSS_FIX-82: `fix-loop.md` §Rules states the fix-run case of Entry, Red test impossible and Green per §Boundaries.
- R-BOSS_FIX-83: `agents/storyman.md` §update states the `Fix:` line of R-BOSS_FIX-46.

### Acceptance Criteria

- AC-BOSS_FIX-1 : Given an open entry whose retained fix changes no rule of a story, When Nicolas runs `boss atw <fix key>`, Then the entry is stamped `Fixed:`, its fix document turns CLOSED when no entry is left open, the doc lines the fix made stale are rewritten, and every step is committed on the current branch, with no command from Nicolas between the request and the report and nothing pushed.
- AC-BOSS_FIX-2 : Given an entry whose files a test runner covers (FIX-HARNESSMECH-7, Go code), When boss fixes it, Then a test reproducing the bug fails before the correction and passes after it; given an entry that touches only agent prose or documentation (FIX-HARNESSMECH-6), the correction is made without a red test and stamped once the checks are green.
- AC-BOSS_FIX-3 : Given a fix document with several open entries of different priorities, When Nicolas runs `boss atw <fix document>`, Then its open entries are fixed one after the other, highest priority first, in document order within a priority and the entries without priority last, each with its own commits; several fix keys named in one request run in the order named; an entry stopped on its own leaves the next ones running.
- AC-BOSS_FIX-4 : Given an entry whose retained fix changes a rule of a submitted or done story, When boss runs it in atw, Then before any code the story is reopened, a dated line of its Decisions names the fix key and the changed rule, and its design is reopened and amended; boss approves the amended design itself, the code follows that design, and the story is submitted again with the entry stamped; a reopened DONE story stays in `__done/` while it goes ACTIVE then SUBMITTED. When the rule belongs to a story still ACTIVE, the Decisions line and the amended design come before the code, and the fix run does not submit the story.
- AC-BOSS_FIX-5 : Given an entry whose direction is not settled (several paths, none retained) or an amended design carrying a pending RLOQ, When boss runs it in atw, Then boss retains a path or an option, logs it in its decision register and goes on; without atw, it stops before the code and the report names what waits for Nicolas. An entry carrying an Intended fix and no Fix proposal is settled: its Intended fix is the retained direction.
- AC-BOSS_FIX-6 : Given a fix run stopped before its end, When Nicolas runs the same request again, Then it resumes where it stopped and leaves the stamped entries as they are; once every entry is fixed or stopped, the fix run ends and a run on another target starts in the same worktree without a reset.
- AC-BOSS_FIX-7 : Given the business edge cases, When they are replayed, Then a fix key found in no fix document, or in two, is refused and named, nothing written ; an entry already stamped, or a CLOSED fix document, is reported as nothing to do, without a commit ; a red test tddman cannot write leaves the entry open and the report gives the three solutions of the fix cycle, none picked ; an entry still red after the attempts of the fix loop (without atw: one correction and two relaunches) stays open, the next entry runs, and the report names its stop.

## Boundaries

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
vanadium harness write --preset atw --target <fix key | fix document>  accepted, its open entries become run units of the state
vanadium harness stop --fix <fix key> --motive <n> --detail "<text>"   stops one entry, the run goes on
```

## Decisions

- 2026-12-29 — the open entries of a fix run are run units of the harness state; `RunOver` counts them and `harness stop --fix <key>` stops one entry. Why: without them a run with no story never reads as over and the ATW Stop hook relaunches it. Ref: Gap-BOSS_FIX-1
- 2026-12-29 — a reopened DONE story stays in `__done/`, read by its path, and goes ACTIVE then SUBMITTED in place. Why: no agent moves a story out of `__done/`, and moving it rewrites the epic links. Ref: Gap-BOSS_FIX-2
- 2026-12-29 — submitted with checkbot green on `internal/harness`, `internal/hook` and `cmd/vanadium` while `internal/formernames` stays red. Why: that failure predates the story, captured as FIX-VANADIUM_FOLDER-1.

## Documentation updates

- changed the commands block and added the `## Fix run` section in `docs/boss.md`
- changed the fix cycle paragraph in `docs/agents.md`
- changed the boss paragraph in `README.md`
- changed the paragraph "Fix cycle, for a delivered bug:" and §boss in `skills/routine/SKILL.md`
- changed the state schema and added `harness stop --fix` in `go/internal/harness/README.md`
- change State and RunOver in `go/internal/harness/harness.archi.md` — why: the state and the end of a run account for fix entries
- add `harness stop` and `harness write --target` in `go/cmd/vanadium/vanadium.archi.md` — why: the CLI gains the stop of one fix entry and the fix target of a write

## Dependencies

- FIX-HARNESSMECH-6 and FIX-HARNESSMECH-7, fixed on 2026-12-24 through run-trace — lifted.

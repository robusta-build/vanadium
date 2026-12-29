---
feature: boss-fix
infix: BOSS_FIX
status: IMPLEMENTED
statusDate: '2026-12-29'
commit: '814f304'
sources: 'boss-fix.story.md, boss-fix.brainstorm.md, ../agent-iteration-4.epic.md'
---

# Design: boss runs the fix cycle of a fix entry to the end

Status note: validated by boss atw

## Goal

boss takes two new targets, fix keys and a fix document, and runs on each open entry the fix cycle of `skills/routine/references/fix-loop.md` up to `Fixed:` and its commit, through a story reopen and a design amendment when the retained fix changes a rule. The harness state gains fix entries as run units beside the stories, so an atw fix run can end, stop one entry and resume. Why: [story](boss-fix.story.md).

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

Inside module `go`, package `internal/hook` and package `cmd/vanadium` are client code of package `internal/harness`; dependencies stay one way, `cmd/vanadium` → `hook` → `harness`.

- library API of package `agents` in app `vanadium` — modified

Client code: Nicolas and the main session, for boss; boss, for storyman.

```
boss [atw | all the way | rloq] <fix key>[, <fix key>…]   each entry, in the order named
boss [atw | all the way | rloq] <fix document path>       its open entries, P0 first, document order within a priority, no priority last
boss [atw | all the way | rloq] <epic | story>            unchanged: never runs its fix document

  refused, nothing written:
    boss refused: <key> is in no fix document.
    boss refused: <key> is in <path> and <path>, pass the fix document path.
    boss refused: <path> is not a fix document.
    boss refused: a fix run takes fix keys or one fix document, without until or new story.
  nothing to do, no run start, no state, no commit when no entry of the request is open:
    <key>: nothing to do, fixed <date>
    <fix document>: nothing to do, CLOSED

  Phase 8, one line per entry of the request:
    <key> — fixed — <sha>
    <key> — stopped motive <n> — <detail>          atw; rloq writes `stopped — <detail>`
    <key> — waiting for Nicolas — <what>            rloq: unsettled entry, pending RLOQ of the amended design
    <key> — nothing to do
  then, for a rule change: <story> — reopened for <key> — submitted <sha> | design APPROVED, story ACTIVE
```

storyman, new prompt line of `update`, any story status:

```
vanadium:storyman update <story path> : <key> changes <rule key>
Fix: <key> changes <rule key>: <new rule, one line>
```

Effect: one dated line in `## Decisions` / `## Décisions`, `- YYYY-MM-DD — <key> changes <rule key>: <new rule>.`, prefixed `reopened: ` (`réouverte : `) when the story was SUBMITTED, LANDED or DONE, which also sets `status: ACTIVE` as today. A story under `__done/` stays there.

- library API of package `routine` in app `vanadium` — modified

Client code: boss, the main session.

```
references/fix-loop.md §Rules   Entry: a fix run is in scope by definition (motive 5 never applies); one entry stops with `--fix <key>`;
                                Green: the commit is the entry's own, not the Phase 6 commit of a story
```

The `SKILL.md` paragraph "Fix cycle, for a delivered bug:" belongs to the story's Documentation updates (docman), not to this contract.

- CLI API of package `cmd/vanadium` in module `go` — modified

Client code: boss.

```
vanadium run start <target>                                     unchanged: stores any target string, exit 5 as for a story
vanadium harness write --preset atw --target <target> [--reset] modified: accepts a fix target
    <target> ::= FIX-<INFIX>-<n>[,FIX-<INFIX>-<n>…]   keys joined by `,`, no space, order kept
               | <path>.fix.md                        relative to the worktree root or absolute
    stdout   fresh|resumed|reset <target> | replaced <old> by <target>     unchanged
    exit 1   target: <key> is in no fix document | <key> is in <path> and <path> | <path> is not a fix document
             | pmf runs an epic                       unchanged for a fix target
vanadium harness stop --fix <key> --motive 4|7 --detail "<text>"  new: stops one entry, the run goes on
    exit 0   recorded
    exit 1   stop.fix: not an entry of the run: <key> | stop.fix: <key> is fixed | stop.motive: a fix stop is motive 4 or 7
             | stop.detail: must not be empty | --story and --fix together
    exit 3   no state file
vanadium harness read                                           unchanged; prints the new `fixes` key
vanadium harness finish                                         unchanged: ends a fix run
```

- library API of package `internal/harness` in module `go` — modified

Types:

```ts
type Stop, Settings, Delivery, Budgets, Counters, Attempt, RunKey, StoryRun; // unchanged

type FixStatus = "running" | "fixed" | "stopped";

type FixRun = {
  key: string;        // FIX-<INFIX>-<n>
  document: string;   // the fix document, `/` path relative to the worktree root
  status: FixStatus;
  stop?: Stop;        // set when stopped
};

type State = {
  version: number;    // schemaVersion 5
  target: string;     // a story, an epic, or a fix target of the CLI grammar
  stories: StoryRun[];
  fixes: FixRun[];    // new, after stories; empty for a story or epic target
  // … presets, owner, settings, delivery, budgets, counters, attempts, stop, finished, run
};

type FixEntry = {
  key: string;
  open: boolean;
  line: number;
  priority: number;   // new: 0 to 5 from the head line suffix `(P<n>)`, -1 without suffix
};
```

Interfaces:

```ts
interface Harness {
  /** true when finished, a valid run stop, or at least one story or fix entry and none running */
  RunOver(s: State): boolean;
  /** stories running, then fix keys running, in run order */
  Running(s: State): string[];
  /** entries in document order, priority read from the head line */
  ReadFixDocument(text: string): FixEntry[];
}

interface StateStore {
  // … unchanged methods
  /** Launch: a fix target lists its entries (FieldError target when a key is in no fix document or in two, or the path is no fix document) */
  Launch(req: LaunchRequest): Launch;
  /** Sync also re-reads each fix entry: a filled `Fixed:` reads fixed, a stop included; a fix document target adds the open entries written during the run */
  Sync(): State;
  /** new: stops one entry on motive 4 or 7; FieldError (stop.fix, stop.motive, stop.detail) leaves the file unchanged */
  StopFix(key: string, stop: Stop): void;
}
```

Client code, in package `internal/hook`:

```ts
import { RunOver, Running } from "internal/harness";

const state = store.Sync();
if (RunOver(state)) return allow();
return block(turnEndReason(root, remaining, Running(state))); // "Still running: <stories and fix keys>", names `harness stop --fix <key>`
```

Client code, in package `cmd/vanadium`:

```ts
import { Stop } from "internal/harness";

if (flags["--fix"] !== undefined) {
  store.StopFix(flags["--fix"], { motive, detail });
}
```

Errors and rules of the state:

- A target matching the fix key grammar or ending in `.fix.md` is never read as a story or an epic: slugs are lowercase, keys uppercase.
- Key lookup: a head line `## <key>` in a `*.fix.md` under `vanadium/features/`, `__cancelled/`, `__future/` and `__chore/` skipped, `__done/` read: a reopened entry of an archived epic stays reachable.
- Order of `fixes`: a key target keeps the order named; a document target is sorted by priority (P0 first), then document line, entries without priority last; entries added by Sync take their place in that order.
- `fixes` holds every entry of the target, a stamped one born `fixed`.
- A resume (same target) keeps each status: fixed stays fixed, stopped stays stopped, running goes on, as for a story; a `Fixed:` stamped meanwhile reads fixed; `--reset` gives every open entry `running`. An entry whose document lost its key reads stopped, motive 4, detail `<key>: entry not found in <document>`.
- A version 4 file reads with `fixes` empty; a version 5 file read by an older binary is refused `version: 5 is newer than 4`.

## Technical Constraints

- Go 1.23, module `go`; no new dependency.
- `decodeState` decodes with `DisallowUnknownFields`: the `fixes` key requires `schemaVersion` 5, never an optional key under version 4.
- Every write of `fixes` goes through the locked `Update` of the store; `StopFix` follows `StopStory`: sync first, then the stop, one write.
- The ATW hooks read `RunOver` on every turn end and question tool: a fix run with no story must read over once no entry is running, or the Stop hook relaunches it until `hookRelaunches` runs out (Gap-BOSS_FIX-1 of the story).
- The command lines given to boss keep the Windows form `vanadium.exe` (`harnessStop` of `internal/hook`).
- `agents/boss.md` is long: the fix run reuses Phase 5 to 7 and `fix-loop.md` by reference, never a copied procedure. `skills/routine/SKILL.md` is at its injection limit: replaced text only.

## Requirements

### Fix target

- R-BOSS_FIX-01: boss reads as a fix target, right after the mode word, one or more fix keys (`FIX-<INFIX>-<n>`, separated by `, `) or one path ending in `.fix.md`; a request mixing a fix target with a story or an epic, or carrying `until` or `new story`, is refused with nothing written.
- R-BOSS_FIX-02: Target resolves each key to the one fix document holding its head line (lookup of §Boundaries); a key in none, in two, or a path that is no fix document is refused and named, nothing written.
- R-BOSS_FIX-03: an entry already stamped, or a CLOSED fix document, is reported as nothing to do; when no entry of the request is open the run ends at Target: no `run start`, no state, no commit.
- R-BOSS_FIX-04: entries run one after the other: keys in the order named; a fix document's open entries P0 first, document order within a priority, entries without priority last.
- R-BOSS_FIX-05: an epic or a story target keeps its run and never runs its fix document.
- R-BOSS_FIX-06: the same target string goes to `harness check clean --target`, `run start` and, in atw, `harness write`: keys joined by `,` without space, or the document path as written; `check clean --target` receives the owner file of each fix document (its `owner` key, in the fix document's folder).

### Entry cycle

- R-BOSS_FIX-21: an entry is settled when its Fix proposal carries a retained bullet (`Retained` / `Retenu`) or an arbitration bullet, or when it has an Intended fix and no Fix proposal; the retained bullets, else the Intended fix, are its retained direction.
- R-BOSS_FIX-22: an unsettled entry, in atw: boss retains a path, writes its `D<n>` line, goes on; in rloq: it stops before the code and the report names what waits for Nicolas; the next entry runs.
- R-BOSS_FIX-23: routing, red test and correction follow `fix-loop.md` §Rules: tddman behind a red test when a test runner covers the files, codebot otherwise; in atw the ladder with `harness attempt --bug <key>`; in rloq one correction and two relaunches.
- R-BOSS_FIX-24: the scope of an entry is the files its retained fix names, whatever epic owns them: motive 5 never applies in a fix run.
- R-BOSS_FIX-25: a red test tddman cannot write, or an entry still red at the end of its attempts, leaves the entry open; atw writes `harness stop --fix <key> --motive 7 --detail "<key>: <cause>"`; the report gives the three solutions of `fix-loop.md` for a red test impossible, none picked; the next entry runs.
- R-BOSS_FIX-26: on green, `Fixed:` is stamped (tddman, or boss after codebot's green checkbot), the fix document turns CLOSED when no entry is left open, docman rewrites the `path:line` the agent reported stale, then one commit `fix(<owner slug>): <key> <title>` holds code, tests, fix document and doc lines, staged by explicit path, on the current branch, never pushed.
- R-BOSS_FIX-27: the `D<n>` lines of a fix run go to `decisions-and-questions.md` of the epic owning the fix document (its folder, else the nearest folder above holding a `*.epic.md`), origin `atw <key>` with the fix key or the entry key of an RLOQ, file the base name of the document the decision concerns.

### Rule change

- R-BOSS_FIX-41: before any code, a retained fix changes a rule when its retained direction cites an `R-<INFIX>-<n>` or `AC-<INFIX>-<n>` key, or when a file it changes carries a `Requirements:` header naming a requirement of a design APPROVED or IMPLEMENTED; the story is the one whose `infix` is that INFIX, `__done/` included, its design the `Design:` path of the header.
- R-BOSS_FIX-42: story SUBMITTED, LANDED or DONE: `vanadium:storyman update <story path>` with the `Fix:` line reopens it ACTIVE with the dated Decisions line; a story under `__done/` stays there, read by its path.
- R-BOSS_FIX-43: then `vanadium:designman update <story> : story reopened: <key> changes <rule key>` brings the design to DRAFT, and Phase 5 steps 2 to 5 run: in atw boss approves it; in rloq a pending RLOQ stops the entry before the code.
- R-BOSS_FIX-44: the correction launch carries the line `Design: <design path>`; after the entry's commit, `vanadium:storyman submit <story path>` with the user validation line and boss's closing commit; never `storyman done`.
- R-BOSS_FIX-45: story still ACTIVE: the same storyman call writes the Decisions line without a status change, the design is amended and approved before the code, and the fix run does not submit the story.
- R-BOSS_FIX-46: storyman reads a `Fix: <key> changes <rule key>: <new rule>` line of an update prompt in any status, per §Boundaries.

### Harness state

- R-BOSS_FIX-61: `harness write --preset atw` accepts a fix target and lists its entries as `fixes` run units; pmf on a fix target is refused as for a story.
- R-BOSS_FIX-62: the state carries `fixes`, one `FixRun` per entry, status `running`, `fixed` or `stopped`, `schemaVersion` 5; a version 4 file reads with `fixes` empty.
- R-BOSS_FIX-63: `Sync` reads `fixed` from a filled `Fixed:`, over a stop too, and adds to a document target the open entries written during the run, in the order of R-BOSS_FIX-04.
- R-BOSS_FIX-64: `RunOver` is true on finished, a valid run stop, or at least one story or entry and none running; `Running` lists running stories, then running fix keys.
- R-BOSS_FIX-65: `StopFix` and `harness stop --fix <key>` stop one entry on motive 4 or 7; the run goes on; the errors of §Boundaries leave the file unchanged.
- R-BOSS_FIX-66: the ATW turn-end and question reasons name the running fix keys with the stories and give the `harness stop --fix <key>` command beside `--story`.
- R-BOSS_FIX-67: a resume keeps the statuses, `--reset` restarts the open entries; boss runs `harness finish` when every entry is fixed; with an entry stopped the run key stays and reads over, so `run start` of another target closes it without `--reset`.

### Agent prose

- R-BOSS_FIX-81: `agents/boss.md` carries the fix targets in §Input and Phase 2 Target, a `## Fix run` section (order of a run, entry cycle, rule change, register), `harness stop --fix` and the finish condition in §Pipeline Overview, the entry stop in §Stop list §Rules, and the per-entry lines in Phase 8.
- R-BOSS_FIX-82: `fix-loop.md` §Rules states the fix-run case of Entry, Red test impossible and Green per §Boundaries.
- R-BOSS_FIX-83: `agents/storyman.md` §update states the `Fix:` line of R-BOSS_FIX-46.

## Acceptance Criteria

- AC-BOSS_FIX-1 : Given an open entry whose retained fix changes no rule of a story, When Nicolas runs `boss atw <fix key>`, Then the entry is stamped `Fixed:`, its fix document turns CLOSED when no entry is left open, the doc lines the fix made stale are rewritten, and every step is committed on the current branch, with no command from Nicolas between the request and the report and nothing pushed.
- AC-BOSS_FIX-2 : Given an entry whose files a test runner covers (FIX-HARNESSMECH-7, Go code), When boss fixes it, Then a test reproducing the bug fails before the correction and passes after it; given an entry that touches only agent prose or documentation (FIX-HARNESSMECH-6), the correction is made without a red test and stamped once the checks are green.
- AC-BOSS_FIX-3 : Given a fix document with several open entries of different priorities, When Nicolas runs `boss atw <fix document>`, Then its open entries are fixed one after the other, highest priority first, in document order within a priority and the entries without priority last, each with its own commits; several fix keys named in one request run in the order named; an entry stopped on its own leaves the next ones running.
- AC-BOSS_FIX-4 : Given an entry whose retained fix changes a rule of a submitted or done story, When boss runs it in atw, Then before any code the story is reopened, a dated line of its Decisions names the fix key and the changed rule, and its design is reopened and amended; boss approves the amended design itself, the code follows that design, and the story is submitted again with the entry stamped; a reopened DONE story stays in `__done/` while it goes ACTIVE then SUBMITTED. When the rule belongs to a story still ACTIVE, the Decisions line and the amended design come before the code, and the fix run does not submit the story.
- AC-BOSS_FIX-5 : Given an entry whose direction is not settled (several paths, none retained) or an amended design carrying a pending RLOQ, When boss runs it in atw, Then boss retains a path or an option, logs it in its decision register and goes on; without atw, it stops before the code and the report names what waits for Nicolas. An entry carrying an Intended fix and no Fix proposal is settled: its Intended fix is the retained direction.
- AC-BOSS_FIX-6 : Given a fix run stopped before its end, When Nicolas runs the same request again, Then it resumes where it stopped and leaves the stamped entries as they are; once every entry is fixed or stopped, the fix run ends and a run on another target starts in the same worktree without a reset.
- AC-BOSS_FIX-7 : Given the business edge cases, When they are replayed, Then a fix key found in no fix document, or in two, is refused and named, nothing written ; an entry already stamped, or a CLOSED fix document, is reported as nothing to do, without a commit ; a red test tddman cannot write leaves the entry open and the report gives the three solutions of the fix cycle, none picked ; an entry still red after the attempts of the fix loop (without atw: one correction and two relaunches) stays open, the next entry runs, and the report names its stop.

Edge cases to test:

- A fix key found in no fix document, and one found in two: refused, both paths named, no state file, no commit.
- A request naming a stamped key and an open key: the stamped one reads nothing to do, the open one runs.
- A fix document with entries P2, P0, a P0 later in the file, and one without priority: run order P0, P0, P2, then the unprioritised one.
- A fix run with no story, every entry fixed: `RunOver` true, the ATW Stop hook does not relaunch, `harness finish` removes the key.
- One entry stopped (red test impossible) among three: the other two run; the key stays; `run start` of another target prints `closed <id> <target>` and starts without `--reset`.
- A stopped entry whose `Fixed:` gets stamped by hand before the resume: it reads fixed.
- An entry with an Intended fix and no Fix proposal: settled, no register line.
- A retained fix citing a requirement of a DONE story under `__done/`: the story goes ACTIVE then SUBMITTED in place; its folder does not move.
- A retained fix citing a requirement of an ACTIVE story: Decisions line and approved design before the code commit; the story stays ACTIVE.
- A fix document entry captured by fixman during a document run: it joins the run in its priority place.

## Dependencies

- Depends on: FIX-HARNESSMECH-6 and FIX-HARNESSMECH-7, fixed on 2026-12-24 (run key taken and freed by `run start`, `harness write` exit 5).

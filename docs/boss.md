# boss

boss runs the pipeline in your place on a story or an epic: story, brainstorm, design, code, docs and submit. On a fix key or a fix document, it runs the fix cycle, see [Fix run](#fix-run). Back to the [README](../README.md); each agent it launches is detailed in [agents.md](agents.md).

![boss: one pipeline, three ways to run it](../assets/boss.png)

## Launch

Type `boss <target>` or `boss atw <target>` in a Claude Code session, with or without the `vanadium:` prefix: the session launches the agent `vanadium:boss` in the background and reports its result. boss can also be the main agent of its own session:

```
claude --agent vanadium:boss "boss <target>"
```

No `settings.json` of the plugin carries an `agent` key: boss is never the default agent of a session.

boss launches only storyman, bsman, designman, tddman, codebot, checkbot, epicman, docman and fixman. It never launches donebot nor `storyman done`: done is yours, after your QA.

## Commands

```
boss [atw | all the way | rloq] <target> [until <step>]
boss [atw | all the way | rloq] <fix target>
boss [atw | all the way | rloq] resolve [<integration-source>]
boss prepare [<target>] [with <path>, <path>]

<target>     ::= <feature>[, <feature>…] | <story path> | <epic> | new story <name>
<step>       ::= story | brainstorm | design | code | submit
<fix target> ::= <fix key>[, <fix key>…] | <fix document path>
<integration-source> ::= <story> | <epic>[, <epic>…] | <source>
<source>     ::= a tool server, a URL or a document path
```

- `boss landing-page`: runs the story to submit.
- `boss landing-page until design`: stops once the design is written, in DRAFT.
- `boss seo, landing-page, deploy until brainstorm`: three brainstorms.
- `boss benchmark`: an epic; takes its stories in the order of its To do, each once its `dependsOn` are submitted, until none can start.
- `boss new story site-modifications`: creates the story first.
- `boss atw FIX-BENCH-3`: fixes that entry; `boss atw vanadium/features/benchmark/benchmark.fix.md`: the open entries of the document.

`until` defaults to `submit`, and a run never goes past SUBMITTED. The files are the only state: the same request run twice resumes where the first run stopped.

## Modes

### rloq, the default

boss answers `lgtm (boss)` on each entry that the Proposition settles, and leaves you the RLOQs. A pending RLOQ never blocks the documents: the next agents assume its Proposition. Its story goes on to its design DRAFT and stops before the code, until you fill its Answer. Then run the same request again.

A pending RLOQ of the epic stops each story that cites its key the same way. So does an RLOQ whose answer contradicts a criterion or a decision and stays in its entry, until you settle it; in atw, that stop is a motive 4.

The other stops of a story: the `until` of the request, tests still red after two retries (a `wip` commit), an agent BLOCKED, a design that still misses an AC or its Boundaries after one `designman update`. The stories that do not depend on a stopped one go on.

### atw, all the way

`boss atw <target>` or `boss all the way <target>`, the mode word right after `boss`. No RLOQ stops a story: boss decides each one, the Proposition or another option, never one that contradicts an AC. It signs the Answer `lgtm (boss atw)`, or `lgtm (boss atw) : <option>`, and logs the decision in the [Decision register](#decision-register). Red tests enter a fix loop instead of stopping the story. boss asks no question, and stops only on one of seven motives:

1. Irreversible or destructive operation: deleting data, a migration with no way back.
2. Security-sensitive action: a secret, a permission, authentication.
3. Side effect outside the worktree: publishing a package or a release.
4. Plan so broken that any next step is a guess: a story that contradicts its epic.
5. Unplanned epic boundary that breaks: a fix that requires changing another epic's code.
6. Unmet dependency on another epic: the expected epic is not delivered yet.
7. Escalation budget exhausted: the retries are used up and the story is still red.

Motive 7, and a motive 4 that concerns one story or one fix entry, stop that story or entry; the others go on. The other motives stop the run. The report names the stop: `Stopped: motive <n> — <story> — <what happened>`.

### pmf

`pmf on` makes boss push, see [pmf](#pmf).

## Pipeline

1. Pre-flight: a clean tree, see [Branch and commits](#branch-and-commits).
2. Target: the story, or the stories of the epic picked on `dependsOn`; where each story stands, read from its files.
3. Story: the missing stories are written, those without AC completed.
4. Brainstorm: bsman, once every story of the run is written, then the brainstorms carried into the stories.
5. Design: designman writes it in DRAFT, then `designman resolve`. boss approves it when every AC is cited verbatim, the Boundaries are written and, in rloq, no RLOQ is pending. It writes `status: APPROVED`, `statusDate` and `Status note: validated by boss`.
6. Implement: tddman, or codebot for a story without design. A story is committed only with a green checkbot and a review.
7. Submit: `storyman submit`, then boss runs the closing commit it proposes.
8. Report.

One epicman writes, updates and resolves the stories of an epic, one after the other. storyman does it when a step concerns a single story, or a story without epic. The brainstorms run in parallel across the stories, and so do the designs; the code is linear, one story after the other. After each agent that writes a document, boss sorts its new open questions with the skill `relevant-oq`, those of the epic included.

Before picking the stories, every run resolves the answers already written in its target, as [resolve](#resolve) does, without answering the empty entries.

## Branch and commits

- boss commits on the current branch, whatever it is. It never switches, creates or compares a branch. On a detached HEAD, it commits on HEAD and says so.
- A rebase or a merge in progress is refused, and so is a modified file, the Vanadium documents of the target apart: commit or discard the paths listed, or run `boss prepare`. `boss resolve` refuses no modified file.
- A request `boss <target>` authorizes the commits of that run: one per step, the documents of several stories together, the code and the submit per story. Explicit paths only. Format `type(scope): description`, no AI attribution.
- boss never pushes, except in pmf.

## Report

boss's last message. The header names the target, the branch and, in atw, the mode. Then one line per story: the step reached and its last commit, or its stop.

```
boss atw benchmark — main
Stopped: motive 7 — delete-speed — tests red after two retries
    - insert-speed: SUBMITTED, commit 4f2a9c1
    - delete-speed: wip 7c1d0e2, tests red after two retries
    - search-speed: skipped: depends on delete-speed

Decided by boss atw, most impactful first
    - OQ-BENCH-3 — insert-speed.design.md — skip list, Proposition set aside (balanced tree)
```

Then these blocks, each omitted when empty:

- Against the story: an agent's answer that contradicts an AC. You settle it.
- Grave objections (atw): each grave review objection ruled or found answered in the run, with its path and line, its decision and its signature (`lgtm (boss atw)`, or `user`). A grave objection does not stop the run.
- Resolved, Already resolved, Needs you: the resolve that opens the run, see [resolve](#resolve).
- Hand-offs: an action left to you on a file outside the agents' reach, such as a global `CLAUDE.md`, or, met after the resolve, on a document outside the run.
- Decided by boss atw: each RLOQ decided in the run, most impactful first.
- RLOQs (rloq): the pending RLOQs, most impactful first, each with its Proposition; one of the epic is listed once, with the stories that cite it.
- Not reached (atw): the RLOQs a stop left empty.

To continue, answer on the `Answer:` line, or by key in the request, and run the same request again. To contest an atw decision, `storyman update <feature> : <event>` reopens the story, and the next `boss <feature>` resumes from there.

## Decision register

In atw and pmf, each decision is one line of `decisions-and-questions.md`, in the epic folder:

```
- D<n> — <origin> — <file> — decided: <text>. Why: <text>. Cost-if-wrong: <cost>. Confidence: <confidence>.
```

- Origin: `atw <key>`, `atw`, `user <key>` or `user`.
- Cost-if-wrong, what must be redone to undo the decision: `reversible-in-story`, `reversible-in-epic` or `touches-outside`. boss takes no decision that touches outside: it stops on a motive.
- Confidence: `high`, `medium` or `low`.

A line is never edited nor deleted. To override a decision, add a `user` line.

## Fix run

`boss [atw] <fix target>` runs the fix cycle on each open entry, up to `Fixed:` and its commit. Named keys run in the order named; the open entries of a fix document run P0 first, in document order within a priority, entries without priority last. A fix target mixed with a story, an epic, `until` or `new story` is refused. An epic or a story target never runs its fix document.

- A key is looked up in every `*.fix.md` under `vanadium/features/`, `__done/` included. A key found in no fix document, or in two, is refused and nothing is written. An entry already stamped, or a CLOSED fix document, reads `nothing to do`, without a commit.
- An entry is settled when its Fix proposal carries a retained bullet, or when it has an Intended fix and no Fix proposal. An unsettled entry is decided by boss in atw and logged; in rloq it waits for you, and the next entry runs.
- tddman corrects behind a red test when a test runner covers the files, codebot otherwise. The scope is the files the retained fix names, whatever epic owns them.
- A retained fix that changes a rule of a story (it cites an `R-` or `AC-` key, or a file it changes names in its `Requirements:` header a requirement of an approved or implemented design) reopens that story before any code, a DONE one included, with a dated Decisions line; its design is reopened, amended and approved, and the story is submitted again after the entry's commit. A story under `__done/` stays there. A story still ACTIVE gets the Decisions line and the amended design, and is not submitted by the fix run.
- Green: `Fixed:` stamped, the fix document CLOSED when no entry is left open, docman on the doc lines reported stale, then one commit per entry, `fix(<owner>): <key> <title>`.
- A red test tddman cannot write, or an entry still red after its attempts, stays open and stops alone; the next entry runs, and the report gives the three solutions of the fix cycle.
- The decisions go to `decisions-and-questions.md` of the epic owning the fix document.

The report gives one line per entry: `<key> — fixed — <sha>`, `<key> — stopped motive <n> — <detail>`, `<key> — waiting for Nicolas — <what>` or `<key> — nothing to do`, then a line per reopened story. The same request run again resumes; once every entry is fixed or stopped, a run on another target starts in the worktree without `--reset`.

## resolve

`boss resolve [<integration-source>]` carries the answers into their documents, in one run over every epic they name, and commits them. It starts no story phase.

- Alone, `boss resolve`: the current epic, the one of the conversation, else the one of the last commit. Its bulk when there is one, and the answers written in its documents; the empty entries stay empty. Without a current epic, boss refuses.
- An epic, several epics, a story: the answers written in their documents and, for an epic, in its bulk.
- A source: the main agent reads it and passes its content to boss, see `skills/routine/SKILL.md` §boss. An answer goes to the epic of its question id, `<epic>/<…>#<key>`; one that names no epic goes to the epic the main agent passes, else to the epic of the last commit. Content that is not an answer goes to the owner of the document it lands in.

The epics run one after the other, an untracked folder included. For each:

1. `epicman resolve <epic>` carries the answers of the epic, of its stories and of their brainstorms, and updates the index; for a story, storyman carries them. Then one designman per design that carries an answer or that a carried answer changes, in parallel.
2. Follow-ups: what an answer changes on a document its agent may not write, another epic or one of its stories included, is written by the owner of that document, or by epicman for several stories of an epic.
3. The bulk on disk is resynced.
4. One commit, `docs(<epic>): resolve answers`, or `docs(<story>): resolve answers`: the Vanadium documents of the epic, those modified before the run included, and the documents its follow-ups wrote. No other path is staged.

When the request names an epic or a story, boss first answers the empty entries of its documents: `lgtm (boss atw)` on the RLOQs in atw, `lgtm (boss)` on the others. Without `atw`, the RLOQs stay empty.

An agent BLOCKED or a failed check stops its epic alone: nothing is committed for it, its changes stay in the tree, its follow-ups are not launched, and the next epics run. Once the cause is removed, the same request resumes it. In a full run, that stop ends the run, on motive 7 in atw and pmf.

```
boss resolve acme-notes — epic/billing-v2
Resolved:
    - billing: commit 4f2a9c1 — reservations: Gap-INVOICES-6
    - search: commit 9b3e1f0 — also wrote vanadium/features/catalog/catalog.epic.md
Already resolved: OQ-BILLING-2
Needs you:
    - Pending: OQ-SEARCH-5 — search.epic.md — Which fields are indexed? — Proposition: title and description
    - Not carried: OQ-INVOICES-3 — invoices — contradicts AC-INVOICES-2
    - Not written: vanadium/features/catalog/tags/tags.story.md — SUBMITTED — the invoice tag is a decision
    - Stopped: payments — epicman BLOCKED: no story could be written — nothing committed
    - Not staged: config.yaml
```

- Resolved: per epic, its commit, the documents written outside it, and the doubts its agents kept, each an entry or a To do line.
- Decided by boss atw (atw): as in the [Report](#report) of a run.
- Pending: an empty entry of a document the run wrote.
- Not carried: an answer left in its entry or in the source, with the reason: a criterion or a decision it contradicts and its entry does not put in question, an epic or a key not found, an entry already answered, a story SUBMITTED, DONE or cancelled.
- Not written: a change left to you, no later run finds it again. Its document is SUBMITTED, DONE, cancelled or archived, or is the one the change started from; its owner is BLOCKED; or its epic stopped.
- Not staged: the modified files outside the commits.

## prepare

`boss prepare [<target>] [with <path>, <path>]` makes the repository ready for a run, on the current branch, whatever it is. It commits the modified documents, one commit per epic (`docs(<epic>): prepare`) or per story outside an epic, then the code paths you confirm with `with`. It never switches, stashes, resets or pushes. With a target, it then runs the [resolve](#resolve) on it, without answering the empty entries.

Modified code or configuration not named by `with` stops the run after the document commits, and the report gives the relaunch line. The report then lists each epic: `ready`, `blocked by <items>`, or `pending RLOQ <keys>`.

```
boss prepare benchmark — main
Commits:
    - 4f2a9c1 docs(benchmark): prepare
Stopped: code or config modified, nothing committed for:
    - src/bench.ts
Relaunch to commit them: boss prepare benchmark with src/bench.ts
```

## pmf

Type `pmf on` in a Claude Code session, then `boss`:

```
pmf on
boss
```

pmf lasts until `pmf off` or the end of the session. When boss is the main agent of its own session, `pmf on` goes in its launch message: `claude --agent vanadium:boss "pmf on"`.

- `boss` alone takes the next unblocked epic: not done, on no `dependsOn` cycle, every `dependsOn` item satisfied (an epic done, a story SUBMITTED, DONE or archived). Among several, the epic whose file was committed last. `boss <epic>` runs that epic; a story target is refused.
- boss commits the modified documents of the epic first, as `boss prepare` does.
- Once the answers already written are resolved, it launches only epicman and tddman. Each To do line of the epic, with its sub-bullets and the epic's Boundaries, is the spec of one tddman run. It creates no story, brainstorm or design.
- It answers every pending RLOQ of the epic as atw does, signed `lgtm (boss atw)`, and epicman carries the answers into the existing stories they concern.
- It commits on the current branch and pushes it, never forced. It switches, creates and merges no branch, and never pulls or rebases. A refused push, no remote or a `wip` commit leaves the commits local, listed on a `Not pushed:` line of the report.
- The local tag `pmf/<epic>/avant`, on HEAD at the start, is the rollback of the epic: `git reset --hard pmf/<epic>/avant`. Pushed commits need a forced push, which boss never does.

```
boss pmf billing — main
    - invoice totals in packages/billing: commit 4f2a9c1
    - invoice export: wip 7c1d0e2, tests red after two retries
Not pushed: wip — local: 4f2a9c1, 9b3e1f0, 7c1d0e2
Rollback: git reset --hard pmf/billing/avant — local branch only
```

## Run state

An atw or pmf run keeps its state in `.harness-state.json` at the root of the worktree, through `vanadium harness`; the file wins over the conversation. An rloq run keeps only its run id there.

- Budgets, set by hand under `budgets` in that file: 5 correction rounds per bug, 3 hook relaunches, 15 minutes without progress. An exhausted budget stops the run on motive 7.
- Each sub-agent ends on one of four statuses: DONE, DONE_WITH_CONCERNS, NEEDS_CONTEXT, BLOCKED. boss relaunches an agent at most twice per phase and per story, epicman per phase and per epic; a third need stops the story on motive 7. In a resolve, the bound is per agent and per epic, and a third need stops that epic.

The format of the state file is in `go/internal/harness/README.md`.

### Run report

A sub-agent writes `.harness-reports/<agent_id>.json` at the root of the worktree before it hands back: its agent, story, status, files, commands, tests and rulings. The harness adds `measured`: the start at `SubagentStart`, the end at the accepted hand-back or at `SubagentStop`, and the seconds between them. Times are measured, never declared: a run whose start was not seen has no seconds. Refusals are counted per run against `budgets.hookRelaunches`; once spent, the harness writes a stub marked `missing` and lets the sub-agent end. The folder is excluded from git.

## Hooks

`hooks/hooks.json` runs `go/bin/vanadium hook` on these events:

- `SessionStart` at startup, `/clear` and compaction: prints the body of `routine` into the context. Claude knows the routine from the first request. A session started with `claude --agent vanadium:<agent>` gets it, a subagent does not, and a resumed or forked session keeps the injection of its origin. At `startup` only, in an interactive session without a valid license number, the hook also shows the free-version reminder through `systemMessage`.
- `SubagentStart`: a sub-agent other than boss gets the path of its run report in its context, and the harness records the start of the run.
- `Stop` (main session) and `SubagentStop` (boss and the sub-agents): in an enforced atw run, send the session back to work until a stop of the seven motives is written, or until no story or fix entry is left running. A sub-agent that ends without a status block is sent back once. A sub-agent that ends without a valid run report is refused, and the harness writes its measured part.
- `PreToolUse` on `AskUserQuestion`: refused in an enforced atw run until a valid stop is written. On `SubagentHandback`: a report without a status block, or a run report missing or malformed, is refused.
- `PreToolUse` on `Bash` and `PowerShell`: in an enforced run without the `pmf` preset, refuses a push to develop, main or master, and any push whose target cannot be read as a literal branch name. The reason names the branch. Sub-agents are bound too.
- `PermissionDenied`: appends each refusal of the auto mode classifier to the refusal journal `.harness-denied.jsonl`; the decision is unchanged.
- `UserPromptSubmit`, `PostToolUse`, `PostToolUseFailure` (`Bash|PowerShell`), `Notification` (`permission_prompt`) and a second `Stop`, all `async`: with `audit: true` in the `vanadium/vanadium.yaml` of the project, each action or interruption is appended to the audit journal, otherwise the hook returns at once. The synchronous entries above also trace the sub-agents, the guard decisions and the shell calls of a run. See [README](../README.md#audit-journal) and [hooks](../hooks/README.md#audit).

Without a state file, or with a state that is not enforced, these events let everything through silently; a state file that cannot be read applies the push guard. The hook writes the state file, the run reports, the refusal journal and, when audit is on, the audit journal with its live files per session, and no other file; it exports no variable and makes no network call.

The hook needs neither Node nor a shell: it is the Go executable itself, run in exec form. With hooks disabled, the session starts without the routine, and `routine` loads by its description on a call to Vanadium. The permission rules to copy into your settings are in `hooks/README.md`.

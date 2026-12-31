---
feature: improve-resolve
infix: IMPROVE_RESOLVE
status: APPROVED
statusDate: '2026-12-22'
sources: '[story](improve-resolve.story.md), [brainstorm](improve-resolve.brainstorm.md), [epic](../agent-iteration-4.epic.md)'
---

# Design: one boss resolve writes every consequence of its answers, across epics

Status note: validated by boss atw

## Goal

`boss resolve <integration-source>` runs one pass per epic its answers name, each with its chain, its follow-ups and its commit, in a single run. A consequence on a document the resolving agent may not write comes back as a `Follow-up:` line and is written by the document's owner in the same run. A reservation becomes an entry or a To do line, and the report keeps only the written epics, then what needs Nicolas. The changes are in the method files of package `agents`: `boss.md` §Input, Phase 1, §Resolve, §Commits, §Sub-agent contract; `epicman.md` Mode 2, Mode 3, §The index, §Facts and hand-offs; the ATW line of `storyman.md`, `bsman.md`, `designman.md`, `tddman.md`. Why: [story](improve-resolve.story.md).

## Boundaries

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  session = external 'Nicolas, main session'
  agents = package {
    #modified
  }
  session -> agents 'library'
}
```

- library API of package `agents` in app `vanadium` — modified

Client code: Nicolas and the main session for boss, boss for epicman, storyman and designman. The main session reads the source and passes it verbatim per `skills/routine/SKILL.md` §boss, which docman rewrites (story, Documentation updates). Read only, unchanged: the CLI API of module `go` (`vanadium bulker resolve`, `vanadium bulker`, `vanadium harness check clean --classify`, `vanadium harness check doc`) and the relay question id.

Types:

```ts
type EntryKey = string;   // OQ-<INFIX>-<n> | Gap-<INFIX>-<n>
type EpicSlug = string;   // the `epic` key of an epic, else the slug of its file

type SourceAnswer = {
  key: EntryKey;
  epic?: EpicSlug;        // the <epic> of its relay id <epic>/<…>#<key>; absent: Epic:, else last commit
  text: string;           // written verbatim, unsigned, into the empty Answer:
};

type FollowUp = {         // hand-back line: Follow-up: <document> : <key>: <event>
  document: string;       // path from the project root
  key: EntryKey;          // the answer that causes it
  event: string;          // one line: the statement made false, or the line required
  ancestry: string[];     // kept by boss: the documents whose follow-ups led here, origin first
};

type EpicPass = {
  epic: EpicSlug;
  commit?: string;        // absent: stopped, or nothing to commit
  writtenOutside: string[];  // documents written by follow-ups outside the epics of the source
  reservations: string[];    // entry keys, or `To do "<line head>"`
  // …
};
```

Signatures, boss:

```
boss [atw | all the way] resolve <integration-source>
    <integration-source> ::= <source> | <story> | <epic> | <epics>
    passes      <source>: one per epic its answers name, in order of each epic's first answer
                <epics>: in the order given; <epic>, <story>: one
                the resolve before Pick of boss <epic> | boss <story>: one, same pass
    pass        answers → step 2 (atw; named epic or story only) → epicman resolve <epic> | storyman resolve <story>
                → designman resolve <story>, per design → follow-up rounds → bulker <epic folder> --if-exists
                → harness check doc → harness check clean --classify → commit
    commit      docs(<epic>): resolve answers — git add -- <untracked paths>; git commit --only -m … -- <paths>
    launches    follow-ups of one epic, round n:
                  epic file or several stories   vanadium:epicman update <epic> : follow-ups      + code block of FollowUp lines
                  one story alone                vanadium:storyman update <story path> : follow-up <key>: <event>
                  a design                       vanadium:designman update <story> : follow-up <key>: <event>
```

Signatures, epicman:

```
epicman resolve <epic>
    carries     the answered entries of the epic, its stories and their brainstorms (linear-epicman)
    index       §The index whole: a To do line per story folder without one, link and status per written story,
                settled sub-bullets dropped, a not-ready line per story an answer adds
    waits       dependsOn of the waiting story of the epic, or of the epic; another epic's wait: a Follow-up line
    overrules   an entry naming a decision of another epic: resolved here, plus a Follow-up line on that epic
epicman update <epic> : follow-ups
    events      one per line, <document> : <key>: <event>; never refused as an unvalidated implementation
    decision    a replaced decision: a new dated line "Replaces, for <scope>, the decision of <date>", Ref: <key>;
                the old line kept as written
```

Hand-back lines, own lines of the final message, after `Status:` and `Concerns:` in atw:

```
Follow-up: <document path> : <key>: <event>        epicman, storyman, designman, resolve and update modes;
                                                    one per consequence on a document the agent may not write
Reservations: <key | To do "<line head>">, …       every agent that wrote an entry or a To do line for a reservation
```

Report, the final message of `boss resolve`, each block omitted when empty:

```
boss resolve relay — epic/billing-v2
Resolved:
    - billing: commit 4f2a9c1 — reservations: Gap-INVOICES-6
    - search: commit 9b3e1f0 — also wrote features/catalog/catalog.epic.md (modified before the run)
Already resolved: OQ-BILLING-2
Needs you:
    - Pending: OQ-SEARCH-5 — search.epic.md — <head line> — Proposition: <text>
    - Not carried: OQ-INVOICES-3 — contradicts AC-INVOICES-2
    - Not written: features/catalog/tags/tags.story.md — SUBMITTED — <event>
    - Stopped: catalog — epicman BLOCKED: <cause> — nothing committed
    - Not staged: rooftop.yaml
```

Errors:

```
boss refused: <name>: no answer placed; pass Epic: <epic> with the source.   + one Not carried line per answer; nothing written
boss refused: <reason>, finish or abort it, then relaunch.                   an unsafe line before the first pass
boss stopped: harness check clean: <stderr reason>.                         exit 5
Stopped: <epic> — <step>: <cause> — nothing committed                        a failed step; the next passes run
Stopped: run — unsafe <reason> before the commit of <epic>                   the passes before it committed
Not written: <document> — <owner> BLOCKED | harness check doc: <cause>       a failed follow-up; left in the tree, the pass commits the rest
```

Guarantees:

- Boss writes no body: a source answer verbatim in an empty `Answer:`, its atw signatures, its register lines; every other write is an owner's.
- One commit per pass, made before the next pass starts; never two commits for one epic in a run.
- A path enters a commit only by explicit path; a path staged before the run never does.
- A pass launches its follow-ups only once its chain has succeeded; a stopped pass launches none.
- A follow-up never targets a document of its own ancestry, so the rounds end.
- No final message of an agent carries a reservation as a sentence alone.

Client code, the main session, after reading the relay with its own tools:

````ts
Agent({ subagent_type: 'vanadium:boss', prompt: `boss resolve relay
Source: relay
Epic: billing
\`\`\`
billing/invoices/invoices.story.md#OQ-INVOICES-2 — lgtm
search/search.epic.md#Gap-SEARCH-4 — Postgres full text, no Elastic
OQ-BILLING-7 — ok
\`\`\`` });
````

Client code, boss, round 1 of the pass of `billing`:

```ts
Agent({ subagent_type: 'vanadium:epicman', prompt: `vanadium:epicman update catalog : follow-ups
\`\`\`
features/catalog/catalog.epic.md : OQ-INVOICES-2: the epic waits for invoices, dependsOn invoices
features/catalog/tags/tags.story.md : OQ-INVOICES-2: the invoice tag is a decision, not a question
\`\`\`` });
```

## Technical Constraints

- The API is the text of the method files under `agents/`, read by Claude Code at each launch: no build, no runtime. A rule holds only when no sentence of the package says the opposite (R-IMPROVE_RESOLVE-61).
- git 2.39 (checked on 2.39.5): `git commit --only -- <path>` refuses an untracked path (`pathspec … did not match any file(s) known to git`), hence `git add -- <path>` first; with `--only`, a path staged by another session stays staged and out of the commit.
- `vanadium harness check clean` lists tracked paths only (`--untracked-files=no`): the untracked documents of an epic folder come from `git ls-files --others --exclude-standard -- <folder>`. `--target` takes several paths, comma-separated; an untracked epic folder is a valid target, its `*.epic.md` globbed on disk. With `--classify` the exit is 1 as soon as one line is printed, path lines included: boss reads the lines, `unsafe <reason>` alone stops, never the exit code.
- Sub-agents are launched one after the other: decision of 2026-12-17 in agent-cost; the parallel exception of OQ-AGENT_ITER_FOUR-4 covers bsman and designman in Phases 4 and 5 only. Relaunch bound: two per agent and per pass.
- The body of `skills/routine/SKILL.md` is 9,754 characters for a cap of 10,000, header line included (`contextCap`, `go/internal/hook/hook.go`): docman's rewrite of its `boss resolve` paragraph replaces text and does not grow it.

## Requirements

### Epics and answers — `agents/boss.md` §Input, §Resolve

- R-IMPROVE_RESOLVE-01: `boss resolve <source>` resolves every epic its answers name in one run, one pass per epic, in the order of each epic's first answer in the source; an untracked epic folder is resolved like a tracked one.
- R-IMPROVE_RESOLVE-02: The epic of an answer is the `<epic>` of its relay id `<epic>/<…>#<key>`, the rest of the id not read. An answer naming no epic goes to the epic of the `Epic:` line, else to the epic of the last commit touching an epic folder (today's rule 1, unchanged), else it is not carried.
- R-IMPROVE_RESOLVE-03: An answer is not carried, and named, when its epic is not found (Phase 2 Target lookup), when its key heads no entry or several entries among the documents of its epic, or when its entry is already answered; the other answers are carried. A source carrying answers, none placed, and no non-answer content is refused, nothing written.
- R-IMPROVE_RESOLVE-04: An answer whose key heads no entry of its epic while the history of the epic folder holds one (`git log -S '<key>:' -- <epic folder>` not empty) is already resolved: listed on `Already resolved:`, never written, never named as not carried.
- R-IMPROVE_RESOLVE-05: `boss resolve <epic>`, `boss resolve <epics>` (in the order given), `boss resolve <story>` (`vanadium:storyman resolve <story>` in place of epicman) and the resolve before Pick of `boss <epic>` and `boss <story>` run the same pass, follow-ups included. Step 2, the answers to empty entries, touches only the epics and stories the request names, never an epic reached by a source answer or a follow-up.
- R-IMPROVE_RESOLVE-06: Non-answer content goes to the owner of its `Landing:` document in the pass of the epic that holds it; that epic gets a pass even when no answer names it.

### Pass, commit, stop — `agents/boss.md` Phase 1, §Resolve, §Commits

- R-IMPROVE_RESOLVE-11: A pass, in order: `vanadium bulker resolve <epic folder> --if-exists --json`; the source answers of the epic written verbatim, unsigned, into their empty `Answer:`; step 2 where R-IMPROVE_RESOLVE-05 allows it; `vanadium:epicman resolve <epic>`; `vanadium:designman resolve <story>` per design its report names or that carries an answered entry; the follow-up rounds; `vanadium bulker <epic folder> --if-exists`; `harness check doc` on each story and design an agent wrote; `harness check clean --classify`; the commit.
- R-IMPROVE_RESOLVE-12: The commit, `docs(<epic>): resolve answers` (`docs(<story>): resolve answers` for a story), holds the Vanadium documents of the epic folder that differ from HEAD or are untracked, its `decisions-and-questions.md` when the run wrote a line there, and the documents the follow-ups of the pass wrote, whole, even when modified before the run, marked `(modified before the run)` on `also wrote`. Untracked paths get `git add -- <path>`, then `git commit --only -m <message> -- <paths>`.
- R-IMPROVE_RESOLVE-13: No other path is staged. A modified tracked path outside the commits of the run is listed on `Not staged:` and stops nothing; a path staged before the run stays staged and out of every commit.
- R-IMPROVE_RESOLVE-14: `boss resolve` runs `harness check clean --classify --target <epic folders of the source>` in place of the Phase 1 guard: an `unsafe` line refuses the run, path lines refuse nothing, exit 5 stops it. The same check before each commit: an `unsafe` line stops the run there, the passes before it committed.
- R-IMPROVE_RESOLVE-15: A failed step of a pass (bulker exit other than 0, an agent of the chain BLOCKED or NEEDS_CONTEXT once its relaunches are used, `harness check doc` exit 1 on a document of the chain) stops that pass: nothing committed for it, its changes left in the tree, none of its follow-ups launched, a `Stopped:` line; the next passes run.
- R-IMPROVE_RESOLVE-16: A follow-up owner BLOCKED, or a follow-up document failing `harness check doc`, leaves that document out of the commit, left in the tree and listed on `Not written:` with the cause; the pass commits the rest.
- R-IMPROVE_RESOLVE-17: A pass with no answer to write, no answered entry, no waiting follow-up and no Vanadium document of its epic differing from HEAD launches no agent and makes no commit; a run made only of such passes reports `Resolve: nothing to resolve`.

### Follow-ups — hand-back of epicman, storyman, designman; `agents/boss.md` §Resolve

- R-IMPROVE_RESOLVE-21: epicman, storyman and designman, in resolve and update modes, return one `Follow-up: <document path> : <key>: <event>` line per consequence of an answer on a document they may not write: a statement the answer makes false, or a line it requires (a To do line, a `dependsOn`, a decision). Never a suggestion.
- R-IMPROVE_RESOLVE-22: Boss launches the follow-ups of a pass after its chain, in rounds: round 1 the lines the chain returned, round n+1 those round n returned, until a round returns none it may launch. The follow-ups of one epic in a round go to one `vanadium:epicman update <epic> : follow-ups` when they touch its epic file or several of its stories (decision of 2026-12-22, Ref: OQ-AGENT_ITER_FOUR-5), one story alone to `vanadium:storyman update`, each design to `vanadium:designman update`; `Mode: atw` first for storyman and designman in atw.
- R-IMPROVE_RESOLVE-23: A follow-up on an epic of the source whose pass is still to come waits for that pass and is launched in its round 1, in its commit. Any other follow-up goes in the commit of the pass that launched it, its epic committed earlier in the run or named by no answer.
- R-IMPROVE_RESOLVE-24: Not launched, listed on `Not written:` with its document and event: a follow-up on a story SUBMITTED, LANDED, DONE or `cancelled`, on a document under `__done/` or `__cancelled/`, on an epic stopped in the run, or on a document of its own ancestry (the document that returned the line and those whose follow-ups led to it).
- R-IMPROVE_RESOLVE-25: An answer that contradicts a criterion or a decision stays in its entry and is listed on `Not carried:`, unless its entry names the decision of another epic it overrules, by that epic's slug and the date of one of its structuring decisions: the owner resolves the entry and returns a follow-up on that epic, whose epicman writes a new dated decision naming the one it replaces and for what scope, the old line kept as written.
- R-IMPROVE_RESOLVE-26: `vanadium:epicman update` never refuses a follow-up event as an implementation not yet validated; a decision it writes from one ends `Ref: <key>`.

### epicman resolve — `agents/epicman.md` Mode 3, §The index, §Facts and hand-offs

- R-IMPROVE_RESOLVE-31: `vanadium:epicman resolve <epic>`, after carrying the answers, applies §The index whole: a To do line per story folder that has none, a link and the status of each written story, the sub-bullets dropped once the story file exists or an answer settles them, a `not-ready` line without link per story an answer adds.
- R-IMPROVE_RESOLVE-32: A wait an answer decides is written by epicman in the `dependsOn` of the waiting story of its epic, or of the epic itself; the wait of another epic or of one of its stories is a follow-up. A "blocked by" or a hand-off that names a story of its epic is written by epicman, no longer named as `vanadium:storyman update`.
- R-IMPROVE_RESOLVE-33: An epic whose index matches its stories and which carries no answered entry is left byte for byte.

### Reservations — ATW line of storyman, bsman, designman, tddman; epicman; `agents/boss.md` §Sub-agent contract

- R-IMPROVE_RESOLVE-41: A reservation of an agent on what it wrote is sorted by `vanadium:relevant-oq`: `RLOQ` or `decide`, an entry of the document it concerns when the agent may write it, else a `Follow-up:` line whose owner writes the entry or the To do line; `nothing`, asserted or dropped.
- R-IMPROVE_RESOLVE-42: An agent that wrote an entry or a To do line for a reservation ends with the `Reservations:` line; the report cites its keys and lines on the epic's `Resolved:` line.
- R-IMPROVE_RESOLVE-43: A final message that still carries a reservation as a sentence: boss sends it to the owner of the document it concerns, `update <document> : reservation of <agent>: <sentence>`, as a follow-up of the pass. This replaces the keyless `atw` register line of §Sub-agent contract.

### Report — `agents/boss.md` §Resolve, Phase 8

- R-IMPROVE_RESOLVE-51: The final message of `boss resolve` is the header `boss [atw] resolve <name> — <branch>`; `Resolved:`, one line per committed pass; `Already resolved:`; in atw, `Decided by boss atw` as Phase 8; `Needs you:` with `Pending:` (each entry with an empty Answer in the documents the run wrote: key, file, head line, Proposition), `Not carried:`, `Not written:`, `Stopped:`, `Not staged:`. Each block omitted when empty.
- R-IMPROVE_RESOLVE-52: No line names work the run could have written: `Not resolved: <key> — epic <x>, not the current epic: boss resolve <x>` and every owner command for a document the run may write go.
- R-IMPROVE_RESOLVE-53: In a full run, the resolve before Pick reports its `Resolved:` and `Needs you:` lines under the Phase 8 header, in place of the `Resolve:` line.

### Texts replaced

- R-IMPROVE_RESOLVE-61: The sentences that say the opposite are replaced, never kept beside the new rule: in `agents/boss.md`, the order of the current epic (git before `Epic:`), "several epics: only the current epic is resolved", "A failed step … stops the run", the single resolve commit of §Input and §Commits, the `Not resolved: … boss resolve <epic>` report line; in `agents/epicman.md`, Mode 3 "Nothing else is written" and the `vanadium:storyman update` lines of §The index and §Facts and hand-offs for a story of its epic; in the ATW line of storyman, bsman, designman and tddman, "A reservation that is not an entry: no `Concerns:` line, the reservation in one line of the body".

### Replay fixture — `evals/`

- R-IMPROVE_RESOLVE-71: `evals/improve-resolve-replay/relay-2026-12-22.md` holds the 14 answers of 2026-12-22, one per line, `<relay id> — <text>`, each text rebuilt from the dated decision ending `Ref: <key>` in 3ea7ef2, 7ca2bd8 or 6702b59.
- R-IMPROVE_RESOLVE-72: The replay tree is a disposable clone at e93920d with the files of 8538e0b, 41cc996, d075ed0, a92ffca and 8473ab7 laid over uncommitted: the agent-cost and frontmatter epics and `rooftop.yaml` modified, the vanadium-rename, agent-iteration-4 and plugin-directory folders untracked. The plugin run is the installed one carrying this story, never the `agents/` of the clone.

## Acceptance Criteria

- AC-IMPROVE_RESOLVE-1 : Given the 14 answers of 2026-12-22 replayed from the story's fixture on a tree like that of run 1 (HEAD e93920d, the documents the main session committed between the runs laid over it uncommitted: the epic of agent-cost modified, the folders of agent-iteration-4 and plugin-directory untracked), When Nicolas runs `boss resolve relay` once, Then the three epics are resolved in that run, one after the other, and every item of "Left unwritten on 2026-12-22" is written.
- AC-IMPROVE_RESOLVE-2 : Given answers that change what an epic plans (a story to add, a story file now written, a sub-bullet an answer settles, a wait between stories or between epics), When the epic is resolved, Then its To do has a line per story to do, links each written story with its status, has lost the settled sub-bullets, and each wait the answers decide is written in the story or the epic that waits.
- AC-IMPROVE_RESOLVE-3 : Given an answer that changes another epic or one of its stories, named by the source or not, When the run ends, Then that document carries the change, written by its owner in the same run, and the report lists it among what was written; a change that implies another one on a third epic is written there too, and one that comes back to the document it started from is named, not written again.
- AC-IMPROVE_RESOLVE-4 : Given an agent of the run that returns a reservation on what it wrote, When the run ends, Then the reservation is an entry of the document it concerns or a To do line of its epic, and the report cites the key or the line.
- AC-IMPROVE_RESOLVE-5 : Given modified and uncommitted Vanadium documents in the epics the run resolves, When it runs, Then they stop nothing and are committed with the resolve, one commit per epic, `docs(<epic>): resolve answers`, made before the next epic starts; the changes an epic's answers make on other epics, already committed or not named by the source, go in that epic's commit; a modified file outside those epics is never staged, is named in the report and stops nothing; a file another session staged stays staged and out of the commits.
- AC-IMPROVE_RESOLVE-6 : Given a finished run, When Nicolas reads the report, Then it gives one line per epic written (its commit, the documents written outside the epics of the source, the keys of the reservations written), then what needs him: the pending questions with their Proposition, the answers that could not be carried and why, the stops, the modified files it did not stage; no item in it is work the run could have written.
- AC-IMPROVE_RESOLVE-7 : Given the business edge cases, When they are replayed, Then an answer whose epic is not found, or whose key is in no document or in several, is named and the others are carried ; an answer that names no epic goes to the epic the main session passes, whatever the last commit touched, else to the epic of the last commit, else it is named as not carried, and a source with no answer placed is refused and named ; an answer that contradicts a criterion or a decision stays in its entry, is named, and the rest goes on, unless its entry names the decision of another epic it overrules: the owner of that epic then writes a new dated decision naming the one it replaces and for what scope, the old line kept as written ; an agent BLOCKED on one epic leaves that epic uncommitted and named, none of its consequences written on other epics, the epics before it committed and the next ones resolved ; a change that falls on a story SUBMITTED or DONE, or under `__done/` or `__cancelled/`, leaves that document untouched and is named with its document ; `boss atw resolve <epic>` whose answers change another epic writes the change there and leaves the pending questions of that epic unanswered ; the same source run a second time writes nothing, makes no commit and reports its answers as already resolved.

Edge cases to test:

- A source mixing answers that name their epic and answers that name none, with and without an `Epic:` line.
- A follow-up on an epic the run already committed: in the commit of the epic that caused it, no second commit for the first.
- A follow-up on an epic of the source whose pass is still to come: written in that pass, in its commit.
- A follow-up whose write implies one on a third epic, and one that returns to the document it started from.
- An answer overruling a decision of another epic that its entry names: a new dated decision there, the old line unchanged.
- An epic BLOCKED in the middle of the source: the epics before committed, its follow-ups not launched, the next ones resolved.
- A follow-up on an epic stopped earlier in the run.
- A file staged by another session before the run, and a modified file outside the epics that no follow-up writes: neither in any commit.
- A follow-up on a document modified before the run: committed whole with the pass that caused it, marked `(modified before the run)` on its report line.
- A follow-up owner BLOCKED: the causing epic committed without that document, named on `Not written:`.
- A storyman hand-back carrying a reservation as a sentence: it ends as an entry or a To do line, its key or line cited by the report.

## Dependencies

- Depends on: linear-epicman, story ACTIVE, no design yet. Taken from its story: `epicman resolve <epic>` carrying the answers of the epic, its stories and their brainstorms in one agent, its report naming the designs to resolve; epicman's right to write and update the stories of its epic; epicman's status block in atw; `storyman resolve <epic>` writing nothing. Coded after it. A name its design changes: `vanadium:designman update improve-resolve : linear-epicman design: <change>`.
- Blocks: vanadium-rename, whose epic `dependsOn` names improve-resolve.

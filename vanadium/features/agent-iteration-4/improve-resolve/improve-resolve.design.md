---
feature: improve-resolve
infix: IMPROVE_RESOLVE
status: IMPLEMENTED
statusDate: '2027-01-01'
commit: 'b39ffe6'
sources: '[story](improve-resolve.story.md), [brainstorm](improve-resolve.brainstorm.md), [epic](../agent-iteration-4.epic.md)'
---

# Design: one boss resolve writes every consequence of its answers, across epics

Status note: validated by boss atw

## Goal

`boss resolve <integration-source>` runs one pass per epic its answers go to, each with its chain, its follow-ups and its commit, in a single run. A consequence on a document the resolving agent may not write comes back as a `Follow-up:` line and is written in the same run, by the document's owner or by epicman for several stories of an epic. A reservation becomes an entry or a To do line, and the report keeps only the written epics, then what needs Nicolas. Everything is text of the method files, on the chain linear-epicman delivered: `agents/boss.md`, `agents/epicman.md`, the ATW line of the other agents, and the rule on contradicting answers in `story-rules.md` and `open-question`. Why: [story](improve-resolve.story.md).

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
  routine = package 'skills/routine' {
    #modified
  }
  openQuestion = package 'skills/open-question' {
    #modified
  }
  session -> agents 'library'
  agents -> routine 'library'
  agents -> openQuestion 'library'
}
```

Read only, unchanged: the CLI API of module `go` (`vanadium bulker resolve`, `vanadium bulker`, `vanadium harness check clean`, `vanadium harness check doc`) and the relay question id.

- library API of package `agents` in app `vanadium` — modified

Client code: Nicolas and the main session for boss, boss for epicman, storyman and designman. The main session reads the source and passes it verbatim per `skills/routine/SKILL.md` §boss, which docman rewrites (story, Documentation updates).

Types:

```ts
type EntryKey = string;   // OQ-<INFIX>-<n> | Gap-<INFIX>-<n>
type EpicSlug = string;   // the `epic` key of an epic, else the slug of its file

type SourceAnswer = {
  key: EntryKey;
  epic?: EpicSlug;        // the <epic> of its question id <epic>/<…>#<key>; absent: Epic:, else last commit
  text: string;           // written verbatim, unsigned, into the empty Answer:
};

type FollowUp = {         // hand-back line: Follow-up: <document> : <key>: <event>
  document: string;       // path from the project root
  key: EntryKey | string; // the answer that causes it; no answer causes it: "reservation of <agent>"
  event: string;          // one line: the statement made false, or the line required
  ancestry: string[];     // kept by boss: the document that held the entry, then the target of each follow-up that led here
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
    passes      <source>: one per epic with an answer placed or carried by a stopped run, in order of each epic's
                first answer, then one per epic that holds a Landing: document and that no answer names
                <epics>: in the order given; <epic>, <story>: one
                the resolve before Pick, and the one of boss prepare <target>: one, same pass
    pass        bulker resolve (epic) → answers → step 2 (named epic or story only)
                → epic: epicman resolve <epic>
                  story: storyman resolve <story> | storyman update <story> with brainstorm,
                         then epicman update <epic> : resolved <story>: <key>, <key> when its output names keys
                → designman resolve | update <story>, as the Designs: line says, one per design, in parallel
                → non-answer content, to the owner of its Landing: document
                → harness check doc, the documents written so far
                → follow-up rounds → bulker <epic folder> --if-exists → harness check doc, the documents of the follow-ups
                → harness check clean --target <target paths> → commit
    commit      git add -- <untracked paths>
                git commit --only -m "docs(<epic>): resolve answers" -m "Resolved: <key>, <key>" -- <paths>
    register    decisions-and-questions.md of the epic of a stopped pass: - Resolve stopped — carried: <key>, <key>
    launches    follow-ups of one epic, round n, `Mode: atw` on line 1 of each in atw:
                  epic file or several stories   vanadium:epicman update <epic> : follow-ups      + code block of FollowUp lines
                  one story alone                vanadium:storyman update <story path> : follow-up <key>: <event>
                  a design                       vanadium:designman update <story> : follow-up <key>: <event>
                  a command of an agent's line   as written
```

Signatures, epicman:

```
epicman resolve <epic> [: <slug>, …]     Mode 3, delivered by linear-epicman: the answers of the epic, its stories, their brainstorms
    index       §The index whole: a To do line per story folder without one, link and status per written story,
                settled sub-bullets dropped, a not-ready line per story an answer adds
    waits       dependsOn of the waiting story of the epic, or of the epic; another epic's wait: a Follow-up line
    overrules   an entry naming a decision of another epic: resolved here, plus a Follow-up line on that epic
epicman update <epic> : follow-ups       an event of Mode 2, the only one that writes stories
    events      one per line, <document> : <key>: <event>; never refused as an unvalidated implementation
    decision    a replaced decision: a new dated line "Replaces, for <scope>, the decision of <date>", Ref: <key>;
                the old line kept as written
    output      §Final message, as Modes 3, 6 and 7
```

Hand-back lines, own lines of the final message; in atw the status block ends the message of epicman, storyman, designman, bsman and tddman, so they come before it:

```
Designs: <designman command> ; …                    epicman, unchanged: the designs of its epic's stories
Stories: <storyman command> ; …                     epicman, unchanged: the stories of its epic the request left out
designman resolve: … | epicman resolve: …           storyman, unchanged: its own design, its own epic
Follow-up: <document path> : <key>: <event>         epicman, storyman, designman, resolve and update modes: one per consequence
                                                    on a document the agent may not write and none of the lines above names
Follow-up: <document path> : reservation of <agent>: <what>   the same and bsman, tddman, every mode: a reservation on such a document
Reservations: <key | To do "<line head>">, …        every agent that wrote an entry or a To do line for a reservation
```

Report, the final message of `boss resolve`, each block omitted when empty:

```
boss resolve relay — epic/billing-v2
Resolved:
    - billing: commit 4f2a9c1 — reservations: Gap-INVOICES-6
    - search: commit 9b3e1f0 — also wrote vanadium/features/catalog/catalog.epic.md (modified before the run)
Already resolved: OQ-BILLING-2
Needs you:
    - Pending: OQ-SEARCH-5 — search.epic.md — <head line> — Proposition: <text>
    - Not carried: OQ-INVOICES-3 — invoices — contradicts AC-INVOICES-2
    - Not written: vanadium/features/catalog/tags/tags.story.md — SUBMITTED — <event>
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
Stopped: <epic> — not run                                                    an epic the stopped run did not reach
Not written: <document> — <owner> BLOCKED | harness check doc: <cause>       a failed follow-up; left in the tree, the pass commits the rest
Not written: <document> — <epic> stopped — <event or command>                returned in a stopped pass, or waiting for it, completed by nobody
Not written: <document> — <epic> not run — <event>                           a follow-up that waited for an epic not reached
```

Guarantees:

- Boss writes no body: a source answer verbatim in an empty `Answer:`, its atw signatures, its register lines; every other write is an owner's, or epicman's for the stories of its epic.
- One commit per pass, made before the next pass starts; never two commits for one epic in a run.
- A path enters a commit only by explicit path; a path staged before the run never does.
- A pass launches its follow-ups only once its chain has succeeded, `harness check doc` included; a pass stopped in its chain launches none.
- What a stopped pass or run leaves undone is named in the report: no later run finds it again.
- A consequence is named on one line only, and a follow-up never targets a document of its own ancestry, so the rounds end.
- No final message of an agent carries a reservation as a sentence alone.

Client code, the main session, after reading the relay with its own tools:

````ts
Agent({ subagent_type: 'vanadium:boss', prompt: `boss atw resolve relay
Source: relay
Epic: billing
\`\`\`
billing/invoices/invoices.story.md#OQ-INVOICES-2 — lgtm
search/search.epic.md#Gap-SEARCH-4 — Postgres full text, no Elastic
OQ-BILLING-7 — ok
\`\`\`` });
````

Client code, boss in atw, round 1 of the pass of `billing`:

```ts
Agent({ subagent_type: 'vanadium:epicman', prompt: `Mode: atw
vanadium:epicman update catalog : follow-ups
\`\`\`
vanadium/features/catalog/catalog.epic.md : OQ-INVOICES-2: the epic waits for invoices, dependsOn invoices
vanadium/features/catalog/tags/tags.story.md : OQ-INVOICES-2: the invoice tag is a decision, not a question
\`\`\`` });
```

- library API of package `skills/routine` in app `vanadium` — modified: `references/story-rules.md` §Resolve gains one exception, an entry that names the decision of another epic it overrules is carried (R-IMPROVE_RESOLVE-25)

Client code: storyman and epicman.

- library API of package `skills/open-question` in app `vanadium` — modified: the same exception in the sentence of §Lifecycle on an answer the body cannot absorb

Client code: every agent that resolves a document.

## Technical Constraints

- The API is the text of the method files, read by Claude Code at each launch: no build, no runtime. A rule holds only when no sentence of `agents/`, `skills/` and `references/` says the opposite (R-IMPROVE_RESOLVE-61).
- git 2.39 (checked on 2.39.5): `git commit --only -- <path>` refuses an untracked path (`pathspec … did not match any file(s) known to git`), hence `git add -- <path>` first; with `--only`, a path staged by another session stays staged and out of the commit.
- `vanadium harness check clean` lists tracked paths only (`--untracked-files=no`): the untracked documents of an epic folder come from `git ls-files --others --exclude-standard -- <folder>`. `--target` takes several paths, comma-separated; an untracked epic folder is a valid target, its `*.epic.md` globbed on disk. The exit is 1 as soon as one line is printed, path lines included: boss reads the lines, `unsafe <reason>` alone stops, never the exit code. The form without `--classify` is the one to use: with it, a detached HEAD prints `unsafe detached HEAD`, while boss commits on HEAD when detached (Phase 1 step 3).
- Hook `atwStatus` (`go/internal/hook/status.go`) accepts an atw hand-back only when the status block ends it: a `Follow-up:` or `Reservations:` line after `Status:` or `Concerns:` gets the message refused.
- Agents run one after the other, and epicman alone on its epic (§Story launches); designman apart, one per design, in parallel (§Resolve step 5). Relaunch bound: two per agent and per pass.
- `TestTheStoryRulesHaveOneSource` (`go/internal/harness`) keeps the rule on contradicting answers in `story-rules.md`: the exception of R-IMPROVE_RESOLVE-25 is not restated in `agents/storyman.md` nor in `agents/epicman.md`.
- The injected routine is limited to 10,000 characters (`contextCap`, `go/internal/hook/hook.go`). With a plugin path of 120 characters it takes 8,762, the largest levels table 1,099: 138 are left. docman's rewrite of the `boss resolve` paragraph of `skills/routine/SKILL.md` replaces text; `TestTheRoutineLeavesRoomForTheLargestLevelsTable` turns red beyond.
- `evals/` is read by `TestNoFormerNameOutsideFeatures` (`go/internal/formernames`): the replay fixture holds no former name.

## Requirements

### Epics and answers — `agents/boss.md` §Input, Phase 2, §Resolve

- R-IMPROVE_RESOLVE-01: `boss resolve <source>` resolves every epic its answers name in one run, one pass per epic, in the order of each epic's first answer in the source; an untracked epic folder is resolved like a tracked one. An epic gets its pass on an answer placed or carried by a stopped run (R-IMPROVE_RESOLVE-04), or on a `Landing:` document: one whose answers are all already resolved or not carried gets none, and its other answered entries wait for the next resolve that names it.
- R-IMPROVE_RESOLVE-02: The epic of an answer is the `<epic>` of its question id `<epic>/<…>#<key>`, the rest of the id not read: a question may have moved from a story to its epic under the same key. An answer naming no epic goes to the epic of the `Epic:` line, else to the epic of the last commit touching an epic folder (rule 1 of §Resolve, unchanged), else it is not carried.
- R-IMPROVE_RESOLVE-03: An answer is not carried, and named, when its epic is not found (Phase 2 Target lookup), when its key heads no entry among the documents of its epic, or several with no base name to tell which, when its entry is in a document R-IMPROVE_RESOLVE-24 protects, or when its entry is already answered, but for the same text in a document not committed, left by a run cut short; the other answers are carried. A source carrying answers, none placed, carried by a stopped run nor already resolved, and no non-answer content is refused, nothing written.
- R-IMPROVE_RESOLVE-04: An answer whose key heads no entry of its epic is looked up in this order; found, it is listed on `Already resolved:`, never written, never named as not carried:
  - carried by a stopped run: HEAD still holds the entry in a document of the epic (`git grep`, the bulk not read), or an uncommitted `- Resolve stopped — carried:` line of the epic's `decisions-and-questions.md` names its key (R-IMPROVE_RESOLVE-15). The epic gets its pass, which commits the documents left in the tree;
  - already resolved: one of two lookups in the history of the epic folder prints a commit, `git log -S '<key>:' -- ':(glob)**/<epic>/**'`, or `git log -E --grep '^Resolved: (.*, )?<key>(,|$)'` on the same path, for an entry no commit ever held (R-IMPROVE_RESOLVE-12). Both read the folder wherever it was, before `vanadium/features/` and under `__done/`. HEAD and the register line come first: the history also holds the commit that added the question.
- R-IMPROVE_RESOLVE-05: `boss resolve <epic>`, `boss resolve <epics>`, `boss resolve <story>`, the resolve before Pick (pmf included) and the resolve of `boss prepare <target>` run the same pass, follow-ups included. Step 2, the answers to empty entries, runs in `boss resolve` alone and touches only the epics and stories the request names, never an epic reached by a source answer or a follow-up.
- R-IMPROVE_RESOLVE-06: Non-answer content goes to the owner of its `Landing:` document in the pass of the epic that holds it; that epic gets a pass even when no answer names it, after those the answers name.

### Pass, commit, stop — `agents/boss.md` Phase 1, §Resolve, §Story launches, §Commits

- R-IMPROVE_RESOLVE-11: A pass, in order: `vanadium bulker resolve <epic folder> --if-exists --json`, but for a story; the source answers of the epic written verbatim, unsigned, into their empty `Answer:`; step 2 where R-IMPROVE_RESOLVE-05 allows it; the chain of R-IMPROVE_RESOLVE-18, then the non-answer content; `harness check doc` on each story and design they wrote, with the `dropped` keys their agents declared; the follow-up rounds; `vanadium bulker <epic folder> --if-exists`, but for a story; `harness check doc` on each story and design a follow-up wrote; `harness check clean --target <target paths>`; the commit.
- R-IMPROVE_RESOLVE-12: The commit, `docs(<epic>): resolve answers`, holds the Vanadium documents of the epic folder that differ from HEAD or are untracked, its `decisions-and-questions.md` when the run wrote a line there, or a stopped run whose answers the pass commits, and the documents the follow-ups of the pass wrote, whole, even when modified before the run, marked `(modified before the run)` on `also wrote`. For a story, `docs(<story>): resolve answers`, the documents of its folder take the place of the epic folder's, with the epic file when the pass wrote it. A second paragraph, `Resolved: <key>, <key>`, lists the keys whose answers the commit holds, those carried by a stopped run included; none: no second paragraph. Untracked paths get `git add -- <path>`, then `git commit --only -m <message> -m <second paragraph> -- <paths>`.
- R-IMPROVE_RESOLVE-13: No other path is staged. A modified tracked path outside the commits of the run is listed on `Not staged:`, unless a `Stopped:` or `Not written:` line names it, and stops nothing; a path staged before the run stays staged and out of every commit.
- R-IMPROVE_RESOLVE-14: `boss resolve` reads `harness check clean --target <epic folders of the source, or the story path>` in place of the Phase 1 guard: an `unsafe` line refuses the run, path lines refuse nothing, exit 5 stops it. A full run keeps its Phase 1 guard. Before the commit of every pass the same check is read the same way, in place of "exit 0 required": an `unsafe` line stops the run there, the passes before it committed.
- R-IMPROVE_RESOLVE-15: A failed step of a pass (bulker exit other than 0, an agent of the chain BLOCKED or NEEDS_CONTEXT once its relaunches are used, `harness check doc` exit 1 on a document of the chain) stops that pass: nothing committed for it, its changes left in the tree, none of its follow-ups launched when the chain failed, a `Stopped:` line; the next passes run. A full run has a single resolve pass: once stopped, it stops the run as today, motive 7 in atw and pmf. With the stop:
  - `- Resolve stopped — carried: <key>, <key>` is appended to the `decisions-and-questions.md` of the epic, the keys whose answered entry has already left its document, design included; the relaunch reads it (R-IMPROVE_RESOLVE-04);
  - what the agents of the pass returned and nobody completed is listed, `Not written: <document> — <epic> stopped — <event or command>`: each `Follow-up:` line, those that waited for this pass included, and each command of a `Designs:`, `Stories:`, `designman resolve:` or `epicman resolve:` line, the blocked one included. A stop from the last `bulker` on comes after the follow-ups: the documents they wrote stay in the tree and are named there too;
  - a run stopped before a commit (R-IMPROVE_RESOLVE-14) ends the pass in hand the same way; each epic whose pass has not run gets `Stopped: <epic> — not run`, and each follow-up that waited for it `Not written: <document> — <epic> not run — <event>`.
- R-IMPROVE_RESOLVE-16: A follow-up owner BLOCKED, or a follow-up document failing `harness check doc`, leaves that document out of the commit, left in the tree and listed on `Not written:` with the cause; the pass commits the rest.
- R-IMPROVE_RESOLVE-17: A pass with no answer to write, no answered entry, no non-answer content, no waiting follow-up and no Vanadium document of its epic that differs from HEAD or is untracked launches no agent and makes no commit; a run that launched nobody and committed nothing, one without any pass included (R-IMPROVE_RESOLVE-01), reports `Resolve: nothing to resolve`.
- R-IMPROVE_RESOLVE-18: The chain of a pass, launched only on an answered entry:
  - epic: `vanadium:epicman resolve <epic>` when the epic, a story or a brainstorm carries one, `: <slug>, …` when the run names several stories of the epic. A single story goes to epicman too, in place of storyman then `epicman update`: the pass also writes the index. storyman keeps `boss resolve <story>` and every step on one story outside the chain of an epic;
  - story: `vanadium:storyman update <story> with brainstorm` when its brainstorm carries one, else `vanadium:storyman resolve <story>`; then `vanadium:epicman update <epic> : resolved <story>: <key>, <key>` when its `epicman resolve:` line names keys;
  - then one designman per design: the command of epicman's `Designs:` line or of storyman's `designman resolve:`, `resolve` or `update` as written, and `vanadium:designman resolve <story>` for any other design that carries one. An `update` resolves the answered entries of its design too: never both.

### Follow-ups — hand-back of epicman, storyman, designman; `agents/boss.md` §Resolve, §Story launches

- R-IMPROVE_RESOLVE-21: epicman, storyman and designman, in resolve and update modes, return one `Follow-up: <document path> : <key>: <event>` line per consequence of an answer on a document they may not write: a statement the answer makes false, or a line it requires (a To do line, a `dependsOn`, a decision). Never a suggestion. The line stands beside `Designs:`, `Stories:`, `designman resolve:` and `epicman resolve:`, which keep their meaning, and names only what none of them names. A line no answer causes reads `reservation of <agent>` in place of `<key>` (R-IMPROVE_RESOLVE-41).
- R-IMPROVE_RESOLVE-22: Boss launches the follow-ups of a pass after its chain, in rounds, until a round returns none it may launch:
  - round 1: the `Follow-up:` lines and the `Stories:` commands the chain returned, and the command of an `untouched` line on an ACTIVE story linked outside the epic folder; round n+1: every `Follow-up:` line and every command round n returned, those of `Designs:`, `designman resolve:` and `epicman resolve:` included;
  - the follow-ups of one epic in a round go to one `vanadium:epicman update <epic> : follow-ups` when they touch its epic file or several of its stories (decision of 2026-12-22, Ref: OQ-AGENT_ITER_FOUR-5), one story alone to `vanadium:storyman update`, each design to `vanadium:designman update`; a command is launched as written;
  - in atw, `Mode: atw` opens each of these prompts, epicman's included (§Launching a sub-agent).
- R-IMPROVE_RESOLVE-23: A follow-up on an epic of the source whose pass is still to come waits for that pass and is launched in its round 1, in its commit. Any other follow-up goes in the commit of the pass that launched it, its epic committed earlier in the run or named by no answer.
- R-IMPROVE_RESOLVE-24: Not launched, listed on `Not written:` with its document and event: a follow-up on a story SUBMITTED, LANDED, DONE or `cancelled`, on a document under `__done/` or `__cancelled/`, on an epic stopped in the run, or on a document of its own ancestry (the document that held the entry, and the target of each follow-up that led to it).
- R-IMPROVE_RESOLVE-25: What an answer corrects is the rule linear-epicman delivered, in `story-rules.md` §Resolve and Mode 3 step 1 (R-LINEAR_EPICMAN-44): a criterion its entry puts in question, and, for an answer of a story or of its brainstorm, a structuring decision of its own epic, which gets a new dated decision. An answer that contradicts any other criterion or decision stays in its entry and is listed on `Not carried:` with the story and the criterion or the decision. One exception joins that rule: an entry, its `Answer:` included, that names the decision of another epic it overrules, by that epic's slug and the date of one of its structuring decisions, is resolved, and its agent returns a follow-up on that epic, whose epicman writes a new dated decision naming the one it replaces and for what scope, the old line kept as written.
- R-IMPROVE_RESOLVE-26: `vanadium:epicman update` never refuses a follow-up event as an implementation not yet validated; a decision it writes from one ends `Ref: <key>`. The event names the criterion or the decision it makes false; the agent that writes it corrects no other, and a line that contradicts another one is not written and is listed on `Not written:` with it.
- R-IMPROVE_RESOLVE-27: `follow-ups` is the only event of Mode 2 that writes stories: those its lines name, per `story-rules.md` and the story template, read then, each at exit 0 of §Check and its status rewritten in the epic. It ends on §Final message, its `Follow-up:` and `Reservations:` lines after `Stories:`.
- R-IMPROVE_RESOLVE-28: Outside a pass (Phases 3 to 6, §Decision protocol), a `Follow-up:` line on a story or a design the run advances, or on its epic file, is launched before the commit of its phase; any other goes to the Hand-offs, like a `Stories:` command outside the run. In pmf, only one on the epic file is launched, the others go to the report.

### epicman resolve — `agents/epicman.md` Mode 3, §The index, §Facts and hand-offs

- R-IMPROVE_RESOLVE-31: `vanadium:epicman resolve <epic>`, after carrying the answers, applies §The index whole: a To do line per story folder that has none, a link and the status of each written story, the sub-bullets dropped once the line has its link or an answer settles them, a goal an answer makes false rewritten, a `not-ready` line without link per story an answer adds. A story file `harness check doc` refuses gets a line without link, its sub-bullets kept, and the report names it (R-LINEAR_EPICMAN-14); a link already there stays.
- R-IMPROVE_RESOLVE-32: A wait an answer decides is written by epicman in the `dependsOn` of the waiting story of its epic, or of the epic itself; the wait of another epic or of one of its stories is a follow-up. In Mode 3 and in the follow-ups event, a "blocked by" or a hand-off that names an ACTIVE story of the epic is written in that story, no longer named as `vanadium:storyman update`; Mode 1 and the other events of Mode 2 still name it.
- R-IMPROVE_RESOLVE-33: With no answered entry anywhere, Mode 3 writes nothing, the index included (`nothing to resolve`, R-LINEAR_EPICMAN-41). With one, a line of the index that already matches its story stays byte for byte.

### Reservations — ATW line of epicman, storyman, bsman, designman, tddman; `agents/boss.md` §Sub-agent contract

- R-IMPROVE_RESOLVE-41: A reservation of an agent on what it wrote is sorted by `vanadium:relevant-oq`: `RLOQ` or `decide`, an entry of the document it concerns when the agent may write it, else, for tddman always, `Follow-up: <document path> : reservation of <agent>: <what>`, and the owner of that document writes the entry or the To do line; `nothing`, asserted or dropped.
- R-IMPROVE_RESOLVE-42: An agent that wrote an entry or a To do line for a reservation returns the `Reservations:` line; the report cites its keys and lines on the epic's `Resolved:` line.
- R-IMPROVE_RESOLVE-43: A final message that still carries a reservation as a sentence: boss sends it to the owner of the document it concerns, `update <document> : reservation of <agent>: <sentence>`, as a follow-up of the pass, or per R-IMPROVE_RESOLVE-28 outside one. This replaces the keyless `atw` register line of §Sub-agent contract.
- R-IMPROVE_RESOLVE-44: In atw, the status block (`Status:`, then `Concerns:` on DONE_WITH_CONCERNS) ends the final message of storyman, designman, bsman and tddman, as it does for epicman; the hand-back lines, and what a mode of storyman puts on its last line, come right before it.

### Report — `agents/boss.md` §Resolve, §Prepare, Phase 8

- R-IMPROVE_RESOLVE-51: The final message of `boss resolve` is the header `boss [atw] resolve <name> — <branch>`; `Resolved:`, one line per committed pass; `Already resolved:`; in atw, `Decided by boss atw` as Phase 8; `Needs you:` with `Pending:` (each entry with an empty Answer in the documents the run wrote: key, file, head line, Proposition), `Not carried:`, `Not written:`, `Stopped:`, `Not staged:`. What a stopped pass or run left undone is on `Not written:`, each epic not reached on `Stopped: <epic> — not run` (R-IMPROVE_RESOLVE-15). Each block omitted when empty.
- R-IMPROVE_RESOLVE-52: No line names work the run could have written: `Not resolved: <key> — epic <x>, not the current epic: boss resolve <x>` and every owner command for a document the run may write go.
- R-IMPROVE_RESOLVE-53: In a full run and in `boss prepare`, the pass reports its `Resolved:`, `Already resolved:` and `Needs you:` lines under the header of that run, in place of the `Resolve:` line; in a full run the pending entries stay in the Phase 8 `RLOQs` block.
- R-IMPROVE_RESOLVE-54: In a pass, boss reads the message of epicman thus: a `Not carried:` line is copied; an `untouched` line on a story R-IMPROVE_RESOLVE-24 protects, a story `left out` and a story file left without link go to `Not written:` with their cause, and stop nothing. An entry storyman or designman names as not absorbed goes to `Not carried:`.

### Texts replaced

- R-IMPROVE_RESOLVE-61: The sentences that say the opposite are replaced, never kept beside the new rule:
  - `agents/boss.md` §Input and §Commits: the single commit of the resolve; Phase 2: two epics refused "but for `<epics>` of `boss resolve`", a source too;
  - `agents/boss.md` §Resolve: the order of the current epic (git before `Epic:`) and its refusal; "several epics: only the current epic is resolved"; "no epicman" for a story; the key "of another epic" of step 1; the storyman branch of step 4 on an epic target; "exit 0 required" before the commit; "A failed step … stops the run: no commit, no relaunch"; the report lines `Resolve:`, `Answers:` and `Not resolved:`;
  - `agents/boss.md` §Story launches, in a pass: `Stories:` commands to the Hand-offs, `Not carried:` and `untouched` lines to the report, one story to storyman on an epic target; §Prepare ("steps 1 and 3 to 7", its `Resolve:` line), the `Resolve:` line of Phase 8, §pmf step 2 (`Follow-up:` beside `Designs:` and `Stories:`);
  - `agents/epicman.md`: in §The seven modes, `story-rules.md` read only in Modes 3, 6 and 7; in §The index, "nothing else of that line", and, there and in §Facts and hand-offs, "by Modes 1 and 2", the follow-ups event apart; golden rule 2 and §Document access, stories written in Modes 3, 6 and 7 only; §Resolve policy, which gains the index and the `dependsOn`;
  - the ATW line of epicman, storyman, bsman, designman and tddman: "A reservation that is not an entry: no `Concerns:` line, the reservation in one line of the body"; that of storyman, bsman, designman and tddman, "The final message starts with `Status:` … on line 1" and "line 2 is `Concerns:`";
  - `story-rules.md` §Resolve, "or another decision, cannot be absorbed", and `skills/open-question/SKILL.md` §Lifecycle, "it contradicts another decision": the exception of R-IMPROVE_RESOLVE-25.

### Replay fixture — `evals/`

- R-IMPROVE_RESOLVE-71: `evals/improve-resolve-replay/relay-2026-12-22.md` holds the 14 answers of 2026-12-22, one per line, `<question id> — <text>`, each text rebuilt from the dated decision ending `Ref: <key>` in 3ea7ef2, 7ca2bd8 or 6702b59.
- R-IMPROVE_RESOLVE-72: The replay tree is a disposable clone with the epics under `vanadium/features/`, where the installed agents look for them: on the parent of e93920d, one commit moves `features/` to `vanadium/features/`, then e93920d is cherry-picked, so that the last commit still touches the frontmatter epic alone. The files of 8538e0b, 41cc996, d075ed0, a92ffca and 8473ab7 are laid over uncommitted, moved the same way: the agent-cost and frontmatter epics modified; `rooftop.yaml` and the vanadium-rename, agent-iteration-4 and plugin-directory folders untracked. The plugin run is the installed one carrying this story, never the `agents/` of the clone.

## Acceptance Criteria

- AC-IMPROVE_RESOLVE-1 : Given the 14 answers of 2026-12-22 replayed from the story's fixture on a tree like that of run 1 (HEAD e93920d, the documents the main session committed between the runs laid over it uncommitted: the epic of agent-cost modified, the folders of agent-iteration-4 and plugin-directory untracked), When Nicolas runs `boss resolve relay` once, Then the three epics are resolved in that run, one after the other, and every item of "Left unwritten on 2026-12-22" is written.
- AC-IMPROVE_RESOLVE-2 : Given answers that change what an epic plans (a story to add, a story file now written, a sub-bullet an answer settles, a wait between stories or between epics), When the epic is resolved, Then its To do has a line per story to do, links each written story with its status, has lost the settled sub-bullets, and each wait the answers decide is written in the story or the epic that waits.
- AC-IMPROVE_RESOLVE-3 : Given an answer that changes another epic or one of its stories, named by the source or not, When the run ends, Then that document carries the change, written in the same run by its owner, or by epicman for several stories of an epic, and the report lists it among what was written; a change that implies another one on a third epic is written there too, and one that comes back to the document it started from is named, not written again.
- AC-IMPROVE_RESOLVE-4 : Given an agent of the run that returns a reservation on what it wrote, When the run ends, Then the reservation is an entry of the document it concerns or a To do line of its epic, and the report cites the key or the line.
- AC-IMPROVE_RESOLVE-5 : Given modified and uncommitted Vanadium documents in the epics the run resolves, When it runs, Then they stop nothing and are committed with the resolve, one commit per epic, `docs(<epic>): resolve answers`, made before the next epic starts; the changes an epic's answers make on other epics, already committed or not named by the source, go in that epic's commit; a modified file outside those epics is never staged, is named in the report and stops nothing; a file another session staged stays staged and out of the commits.
- AC-IMPROVE_RESOLVE-6 : Given a finished run, When Nicolas reads the report, Then it gives one line per epic written (its commit, the documents written outside the epics of the source, the keys of the reservations written), then what needs him: the pending questions with their Proposition, the answers that could not be carried and why, the stops, the modified files it did not stage; no item in it is work the run could have written.
- AC-IMPROVE_RESOLVE-7 : Given the business edge cases, When they are replayed, Then an answer whose epic is not found, or whose key is in no document or in several, is named and the others are carried ; an answer that names no epic goes to the epic the main session passes, whatever the last commit touched, else to the epic of the last commit, else it is named as not carried, and a source with no answer placed is refused and named ; an answer corrects a criterion its entry puts in question (the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key) ; an answer of a story or of its brainstorm that contradicts a structuring decision of its own epic is carried, and that epic gets a new dated decision ; an answer that contradicts any other criterion or decision stays in its entry, is named with the story and the criterion or the decision, and the rest goes on, unless its entry names the decision of another epic it overrules: the owner of that epic then writes a new dated decision naming the one it replaces and for what scope, the old line kept as written ; an agent BLOCKED on one epic leaves that epic uncommitted and named, none of its consequences written on other epics, the epics before it committed and the next ones resolved ; a change that falls on a story SUBMITTED or DONE, or under `__done/` or `__cancelled/`, leaves that document untouched and is named with its document ; `boss atw resolve <epic>` whose answers change another epic writes the change there and leaves the pending questions of that epic unanswered ; the same source run a second time writes nothing, makes no commit and reports its answers as already resolved.

Edge cases to test:

- A source mixing answers that name their epic and answers that name none, with and without an `Epic:` line.
- A question id naming a story whose question has since moved to the epic under the same key: the answer lands in the epic.
- A single story of an epic carries the answers: epicman resolves the epic, no storyman is launched, the index is up to date.
- A follow-up on an epic the run already committed: in the commit of the epic that caused it, no second commit for the first.
- A follow-up on an epic of the source whose pass is still to come: written in that pass, in its commit.
- Follow-ups on two stories of another epic, one of them with a DRAFT design: one epicman writes both, the design is updated in the next round, all in the same commit.
- A follow-up whose write implies one on a third epic, and one that returns to the document it started from.
- An answer against a criterion its entry puts in question: the criterion is corrected. Against any other criterion: the answer stays, named with the story and the criterion.
- An answer of a story that contradicts a structuring decision of its own epic: carried, and a new dated decision in the epic.
- An answer overruling a decision of another epic that its entry names: a new dated decision there, the old line unchanged.
- An epic BLOCKED in the middle of the source: the epics before committed, its follow-ups not launched, the next ones resolved.
- A follow-up on an epic stopped earlier in the run.
- A file staged by another session before the run, and a modified file outside the epics that no follow-up writes: neither in any commit.
- A follow-up on a document modified before the run: committed whole with the pass that caused it, marked `(modified before the run)` on its report line.
- A follow-up owner BLOCKED: the causing epic committed without that document, named on `Not written:`.
- A story file `harness check doc` refuses, in the folder of a resolved epic: its To do line gets no link, the report names it.
- A storyman hand-back carrying a reservation as a sentence: it ends as an entry or a To do line, its key or line cited by the report.

## Dependencies

- Depends on: linear-epicman, SUBMITTED (commit 99213c9), its [design](../linear-epicman/linear-epicman.design.md) IMPLEMENTED. Used as delivered: Modes 2 and 3 and §Final message of `agents/epicman.md`, `story-rules.md` §Resolve, §Story launches and the chain of §Resolve of `agents/boss.md`, the output lines of `vanadium:storyman`.
- Blocks: none. vanadium-rename went first (epic decision of 2026-12-27).

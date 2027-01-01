---
feature: improve-resolve
infix: IMPROVE_RESOLVE
status: SUBMITTED
statusDate: '2027-01-01'
commit: 'b39ffe6'
resolved: '2027-01-01'
dependsOn: linear-epicman
---

# Story : One boss resolve writes every consequence of its answers, across epics

## Story

As Nicolas, I want one `boss resolve <source>` to carry the answers into every epic the source names and to write all that they imply, so that nothing is left for me to relaunch or write by hand. A resolve boss cannot finish is a bug of Vanadium.

## Context & goal

On 2026-12-22, `boss resolve relay` held 14 answered questions over three epics, agent-cost (4), agent-iteration-4 (6) and plugin-directory (4); it took 4 boss runs and 5 commits by the main session in between, and still left 9 follow-ups unwritten. One `boss resolve` now runs one pass and one commit per epic the answers name, writes what an answer changes on another epic in the same run, and turns each reservation of an agent into an entry or a To do line. The replay of that day, its answers rebuilt from the dated decisions of commits 3ea7ef2, 7ca2bd8 and 6702b59, is in `evals/improve-resolve-replay/`.

## Left unwritten on 2026-12-22

- agent-cost: start-reminders has no To do line, so `boss agent-cost` never picks it; the cost-baseline line has no link though its story exists; a sub-bullet still says the base goes in the epic folder.
- plugin-directory: the hash check decided by OQ-PLUGIN_DIRECTORY-2 has no To do line; the plugin-folder sub-bullet still waits for an answered question.
- vanadium-rename: `dependsOn: linear-epicman` (OQ-AGENT_ITER_FOUR-2).
- agent-cost: no dated decision replaces, for linear-epicman, the "several epics" per epicman of the decision of 2026-12-17 (Gap-LINEAR_EPICMAN-1).
- start-reminders: the answer to OQ-START_REMINDERS-2 relies on a `features:` key of `vanadium.yaml` that does not exist; `vanadium/features/` is hard-coded in `go/internal/hook` and `go/internal/harness/stories.go`. Storyman said so in its hand-back; no entry nor To do line carries it.

## Delivered

### Requirements

- R-IMPROVE_RESOLVE-01: `boss resolve <source>` resolves every epic its answers name in one run, one pass per epic, in the order of each epic's first answer in the source; an untracked epic folder is resolved like a tracked one. An epic gets its pass on an answer placed or carried by a stopped run (R-IMPROVE_RESOLVE-04), or on a `Landing:` document: one whose answers are all already resolved or not carried gets none, and its other answered entries wait for the next resolve that names it.
- R-IMPROVE_RESOLVE-02: The epic of an answer is the `<epic>` of its question id `<epic>/<…>#<key>`, the rest of the id not read: a question may have moved from a story to its epic under the same key. An answer naming no epic goes to the epic of the `Epic:` line, else to the epic of the last commit touching an epic folder (rule 1 of §Resolve, unchanged), else it is not carried.
- R-IMPROVE_RESOLVE-03: An answer is not carried, and named, when its epic is not found (Phase 2 Target lookup), when its key heads no entry among the documents of its epic, or several with no base name to tell which, when its entry is in a document R-IMPROVE_RESOLVE-24 protects, or when its entry is already answered, but for the same text in a document not committed, left by a run cut short; the other answers are carried. A source carrying answers, none placed, carried by a stopped run nor already resolved, and no non-answer content is refused, nothing written.
- R-IMPROVE_RESOLVE-04: An answer whose key heads no entry of its epic is looked up in this order; found, it is listed on `Already resolved:`, never written, never named as not carried: carried by a stopped run: HEAD still holds the entry in a document of the epic (`git grep`, the bulk not read), or an uncommitted `- Resolve stopped — carried:` line of the epic's `decisions-and-questions.md` names its key (R-IMPROVE_RESOLVE-15). The epic gets its pass, which commits the documents left in the tree; already resolved: one of two lookups in the history of the epic folder prints a commit, `git log -S '<key>:' -- ':(glob)**/<epic>/**'`, or `git log -E --grep '^Resolved: (.*, )?<key>(,|$)'` on the same path, for an entry no commit ever held (R-IMPROVE_RESOLVE-12). Both read the folder wherever it was, before `vanadium/features/` and under `__done/`. HEAD and the register line come first: the history also holds the commit that added the question.
- R-IMPROVE_RESOLVE-05: `boss resolve <epic>`, `boss resolve <epics>`, `boss resolve <story>`, the resolve before Pick (pmf included) and the resolve of `boss prepare <target>` run the same pass, follow-ups included. Step 2, the answers to empty entries, runs in `boss resolve` alone and touches only the epics and stories the request names, never an epic reached by a source answer or a follow-up.
- R-IMPROVE_RESOLVE-06: Non-answer content goes to the owner of its `Landing:` document in the pass of the epic that holds it; that epic gets a pass even when no answer names it, after those the answers name.
- R-IMPROVE_RESOLVE-11: A pass, in order: `vanadium bulker resolve <epic folder> --if-exists --json`, but for a story; the source answers of the epic written verbatim, unsigned, into their empty `Answer:`; step 2 where R-IMPROVE_RESOLVE-05 allows it; the chain of R-IMPROVE_RESOLVE-18, then the non-answer content; `harness check doc` on each story and design they wrote, with the `dropped` keys their agents declared; the follow-up rounds; `vanadium bulker <epic folder> --if-exists`, but for a story; `harness check doc` on each story and design a follow-up wrote; `harness check clean --target <target paths>`; the commit.
- R-IMPROVE_RESOLVE-12: The commit, `docs(<epic>): resolve answers`, holds the Vanadium documents of the epic folder that differ from HEAD or are untracked, its `decisions-and-questions.md` when the run wrote a line there, or a stopped run whose answers the pass commits, and the documents the follow-ups of the pass wrote, whole, even when modified before the run, marked `(modified before the run)` on `also wrote`. For a story, `docs(<story>): resolve answers`, the documents of its folder take the place of the epic folder's, with the epic file when the pass wrote it. A second paragraph, `Resolved: <key>, <key>`, lists the keys whose answers the commit holds, those carried by a stopped run included; none: no second paragraph. Untracked paths get `git add -- <path>`, then `git commit --only -m <message> -m <second paragraph> -- <paths>`.
- R-IMPROVE_RESOLVE-13: No other path is staged. A modified tracked path outside the commits of the run is listed on `Not staged:`, unless a `Stopped:` or `Not written:` line names it, and stops nothing; a path staged before the run stays staged and out of every commit.
- R-IMPROVE_RESOLVE-14: `boss resolve` reads `harness check clean --target <epic folders of the source, or the story path>` in place of the Phase 1 guard: an `unsafe` line refuses the run, path lines refuse nothing, exit 5 stops it. A full run keeps its Phase 1 guard. Before the commit of every pass the same check is read the same way, in place of "exit 0 required": an `unsafe` line stops the run there, the passes before it committed.
- R-IMPROVE_RESOLVE-15: A failed step of a pass (bulker exit other than 0, an agent of the chain BLOCKED or NEEDS_CONTEXT once its relaunches are used, `harness check doc` exit 1 on a document of the chain) stops that pass: nothing committed for it, its changes left in the tree, none of its follow-ups launched when the chain failed, a `Stopped:` line; the next passes run. A full run has a single resolve pass: once stopped, it stops the run as today, motive 7 in atw and pmf. With the stop: `- Resolve stopped — carried: <key>, <key>` is appended to the `decisions-and-questions.md` of the epic, the keys whose answered entry has already left its document, design included; the relaunch reads it (R-IMPROVE_RESOLVE-04); what the agents of the pass returned and nobody completed is listed, `Not written: <document> — <epic> stopped — <event or command>`: each `Follow-up:` line, those that waited for this pass included, and each command of a `Designs:`, `Stories:`, `designman resolve:` or `epicman resolve:` line, the blocked one included. A stop from the last `bulker` on comes after the follow-ups: the documents they wrote stay in the tree and are named there too; a run stopped before a commit (R-IMPROVE_RESOLVE-14) ends the pass in hand the same way; each epic whose pass has not run gets `Stopped: <epic> — not run`, and each follow-up that waited for it `Not written: <document> — <epic> not run — <event>`.
- R-IMPROVE_RESOLVE-16: A follow-up owner BLOCKED, or a follow-up document failing `harness check doc`, leaves that document out of the commit, left in the tree and listed on `Not written:` with the cause; the pass commits the rest.
- R-IMPROVE_RESOLVE-17: A pass with no answer to write, no answered entry, no non-answer content, no waiting follow-up and no Vanadium document of its epic that differs from HEAD or is untracked launches no agent and makes no commit; a run that launched nobody and committed nothing, one without any pass included (R-IMPROVE_RESOLVE-01), reports `Resolve: nothing to resolve`.
- R-IMPROVE_RESOLVE-18: The chain of a pass, launched only on an answered entry: epic: `vanadium:epicman resolve <epic>` when the epic, a story or a brainstorm carries one, `: <slug>, …` when the run names several stories of the epic. A single story goes to epicman too, in place of storyman then `epicman update`: the pass also writes the index. storyman keeps `boss resolve <story>` and every step on one story outside the chain of an epic; story: `vanadium:storyman update <story> with brainstorm` when its brainstorm carries one, else `vanadium:storyman resolve <story>`; then `vanadium:epicman update <epic> : resolved <story>: <key>, <key>` when its `epicman resolve:` line names keys; then one designman per design: the command of epicman's `Designs:` line or of storyman's `designman resolve:`, `resolve` or `update` as written, and `vanadium:designman resolve <story>` for any other design that carries one. An `update` resolves the answered entries of its design too: never both.
- R-IMPROVE_RESOLVE-21: epicman, storyman and designman, in resolve and update modes, return one `Follow-up: <document path> : <key>: <event>` line per consequence of an answer on a document they may not write: a statement the answer makes false, or a line it requires (a To do line, a `dependsOn`, a decision). Never a suggestion. The line stands beside `Designs:`, `Stories:`, `designman resolve:` and `epicman resolve:`, which keep their meaning, and names only what none of them names. A line no answer causes reads `reservation of <agent>` in place of `<key>` (R-IMPROVE_RESOLVE-41).
- R-IMPROVE_RESOLVE-22: Boss launches the follow-ups of a pass after its chain, in rounds, until a round returns none it may launch: round 1: the `Follow-up:` lines and the `Stories:` commands the chain returned, and the command of an `untouched` line on an ACTIVE story linked outside the epic folder; round n+1: every `Follow-up:` line and every command round n returned, those of `Designs:`, `designman resolve:` and `epicman resolve:` included; the follow-ups of one epic in a round go to one `vanadium:epicman update <epic> : follow-ups` when they touch its epic file or several of its stories (decision of 2026-12-22, Ref: OQ-AGENT_ITER_FOUR-5), one story alone to `vanadium:storyman update`, each design to `vanadium:designman update`; a command is launched as written; in atw, `Mode: atw` opens each of these prompts, epicman's included (§Launching a sub-agent).
- R-IMPROVE_RESOLVE-23: A follow-up on an epic of the source whose pass is still to come waits for that pass and is launched in its round 1, in its commit. Any other follow-up goes in the commit of the pass that launched it, its epic committed earlier in the run or named by no answer.
- R-IMPROVE_RESOLVE-24: Not launched, listed on `Not written:` with its document and event: a follow-up on a story SUBMITTED, LANDED, DONE or `cancelled`, on a document under `__done/` or `__cancelled/`, on an epic stopped in the run, or on a document of its own ancestry (the document that held the entry, and the target of each follow-up that led to it).
- R-IMPROVE_RESOLVE-25: What an answer corrects is the rule linear-epicman delivered, in `story-rules.md` §Resolve and Mode 3 step 1 (R-LINEAR_EPICMAN-44): a criterion its entry puts in question, and, for an answer of a story or of its brainstorm, a structuring decision of its own epic, which gets a new dated decision. An answer that contradicts any other criterion or decision stays in its entry and is listed on `Not carried:` with the story and the criterion or the decision. One exception joins that rule: an entry, its `Answer:` included, that names the decision of another epic it overrules, by that epic's slug and the date of one of its structuring decisions, is resolved, and its agent returns a follow-up on that epic, whose epicman writes a new dated decision naming the one it replaces and for what scope, the old line kept as written.
- R-IMPROVE_RESOLVE-26: `vanadium:epicman update` never refuses a follow-up event as an implementation not yet validated; a decision it writes from one ends `Ref: <key>`. The event names the criterion or the decision it makes false; the agent that writes it corrects no other, and a line that contradicts another one is not written and is listed on `Not written:` with it.
- R-IMPROVE_RESOLVE-27: `follow-ups` is the only event of Mode 2 that writes stories: those its lines name, per `story-rules.md` and the story template, read then, each at exit 0 of §Check and its status rewritten in the epic. It ends on §Final message, its `Follow-up:` and `Reservations:` lines after `Stories:`.
- R-IMPROVE_RESOLVE-28: Outside a pass (Phases 3 to 6, §Decision protocol), a `Follow-up:` line on a story or a design the run advances, or on its epic file, is launched before the commit of its phase; any other goes to the Hand-offs, like a `Stories:` command outside the run. In pmf, only one on the epic file is launched, the others go to the report.
- R-IMPROVE_RESOLVE-31: `vanadium:epicman resolve <epic>`, after carrying the answers, applies §The index whole: a To do line per story folder that has none, a link and the status of each written story, the sub-bullets dropped once the line has its link or an answer settles them, a goal an answer makes false rewritten, a `not-ready` line without link per story an answer adds. A story file `harness check doc` refuses gets a line without link, its sub-bullets kept, and the report names it (R-LINEAR_EPICMAN-14); a link already there stays.
- R-IMPROVE_RESOLVE-32: A wait an answer decides is written by epicman in the `dependsOn` of the waiting story of its epic, or of the epic itself; the wait of another epic or of one of its stories is a follow-up. In Mode 3 and in the follow-ups event, a "blocked by" or a hand-off that names an ACTIVE story of the epic is written in that story, no longer named as `vanadium:storyman update`; Mode 1 and the other events of Mode 2 still name it.
- R-IMPROVE_RESOLVE-33: With no answered entry anywhere, Mode 3 writes nothing, the index included (`nothing to resolve`, R-LINEAR_EPICMAN-41). With one, a line of the index that already matches its story stays byte for byte.
- R-IMPROVE_RESOLVE-41: A reservation of an agent on what it wrote is sorted by `vanadium:relevant-oq`: `RLOQ` or `decide`, an entry of the document it concerns when the agent may write it, else, for tddman always, `Follow-up: <document path> : reservation of <agent>: <what>`, and the owner of that document writes the entry or the To do line; `nothing`, asserted or dropped.
- R-IMPROVE_RESOLVE-42: An agent that wrote an entry or a To do line for a reservation returns the `Reservations:` line; the report cites its keys and lines on the epic's `Resolved:` line.
- R-IMPROVE_RESOLVE-43: A final message that still carries a reservation as a sentence: boss sends it to the owner of the document it concerns, `update <document> : reservation of <agent>: <sentence>`, as a follow-up of the pass, or per R-IMPROVE_RESOLVE-28 outside one. This replaces the keyless `atw` register line of §Sub-agent contract.
- R-IMPROVE_RESOLVE-44: In atw, the status block (`Status:`, then `Concerns:` on DONE_WITH_CONCERNS) ends the final message of storyman, designman, bsman and tddman, as it does for epicman; the hand-back lines, and what a mode of storyman puts on its last line, come right before it.
- R-IMPROVE_RESOLVE-51: The final message of `boss resolve` is the header `boss [atw] resolve <name> — <branch>`; `Resolved:`, one line per committed pass; `Already resolved:`; in atw, `Decided by boss atw` as Phase 8; `Needs you:` with `Pending:` (each entry with an empty Answer in the documents the run wrote: key, file, head line, Proposition), `Not carried:`, `Not written:`, `Stopped:`, `Not staged:`. What a stopped pass or run left undone is on `Not written:`, each epic not reached on `Stopped: <epic> — not run` (R-IMPROVE_RESOLVE-15). Each block omitted when empty.
- R-IMPROVE_RESOLVE-52: No line names work the run could have written: `Not resolved: <key> — epic <x>, not the current epic: boss resolve <x>` and every owner command for a document the run may write go.
- R-IMPROVE_RESOLVE-53: In a full run and in `boss prepare`, the pass reports its `Resolved:`, `Already resolved:` and `Needs you:` lines under the header of that run, in place of the `Resolve:` line; in a full run the pending entries stay in the Phase 8 `RLOQs` block.
- R-IMPROVE_RESOLVE-54: In a pass, boss reads the message of epicman thus: a `Not carried:` line is copied; an `untouched` line on a story R-IMPROVE_RESOLVE-24 protects, a story `left out` and a story file left without link go to `Not written:` with their cause, and stop nothing. An entry storyman or designman names as not absorbed goes to `Not carried:`.
- R-IMPROVE_RESOLVE-61: The sentences that say the opposite are replaced, never kept beside the new rule: `agents/boss.md` §Input and §Commits: the single commit of the resolve; Phase 2: two epics refused "but for `<epics>` of `boss resolve`", a source too; `agents/boss.md` §Resolve: the order of the current epic (git before `Epic:`) and its refusal; "several epics: only the current epic is resolved"; "no epicman" for a story; the key "of another epic" of step 1; the storyman branch of step 4 on an epic target; "exit 0 required" before the commit; "A failed step … stops the run: no commit, no relaunch"; the report lines `Resolve:`, `Answers:` and `Not resolved:`; `agents/boss.md` §Story launches, in a pass: `Stories:` commands to the Hand-offs, `Not carried:` and `untouched` lines to the report, one story to storyman on an epic target; §Prepare ("steps 1 and 3 to 7", its `Resolve:` line), the `Resolve:` line of Phase 8, §pmf step 2 (`Follow-up:` beside `Designs:` and `Stories:`); `agents/epicman.md`: in §The seven modes, `story-rules.md` read only in Modes 3, 6 and 7; in §The index, "nothing else of that line", and, there and in §Facts and hand-offs, "by Modes 1 and 2", the follow-ups event apart; golden rule 2 and §Document access, stories written in Modes 3, 6 and 7 only; §Resolve policy, which gains the index and the `dependsOn`; the ATW line of epicman, storyman, bsman, designman and tddman: "A reservation that is not an entry: no `Concerns:` line, the reservation in one line of the body"; that of storyman, bsman, designman and tddman, "The final message starts with `Status:` … on line 1" and "line 2 is `Concerns:`"; `story-rules.md` §Resolve, "or another decision, cannot be absorbed", and `skills/open-question/SKILL.md` §Lifecycle, "it contradicts another decision": the exception of R-IMPROVE_RESOLVE-25.
- R-IMPROVE_RESOLVE-71: `evals/improve-resolve-replay/relay-2026-12-22.md` holds the 14 answers of 2026-12-22, one per line, `<question id> — <text>`, each text rebuilt from the dated decision ending `Ref: <key>` in 3ea7ef2, 7ca2bd8 or 6702b59.
- R-IMPROVE_RESOLVE-72: The replay tree is a disposable clone with the epics under `vanadium/features/`, where the installed agents look for them: on the parent of e93920d, one commit moves `features/` to `vanadium/features/`, then e93920d is cherry-picked, so that the last commit still touches the frontmatter epic alone. The files of 8538e0b, 41cc996, d075ed0, a92ffca and 8473ab7 are laid over uncommitted, moved the same way: the agent-cost and frontmatter epics modified; `rooftop.yaml` and the vanadium-rename, agent-iteration-4 and plugin-directory folders untracked. The plugin run is the installed one carrying this story, never the `agents/` of the clone.

### Acceptance Criteria

- AC-IMPROVE_RESOLVE-1 : Given the 14 answers of 2026-12-22 replayed from the story's fixture on a tree like that of run 1 (HEAD e93920d, the documents the main session committed between the runs laid over it uncommitted: the epic of agent-cost modified, the folders of agent-iteration-4 and plugin-directory untracked), When Nicolas runs `boss resolve relay` once, Then the three epics are resolved in that run, one after the other, and every item of "Left unwritten on 2026-12-22" is written.
- AC-IMPROVE_RESOLVE-2 : Given answers that change what an epic plans (a story to add, a story file now written, a sub-bullet an answer settles, a wait between stories or between epics), When the epic is resolved, Then its To do has a line per story to do, links each written story with its status, has lost the settled sub-bullets, and each wait the answers decide is written in the story or the epic that waits.
- AC-IMPROVE_RESOLVE-3 : Given an answer that changes another epic or one of its stories, named by the source or not, When the run ends, Then that document carries the change, written in the same run by its owner, or by epicman for several stories of an epic, and the report lists it among what was written; a change that implies another one on a third epic is written there too, and one that comes back to the document it started from is named, not written again.
- AC-IMPROVE_RESOLVE-4 : Given an agent of the run that returns a reservation on what it wrote, When the run ends, Then the reservation is an entry of the document it concerns or a To do line of its epic, and the report cites the key or the line.
- AC-IMPROVE_RESOLVE-5 : Given modified and uncommitted Vanadium documents in the epics the run resolves, When it runs, Then they stop nothing and are committed with the resolve, one commit per epic, `docs(<epic>): resolve answers`, made before the next epic starts; the changes an epic's answers make on other epics, already committed or not named by the source, go in that epic's commit; a modified file outside those epics is never staged, is named in the report and stops nothing; a file another session staged stays staged and out of the commits.
- AC-IMPROVE_RESOLVE-6 : Given a finished run, When Nicolas reads the report, Then it gives one line per epic written (its commit, the documents written outside the epics of the source, the keys of the reservations written), then what needs him: the pending questions with their Proposition, the answers that could not be carried and why, the stops, the modified files it did not stage; no item in it is work the run could have written.
- AC-IMPROVE_RESOLVE-7 : Given the business edge cases, When they are replayed, Then an answer whose epic is not found, or whose key is in no document or in several, is named and the others are carried ; an answer that names no epic goes to the epic the main session passes, whatever the last commit touched, else to the epic of the last commit, else it is named as not carried, and a source with no answer placed is refused and named ; an answer corrects a criterion its entry puts in question (the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key) ; an answer of a story or of its brainstorm that contradicts a structuring decision of its own epic is carried, and that epic gets a new dated decision ; an answer that contradicts any other criterion or decision stays in its entry, is named with the story and the criterion or the decision, and the rest goes on, unless its entry names the decision of another epic it overrules: the owner of that epic then writes a new dated decision naming the one it replaces and for what scope, the old line kept as written ; an agent BLOCKED on one epic leaves that epic uncommitted and named, none of its consequences written on other epics, the epics before it committed and the next ones resolved ; a change that falls on a story SUBMITTED or DONE, or under `__done/` or `__cancelled/`, leaves that document untouched and is named with its document ; `boss atw resolve <epic>` whose answers change another epic writes the change there and leaves the pending questions of that epic unanswered ; the same source run a second time writes nothing, makes no commit and reports its answers as already resolved.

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
  evals = package {
    #modified
  }
  session -> routine 'library'
  session -> agents 'library'
  session -> evals 'CLI'
  evals -> agents 'library'
  agents -> routine 'library'
  agents -> openQuestion 'library'
}
```

- library API of package `agents` in app `vanadium` — modified

Client code: Nicolas and the main session for boss; boss for epicman, storyman and designman.

```
boss [atw] resolve <integration-source>   <story> | <epic> | <epics> | <source>: one pass and one commit per epic, in one run
    epic of an answer    the <epic> of its question id <epic>/<…>#<key>, the source passed verbatim; else the Epic: line, else the last commit
    writes               the answers, the index of each epic, the follow-ups on other epics, a trace per reservation
    commit               docs(<epic>): resolve answers, then a paragraph Resolved: <key>, <key>; explicit paths only
    register             - Resolve stopped — carried: <key>, <key>   in decisions-and-questions.md of the epic of a stopped pass
    report               Resolved, Already resolved, Decided by boss atw, Needs you
epicman resolve <epic> [: <slug>, …]      also applies §The index whole and writes the waits in dependsOn
epicman update <epic> : follow-ups        one <document> : <key>: <event> per line; the only event of Mode 2 that writes stories
storyman update <story path> : follow-up <key>: <event>
designman update <story> : follow-up <key>: <event>
hand-back lines
    Follow-up: <document path> : <key>: <event>                  epicman, storyman, designman
    Follow-up: <document path> : reservation of <agent>: <what>  the same, bsman and tddman
    Reservations: <key | To do "<line head>">, …                 an agent that wrote an entry or a To do line for a reservation
    Status: and Concerns:                                        end the message in atw
```

- library API of package `skills/routine` in app `vanadium` — modified: `SKILL.md` asks for the question ids with the content of a source; `references/story-rules.md` §Resolve carries an entry that names the decision of another epic it overrules
- library API of package `skills/open-question` in app `vanadium` — modified: the same exception in §Lifecycle
- CLI API of package `evals` in app `vanadium` — modified: `improve-resolve-replay`

Client code: Nicolas.

```
evals/improve-resolve-replay/tree.sh <new directory>   builds the tree of 2026-12-22 in a disposable clone, prints the prompt to paste
evals/improve-resolve-replay/check.sh <tree>           one line per item, ok or missing; exit 0 when nothing is missing
```

## Decisions

- 2026-12-22 — one resolve commit per epic, made before the next epic starts. Why: an epic BLOCKED leaves those before it committed. Ref: OQ-IMPROVE_RESOLVE-1
- 2026-12-22 — one scope for every form of the integration source, every epic its answers name or change. Why: two scopes would leave the same follow-ups unwritten. Ref: OQ-IMPROVE_RESOLVE-3
- 2026-12-22 — an answer replaces another epic's decision only when its entry names that decision, by a new dated decision, the old line kept; any other contradiction stays in its entry. Why: decision lines stay append-only. Ref: Gap-IMPROVE_RESOLVE-5
- 2026-12-22 — boss reads the epic of an answer in its relay id, the source passed verbatim by the main session. Why: the relay already writes that id. Ref: OQ-IMPROVE_RESOLVE-6
- 2026-12-22 — a follow-up on a document modified before the run commits it whole, marked `(modified before the run)` in the report. Why: a file cannot be split by path. Ref: Gap-IMPROVE_RESOLVE-10
- 2027-01-01 — the delivery adds to the first design the `Resolved:` paragraph of the commit, the `Resolve stopped — carried:` line of the register, and the naming of what a stopped pass leaves undone. Why: the history lookup alone missed answers, and a second run would have written again.
- 2027-01-01 — a `git commit` refused by git during a pass is not in the list of failed steps of R-IMPROVE_RESOLVE-15. Why: no case met so far.
- 2027-01-01 — submitted with checkbot green, AC-IMPROVE_RESOLVE-1 not verified live; AC-IMPROVE_RESOLVE-2 to AC-IMPROVE_RESOLVE-7 are checked as method text and, for the lookups and the commit command, in real git repositories. Why: the replay needs the installed plugin and Nicolas runs it: `evals/improve-resolve-replay/tree.sh <new directory>`, the prompt it prints, then `check.sh <tree>`.

## Documentation updates

- changed §resolve, the command grammar, the run report and §prepare in `docs/boss.md`
- changed `epicman resolve`, `epicman update`, §Open questions and the Definition of Done in `docs/agents.md`
- changed the paragraph on `boss resolve` and the folder tree in `README.md`
- changed `resolve`, `integration source`, `current epic` and `prepare`, and created `follow-up`, in `skills/routine/references/ubiquitous-language.md`
- changed the paragraph on `boss resolve` in `skills/routine/SKILL.md`

## Dependencies

- linear-epicman, which rewrote the same resolve chain of boss and epicman: submitted on 2027-01-01 (commit 99213c9) — lifted. This story is coded on its names, and AC-IMPROVE_RESOLVE-7 follows its rule on the answers that correct a criterion. Ref: Gap-LINEAR_EPICMAN-6
- vanadium-rename, which went first and is merged (epic decision of 2026-12-27) — lifted. It no longer waits for this story.

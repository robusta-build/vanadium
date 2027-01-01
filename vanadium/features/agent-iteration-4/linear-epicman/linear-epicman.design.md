---
feature: linear-epicman
infix: LINEAR_EPICMAN
status: IMPLEMENTED
statusDate: '2027-01-01'
commit: '99213c9'
sources: '[story](linear-epicman.story.md), [brainstorm](linear-epicman.brainstorm.md), [epic](../agent-iteration-4.epic.md)'
---

# Design: epicman writes, updates and resolves the stories of its epic in one context

Status note: validated by boss atw

## Goal

epicman gains two requests, `<epic> : stories` and `update <epic> with brainstorms`, and its `resolve` now carries the answers of the epic, of its stories and of their brainstorms. The writing rules of a story leave `agents/storyman.md` for one reference, `story-rules.md`, read by both agents. boss, bulkman and the routine launch one epicman where they launched one storyman per story, and a pending RLOQ of the epic holds the stories that cite it. Everything is text of `agents/`, `skills/` and `references/`; module `go` changes in its tests only. Why: [story](linear-epicman.story.md).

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
  references = package {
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
  agents -> references 'library'
}
```

Read only, unchanged: the CLI API of module `go` (`vanadium harness check doc`, `vanadium harness check resolved`, `vanadium bulker`) and the audit journal.

- library API of package `agents` in app `vanadium` — modified

Client code: the main session for all of them, boss for epicman and storyman, storyman submit for `epicman update`.

Requests of epicman, Modes 1 to 5 keeping their numbers:

```
vanadium:epicman <epic>                                          Mode 1   the epic alone, no story
vanadium:epicman update <epic> : <event>                         Mode 2   as light as today
vanadium:epicman resolve <epic> [: <slug>, …]                    Mode 3   the epic, its stories, their brainstorms; no limit
vanadium:epicman done <epic> | cancel <epic>                     Modes 4, 5   unchanged
vanadium:epicman <epic> : stories [<slug>, …]                    Mode 6   the stories without a finished file, at most 8
vanadium:epicman update <epic> with brainstorms [: <slug>, …]    Mode 7   the brainstorms into their stories, at most 8
    avec brainstorms       same meaning
    <key> answered: <text> optional prompt lines of Mode 3, one per key
    tools                  today's list and Agent(vanadium:storyman)
```

Final message of Modes 3, 6 and 7, each line after the stories omitted when empty:

```
epicman billing : stories
- invoices: written, ready
- quotes: written, not-ready — pending OQ-BILLING-4
- taxes: finished, ready
- refunds: updated — shares its number with invoices — dropped AC-REFUNDS-5
- exports: left out — <cause>
- archives: untouched — SUBMITTED — <fact>
Not carried: OQ-BILLING-2 — refunds — contradicts AC-REFUNDS-3
Designs: vanadium:designman update refunds : the number is shared with invoices
Stories: vanadium:storyman update payments : <fact>
Left for another run: payouts, payments
Pending: OQ-BILLING-4 (epic) — quotes
Status: DONE_WITH_CONCERNS                    atw only, the last lines of the message
Concerns: OQ-BILLING-4, Gap-INVOICES-2        keys of the epic and of its stories
```

```
<story line> ::= - <slug>: <written | finished | updated | resolved | untouched | left out>[, <index status>][ — <why>][ — dropped <AC key>, …]
<designs>    ::= vanadium:designman resolve <slug> | vanadium:designman update <slug> : <what changed>, separated by ` ; `
```

Errors, nothing written:

```
epicman refused: no epic <name>: vanadium:epicman <name> creates it.          Modes 3, 6, 7
epicman refused: one epic per run: <epic>, then <epic>.
nothing to write | nothing to carry | nothing to resolve                      not an error: DONE in atw
```

storyman:

```
vanadium:storyman resolve <story> [epic entries: <key>, …]       same call, same output; an answer against a criterion
                                                                 follows R-LINEAR_EPICMAN-44
vanadium:storyman resolve <epic>                                 writes nothing, launches nothing, one line:
    storyman works on one story: vanadium:epicman resolve <epic>
```

Launches of boss, per step:

```
Phase 3    two stories or more without a finished file     vanadium:epicman <epic> : stories [<slug>, …]
           one                                             vanadium:storyman <slug> : <line text and its sub-bullets>
           answers of two stories or more, or of the epic  vanadium:epicman resolve <epic> [: <slug>, …]
Phase 4    step 3, two stories or more                     vanadium:epicman update <epic> with brainstorms [: <slug>, …]
           step 3, one                                     vanadium:storyman update <story path> with brainstorm
Phase 5    step 0, exit 1                                  the call of Phase 4 step 3 again, on the stories that fail
§Resolve   1 answers → 2 empty entries → 3 grep → 4 epicman resolve <epic> | storyman resolve <story>
           → 5 designman, per design → 6 bulker <epic folder> --if-exists → 7 commit
```

Client code, boss in atw:

```ts
Agent({ subagent_type: 'vanadium:epicman', prompt: `Mode: atw
vanadium:epicman billing : stories invoices, quotes, refunds` });
```

- library API of package `skills/routine` in app `vanadium` — modified

Client code: the main session for `SKILL.md`; storyman and epicman for `story-rules.md`; every agent for the two other references.

```
references/story-rules.md        new, seven sections, cited by name
    §Hierarchy        boss → epicman → storyman → bsman, tddman, docman, reviewbot: who commands, not who must launch
    §Writing          from storyman.md: golden rules 1, 5 and 6, Concision goal, Formatting, Discovery of the project context,
                      Acceptance Criteria, Boundaries, Ticket, Dependencies, Documentation updates, file path, slug and infix,
                      template and language series, a wide change proposed as a new story
    §Open questions   sort, `decide` entries signed by the agent that writes, a pending question of the epic, a shared doubt
    §Brainstorm       from `with brainstorm`: criteria and edge cases carried, entries moved, trace lines; its answers per §Resolve
    §Resolve          from "resolve a story" and Resolve policy: answers carried, the criteria an answer corrects, an answer the body
                      cannot absorb, READY to ACTIVE, the bulk never an input
    §Resolved key     from storyman.md: who writes `resolved`, when, by which Edit
    §Check            from storyman.md: `harness check doc` on each story written, `--dropped`
references/document-access.md    the redefinition of a Resolve policy binds every agent that resolves that genre
references/frontmatter.md        §Read and write: `resolved` is written by the agent that carries the answers, storyman or epicman
SKILL.md                         one story to storyman, several stories of an epic to one epicman
```

- library API of package `skills/open-question` in app `vanadium` — modified: §Rules and §Lifecycle name the agent that carries a brainstorm (storyman for one story, epicman for an epic) and the move of a shared question from a story to its epic; §The key says that question keeps its key, whatever its Infix; §Lifecycle says which criteria an answer corrects (R-LINEAR_EPICMAN-91)
- library API of package `references` in app `vanadium` — modified: `storyman/story.template.md` names its two readers and no longer storyman as the only writer of `resolved`; `designman/bulk.md` names `vanadium:epicman resolve <epic>` after a bulk resolve
- CLI API of package `evals` in app `vanadium` — modified

Client code: Nicolas at the terminal, through `claude plugin eval`.

```
evals/epicman-resolve-carries-everywhere/prompt.md, graders/*.md    new, regex graders, the format of storyman-update-moves-pending-oq
```

## Technical Constraints

- The API is the text of the method files, read by Claude Code at each launch: a rule holds only when no sentence of `agents/`, `skills/` and `references/` says the opposite (R-LINEAR_EPICMAN-91).
- `${CLAUDE_PLUGIN_ROOT}` is filled in the body of an agent, never in a file read with Read. `story-rules.md` keeps the token, as the other references do, and the root comes from the `Paths:` paragraph of the agent that reads it.
- Hook `atwStatus` (`go/internal/hook/status.go`) accepts an atw hand-back only when the status block is at its end: `Status:` last, or `Status: DONE_WITH_CONCERNS` followed by `Concerns:`. It already binds epicman, which has no such rule today.
- The injected routine is limited to 10,000 characters (`contextCap`, `go/internal/hook/hook.go`). With a plugin path of 120 characters and the largest levels table, about 410 are left: `SKILL.md` may not grow by more.
- The audit journal reads the target of a call on the first word after the agent and its verb (`readCall`, `go/internal/hook/audit.go`). `<epic> : stories` reads verb `create`, target `<epic>`; a new verb before the epic would lose the target.
- The `Agent(vanadium:storyman)` form of `tools` is the one of `agents/boss.md`; the body of epicman states the same limit in a sentence.

## Requirements

### Requests — `agents/epicman.md`

- R-LINEAR_EPICMAN-01: `vanadium:epicman <epic>` creates the epic or puts it back in shape and writes no story; stories are written by Modes 6 and 7, and resolved by Mode 3.
- R-LINEAR_EPICMAN-02: Slugs narrow a request to the stories named; any other story stays byte for byte. A slug without To do line is `left out`.
- R-LINEAR_EPICMAN-03: One epic per run. A request naming two epics, or Modes 3, 6 and 7 on an epic without file, writes nothing and gives the accepted form.
- R-LINEAR_EPICMAN-04: epicman may launch `vanadium:storyman`, one at a time, and no other agent; no step asks for it. `done` and `cancel` still return their `Launch:` line.
- R-LINEAR_EPICMAN-05: epicman reads `story-rules.md` and the story template only when the run writes the content of a story: Modes 6 and 7, and Mode 3 once a story has an answer to carry.

### Writing the stories — Mode 6

- R-LINEAR_EPICMAN-11: Without slugs, the run takes the To do lines without link. A named story already linked is taken only when `harness check doc` refuses its file; otherwise its line reads `untouched — already written`.
- R-LINEAR_EPICMAN-12: A story file the epic does not link yet is checked and finished before any new story is written. Then each story comes after those it waits for (the `dependsOn` of a story, the sub-bullets of its line, the Structuring decisions), otherwise in To do order. A cycle, or a wait on another epic, changes nothing: a wait concerns the code.
- R-LINEAR_EPICMAN-13: One story at a time, to the end: the file written per `story-rules.md` from its line and sub-bullets, §Check at exit 0, then its To do line with link, goal and status, the sub-bullets removed. The link is the mark of a finished story.
- R-LINEAR_EPICMAN-14: No mode of epicman links a story file that `harness check doc` refuses: the line keeps no link and the report names it.
- R-LINEAR_EPICMAN-15: Modes 6 and 7 stop at 8 stories written, finished or carried; a story only corrected by R-LINEAR_EPICMAN-21 does not count. `Left for another run:` names the rest, and the caller launches the same request on these slugs once the first run has ended.
- R-LINEAR_EPICMAN-16: A story that cannot be written is `left out` with its cause, gets no link, and the next one starts.

### What one story teaches the others

- R-LINEAR_EPICMAN-21: A fact met on one story that changes the criteria, the Boundaries or the dependencies of another ACTIVE story of the request is written in both during the run, and §Check runs again on the corrected file. Without slugs, the request covers every ACTIVE story of the epic, those of earlier runs included.
- R-LINEAR_EPICMAN-22: The concerned story is not written when the request left it out (a `Stories:` line, `vanadium:storyman update <slug> : <fact>`) or when it is SUBMITTED, LANDED, DONE or archived (an `untouched` line with the fact).
- R-LINEAR_EPICMAN-23: A corrected story that has a design gives `vanadium:designman update <slug> : <what changed>` on the `Designs:` line. epicman never writes a design.
- R-LINEAR_EPICMAN-24: A doubt two stories or more share is one entry of the epic; the stories follow its Proposition and cite its key. A pending entry of a story found shared later moves to the epic as is, its key unchanged, and that story cites the key. Only a question born in the epic takes the epic's Infix.
- R-LINEAR_EPICMAN-25: A criterion written on the Proposition of a pending entry, of its story or of the epic, cites the key of that entry. A pending key is cited bare; `Ref: <key>` (`Réf : <key>`) marks a carried answer and nothing else. Once the answer is carried the bare key goes, replaced by `Ref: <key>` when the entry is the epic's.
- R-LINEAR_EPICMAN-26: A story touched by a question still pending in the epic is written on its Proposition and cites its key; `Pending:` names the question and the stories.

### Carrying the brainstorms — Mode 7

- R-LINEAR_EPICMAN-31: Without slugs, the run takes the ACTIVE stories whose brainstorm still holds an entry, or for which `harness check resolved` exits 1. Each is carried per `story-rules.md` §Brainstorm, checked, and its status rewritten in the epic before the next.
- R-LINEAR_EPICMAN-32: An answer that changes a block of the story's Boundaries or contradicts a structuring decision is also written in the epic by epicman in the same run: a dated decision ending `Ref: <key>`, and the Boundaries sketch. boss launches no `update <epic> : resolved …` after it.

### Resolving — Mode 3

- R-LINEAR_EPICMAN-41: In one run, without limit, Mode 3 carries the answered entries of the epic, of its ACTIVE stories (a READY one reads ACTIVE; `__done/`, `__cancelled/` and `__future/` excluded) and of their brainstorms. A brainstorm that holds an answered entry is carried whole per §Brainstorm, as `storyman resolve <epic>` does today. Pending entries stay. With no answered entry anywhere, nothing is written.
- R-LINEAR_EPICMAN-42: An entry of the epic concerns a story when its question, Proposition or Answer holds the slug, or when the story cites its key; a story that holds `Ref: <key>` already carries it.
- R-LINEAR_EPICMAN-43: epicman reads every ACTIVE story an epic answer concerns before it writes any. All can absorb it: each carries it with `Ref: <key>`, then the entry becomes a dated structuring decision and leaves the epic. One cannot: no story carries it, the entry stays, and `Not carried:` gives the key, the story and the criterion.
- R-LINEAR_EPICMAN-44: An answer corrects a criterion its entry puts in question: the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key. An answer that contradicts any other criterion, or another decision, stays in its entry and is named with the story and the criterion or the decision. An entry of a brainstorm left so moves into the story as is, its Answer included, with its trace line. One rule for both agents, whether the entry comes from the story, its brainstorm or the epic, stated in `story-rules.md` §Resolve alone; the sentences it replaces are in R-LINEAR_EPICMAN-91.
- R-LINEAR_EPICMAN-45: A SUBMITTED, LANDED or DONE story an epic answer concerns is not touched and does not hold the entry: the ACTIVE ones carry it, the epic keeps the dated decision, and the other has an `untouched` line.
- R-LINEAR_EPICMAN-46: With slugs, Mode 3 carries the answers of the named stories and the epic answers that concern them. An epic answer that also concerns an ACTIVE story left out stays in the epic, answered, until a run carries it there; the report names that story.
- R-LINEAR_EPICMAN-47: `Designs:` gives `vanadium:designman resolve <slug>` for a design that holds an answered entry, and `vanadium:designman update <slug> : <key>: <what changed>` for a design DRAFT or APPROVED whose story had a criterion or a Boundary changed by an answer.
- R-LINEAR_EPICMAN-48: A prompt line `<key> answered: <text>` is carried like a filled `Answer:` of that key.
- R-LINEAR_EPICMAN-49: Modes 1 and 2 still resolve the epic's own entries, but for an answer that concerns an ACTIVE story: it stays, and the report names `vanadium:epicman resolve <epic>`.

### Index, atw, access — `agents/epicman.md`

- R-LINEAR_EPICMAN-51: In §The index, a line reads `not-ready` when its story, brainstorm or design carries a pending RLOQ, or cites the key of a pending RLOQ of the epic (the key followed by no other digit).
- R-LINEAR_EPICMAN-52: `## ATW mode`, as in storyman, applied when line 1 is `Mode: atw`: the status block ends the message. DONE with a story left out keeps its line; DONE_WITH_CONCERNS lists the `Rloq: true` keys the run wrote or moved, in the epic and in its stories; NEEDS_CONTEXT for a refusal; BLOCKED when no story of the request could be written.
- R-LINEAR_EPICMAN-53: `## Document access` gains, under `Edits:`, `story` (its content in Modes 3, 6 and 7, its status keys in `done` and `cancel`) and `brainstorm` (an entry moved into the story replaced by its trace line); golden rule 2 says the same. storyman stays the only owner of the story.
- R-LINEAR_EPICMAN-54: `## Resolve policy` keeps the epic's rule and sends to `story-rules.md` §Resolve for a story, or to the project's `storyman §Resolve policy` when its CLAUDE.md redefines it.

### storyman — `agents/storyman.md`

- R-LINEAR_EPICMAN-61: storyman keeps its modes, its ATW section, `submit`, `done`, `cancel`, the reopening, the `Fix:` line, the `epic entries:` argument, its output lines and the two exceptions of its golden rule 4. The rules listed under `story-rules.md` leave it; `## Resolve policy` keeps its title and points to §Resolve.
- R-LINEAR_EPICMAN-62: storyman reads `story-rules.md` in create, update and resolve; `submit` reads its §Check alone; `done` and `cancel` do not read it.
- R-LINEAR_EPICMAN-63: On a whole epic, storyman writes nothing, launches nothing and names the epicman command: `resolve <epic>`, `update <epic> with brainstorms`, `<epic> : stories`. In atw, NEEDS_CONTEXT. "Resolve an epic" and its launch of one storyman per story are removed.

### References and routine

- R-LINEAR_EPICMAN-71: A writing rule of a story is stated in `story-rules.md` or in the template, in neither agent; a story written by either follows the same template, keys, entries and check, the signature `lgtm (<agent>)` aside.
- R-LINEAR_EPICMAN-72: In `document-access.md`, the redefinition of an owner's `Resolve policy` binds every agent that resolves a document of that genre; a redefinition of `Document access` still holds for the named agent alone.
- R-LINEAR_EPICMAN-73: `SKILL.md` says: one story goes to storyman; several stories of an epic, to write, update or resolve, go to one epicman, never to several storymen; a report with `Left for another run:` is followed by the next epicman once the first has ended; after a bulk, `vanadium:epicman resolve <epic>`. §Agents keeps true that `epicman done` returns its bot call although epicman now has Agent.
- R-LINEAR_EPICMAN-74: `bulkman resolve <epic>` ends on one epic line, `vanadium:epicman resolve <epic>`, as soon as a story or a brainstorm received an answer, in place of the follow-ups of the stories, the brainstorms and the epic; the designs' follow-ups stay. The report of `bulker` does not change.

### boss — `agents/boss.md`

- R-LINEAR_EPICMAN-81: One launch rule, stated once and cited by the phases: two stories or more of an epic to write, update or resolve go to one epicman, one story or a story without epic to storyman. Slugs are passed when the request names stories, or when the step concerns only some. The brainstorms of a run start once all its stories are written; bsman and designman stay one per story, in parallel.
- R-LINEAR_EPICMAN-82: The launches of Phases 3, 4 and 5 and the chain of §Resolve are those of the Boundaries. Answers by key in the request that touch several stories go as `<key> answered:` lines of one `vanadium:epicman resolve <epic>`. §Prepare runs steps 1 and 3 to 7 of the chain.
- R-LINEAR_EPICMAN-83: boss reads epicman's message line by line: a story `left out` is BLOCKED, that story alone; `Left for another run:` launches the next epicman before any sort, outside the bound of two relaunches, counted for epicman per phase and per epic; each `Designs:` command is launched before the design of that story goes on; a `Stories:` line on a story outside the run goes to the Hand-offs.
- R-LINEAR_EPICMAN-84: A pending RLOQ of a story is one its story, brainstorm or design carries, or one of its epic that one of them cites. Defined once in the rloq rule, read by Phase 5 step 4 and Phase 6: outside atw, that story stops at design DRAFT, before the code. The `RLOQs` block lists such an epic entry once, with its stories.
- R-LINEAR_EPICMAN-85: boss reads the new entries of the epic after each epicman run. Outside atw it writes no Answer there, and the pending RLOQs go to the report. In atw, §Decision protocol rules them before the first agent of the stories and after each epicman run; signed ones go through one `vanadium:epicman resolve <epic>`, which replaces the two launches of today.
- R-LINEAR_EPICMAN-86: `Mode: atw` opens every prompt of boss to epicman, in atw and in pmf; epicman leaves the list of agents that never get it.
- R-LINEAR_EPICMAN-87: In pmf, boss asks epicman neither for stories nor for brainstorms; the resolve that opens the run is the one of the other modes.
- R-LINEAR_EPICMAN-88: The commits of Phases 3 and 4 stage the epic file with the stories. Before each, `harness check doc` runs on each story epicman wrote, with the `dropped` keys of its line.
- R-LINEAR_EPICMAN-89: The `Resolve:` report line names the agents launched, in order: `Resolve: epicman, designman integration — Source: <name> — commit <sha>`, or `storyman` for a single story, in §Resolve, §Prepare and Phase 8.

### Texts that say the opposite

- R-LINEAR_EPICMAN-91: The sentences that launch or name one storyman per story of an epic are replaced in the files the story lists, never kept beside the new rule, in boss: the opening rule on documents in parallel, §Pipeline Overview (steps 3 to 6 and the line on parallel steps), §Input (`with brainstorms`), Phase 2 (answers before advancing a story), Phases 3 to 6, §Resolve, §Prepare, §ATW instructions, §pmf. §Fix run does not change. The user documentation follows the story's Documentation updates, written by docman at submit.
  The sentences that each state half of R-LINEAR_EPICMAN-44 are replaced too, none moved as is:
  - `agents/storyman.md` §update, "an answer contrary to an AC corrects that AC": removed, §Brainstorm sends to §Resolve for the answers;
  - `agents/storyman.md` §resolve a story, "it contradicts an AC or another decision": replaced by R-LINEAR_EPICMAN-44; the line before it, "You fix the AC or the Boundary that the decision makes false", moves to §Resolve, the Boundary as today, the AC only when R-LINEAR_EPICMAN-44 lets the answer correct it;
  - `skills/open-question/SKILL.md` §Lifecycle, the same parenthesis: "it contradicts another decision, or a criterion its entry does not put in question".

### How each requirement is checked

Existing Go tests, unchanged:

- `TestTheRoutineLeavesRoomForTheLargestLevelsTable` (`internal/hook`): R-73 stays under the limit of the injection.
- `TestEveryAgentDeclaresItsDocumentAccess` and `TestNoGenreIsOwnedTwice` (`internal/harness`): R-53, R-54, and the `## Resolve policy` title of R-61.
- The tests of `harness check doc` and `harness check resolved` cover the commands R-13, R-14 and R-31 rely on, not their use by an agent.

Worth writing, test files only:

- `TestTheStoryRulesHaveOneSource`, in `internal/harness/agents_access_test.go`, red before the move: `story-rules.md` holds its seven sections; `storyman.md` and `epicman.md` each cite it; `storyman.md` holds none of the section titles that moved, nor `corrects that AC`, nor `contradicts an AC`; `skills/open-question/SKILL.md` does not hold `contradicts an AC`; no file of `agents/`, `skills/` and `references/` but `storyman.md` holds `storyman resolve <epic>`. Covers R-61, R-71 and the sweep of R-91.
- Two rows of `TestAuditCallReadsVerbAndTarget` (`internal/hook`): `epicman e-1 : stories login` reads `create`, `e-1`; `epicman update e-1 with brainstorms` reads `update`, `e-1`. They pass at once and keep AC-LINEAR_EPICMAN-4 readable in the journal.
- Eval `epicman-resolve-carries-everywhere`: an epic with one answer that sets its Proposition aside, names one ACTIVE story and a SUBMITTED one, and whose key is cited by a criterion of a second ACTIVE story; a second answer that contradicts a criterion its entry does not put in question; one pending entry. Graders on the files: `Ref: <key>` in the two ACTIVE stories, the criterion that cited the key corrected, the SUBMITTED story unchanged, the dated decision in the epic, the contradicting and pending entries still there. Covers R-41 to R-45.

The eval `storyman-update-moves-pending-oq` must still pass once its rules have moved (R-61, R-71). Evals cost quota: Nicolas runs them, no agent does.

Replays by hand, on a scratch copy of a project, the journal on (`audit: true`). The implementation does not run them and says so in its report:

- Four lines to write, one waiting for the next, one doubt shared by two, a fact of the third that makes a criterion of the first false; then the same with slugs; then a run cut after two stories (R-01 to R-32, AC-LINEAR_EPICMAN-1 and 2).
- Nine lines to write (R-15).
- `boss atw <epic> until brainstorm`, `boss <epic>` with a pending RLOQ in the epic, a pmf run (R-81 to R-89, AC-LINEAR_EPICMAN-4).
- A new session asked for three stories (R-73, AC-LINEAR_EPICMAN-5).
- One To do line given to each agent, the two files compared; a project that redefines `storyman §Resolve policy` (R-71, R-72, AC-LINEAR_EPICMAN-6).

Read at review, no test: R-02 to R-05, R-46 to R-49, R-51, R-52, R-62, R-63, R-74. Short ids above stand for `R-LINEAR_EPICMAN-<n>`.

## Acceptance Criteria

- AC-LINEAR_EPICMAN-1 : Given an epic with several stories to write, whose questions Nicolas has answered, When he asks epicman for its stories, all of them or some by name, Then a single agent has worked, each story comes after those it has to wait for and otherwise in the order of To do, each file is complete and checked before the next one starts, the epic links each story with its status, and the stories not named stay untouched. The epicman that creates an epic, or puts one back in shape, writes no story. Ref: OQ-AGENT_ITER_FOUR-3
- AC-LINEAR_EPICMAN-2 : Given a problem met on one story that also concerns another story of the epic, When the run ends, Then both take it into account, the one already written included, and the report names the design to update when that one is already designed, or the story itself when the request left it out ; a doubt they share is asked once, in the epic, the stories citing its key ; while that question waits for Nicolas, each story citing it reads `not-ready` in the epic, and boss outside atw stops it at design DRAFT, before the code.
- AC-LINEAR_EPICMAN-3 : Given answers filled in an epic, in several of its stories and in their brainstorms, When Nicolas asks epicman to resolve the epic, Then a single agent carries them all, an answer of the epic reaching each story it names, and each story that cites its key, before it leaves the epic ; pending entries stay ; the report has one line per story and names the designs to resolve.
- AC-LINEAR_EPICMAN-4 : Given `boss <epic>`, in rloq or in atw, with several stories to write, update or resolve, When it runs, Then its journal shows one epicman for each step that writes several stories (creation, brainstorms, answers), and storyman only at submit or for a step that concerns a single story ; in atw the epicman ends on the status and the keys boss has to decide, as storyman does.
- AC-LINEAR_EPICMAN-5 : Given a new session, When Nicolas asks for several stories of an epic, Then the session launches one epicman and no storyman, and the routine is still injected whole at session start.
- AC-LINEAR_EPICMAN-6 : Given a story written by epicman and another by storyman, When they are compared, Then they follow the same template, keys, entries and checks, the signature aside, and a writing rule changed in its single place holds for both.
- AC-LINEAR_EPICMAN-7 : Given the business edge cases, When they are replayed, Then a run that writes stories or carries brainstorms stops at 8 stories, its report names the rest and the caller launches another epicman after the first, while a resolve carries every answer of the epic in one run ; a run cut short leaves complete each story the epic links, and the next one first checks and finishes a story file the epic does not link yet, then writes only the missing ones ; a story that cannot be written is named and does not stop the others ; a story touched by a question still pending in the epic is written on its Proposition and cites its key, and the report names the question ; an answer corrects a criterion its entry puts in question (the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key), while an answer that contradicts any other criterion stays in its entry and is named with the story and the criterion, and when it is an answer of the epic no other story carries it ; a story SUBMITTED or DONE is not touched, and an answer of the epic that names one and an ACTIVE story is carried in the ACTIVE one and kept in the epic as a dated decision, the report naming the other ; a project that redefines how stories are resolved is obeyed by epicman too ; in pmf, epicman creates no story and carries no new brainstorm, and the resolve that opens the run still carries the answers of existing stories.

Edge cases to test:

- An answer of the epic that sets its Proposition aside, while a criterion was written on that Proposition and cites the key: the criterion is corrected, not reported as contradicted.
- An answer of the epic that concerns three stories and contradicts a criterion of one, which its entry does not put in question: no story changes, the entry stays.
- An answer of a brainstorm that contradicts a criterion its entry does not put in question: the criterion stays, the entry moves into the story with its Answer and is named.
- An answer of the epic that names an ACTIVE story and a SUBMITTED one.
- A story that cites the key of an epic question without being named in it.
- `resolve <epic> : <slug>` with an epic answer that also concerns a story left out: carried in the named one, still in the epic, then carried in the other by the next whole resolve, once in each.
- `epicman update <epic>` at submit while an answer of the epic waits for an ACTIVE story: the delivery is logged, the answer stays.
- A question of a story written in an earlier run, shared by a story of this run: it moves to the epic under the key of its story.
- A run cut between the story file and its line in the epic, then `epicman <epic>` before the next `: stories`.
- Nine stories to write, a tenth already written and corrected by the run.
- A story with a DRAFT design whose criterion an answer changes: the design to update is named.
- A wait cycle between two stories of To do, and a wait on a story of another epic.
- An epic where a single story has a brainstorm to carry: storyman, not epicman.

## Dependencies

- Depends on: none.
- Blocks: improve-resolve, coded right after on these names. Kept as its design uses them: `vanadium:epicman resolve <epic>` and its content, epicman's right to write the stories of its epic, its status block in atw, `storyman resolve <epic>` writing nothing, steps 1 and 2 of the chain of §Resolve, the titles Mode 2, Mode 3, §The index and §Facts and hand-offs.
- To change there, by `vanadium:designman update improve-resolve : linear-epicman design`:
  - the chain launches the designman command epicman's `Designs:` line names, `resolve` or `update`, no longer `resolve` alone (R-IMPROVE_RESOLVE-11, signatures of boss);
  - `Mode: atw` opens the prompts to epicman too, follow-ups included (R-IMPROVE_RESOLVE-22, client code);
  - epicman has the ATW line on reservations to replace, with storyman, bsman, designman and tddman; "Nothing else is written" is no longer in Mode 3 (R-IMPROVE_RESOLVE-61);
  - an answer corrects a criterion its entry puts in question (R-LINEAR_EPICMAN-44), where R-IMPROVE_RESOLVE-25 leaves in place every answer that contradicts a criterion; AC-IMPROVE_RESOLVE-7 says the same and is corrected first, by `vanadium:storyman update improve-resolve`;
  - its `Follow-up:` line stands beside `Designs:` and `Stories:`, or replaces them: its design says which;
  - the routine measures 8,490 characters with a path of 120, not 9,754, and about 410 are left with the levels table;
  - its Dependencies: this design exists, and vanadium-rename no longer waits for it.

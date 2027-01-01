---
feature: linear-epicman
infix: LINEAR_EPICMAN
status: SUBMITTED
statusDate: '2027-01-01'
commit: '99213c9'
resolved: '2027-01-01'
---

# Story : Epicman writes the stories of its epic itself, one after the other

## Story

As Nicolas, I want epicman to do storyman's work for the stories of its epic, one after the other in a single context, so that the same sources are not read again for each story, and each story benefits from what the previous ones taught.

## Context & goal

Every story of an epic had its own storyman, launched in parallel and starting from nothing: on 2026-12-21, four storymen on the four stories of one epic used about 587,000 tokens, after about 153,000 for the epicman that wrote the epic. One epicman now writes, updates and resolves the stories of its epic, answers of the brainstorms included; storyman keeps a story without epic, any single story, `submit`, `done` and `cancel`. The writing rules of a story live in one reference read by both, and storyman remains the owner of the story document.

## Delivered

### Requirements

- R-LINEAR_EPICMAN-01: `vanadium:epicman <epic>` creates the epic or puts it back in shape and writes no story; stories are written by Modes 6 and 7, and resolved by Mode 3.
- R-LINEAR_EPICMAN-02: Slugs narrow a request to the stories named; any other story stays byte for byte. A slug without To do line is `left out`.
- R-LINEAR_EPICMAN-03: One epic per run. A request naming two epics, or Modes 3, 6 and 7 on an epic without file, writes nothing and gives the accepted form.
- R-LINEAR_EPICMAN-04: epicman may launch `vanadium:storyman`, one at a time, and no other agent; no step asks for it. `done` and `cancel` still return their `Launch:` line.
- R-LINEAR_EPICMAN-05: epicman reads `story-rules.md` and the story template only when the run writes the content of a story: Modes 6 and 7, and Mode 3 once a story has an answer to carry.
- R-LINEAR_EPICMAN-11: Without slugs, the run takes the To do lines without link. A named story already linked is taken only when `harness check doc` refuses its file; otherwise its line reads `untouched — already written`.
- R-LINEAR_EPICMAN-12: A story file the epic does not link yet is checked and finished before any new story is written. Then each story comes after those it waits for (the `dependsOn` of a story, the sub-bullets of its line, the Structuring decisions), otherwise in To do order. A cycle, or a wait on another epic, changes nothing: a wait concerns the code.
- R-LINEAR_EPICMAN-13: One story at a time, to the end: the file written per `story-rules.md` from its line and sub-bullets, §Check at exit 0, then its To do line with link, goal and status, the sub-bullets removed. The link is the mark of a finished story.
- R-LINEAR_EPICMAN-14: No mode of epicman links a story file that `harness check doc` refuses: the line keeps no link and the report names it.
- R-LINEAR_EPICMAN-15: Modes 6 and 7 stop at 8 stories written, finished or carried; a story only corrected by R-LINEAR_EPICMAN-21 does not count. `Left for another run:` names the rest, and the caller launches the same request on these slugs once the first run has ended.
- R-LINEAR_EPICMAN-16: A story that cannot be written is `left out` with its cause, gets no link, and the next one starts.
- R-LINEAR_EPICMAN-21: A fact met on one story that changes the criteria, the Boundaries or the dependencies of another ACTIVE story of the request is written in both during the run, and §Check runs again on the corrected file. Without slugs, the request covers every ACTIVE story of the epic, those of earlier runs included.
- R-LINEAR_EPICMAN-22: The concerned story is not written when the request left it out (a `Stories:` line, `vanadium:storyman update <slug> : <fact>`) or when it is SUBMITTED, LANDED, DONE or archived (an `untouched` line with the fact).
- R-LINEAR_EPICMAN-23: A corrected story that has a design gives `vanadium:designman update <slug> : <what changed>` on the `Designs:` line. epicman never writes a design.
- R-LINEAR_EPICMAN-24: A doubt two stories or more share is one entry of the epic; the stories follow its Proposition and cite its key. A pending entry of a story found shared later moves to the epic as is, its key unchanged, and that story cites the key. Only a question born in the epic takes the epic's Infix.
- R-LINEAR_EPICMAN-25: A criterion written on the Proposition of a pending entry, of its story or of the epic, cites the key of that entry. A pending key is cited bare; `Ref: <key>` (`Réf : <key>`) marks a carried answer and nothing else. Once the answer is carried the bare key goes, replaced by `Ref: <key>` when the entry is the epic's.
- R-LINEAR_EPICMAN-26: A story touched by a question still pending in the epic is written on its Proposition and cites its key; `Pending:` names the question and the stories.
- R-LINEAR_EPICMAN-31: Without slugs, the run takes the ACTIVE stories whose brainstorm still holds an entry, or for which `harness check resolved` exits 1. Each is carried per `story-rules.md` §Brainstorm, checked, and its status rewritten in the epic before the next.
- R-LINEAR_EPICMAN-32: An answer that changes a block of the story's Boundaries or contradicts a structuring decision is also written in the epic by epicman in the same run: a dated decision ending `Ref: <key>`, and the Boundaries sketch. boss launches no `update <epic> : resolved …` after it.
- R-LINEAR_EPICMAN-41: In one run, without limit, Mode 3 carries the answered entries of the epic, of its ACTIVE stories (a READY one reads ACTIVE; `__done/`, `__cancelled/` and `__future/` excluded) and of their brainstorms. A brainstorm that holds an answered entry is carried whole per §Brainstorm, as `storyman resolve <epic>` does today. Pending entries stay. With no answered entry anywhere, nothing is written.
- R-LINEAR_EPICMAN-42: An entry of the epic concerns a story when its question, Proposition or Answer holds the slug, or when the story cites its key; a story that holds `Ref: <key>` already carries it.
- R-LINEAR_EPICMAN-43: epicman reads every ACTIVE story an epic answer concerns before it writes any. All can absorb it: each carries it with `Ref: <key>`, then the entry becomes a dated structuring decision and leaves the epic. One cannot: no story carries it, the entry stays, and `Not carried:` gives the key, the story and the criterion.
- R-LINEAR_EPICMAN-44: An answer corrects a criterion its entry puts in question: the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key. An answer that contradicts any other criterion, or another decision, stays in its entry and is named with the story and the criterion or the decision. An entry of a brainstorm left so moves into the story as is, its Answer included, with its trace line. One rule for both agents, whether the entry comes from the story, its brainstorm or the epic, stated in `story-rules.md` §Resolve alone; the sentences it replaces are in R-LINEAR_EPICMAN-91.
- R-LINEAR_EPICMAN-45: A SUBMITTED, LANDED or DONE story an epic answer concerns is not touched and does not hold the entry: the ACTIVE ones carry it, the epic keeps the dated decision, and the other has an `untouched` line.
- R-LINEAR_EPICMAN-46: With slugs, Mode 3 carries the answers of the named stories and the epic answers that concern them. An epic answer that also concerns an ACTIVE story left out stays in the epic, answered, until a run carries it there; the report names that story.
- R-LINEAR_EPICMAN-47: `Designs:` gives `vanadium:designman resolve <slug>` for a design that holds an answered entry, and `vanadium:designman update <slug> : <key>: <what changed>` for a design DRAFT or APPROVED whose story had a criterion or a Boundary changed by an answer.
- R-LINEAR_EPICMAN-48: A prompt line `<key> answered: <text>` is carried like a filled `Answer:` of that key.
- R-LINEAR_EPICMAN-49: Modes 1 and 2 still resolve the epic's own entries, but for an answer that concerns an ACTIVE story: it stays, and the report names `vanadium:epicman resolve <epic>`.
- R-LINEAR_EPICMAN-51: In §The index, a line reads `not-ready` when its story, brainstorm or design carries a pending RLOQ, or cites the key of a pending RLOQ of the epic (the key followed by no other digit).
- R-LINEAR_EPICMAN-52: `## ATW mode`, as in storyman, applied when line 1 is `Mode: atw`: the status block ends the message. DONE with a story left out keeps its line; DONE_WITH_CONCERNS lists the `Rloq: true` keys the run wrote or moved, in the epic and in its stories; NEEDS_CONTEXT for a refusal; BLOCKED when no story of the request could be written.
- R-LINEAR_EPICMAN-53: `## Document access` gains, under `Edits:`, `story` (its content in Modes 3, 6 and 7, its status keys in `done` and `cancel`) and `brainstorm` (an entry moved into the story replaced by its trace line); golden rule 2 says the same. storyman stays the only owner of the story.
- R-LINEAR_EPICMAN-54: `## Resolve policy` keeps the epic's rule and sends to `story-rules.md` §Resolve for a story, or to the project's `storyman §Resolve policy` when its CLAUDE.md redefines it.
- R-LINEAR_EPICMAN-61: storyman keeps its modes, its ATW section, `submit`, `done`, `cancel`, the reopening, the `Fix:` line, the `epic entries:` argument, its output lines and the two exceptions of its golden rule 4. The rules listed under `story-rules.md` leave it; `## Resolve policy` keeps its title and points to §Resolve.
- R-LINEAR_EPICMAN-62: storyman reads `story-rules.md` in create, update and resolve; `submit` reads its §Check alone; `done` and `cancel` do not read it.
- R-LINEAR_EPICMAN-63: On a whole epic, storyman writes nothing, launches nothing and names the epicman command: `resolve <epic>`, `update <epic> with brainstorms`, `<epic> : stories`. In atw, NEEDS_CONTEXT. "Resolve an epic" and its launch of one storyman per story are removed.
- R-LINEAR_EPICMAN-71: A writing rule of a story is stated in `story-rules.md` or in the template, in neither agent; a story written by either follows the same template, keys, entries and check, the signature `lgtm (<agent>)` aside.
- R-LINEAR_EPICMAN-72: In `document-access.md`, the redefinition of an owner's `Resolve policy` binds every agent that resolves a document of that genre; a redefinition of `Document access` still holds for the named agent alone.
- R-LINEAR_EPICMAN-73: `SKILL.md` says: one story goes to storyman; several stories of an epic, to write, update or resolve, go to one epicman, never to several storymen; a report with `Left for another run:` is followed by the next epicman once the first has ended; after a bulk, `vanadium:epicman resolve <epic>`. §Agents keeps true that `epicman done` returns its bot call although epicman now has Agent.
- R-LINEAR_EPICMAN-74: `bulkman resolve <epic>` ends on one epic line, `vanadium:epicman resolve <epic>`, as soon as a story or a brainstorm received an answer, in place of the follow-ups of the stories, the brainstorms and the epic; the designs' follow-ups stay. The report of `bulker` does not change.
- R-LINEAR_EPICMAN-81: One launch rule, stated once and cited by the phases: two stories or more of an epic to write, update or resolve go to one epicman, one story or a story without epic to storyman. Slugs are passed when the request names stories, or when the step concerns only some. The brainstorms of a run start once all its stories are written; bsman and designman stay one per story, in parallel.
- R-LINEAR_EPICMAN-82: The launches of Phases 3, 4 and 5 and the chain of §Resolve are those of the Boundaries. Answers by key in the request that touch several stories go as `<key> answered:` lines of one `vanadium:epicman resolve <epic>`. §Prepare runs steps 1 and 3 to 7 of the chain.
- R-LINEAR_EPICMAN-83: boss reads epicman's message line by line: a story `left out` is BLOCKED, that story alone; `Left for another run:` launches the next epicman before any sort, outside the bound of two relaunches, counted for epicman per phase and per epic; each `Designs:` command is launched before the design of that story goes on; a `Stories:` line on a story outside the run goes to the Hand-offs.
- R-LINEAR_EPICMAN-84: A pending RLOQ of a story is one its story, brainstorm or design carries, or one of its epic that one of them cites. Defined once in the rloq rule, read by Phase 5 step 4 and Phase 6: outside atw, that story stops at design DRAFT, before the code. The `RLOQs` block lists such an epic entry once, with its stories.
- R-LINEAR_EPICMAN-85: boss reads the new entries of the epic after each epicman run. Outside atw it writes no Answer there, and the pending RLOQs go to the report. In atw, §Decision protocol rules them before the first agent of the stories and after each epicman run; signed ones go through one `vanadium:epicman resolve <epic>`, which replaces the two launches of today.
- R-LINEAR_EPICMAN-86: `Mode: atw` opens every prompt of boss to epicman, in atw and in pmf; epicman leaves the list of agents that never get it.
- R-LINEAR_EPICMAN-87: In pmf, boss asks epicman neither for stories nor for brainstorms; the resolve that opens the run is the one of the other modes.
- R-LINEAR_EPICMAN-88: The commits of Phases 3 and 4 stage the epic file with the stories. Before each, `harness check doc` runs on each story epicman wrote, with the `dropped` keys of its line.
- R-LINEAR_EPICMAN-89: The `Resolve:` report line names the agents launched, in order: `Resolve: epicman, designman integration — Source: <name> — commit <sha>`, or `storyman` for a single story, in §Resolve, §Prepare and Phase 8.
- R-LINEAR_EPICMAN-91: The sentences that launch or name one storyman per story of an epic are replaced in the files the story lists, never kept beside the new rule, in boss: the opening rule on documents in parallel, §Pipeline Overview (steps 3 to 6 and the line on parallel steps), §Input (`with brainstorms`), Phase 2 (answers before advancing a story), Phases 3 to 6, §Resolve, §Prepare, §ATW instructions, §pmf. §Fix run does not change. The user documentation follows the story's Documentation updates, written by docman at submit.

### Acceptance Criteria

- AC-LINEAR_EPICMAN-1 : Given an epic with several stories to write, whose questions Nicolas has answered, When he asks epicman for its stories, all of them or some by name, Then a single agent has worked, each story comes after those it has to wait for and otherwise in the order of To do, each file is complete and checked before the next one starts, the epic links each story with its status, and the stories not named stay untouched. The epicman that creates an epic, or puts one back in shape, writes no story. Ref: OQ-AGENT_ITER_FOUR-3
- AC-LINEAR_EPICMAN-2 : Given a problem met on one story that also concerns another story of the epic, When the run ends, Then both take it into account, the one already written included, and the report names the design to update when that one is already designed, or the story itself when the request left it out ; a doubt they share is asked once, in the epic, the stories citing its key ; while that question waits for Nicolas, each story citing it reads `not-ready` in the epic, and boss outside atw stops it at design DRAFT, before the code.
- AC-LINEAR_EPICMAN-3 : Given answers filled in an epic, in several of its stories and in their brainstorms, When Nicolas asks epicman to resolve the epic, Then a single agent carries them all, an answer of the epic reaching each story it names, and each story that cites its key, before it leaves the epic ; pending entries stay ; the report has one line per story and names the designs to resolve.
- AC-LINEAR_EPICMAN-4 : Given `boss <epic>`, in rloq or in atw, with several stories to write, update or resolve, When it runs, Then its journal shows one epicman for each step that writes several stories (creation, brainstorms, answers), and storyman only at submit or for a step that concerns a single story ; in atw the epicman ends on the status and the keys boss has to decide, as storyman does.
- AC-LINEAR_EPICMAN-5 : Given a new session, When Nicolas asks for several stories of an epic, Then the session launches one epicman and no storyman, and the routine is still injected whole at session start.
- AC-LINEAR_EPICMAN-6 : Given a story written by epicman and another by storyman, When they are compared, Then they follow the same template, keys, entries and checks, the signature aside, and a writing rule changed in its single place holds for both.
- AC-LINEAR_EPICMAN-7 : Given the business edge cases, When they are replayed, Then a run that writes stories or carries brainstorms stops at 8 stories, its report names the rest and the caller launches another epicman after the first, while a resolve carries every answer of the epic in one run ; a run cut short leaves complete each story the epic links, and the next one first checks and finishes a story file the epic does not link yet, then writes only the missing ones ; a story that cannot be written is named and does not stop the others ; a story touched by a question still pending in the epic is written on its Proposition and cites its key, and the report names the question ; an answer corrects a criterion its entry puts in question (the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key), while an answer that contradicts any other criterion stays in its entry and is named with the story and the criterion, and when it is an answer of the epic no other story carries it ; a story SUBMITTED or DONE is not touched, and an answer of the epic that names one and an ACTIVE story is carried in the ACTIVE one and kept in the epic as a dated decision, the report naming the other ; a project that redefines how stories are resolved is obeyed by epicman too ; in pmf, epicman creates no story and carries no new brainstorm, and the resolve that opens the run still carries the answers of existing stories.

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

- library API of package `agents` in app `vanadium` — modified

Client code: the main session, and boss for epicman and storyman.

```
vanadium:epicman <epic>                                          Mode 1   the epic alone, no story
vanadium:epicman update <epic> : <event>                         Mode 2   unchanged
vanadium:epicman resolve <epic> [: <slug>, …]                    Mode 3   the epic, its stories, their brainstorms; no limit
vanadium:epicman done <epic> | cancel <epic>                     Modes 4, 5   unchanged
vanadium:epicman <epic> : stories [<slug>, …]                    Mode 6   the stories without a finished file, at most 8
vanadium:epicman update <epic> with brainstorms [: <slug>, …]    Mode 7   the brainstorms into their stories, at most 8
    <key> answered: <text>   optional prompt lines of Mode 3, one per key
    report                   one line per story, then Not carried, Designs, Stories, Left for another run, Pending
    atw                      the lines Status: and Concerns: end the message
vanadium:storyman resolve <epic>                                 writes nothing, names `vanadium:epicman resolve <epic>`
vanadium:bulkman resolve <epic>                                  its epic line names `vanadium:epicman resolve <epic>`
```

- library API of package `skills/routine` in app `vanadium` — modified

Client code: the main session for `SKILL.md`; storyman and epicman for `story-rules.md`; every agent for the two other references.

```
SKILL.md                         one story to storyman, several stories of an epic to one epicman
references/story-rules.md        new: §Hierarchy, §Writing, §Open questions, §Brainstorm, §Resolve, §Resolved key, §Check
references/document-access.md    the redefinition of a Resolve policy binds every agent that resolves that genre
references/frontmatter.md        `resolved` is written by the agent that carries the answers, storyman or epicman
```

- library API of package `skills/open-question` in app `vanadium` — modified: the agent that carries a brainstorm, the move of a shared question from a story to its epic, the criteria an answer corrects
- library API of package `references` in app `vanadium` — modified: `storyman/story.template.md` names its two readers, `designman/bulk.md` names `vanadium:epicman resolve <epic>`
- CLI API of package `evals` in app `vanadium` — modified: `epicman-resolve-carries-everywhere`

## Decisions

- 2026-12-22 — bsman and designman stay one per story, in parallel. Why: a design reads more code than a story, and a bsman that starts fresh challenges better. Ref: OQ-AGENT_ITER_FOUR-4
- 2027-01-01 — an answer corrects a criterion its entry puts in question, a criterion written on that entry's Proposition included; an answer that contradicts any other criterion stays in its entry and is named. Why: a story written on a Proposition always contradicts another answer. Ref: Gap-LINEAR_EPICMAN-6
- 2027-01-01 — an answer of a story or of its brainstorm that contradicts a structuring decision of the epic is carried into the story, and the epic gets a new dated decision; for that case, this replaces "or another decision, stays in its entry" of R-LINEAR_EPICMAN-44. Why: R-LINEAR_EPICMAN-32 and R-LINEAR_EPICMAN-44 said two things, and the code follows R-LINEAR_EPICMAN-32.
- 2027-01-01 — submitted with checkbot green, the evals and the replays by hand listed in the design not run. Why: evals cost quota and Nicolas runs them; the replays need a scratch project with the journal on.

## Documentation updates

- changed §epicman, §storyman, §bulkman and §Open questions in `docs/agents.md`
- changed §rloq, §Pipeline, §resolve, §Report and §pmf in `docs/boss.md`
- changed the paragraph on `bulkman` and the agent list in `README.md`
- changed the verbs create, update and resolve, and `Mode: atw`, in `skills/routine/references/ubiquitous-language.md`
- changed §Changes in `docs/optimization/history.md`
- change the commands, the launches of storyman and the atw paragraph in `vanadium.archi.md` — why: `storyman resolve <epic>` launches nobody any more, epicman has an atw mode, and the line on the launches names archiman, which no longer exists

## Dependencies

- vanadium-rename, which went first and is merged (epic decision of 2026-12-27) — lifted.
- improve-resolve waits for this story and is coded right after, on the names set here; what it has to change is listed in §Dependencies of the design.

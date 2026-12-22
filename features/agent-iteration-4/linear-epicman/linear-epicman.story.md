---
feature: linear-epicman
infix: LINEAR_EPICMAN
status: ACTIVE
---

# Story : Epicman writes the stories of its epic itself, one after the other

## Story

As Nicolas, I want epicman to do storyman's work for the stories of its epic, one after the other in a single context, so that the same sources are not read again for each story, and each story benefits from what the previous ones taught.

## Context & goal

Today every story of an epic gets its own storyman, launched in parallel by the main session, by boss or by `storyman resolve <epic>`. Each one starts from nothing and reads the epic, the routine and the code again. None knows what the others found: a doubt they share is asked several times, or settled in two different ways.

Starting point, measured on 2026-12-21: four storymen in parallel on the four stories of one epic used about 587,000 tokens, after about 153,000 for the epicman that wrote the epic.

The time won by the parallel launch does not matter to Nicolas. What counts is fewer agents starting from nothing, and more precise stories.

## Who does what

- epicman: creates, updates and resolves the stories of its epic, answers of the brainstorms included, and keeps their lines in the epic up to date in the same run.
- storyman: a story without epic, any single story, `submit`, `done` and `cancel`. Called on a whole epic, it writes nothing and names the epicman command.
- boss: one epicman wherever it launches one storyman per story today: creation, brainstorms carried into the stories, answers.
- main session: the stories of an epic go to one epicman, never to several storymen.
- One reference holds the writing rules of a story, read by both agents. It also states the hierarchy boss → epicman → storyman → bsman, tddman, docman, reviewbot: who commands, not who must launch. Epicman may launch a storyman, which it cannot do today, but never needs to, and never several at once.

Unchanged: storyman remains the owner of the story document, epicman receives the right to write it. The brainstorm and design steps are not touched, whatever the answer to OQ-AGENT_ITER_FOUR-4 of the epic.

Texts that say the opposite today, besides the documentation below:

- `agents/epicman.md`: golden rules, document access, resolve
- `agents/storyman.md`: `resolve <epic>`
- `agents/boss.md`: documents advancing in parallel, Phases 3 and 4, §Resolve, §Decision protocol, and epicman launched without the atw line
- `agents/bulkman.md` and `references/designman/bulk.md`: the command proposed after a bulk is resolved
- `skills/compound-routine/SKILL.md`: 98 characters are left before nothing is injected at session start, so the rule replaces text

## Acceptance Criteria

- AC-LINEAR_EPICMAN-1 : Given an epic with several stories to write, When epicman writes them, in the run that creates the epic or on a later request (OQ-AGENT_ITER_FOUR-3), Then a single agent has worked, each story comes after those it depends on and otherwise in the order of To do, each file is complete and checked before the next one starts, and the epic links each story with its status.
- AC-LINEAR_EPICMAN-2 : Given a problem met on one story that also concerns another story of the epic, When the run ends, Then both take it into account, the one already written included, and a doubt they share is asked once, in the epic, the stories citing its key.
- AC-LINEAR_EPICMAN-3 : Given answers filled in an epic, in several of its stories and in their brainstorms, When Nicolas asks epicman to resolve the epic, Then a single agent carries them all, an answer of the epic reaching each story it names before it leaves the epic ; pending entries stay ; the report has one line per story and names the designs to resolve.
- AC-LINEAR_EPICMAN-4 : Given `boss <epic>`, in rloq or in atw, with several stories to write, update or resolve, When it runs, Then its journal shows one epicman for them and no storyman, and in atw the epicman ends on the status and the keys boss has to decide, as storyman does.
- AC-LINEAR_EPICMAN-5 : Given a new session, When Nicolas asks for several stories of an epic, Then the session launches one epicman and no storyman, and the routine is still injected whole at session start.
- AC-LINEAR_EPICMAN-6 : Given a story written by epicman and another by storyman, When they are compared, Then they follow the same template, keys, entries and checks, and a writing rule changed in its single place holds for both.
- AC-LINEAR_EPICMAN-7 : Given the business edge cases, When they are replayed, Then beyond 8 stories the report names the rest and the caller launches another epicman after the first ; a run cut short leaves complete stories, and the next one writes only the missing ones ; a story that cannot be written is named and does not stop the others ; an answer that contradicts a criterion stays in place and is named ; a story SUBMITTED or DONE is not touched ; a project that redefines how stories are resolved is obeyed by epicman too ; in pmf, epicman writes no story.

## Boundaries

Command and file names are sketches, set by designman.

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  session = external 'main session'
  routine = package 'skills/compound-routine' {
    #modified
  }
  agents = package {
    #modified
  }
  session -> routine 'library'
  session -> agents 'library'
  agents -> routine 'library'
}
```

- library API of package `agents` in app `rbc` — modified

Client code: the main session, and boss for epicman and storyman.

```
epicman <epic>                           writes the epic, then its stories without a file, at most 8 per run
                                         (same run or later request: OQ-AGENT_ITER_FOUR-3)
epicman update <epic> with brainstorms   carries the brainstorms of its stories into them
epicman resolve <epic>                   carries the answers of the epic, of its stories and of their brainstorms
    report: one line per story written, resolved or left out; designs to resolve; stories left for another run
    atw:    Status: and Concerns: lines, keys of all its stories
storyman <story> | update | resolve <story> | submit | done | cancel    unchanged
storyman resolve <epic>                  writes nothing, names `epicman resolve <epic>`
```

- library API of package `skills/compound-routine` in app `rbc` — modified

Client code: the main session for the routine, epicman and storyman for the reference.

```
SKILL.md                    the stories of an epic go to one epicman, one after the other
references/story-rules.md   new: how a story is written and resolved, and the hierarchy of the agents
```

## Open Questions & Gaps

- Gap-LINEAR_EPICMAN-1: The decision of 2026-12-17 lets one epicman take several epics, boss refuses two epics in a run: one epic per epicman, or several?
- Proposition: one epic per run. Several epics are several epicmen, one after the other.
- Rationale: the saving comes from the sources the stories share, and two epics share few; a run already stops at 8 stories. Against it: two epics that rewrite the same files would gain from a single reader.
- Rloq: true
- Answer:

## Documentation updates

- change §epicman, §storyman and §bulkman in `docs/agents.md` — why: who writes and resolves the stories of an epic
- change §Pipeline and §resolve in `docs/boss.md` — why: the stories are no longer written in parallel, and the resolve chain loses its storyman step for an epic
- change the paragraph on `bulkman` in `README.md` — why: it sends to `storyman resolve <epic>`
- change the verbs create and resolve in `skills/compound-routine/references/ubiquitous-language.md` — why: epicman creates and resolves stories too
- change the commands and the launches of storyman in `rb-compound.archi.md` — why: `storyman resolve <epic>` launches nobody any more
- change §Changes in `docs/optimization/history.md` — why: the measured windows are cut on the dated changes; the starting point of 2026-12-21 goes with it

## Dependencies

- None to start, on the Proposition of Gap-AGENT_ITER_FOUR-1. Answered the other way, the story takes `dependsOn: cost-baseline`.

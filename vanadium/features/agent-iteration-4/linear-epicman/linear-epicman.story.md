---
feature: linear-epicman
infix: LINEAR_EPICMAN
status: ACTIVE
resolved: '2027-01-01'
---

# Story : Epicman writes the stories of its epic itself, one after the other

## Story

As Nicolas, I want epicman to do storyman's work for the stories of its epic, one after the other in a single context, so that the same sources are not read again for each story, and each story benefits from what the previous ones taught.

## Context & goal

Today every story of an epic gets its own storyman, launched in parallel by the main session, by boss or by `storyman resolve <epic>`. Each one starts from nothing and reads the epic, the routine and the code again. None knows what the others found: a doubt they share is asked several times, or settled in two different ways.

Starting point, measured on 2026-12-21: four storymen in parallel on the four stories of one epic used about 587,000 tokens, after about 153,000 for the epicman that wrote the epic.

The time won by the parallel launch does not matter to Nicolas. What counts is fewer agents starting from nothing, and more precise stories.

## Who does what

- epicman: creates, updates and resolves the stories of its epic, answers of the brainstorms included, and keeps their lines in the epic up to date in the same run. Writing the stories is a request of its own: `epicman <epic>` alone creates the epic or puts it back in shape. One epic per run: several epics are several epicmen, one after the other.
- storyman: a story without epic, any single story, `submit`, `done` and `cancel`. Called on a whole epic, it writes nothing and names the epicman command.
- boss: one epicman wherever it launches one storyman per story today: creation, brainstorms carried into the stories, answers. The brainstorms start once all the stories are written. In a resolve, that epicman comes before designman and replaces both storyman and the last epicman.
- main session: the stories of an epic go to one epicman, never to several storymen.
- A story that cites a pending RLOQ of its epic is treated as if it carried it.
- One reference holds the writing rules of a story, read by both agents, and only when they write the content of a story. It also states the hierarchy boss → epicman → storyman → bsman, tddman, docman, reviewbot: who commands, not who must launch. Epicman may launch a storyman, which it cannot do today, but never needs to, and never several at once.

Unchanged: storyman remains the owner of the story document, epicman receives the right to write it. The brainstorm and design steps are not touched: one bsman and one designman per story, in parallel, as today. Ref: OQ-AGENT_ITER_FOUR-4

Left to improve-resolve: several epics in one resolve, the To do lines, sub-bullets and `dependsOn` an answer changes, its consequences on other epics.

Texts that say the opposite today, besides the documentation below:

- `agents/epicman.md`: golden rules, document access, resolve, and §The index, which reads no RLOQ of the epic
- `agents/storyman.md`: `resolve <epic>`
- `agents/boss.md`: the opening rule on documents in parallel, §Pipeline Overview, Phases 3 and 4, Phase 5 step 0, which relaunches storyman, the RLOQ stops of Phases 5 and 6, which read none of the epic, §Resolve, the report lines of §Resolve and §Prepare, §Decision protocol, §Mandatory updates, and §Launching a sub-agent, where epicman never gets the atw line. §Fix run calls storyman on one story at a time and does not change.
- `agents/bulkman.md` and `references/designman/bulk.md`: the command proposed after a bulk is resolved
- `skills/routine/SKILL.md`: `storyman resolve <epic>` after a bulk. The rule may be added: a Go test of `go/internal/hook` fails when the routine and the largest levels table pass the limit of the injection.
- `skills/routine/references/document-access.md`: a redefinition of storyman holds for that agent alone
- `skills/open-question/SKILL.md` §Lifecycle: only storyman carries a brainstorm
- `references/storyman/story.template.md` and `skills/routine/references/frontmatter.md`: storyman alone writes the `resolved` key, and alone reads the template

## Acceptance Criteria

- AC-LINEAR_EPICMAN-1 : Given an epic with several stories to write, whose questions Nicolas has answered, When he asks epicman for its stories, all of them or some by name, Then a single agent has worked, each story comes after those it has to wait for and otherwise in the order of To do, each file is complete and checked before the next one starts, the epic links each story with its status, and the stories not named stay untouched. The epicman that creates an epic, or puts one back in shape, writes no story. Ref: OQ-AGENT_ITER_FOUR-3
- AC-LINEAR_EPICMAN-2 : Given a problem met on one story that also concerns another story of the epic, When the run ends, Then both take it into account, the one already written included, and the report names the design to update when that one is already designed, or the story itself when the request left it out ; a doubt they share is asked once, in the epic, the stories citing its key ; while that question waits for Nicolas, each story citing it reads `not-ready` in the epic, and boss outside atw stops it at design DRAFT, before the code.
- AC-LINEAR_EPICMAN-3 : Given answers filled in an epic, in several of its stories and in their brainstorms, When Nicolas asks epicman to resolve the epic, Then a single agent carries them all, an answer of the epic reaching each story it names, and each story that cites its key, before it leaves the epic ; pending entries stay ; the report has one line per story and names the designs to resolve.
- AC-LINEAR_EPICMAN-4 : Given `boss <epic>`, in rloq or in atw, with several stories to write, update or resolve, When it runs, Then its journal shows one epicman for each step that writes several stories (creation, brainstorms, answers), and storyman only at submit or for a step that concerns a single story ; in atw the epicman ends on the status and the keys boss has to decide, as storyman does.
- AC-LINEAR_EPICMAN-5 : Given a new session, When Nicolas asks for several stories of an epic, Then the session launches one epicman and no storyman, and the routine is still injected whole at session start.
- AC-LINEAR_EPICMAN-6 : Given a story written by epicman and another by storyman, When they are compared, Then they follow the same template, keys, entries and checks, the signature aside, and a writing rule changed in its single place holds for both.
- AC-LINEAR_EPICMAN-7 : Given the business edge cases, When they are replayed, Then a run that writes stories or carries brainstorms stops at 8 stories, its report names the rest and the caller launches another epicman after the first, while a resolve carries every answer of the epic in one run ; a run cut short leaves complete each story the epic links, and the next one first checks and finishes a story file the epic does not link yet, then writes only the missing ones ; a story that cannot be written is named and does not stop the others ; a story touched by a question still pending in the epic is written on its Proposition and cites its key, and the report names the question ; an answer corrects a criterion its entry puts in question (the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key), while an answer that contradicts any other criterion stays in its entry and is named with the story and the criterion, and when it is an answer of the epic no other story carries it ; a story SUBMITTED or DONE is not touched, and an answer of the epic that names one and an ACTIVE story is carried in the ACTIVE one and kept in the epic as a dated decision, the report naming the other ; a project that redefines how stories are resolved is obeyed by epicman too ; in pmf, epicman creates no story and carries no new brainstorm, and the resolve that opens the run still carries the answers of existing stories.

## Boundaries

Command and file names are sketches, set by designman.

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  session = external 'Nicolas, main session'
  routine = package 'skills/routine' {
    #modified
  }
  agents = package {
    #modified
  }
  storyTemplate = package 'references/storyman' {
    #modified
  }
  session -> routine 'library'
  session -> agents 'library'
  agents -> routine 'library'
  agents -> storyTemplate 'library'
}
```

- library API of package `agents` in app `vanadium` — modified

Client code: the main session, and boss for epicman and storyman.

```
epicman <epic>                                          creates the epic or puts it back in shape, writes no story (OQ-AGENT_ITER_FOUR-3)
epicman <epic> : stories [<slug>, …]                    new: writes the stories without a file, at most 8 per run
epicman update <epic> with brainstorms [: <slug>, …]    new: carries the brainstorms into their stories, at most 8 per run
epicman resolve <epic> [: <slug>, …]                    modified: carries the answers of the epic, of its stories and of their brainstorms, all in one run
epicman update <epic> : <event> | done | cancel         unchanged
    slugs    narrow the run to the stories named
    report   one line per story written, resolved or left out, and why; designs to resolve or update; stories left for another run
    atw      Status: and Concerns: lines, keys of the epic and of its stories
    index    a story that cites a pending RLOQ of its epic reads not-ready
storyman resolve <epic>                                 modified: writes nothing, names `epicman resolve <epic>`
storyman <story> | update | resolve <story> | submit | done | cancel    unchanged
bulkman resolve <epic>                                  modified: its epic line names `epicman resolve <epic>`
```

epicman may launch storyman and no other agent.

- library API of package `skills/routine` in app `vanadium` — modified

Client code: the main session for the routine, epicman and storyman for the writing rules, every agent for the document access.

```
SKILL.md                         one story goes to storyman, several stories of an epic to one epicman
references/story-rules.md        new: how a story is written and resolved, and the hierarchy of the agents
references/document-access.md    modified: an agent that writes a story follows the redefinition of its owner
references/frontmatter.md        modified: epicman writes the `resolved` key too
```

- library API of package `references/storyman` in app `vanadium` — modified

Client code: storyman, and now epicman.

```
story.template.md    same template, two readers
```

## Documentation updates

- change §epicman, §storyman and §bulkman in `docs/agents.md` — why: who writes and resolves the stories of an epic
- change §rloq, §Pipeline and §resolve in `docs/boss.md` — why: a pending RLOQ of the epic stops the stories citing it, the stories are no longer written in parallel, and the resolve chain loses its storyman step for an epic
- change the paragraph on `bulkman` in `README.md` — why: it sends to `storyman resolve <epic>`
- change the verbs create and resolve, and `Mode: atw`, in `skills/routine/references/ubiquitous-language.md` — why: epicman creates and resolves stories too, and gets the atw line
- change the commands, the launches of storyman and the atw paragraph in `vanadium.archi.md` — why: `storyman resolve <epic>` launches nobody any more, epicman has an atw mode, and the line on the launches names archiman, which no longer exists
- change §Changes in `docs/optimization/history.md` — why: the measured windows are cut on the dated changes; the starting point of 2026-12-21 goes with it

## Dependencies

- None: the story starts now, without waiting for the cost command of agent-cost. Ref: Gap-AGENT_ITER_FOUR-1
- The rename to Vanadium went first and is merged (epic decision of 2026-12-27): nothing to wait for, and the story uses the new names.
- improve-resolve waits for this story: it is coded right after, on the names set here.

---
epic: agent-iteration-4
infix: AGENT_ITER_FOUR
version: MVP
module: plugin
---

# Epic : Agents, iteration 4

## Feature Statement

As Nicolas, I want the problems I meet while using the agents fixed as they show up, so that a run costs less, its documents are more precise, and I can see what its reviews find.

## Context

Sequel of [agent-iteration-3](../agent-iteration-3/agent-iteration-3.epic.md). The epic stays open: Nicolas adds a story when a problem shows up in use.

Three problems open it, all met on 2026-12-21:

- The cost analytics count the Reviews and the refused ones, not what they object to, nor at which round.
- The main session launched four storymen in parallel on the four stories an epicman had just planned. The epicman had used about 153,000 tokens; the smallest storyman used about 107,000 for an 80-line story, mostly to read the same sources again.
- The agent levels of `rbc.yaml` never reach the main session: the routine takes 9,902 of the 10,000 characters a hook may inject, and the levels table is dropped with a warning.

Order with [vanadium-rename](../vanadium-rename/vanadium-rename.epic.md), which rewrites the same files: review-rounds and linear-epicman go before it (OQ-AGENT_ITER_FOUR-2), levels-table after its story plugin-names, which shortens the routine.

## Boundaries

Command and file names are sketches, set by designman.

```likec4
specification {
  element app
  element module
  tag modified
}
model {
  rbc = app {
    #modified
    description 'review-rounds, linear-epicman'
  }
  go = module {
    #modified
    description 'levels-table'
  }
  rbc -> go 'CLI'
}
```

- CLI API of package `docs/optimization` in app `rbc` — modified (review-rounds)

```
python3 measure.py <start> <end> --out <dir>   also writes, per window and review round: Reviews, objections by judgement, new, kept, withdrawn, grave
```

- library API of package `agents` in app `rbc` — modified (linear-epicman)

Client code: the main session and boss.

```
epicman <epic>            writes the epic, then its stories, one after the other
epicman resolve <epic>    resolves the entries of the epic, then those of its stories, one after the other
storyman resolve <epic>   no longer launches one agent per story
boss                      launches one epicman for the stories of an epic, no longer one storyman per story
```

- library API of package `skills/compound-routine` in app `rbc` — modified (linear-epicman)

Client code: the main session, epicman and storyman.

```
SKILL.md                    the stories of an epic go to one epicman, never to storymen in parallel
references/story-rules.md   new: how a story is written, read by epicman and storyman
```

- CLI API of module `go` — modified (levels-table)

Client code: the hooks of app `rbc`.

```
rbc hook   SessionStart: the context holds the routine and the whole levels table, up to 14 overridden agents
```

## Done

## To do

- review-rounds — The cost analytics count reviewbot's objections at each review round of a story — not-ready
  - First in the order: the counts are read from the transcripts, which Claude Code deletes after 30 days. The first Reviews date from 2026-12-01.
  - No agent writes anything more: each Review already lists its objections in its hand-back. Before 2026-12-12 it has two judgements and no `grave` mark: those counts stay empty, not zero.
  - A detail per story names client projects: it stays outside the repository, like `--rows`.
  - The counting rule goes in `docs/optimization/method.md`. The story cost-baseline of agent-cost, whose `rbc cost` replaces `measure.py`, takes it from there.
- linear-epicman — Epicman writes and resolves the stories of its epic itself, one after the other, in one context — not-ready
  - Takes over the line of the same name in [agent-cost](../agent-cost/agent-cost.epic.md), with its hand-offs: one reference for the writing rules of a story, the hierarchy of the agents written in it.
  - The order of the stories is the one of To do, dependencies first.
  - Texts that say the opposite today: the golden rules of `agents/epicman.md`, `resolve <epic>` in `agents/storyman.md`, "documents of many stories of an epic advance in parallel" and Phases 3 and 4 in `agents/boss.md`, the parallel steps in `docs/boss.md`.
  - The main session is bound by the routine alone, which has 98 characters left: the rule replaces text there. Over 10,000, nothing is injected.
- levels-table — The main session receives the agent levels set in `rbc.yaml`, even with every agent overridden — not-ready
  - Found on 2026-12-21, not arbitrated by Nicolas. Reproduced with two valid overrides. No project of the machine had an `rbc.yaml` on 2026-12-17.
  - To write with `dependsOn: plugin-names`, which shortens the routine to about 9,000 characters, room for the largest table included.
  - Left to do here: check in a real session that the levels arrive and are followed, at SessionStart and at SubagentStart (covered by a unit test only). If plugin-names proves it, this line is cancelled.

## Structuring decisions

- 2026-12-21 — Epicman does the work of storyman for the stories of its epic, in one context, one after the other, never in parallel. Why: contexts are not multiplied, and the agent knows the problems met on the previous stories. Decided by Nicolas.
- 2026-12-21 — linear-epicman is carried here, no longer by agent-cost. The decisions of 2026-12-17 in agent-cost still hold for it: resolve follows the same sequence as writing, the writing rules of a story have a single source, and epicman may still launch storyman. Why: Nicolas placed the request in this epic.
- 2026-12-21 — The routine is shortened once, by plugin-names of vanadium-rename, not here. Why: the longer names push it over the limit anyway, and that story already counts the levels table in.

## Open Questions & Gaps

- Gap-AGENT_ITER_FOUR-1: agent-cost makes linear-epicman wait for the new cost command, Nicolas's request does not: does it start now or wait?
- Proposition: it starts now.
- Rationale: the baseline of 2026-12-03 → 2026-12-17 is saved with its raw rows, and `measure.py` can measure the period after with the same method.
- Rloq: true
- Answer:

- OQ-AGENT_ITER_FOUR-2: Do the review counts and the sequential epicman go before the rename to Vanadium, or wait for its release?
- Proposition: before. vanadium-rename waits for linear-epicman; a story added here once the rename has started waits for the release.
- Rationale: the rename rewrites the same agent files and stays on its branch until the release, which would hold back two small stories; going last, it renames their text with the rest.
- Rloq: true
- Answer:

- OQ-AGENT_ITER_FOUR-3: Does the epicman that creates an epic write its stories in the same run, or only when asked?
- Proposition: in the same run, unless the request says to stop at the epic.
- Rationale: the saving comes from what the agent has just read, and a second launch reads it again; in return, the stories are written before Nicolas has read the epic.
- Rloq: true
- Answer:

- OQ-AGENT_ITER_FOUR-4: Do the brainstorms and designs of an epic also go to a single agent, or keep one bsman and one designman per story?
- Proposition: one per story, in parallel, as today. A single designman per epic becomes a later story if the measure confirms the saving on linear-epicman.
- Rationale: a design reads more code than a story, and a bsman that starts fresh challenges better. Against it: the default rule of 2026-12-17 (no agents in parallel), and designman costs more than storyman on the baseline, 541 $ against 360 $.
- Rloq: true
- Answer:

- OQ-AGENT_ITER_FOUR-5: What does storyman keep once epicman writes the stories of an epic?
- Proposition: a story without epic, any single story, `submit`, `done` and `cancel`. As soon as several stories of an epic are to write, update or resolve, epicman does it.
- Rationale: for one story a launch costs the same either way; the saving starts at the second.
- Rloq: false
- Answer: lgtm (epicman)

- OQ-AGENT_ITER_FOUR-6: What happens when an epic has more stories than one context can hold?
- Proposition: epicman writes at most 8 stories per run, each file finished before the next; its report names the rest, and the caller launches another epicman after it.
- Rationale: an agent measures the context it has left badly, and counts stories well; 8 is a first value, to adjust with use.
- Rloq: false
- Answer: lgtm (epicman)

## Out of scope

- The default level of each agent and the cost per submitted story: epic agent-cost.

---
epic: agent-iteration-4
infix: AGENT_ITER_FOUR
version: MVP
dependsOn: vanadium-rename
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
- The agent levels of the project file (`vanadium.yaml`) never reach the main session: the routine takes 9,902 of the 10,000 characters a hook may inject, and the levels table is dropped with a warning.

Order with [vanadium-rename](../vanadium-rename/vanadium-rename.epic.md), which rewrote the same files: the rename went first (decision of 2026-12-27) and is merged in this branch (bd236e8). The stories here not started are rewritten with the new names; its story plugin-names shortened the routine, which levels-table needed.

## Boundaries

The names of a story still in To do are sketches, set by designman.

```likec4
specification {
  element app
  element module
  tag modified
}
model {
  vanadium = app {
    #modified
    description 'review-rounds, linear-epicman, improve-resolve, boss-fix'
  }
  go = module {
    #modified
    description 'levels-table, boss-fix'
  }
  vanadium -> go 'CLI'
}
```

- CLI API of package `docs/optimization` in app `vanadium` — modified (review-rounds)

```
python3 measure.py <start> <end> [--step <days> | --cut <date> ...] [--out <dir>] [--rows <file.csv.gz>]
                   [--detail <file.csv>] [--reviews-only]
  reviews.csv        new: per window and review round, Reviews, objections by judgement, raised, kept, corrected, argued away, left open, grave
  windows.csv        new column objectionsRaised
  --cut <date>       new: cuts the period at each date
  --detail <file>    new: per-story CSV, outside the repository
  --reviews-only     new: writes reviews.csv only
```

- library API of package `agents` in app `vanadium` — modified (linear-epicman, improve-resolve, boss-fix)

Client code: the main session and boss.

```
epicman <epic>                                         creates the epic or puts it back in shape, writes no story
epicman <epic> : stories [<slug>, …]                   writes its stories, one after the other, at most 8 per run
epicman update <epic> with brainstorms [: <slug>, …]   carries the brainstorms into their stories, at most 8 per run
epicman resolve <epic> [: <slug>, …]                   carries the answers of the epic, of its stories and of their brainstorms, one after the other, all in one run, then the index and the waits
epicman update <epic> : follow-ups                     writes in the epic and its stories what answers given elsewhere imply
storyman update <story path> : follow-up <key>: <event>   the same, for one story
designman update <story> : follow-up <key>: <event>       the same, for a design
storyman resolve <epic>   writes nothing, names `epicman resolve <epic>`
bulkman resolve <epic>    names `epicman resolve <epic>` once a story or a brainstorm received an answer
boss                      launches one epicman for two stories or more of an epic to write or update, and for the resolve of an epic, one storyman for a single story
boss [atw] resolve <source>   every epic the answers of the source name or change, one pass and one commit per epic, in one run
    epic of an answer     the <epic> of its question id <epic>/<…>#<key>, the source passed verbatim; else the `Epic:` line, else the last commit
    commit                docs(<epic>): resolve answers, then a paragraph Resolved: <key>, <key>
    register              Resolve stopped — carried: <key>, <key>   in decisions-and-questions.md of the epic of a stopped pass
    report                Resolved, Already resolved, Decided by boss atw, then Needs you
boss [atw] resolve <epic> | <epics> | <story>   same pass and same scope as a source, the answers of an epic's bulk copied first
boss [atw] <fix key>[, <fix key>…]   runs the fix cycle of each entry up to `Fixed:` and its commit, in the order named
boss [atw] <fix document path>       its open entries, P0 first
hand-back lines
    Follow-up: <document path> : <key>: <event>                   a consequence of an answer on a document the agent may not write
    Follow-up: <document path> : reservation of <agent>: <what>   a doubt on a document the agent may not write
    Reservations: <key | To do "<line head>">, …                  the entries and To do lines written for a doubt
```

- library API of package `skills/routine` in app `vanadium` — modified (linear-epicman, improve-resolve)

Client code: the main session for `SKILL.md`, epicman and storyman for `story-rules.md`, every agent for the two others.

```
SKILL.md                        several stories of an epic go to one epicman, never to several storymen; one story goes to storyman; the content of a source is passed to boss with its question ids
references/story-rules.md       new: how a story is written and resolved, and the hierarchy of the agents; an entry may overrule the decision of another epic it names
references/document-access.md   the redefinition of a Resolve policy binds every agent that resolves that genre
references/frontmatter.md       `resolved` is written by the agent that carries the answers, storyman or epicman
```

- library API of package `skills/open-question` in app `vanadium` — modified (linear-epicman, improve-resolve): the criteria an answer corrects, and the decision of another epic its entry may overrule
- CLI API of package `evals` in app `vanadium` — modified (improve-resolve)

Client code: Nicolas.

```
evals/improve-resolve-replay/tree.sh <new directory>   builds the tree of 2026-12-22 in a disposable clone, prints the prompt to paste
evals/improve-resolve-replay/check.sh <tree>           one line per item, ok or missing; exit 0 when nothing is missing
```

- CLI API of module `go` — modified (levels-table, boss-fix)

Client code: the hooks of app `vanadium`.

```
vanadium hook   SessionStart: the context holds the routine and the whole levels table, up to 14 overridden agents
vanadium harness stop --fix <key> --motive 4|7 --detail "<text>"   stops one fix entry, the run goes on
```

## Done

- [review-rounds](review-rounds/review-rounds.story.md) — The cost analytics count reviewbot's objections at each review round of a story — submitted
- [boss-fix](boss-fix/boss-fix.story.md) — Boss runs the fix cycle of a fix entry or a fix document to the end — submitted
- [linear-epicman](linear-epicman/linear-epicman.story.md) — Epicman writes and resolves the stories of its epic itself, one after the other, in one context — submitted
- [improve-resolve](improve-resolve/improve-resolve.story.md) — One boss resolve writes every consequence of its answers, in every epic they name or change — submitted

## To do

- [skill-evals](skill-evals/skill-evals.story.md) — Each skill is linted at every commit, and commit, relevant-oq, routine and deslop are tested with and without the skill — not-ready
- levels-table — The main session receives the agent levels set in `vanadium.yaml`, even with every agent overridden — not-ready
  - Found on 2026-12-21, not arbitrated by Nicolas. Reproduced with two valid overrides. No project of the machine had an `vanadium.yaml` on 2026-12-17.
  - plugin-names (vanadium-rename) is submitted and merged (bd236e8): the routine is shortened, room for the largest table included.
  - Left to do: check in a real session that the levels set in `vanadium.yaml` reach the main session and are followed, at SessionStart and at SubagentStart (covered by a unit test only). If it holds, this line is cancelled.

## Structuring decisions

- 2026-12-21 — Epicman does the work of storyman for the stories of its epic, in one context, one after the other, never in parallel. Why: contexts are not multiplied, and the agent knows the problems met on the previous stories. Decided by Nicolas.
- 2026-12-21 — linear-epicman is carried here, no longer by agent-cost. The decisions of 2026-12-17 in agent-cost still hold for it: resolve follows the same sequence as writing, the writing rules of a story have a single source, and epicman may still launch storyman. Why: Nicolas placed the request in this epic.
- 2026-12-21 — The routine is shortened once, by plugin-names of vanadium-rename, not here. Why: the longer names push it over the limit anyway, and that story already counts the levels table in.
- 2026-12-22 — linear-epicman starts now, without waiting for the cost command of agent-cost. Why: the baseline 2026-12-03 → 2026-12-17 is saved with its raw rows, and `measure.py` measures the period after with the same method. Ref: Gap-AGENT_ITER_FOUR-1
- 2026-12-22 — review-rounds and linear-epicman go before vanadium-rename and do not wait for its release; vanadium-rename waits for linear-epicman, and a story added here once the rename has started waits for the release. Why: the rename rewrites the same agent files and stays on its branch until the release; going last, it renames their text with the rest. Ref: OQ-AGENT_ITER_FOUR-2
- 2026-12-22 — The epicman that creates an epic stops at the epic: its stories are written by a later epicman run, once Nicolas has answered the questions of the epic. Why: his answers guide the stories. Ref: OQ-AGENT_ITER_FOUR-3
- 2026-12-22 — Brainstorms and designs keep one bsman and one designman per story, in parallel, an exception to the agent-cost rule of 2026-12-17 against parallel agents. A single designman per epic becomes a later story if the measure confirms the saving on linear-epicman. Why: a design reads more code than a story, and a bsman that starts fresh challenges better. Ref: OQ-AGENT_ITER_FOUR-4
- 2026-12-22 — Storyman keeps a story without epic, any single story, `submit`, `done` and `cancel`; as soon as several stories of an epic are to write, update or resolve, epicman does it. Why: for one story a launch costs the same either way, the saving starts at the second. Ref: OQ-AGENT_ITER_FOUR-5
- 2026-12-22 — Epicman writes at most 8 stories per run, each file finished before the next; its report names the rest, and the caller launches another epicman after it. Why: an agent measures the context it has left badly and counts stories well; 8 is a first value, adjusted with use. Ref: OQ-AGENT_ITER_FOUR-6
- 2026-12-22 — One epic per epicman run: several epics are several epicmen, one after the other. Replaces, for linear-epicman, the "several epics" of the agent-cost decision of 2026-12-17. Why: the saving comes from the sources the stories share, two epics share few, and a run already stops at 8 stories. Ref: Gap-LINEAR_EPICMAN-1
- 2026-12-22 — `boss resolve <epic>` and a bulk resolve get the scope of a source: every epic their answers name or change, one scope for every form of the integration source. Why: the answers of one epic reach others too, as the wait of vanadium-rename came from an answer of this epic; two scopes would leave the same follow-ups unwritten. Decided by boss atw. Ref: OQ-IMPROVE_RESOLVE-3
- 2026-12-22 — The report of a resolve gives one line per epic written (its commit, the documents written outside the epics of the source, the keys of the reservations written), then only what needs Nicolas. Why: the run now writes epics Nicolas did not name, and he must see where; what needs him stays apart. Decided by boss atw. Ref: Gap-IMPROVE_RESOLVE-4
- 2026-12-22 — Boss reads the epic of an answer in its relay id `<epic>/<…>#<key>`, the source passed verbatim by the main session, never regrouped under one `Epic:` line per epic; the `Epic:` line, then the last commit, place only the answers that name no epic. Why: the relay already writes that id, and a regrouping would rewrite the source before boss reads it. Decided by boss atw. Ref: OQ-IMPROVE_RESOLVE-6
- 2026-12-22 — vanadium-rename waits for improve-resolve, which itself waits for linear-epicman: the `dependsOn` of vanadium-rename names improve-resolve. Refines the decision of 2026-12-22 on OQ-AGENT_ITER_FOUR-2, which ordered review-rounds and linear-epicman before the rename. Why: improve-resolve rewrites the same resolve rules of `agents/boss.md` and `agents/epicman.md`, and the rename has not started. Decided by boss atw. Ref: OQ-IMPROVE_RESOLVE-7
- 2026-12-24 — boss-fix goes before vanadium-rename, which waits for it after improve-resolve. Applies the decision of 2026-12-22 on OQ-AGENT_ITER_FOUR-2. Why: boss-fix rewrites `agents/boss.md`, the rename has not started, and going last it renames the text of boss-fix with the rest.
- 2026-12-27 — vanadium-rename goes first, before linear-epicman, improve-resolve, boss-fix and the work on harness2; the stories of this epic not started wait for its release, or are rewritten with the new names. Replaces the decisions of 2026-12-22 (OQ-AGENT_ITER_FOUR-2, OQ-IMPROVE_RESOLVE-7) and of 2026-12-24 on the order with vanadium-rename. Why: the chain linear-epicman → improve-resolve → boss-fix holds back a rename wanted today. Decided by Nicolas.
- 2026-12-29 — review-rounds counts apart, as left open, an objection tddman never answers (no evidence, or still kept after his second reply), by judgement and grave, in the last round that holds it; `measure.py` writes it next to raised, kept, corrected and argued away. Why: such an objection is neither withdrawn nor kept by a reply, and counting it elsewhere would bias the rounds. Ref: OQ-REVIEW_ROUNDS-3
- 2026-12-29 — In boss-fix, the open entries of a fix run become run units of the harness state, beside the stories: `RunOver` counts them, and `vanadium harness stop --fix <key>` stops one entry while the run goes on. Why: without them a run with no story never reads as over, and the ATW Stop hook would relaunch a fix run until its budget runs out. Decided by boss atw. Ref: Gap-BOSS_FIX-1
- 2027-01-01 — A story that cites a pending `Rloq: true` entry of its epic is treated as if it carried it: its line reads `not-ready`, and boss outside atw stops it at design DRAFT. Why: a question asked once in the epic must hold the code as it did in the story. Decided by boss atw. Ref: Gap-LINEAR_EPICMAN-2
- 2027-01-01 — The stories have a request of their own, `epicman <epic> : stories`; `epicman <epic>` alone creates the epic or puts it back in shape. Refines the decision of 2026-12-22 on OQ-AGENT_ITER_FOUR-3. Why: a tidy-up of an epic must not write files nobody asked for. Decided by boss atw. Ref: OQ-LINEAR_EPICMAN-4
- 2027-01-01 — The limit of 8 stories per run covers writing stories and carrying brainstorms, never a resolve, which carries every answer of the epic in one run. Refines the decision of 2026-12-22 on OQ-AGENT_ITER_FOUR-6. Decided by bsman. Ref: OQ-LINEAR_EPICMAN-5
- 2027-01-01 — An answer corrects a criterion its entry puts in question: the entry names the criterion or its rule, or the criterion was written on its Proposition and cites its key. An answer that contradicts any other criterion stays in its entry and is named. Why: a story written on a Proposition always contradicts another answer. Decided by boss atw. Ref: Gap-LINEAR_EPICMAN-6
- 2027-01-01 — An answer of a story or of its brainstorm that contradicts a structuring decision of the epic is carried into the story, and the epic gets a new dated decision. Why: R-LINEAR_EPICMAN-32 and R-LINEAR_EPICMAN-44 said two things, and the delivered rules follow the first.
- 2027-01-01 — In the resolve of an epic, a single story that carries the answers goes to epicman too, never to storyman then epicman; storyman keeps `boss resolve <story>` and every step on one story outside the resolve of an epic. Refines the decision of 2026-12-22 on OQ-AGENT_ITER_FOUR-5, which left any single story to storyman. Why: epicman writes the index in every resolve of an epic, so storyman would only add a launch. Decided by boss atw. Ref: OQ-IMPROVE_RESOLVE-11

## Out of scope

- The default level of each agent and the cost per submitted story: epic agent-cost.

---
feature: improve-resolve
infix: IMPROVE_RESOLVE
status: ACTIVE
resolved: '2026-12-22'
dependsOn: linear-epicman
---

# Story : One boss resolve writes every consequence of its answers, across epics

## Story

As Nicolas, I want one `boss resolve <source>` to carry the answers into every epic the source names and to write all that they imply, so that nothing is left for me to relaunch or write by hand. A resolve boss cannot finish is a bug of RB Compound.

## Context & goal

On 2026-12-22, `boss resolve relay` on branch `epic/agent-iteration-4` held 14 answered questions over three epics: agent-cost (4), agent-iteration-4 (6), plugin-directory (4). It took 4 boss runs and 5 commits by the main session in between, and still left 9 follow-ups unwritten. Its three resolves are commits 3ea7ef2, 7ca2bd8 and 6702b59.

The causes, all in the rules of the agents:

- The current epic is the one the last commit touched, and it wins over the `Epic:` line. That commit was e93920d (bulker-show), so run 1 targeted `frontmatter`, an epic the relay did not name, then `harness check clean` refused a modified document of agent-cost, an epic the answers were for.
- One epic per run. The relay names its epic in each question id (`<epic>/<source>#<key>`), yet the main session had to commit each epic folder to make it current, then relaunch boss. Untracked, agent-iteration-4 and plugin-directory could never be current.
- `epicman resolve` writes the decisions and the Boundaries sketch, "Nothing else is written": the To do lines, links and sub-bullets the answers change stay as they were.
- A consequence on another epic is only reported: "two follow-ups on other epics, which this run does not write".
- A reservation of an agent lives in its hand-back only.

Texts that say the opposite today: `agents/boss.md` §Resolve (current epic, several epics, commit), `agents/epicman.md` Mode 3 and §Resolve policy, the hand-back of the agents (a reservation that is not an entry is one line of the body).

## Left unwritten on 2026-12-22

- agent-cost: start-reminders has no To do line, so `boss agent-cost` never picks it; the cost-baseline line has no link though its story exists; a sub-bullet still says the base goes in the epic folder.
- plugin-directory: the hash check decided by OQ-PLUGIN_DIRECTORY-2 has no To do line; the plugin-folder sub-bullet still waits for an answered question.
- vanadium-rename: `dependsOn: linear-epicman` (OQ-AGENT_ITER_FOUR-2).
- agent-cost: the decision of 2026-12-17 still says "several epics" per epicman (Gap-LINEAR_EPICMAN-1).
- start-reminders: the answer to OQ-START_REMINDERS-2 relies on a `features:` key of `rbc.yaml` that does not exist; `features/` is hard-coded in `go/internal/hook` and `go/internal/harness/stories.go`. Storyman said so in its hand-back; no entry nor To do line carries it.

## Acceptance Criteria

- AC-IMPROVE_RESOLVE-1 : Given the relay of 2026-12-22 replayed on a tree like that of run 1 (HEAD e93920d, the epic of agent-cost modified, the folders of agent-iteration-4 and plugin-directory untracked), When Nicolas runs `boss resolve relay` once, Then the three epics are resolved in that run, one after the other, and every item of "Left unwritten on 2026-12-22" is written.
- AC-IMPROVE_RESOLVE-2 : Given answers that change what an epic plans (a story to add, a story file now written, a sub-bullet an answer settles, a wait between stories), When the epic is resolved, Then its To do has a line per story to do, links each written story with its status, has lost the settled sub-bullets, and each wait the answers decide is written in the story that waits.
- AC-IMPROVE_RESOLVE-3 : Given an answer that changes another epic or one of its stories, named by the source or not, When the run ends, Then that document carries the change, written by its owner in the same run, and the report lists it among what was written.
- AC-IMPROVE_RESOLVE-4 : Given an agent of the run that returns a reservation on what it wrote, When the run ends, Then the reservation is an entry of the document it concerns or a To do line of its epic, and the report cites the key or the line.
- AC-IMPROVE_RESOLVE-5 : Given modified and uncommitted Compound documents in the epics the run resolves, When it runs, Then they stop nothing and are committed with the resolve, one commit per epic (OQ-IMPROVE_RESOLVE-1); a modified file outside those epics is never staged, is named in the report and stops nothing (OQ-IMPROVE_RESOLVE-2).
- AC-IMPROVE_RESOLVE-6 : Given a finished run, When Nicolas reads the report, Then it lists only what needs him: the pending questions with their Proposition, the answers that could not be carried and why, the stops; nothing in it could have been written by the run.
- AC-IMPROVE_RESOLVE-7 : Given the business edge cases, When they are replayed, Then an answer whose epic is not found, or whose key is in no document or in several, is named and the others are carried ; an answer that contradicts a criterion or a decision stays in its entry, is named, and the rest goes on ; an agent BLOCKED on one epic leaves that epic uncommitted and named, the epics before it committed and the next ones resolved ; a source whose answers name no epic resolves the epic the main session passes, whatever the last commit touched, else the epic of the last commit, else the run is refused and names the source ; the same source run a second time writes nothing.

## Boundaries

Command names are sketches, set by designman.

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

- library API of package `agents` in app `rbc` — modified

Client code: Nicolas and the main session for boss, boss for epicman and storyman.

```
boss resolve <source>    every epic its answers name, untracked ones included, one after the other, in one run
    writes               the answers, the index of each epic, the follow-ups on other epics, a trace per reservation
    stages               the documents of the epics it wrote, never another file
    report               only what needs Nicolas
boss resolve <epic>      same scope as a source (OQ-IMPROVE_RESOLVE-3)
epicman resolve <epic>   also writes what the answers change in the index: To do lines, links, statuses, sub-bullets, the epic's dependsOn
agent hand-back          a reservation is an entry or a To do line, never a sentence alone
```

## Open Questions & Gaps

- OQ-IMPROVE_RESOLVE-1: One resolve commit per epic, or one commit for the whole source?
- Proposition: one per epic, `docs(<epic>): resolve answers`, made before the next epic starts.
- Rationale: an epic that fails leaves those before it committed, and the log of an epic folder shows its own resolve.
- Rloq: true
- Answer:

- OQ-IMPROVE_RESOLVE-2: A modified file outside the epics the run resolves: named in the report and left out, or does it still stop the run?
- Proposition: named and left out; the run goes on and never stages it.
- Rationale: staging by explicit path already keeps it out of the commit; a stop only sends Nicolas to commit a file the resolve does not touch.
- Rloq: true
- Answer:

- OQ-IMPROVE_RESOLVE-3: Do `boss resolve <epic>` and a bulk resolve get the scope of a source, every epic their answers name or change?
- Proposition: yes, one scope for every form of the integration source.
- Rationale: the answers of one epic reach others too (the wait of vanadium-rename came from an agent-iteration-4 answer); two scopes would leave the same follow-ups unwritten.
- Rloq: true
- Answer:

## Documentation updates

- change §resolve in `docs/boss.md` — why: one run resolves every epic of a source and writes the consequences
- change `epicman resolve` in `docs/agents.md` — why: it also writes the index the answers change
- change the paragraph on `boss resolve` in `README.md` — why: it integrates "into the current epic"
- change `current epic` and `integration source` in `skills/compound-routine/references/ubiquitous-language.md` — why: a source integrates into every epic it names
- change the paragraph on `boss resolve` in `skills/compound-routine/SKILL.md`, replacing text, never adding — why: the `Epic:` line; the routine is at the injection limit

## Dependencies

- linear-epicman, which rewrites the same resolve chain of boss and epicman: coded first, this story would be rewritten by it. Brainstorm and design start now.
- The rename to Vanadium has not started: this story does not wait for its release. Ref: OQ-AGENT_ITER_FOUR-2

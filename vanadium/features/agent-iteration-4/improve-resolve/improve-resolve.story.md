---
feature: improve-resolve
infix: IMPROVE_RESOLVE
status: ACTIVE
resolved: '2027-01-01'
dependsOn: linear-epicman
---

# Story : One boss resolve writes every consequence of its answers, across epics

## Story

As Nicolas, I want one `boss resolve <source>` to carry the answers into every epic the source names and to write all that they imply, so that nothing is left for me to relaunch or write by hand. A resolve boss cannot finish is a bug of Vanadium.

## Context & goal

On 2026-12-22, `boss resolve relay` on branch `epic/agent-iteration-4` held 14 answered questions over three epics: agent-cost (4), agent-iteration-4 (6), plugin-directory (4). It took 4 boss runs and 5 commits by the main session in between, and still left 9 follow-ups unwritten. Its three resolves are commits 3ea7ef2, 7ca2bd8 and 6702b59.

The causes, all in the rules of the agents:

- The current epic is the one the last commit touched, and it wins over the `Epic:` line. That commit was e93920d (bulker-show), so run 1 targeted `frontmatter`, an epic the relay did not name, then `harness check clean` refused a modified document of agent-cost, an epic the answers were for.
- One epic per run. The relay names its epic in each question id (`<epic>/<source>#<key>`), yet the main session had to commit each epic folder to make it current, then relaunch boss. Untracked, agent-iteration-4 and plugin-directory could never be current.
- `epicman resolve` wrote the decisions and the Boundaries sketch, nothing else. Since linear-epicman it also carries the answers into the stories of the epic and rewrites the line statuses; the To do lines, links and sub-bullets the answers change still stay as they were.
- A consequence on another epic is only reported: "two follow-ups on other epics, which this run does not write".
- A reservation of an agent lives in its hand-back only.

Texts that say the opposite today: `agents/boss.md` §Resolve (current epic, several epics, commit), `agents/epicman.md` §The index ("nothing else of that line") and §Resolve policy, the hand-back of the agents (a reservation that is not an entry is one line of the body).

The answers of 2026-12-22 were never committed: the parents of the three resolve commits carry empty `Answer:` lines. The replay rebuilds them from the dated decisions ending `Ref: <key>` of those commits, each under its relay id, kept as a fixture of the story.

## Left unwritten on 2026-12-22

- agent-cost: start-reminders has no To do line, so `boss agent-cost` never picks it; the cost-baseline line has no link though its story exists; a sub-bullet still says the base goes in the epic folder.
- plugin-directory: the hash check decided by OQ-PLUGIN_DIRECTORY-2 has no To do line; the plugin-folder sub-bullet still waits for an answered question.
- vanadium-rename: `dependsOn: linear-epicman` (OQ-AGENT_ITER_FOUR-2).
- agent-cost: no dated decision replaces, for linear-epicman, the "several epics" per epicman of the decision of 2026-12-17 (Gap-LINEAR_EPICMAN-1).
- start-reminders: the answer to OQ-START_REMINDERS-2 relies on a `features:` key of `vanadium.yaml` that does not exist; `vanadium/features/` is hard-coded in `go/internal/hook` and `go/internal/harness/stories.go`. Storyman said so in its hand-back; no entry nor To do line carries it.

## Acceptance Criteria

- AC-IMPROVE_RESOLVE-1 : Given the 14 answers of 2026-12-22 replayed from the story's fixture on a tree like that of run 1 (HEAD e93920d, the documents the main session committed between the runs laid over it uncommitted: the epic of agent-cost modified, the folders of agent-iteration-4 and plugin-directory untracked), When Nicolas runs `boss resolve relay` once, Then the three epics are resolved in that run, one after the other, and every item of "Left unwritten on 2026-12-22" is written.
- AC-IMPROVE_RESOLVE-2 : Given answers that change what an epic plans (a story to add, a story file now written, a sub-bullet an answer settles, a wait between stories or between epics), When the epic is resolved, Then its To do has a line per story to do, links each written story with its status, has lost the settled sub-bullets, and each wait the answers decide is written in the story or the epic that waits.
- AC-IMPROVE_RESOLVE-3 : Given an answer that changes another epic or one of its stories, named by the source or not, When the run ends, Then that document carries the change, written in the same run by its owner, or by epicman for several stories of an epic, and the report lists it among what was written; a change that implies another one on a third epic is written there too, and one that comes back to the document it started from is named, not written again.
- AC-IMPROVE_RESOLVE-4 : Given an agent of the run that returns a reservation on what it wrote, When the run ends, Then the reservation is an entry of the document it concerns or a To do line of its epic, and the report cites the key or the line.
- AC-IMPROVE_RESOLVE-5 : Given modified and uncommitted Vanadium documents in the epics the run resolves, When it runs, Then they stop nothing and are committed with the resolve, one commit per epic, `docs(<epic>): resolve answers`, made before the next epic starts; the changes an epic's answers make on other epics, already committed or not named by the source, go in that epic's commit; a modified file outside those epics is never staged, is named in the report and stops nothing; a file another session staged stays staged and out of the commits.
- AC-IMPROVE_RESOLVE-6 : Given a finished run, When Nicolas reads the report, Then it gives one line per epic written (its commit, the documents written outside the epics of the source, the keys of the reservations written), then what needs him: the pending questions with their Proposition, the answers that could not be carried and why, the stops, the modified files it did not stage; no item in it is work the run could have written.
- AC-IMPROVE_RESOLVE-7 : Given the business edge cases, When they are replayed, Then an answer whose epic is not found, or whose key is in no document or in several, is named and the others are carried ; an answer that names no epic goes to the epic the main session passes, whatever the last commit touched, else to the epic of the last commit, else it is named as not carried, and a source with no answer placed is refused and named ; an answer corrects a criterion its entry puts in question (the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key) ; an answer of a story or of its brainstorm that contradicts a structuring decision of its own epic is carried, and that epic gets a new dated decision ; an answer that contradicts any other criterion or decision stays in its entry, is named with the story and the criterion or the decision, and the rest goes on, unless its entry names the decision of another epic it overrules: the owner of that epic then writes a new dated decision naming the one it replaces and for what scope, the old line kept as written ; an agent BLOCKED on one epic leaves that epic uncommitted and named, none of its consequences written on other epics, the epics before it committed and the next ones resolved ; a change that falls on a story SUBMITTED or DONE, or under `__done/` or `__cancelled/`, leaves that document untouched and is named with its document ; `boss atw resolve <epic>` whose answers change another epic writes the change there and leaves the pending questions of that epic unanswered ; the same source run a second time writes nothing, makes no commit and reports its answers as already resolved.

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

- library API of package `agents` in app `vanadium` — modified

Client code: Nicolas and the main session for boss, boss for epicman and storyman.

```
boss resolve <source>    every epic its answers name, untracked ones included, one after the other, in one run
    epic of an answer    the <epic> of its relay id <epic>/<…>#<key>, the source passed verbatim; else the Epic: line, else the last commit
    writes               the answers, the index of each epic, the follow-ups on other epics, a trace per reservation
    stages               the documents of the epics it wrote, never another file
    report               one line per epic written, then only what needs Nicolas
boss resolve <epic>      same scope as a source: every epic its answers name or change
bulk resolve             same scope as a source
epicman resolve <epic>   also writes what the answers change in the index: To do lines, links, statuses, sub-bullets, the epic's dependsOn
agent hand-back          a reservation is an entry or a To do line, never a sentence alone
```

## Documentation updates

- change §resolve in `docs/boss.md` — why: one run resolves every epic of a source and writes the consequences
- change `epicman resolve` in `docs/agents.md` — why: it also writes the index the answers change
- change the paragraph on `boss resolve` in `README.md` — why: it integrates "into the current epic"
- change `current epic` and `integration source` in `skills/routine/references/ubiquitous-language.md`, and add `follow-up` if `agents/boss.md` makes it a term — why: a source integrates into every epic it names
- change the paragraph on `boss resolve` in `skills/routine/SKILL.md`, replacing text, never adding — why: the `Epic:` line; the routine is at the injection limit

## Dependencies

- linear-epicman, which rewrote the same resolve chain of boss and epicman: submitted on 2027-01-01 (commit 99213c9) — lifted. This story is coded on its names, and AC-IMPROVE_RESOLVE-7 follows its rule on the answers that correct a criterion. Ref: Gap-LINEAR_EPICMAN-6
- vanadium-rename, which went first and is merged (epic decision of 2026-12-27) — lifted. It no longer waits for this story.

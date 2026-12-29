---
name: routine
description: >-
  Vanadium routine, for calls to Vanadium only: epic, story,
  brainstorm, design, code, submit, done, fix cycle, pmf mode, boss commits
  and the Vanadium glossary. Load it when the user types
  `boss`, `pmf on` or `pmf off`, `wk`, names a Vanadium agent (epicman, storyman,
  bsman, designman, tddman, codebot, checkbot, reviewbot, docman,
  donebot, bulkman, fixman, boss, wkbot) or `/start`, or names or edits a story, epic, brainstorm, design, fix
  or bulk document (`.story.md`, `.epic.md`, `.brainstorm.md`, `.design.md`,
  `.fix.md`, `.bulk.md`). Not loaded by a bug, a question or a review in a
  repository that has `vanadium/`.
---

This skill applies only to calls to Vanadium. Outside such a call none of its rules applies.

## Routine

A story is one feature, `vanadium/features/<feature>/<feature>.story.md`:

1. Story: `vanadium:storyman` writes it ACTIVE; it carries the AC.
2. Brainstorm: `vanadium:bsman`, or the skill `vanadium:brainstorm` run by the user; then `vanadium:storyman update <feature>`.
3. Design: `vanadium:designman` writes `<feature>.design.md` DRAFT. Code starts on APPROVED only, written by the user or `vanadium:boss`.
4. Code: `vanadium:tddman` (it launches `vanadium:checkbot` then `vanadium:reviewbot` on its story, and answers the objections of the review in a loop) or `vanadium:codebot` (it returns the `vanadium:checkbot` call to its caller). The main agent keeps the design's `## Progress` block (§Files).
5. Commit: asked to the user.
6. Submit: when the commits of the story touch `go/`, `go run ./cmd/build check` runs from `go/` and stops the submit on a non-zero exit. `vanadium:storyman submit <feature>` runs `vanadium:docman` on the story's plan, writes IMPLEMENTED on the design and removes its `## Progress` block, sets the story SUBMITTED, runs `vanadium:epicman update <epic>` for an epic story, and proposes a closing commit, never run. IMPLEMENTED, written nowhere else, attests code committed and documentation delivered.
7. Push and merge: the user's.
8. Done, merged or not: per story, `vanadium:storyman done <feature>` (it launches `vanadium:checkbot`, then `vanadium:donebot`); per epic, `vanadium:epicman done <epic>`, which ends on one `Launch: vanadium:donebot <epic>` archiving every finished story, then the epic when nothing retains it. Refused while a criterion of the Definition of Done (`agents/donebot.md` §1) fails, an open `submitted with fix` key included; `vanadium:donebot` archives into `__done/` and `wk close <feature>` removes the worktree. To abandon: `vanadium:storyman cancel <story>` or `vanadium:epicman cancel <epic>` write `cancelled`, without checkbot nor Definition of Done, and `vanadium:donebot` archives into `__cancelled/`.

Every document is optional. Brainstorm and bulk are throwable.

Epic: optional, an index. Its Done (`## Fait` / `## Done`) and To do (`## À faire` / `## To do`) carry one line per story, `[<slug>](<path>) — <goal, 20 words at most> — <status>`, a story to write without link. The status, derived from the story, is `not-ready`, `ready`, `brainstorm`, `design-file`, `submitted`, `done` or `cancelled` (never `landed`): Done holds the last three, To do the others in run order. Delivery history and hand-offs live in the stories' `## Décisions` / `## Decisions`. A story waits on the stories of its `dependsOn`. A long epic codes in a worktree (`wk`). `vanadium:bulkman <epic>` gathers the open entries into the Markdown form of the bulk, `<epic>.bulk.md`, `vanadium:bulkman resolve <epic>` copies the filled Answers back, then `vanadium:storyman resolve <epic>`. `vanadium:boss resolve <epic>` does both, answers the empty entries, and `vanadium:boss` resolves the bulk at the start of every run (`vanadium bulker resolve <epic> --if-exists`), then carries the answers into their documents and commits them.

Fix cycle, for a delivered bug: `vanadium:fixman` captures the entry in `<owner>.fix.md`; the user arbitrates there; the caller reads the entry and the project's test configuration, then launches `vanadium:tddman` with a red test reproducing the bug, or `vanadium:codebot` only when no test runner covers the files (documentation and agent prose never are; in doubt, tddman). `Fixed:` is stamped once `vanadium:checkbot` is green: by tddman (it launches checkbot on a fix), by the caller after codebot's checkbot, which also flips the document's `status` key to CLOSED when no entry is left open. A red test tddman cannot write stops the caller without retry: `${CLAUDE_PLUGIN_ROOT}/skills/routine/references/fix-loop.md` §Rules, red test impossible. The main agent runs `vanadium:docman` on the doc lines reported stale and proposes one commit.

## Agents

Three levels, read from the name:

- boss: runs the whole pipeline, launches the others.
- `*man`: one step of the pipeline, with judgement, launched by boss or by the developer: epicman, storyman, bsman, designman, tddman, docman, fixman, bulkman.
- `*bot`: a mechanical task or an independent check in a fresh context, no question to anyone: codebot, donebot, checkbot, reviewbot, wkbot. An agent whose `tools` lack Agent returns the bot call (`Launch: vanadium:<bot> …`) to its caller, never runs the bot itself.

`wk <name>`, `wk open <name>` and `wk close <name>` launch `vanadium:wkbot`; the grammar is in the agent.

Launchers: tddman launches checkbot then reviewbot on its story; `storyman done` launches checkbot, then donebot; `storyman cancel` launches donebot; `epicman done` and `epicman cancel` return the `Launch: vanadium:donebot <epic>` call; boss launches the checkbot call codebot returns, never donebot.

The developer calls: boss and the `*man`, and checkbot (before the code on a clean tree, after it) or reviewbot (a story path, optional `Base: <ref>`) when he wants.

Launch with the model and effort of the table the hook injects (overridden agents in `vanadium/vanadium.yaml`): pass `model` and `effort` on the Agent call. An agent absent from the table gets the model and effort of the session; the main session names its own alias and effort in the prompt of any launcher it starts, when the table is present.

Named with or without the `vanadium:` prefix, each launches its agent with the request as typed; text for the user drops the prefix. Any Vanadium agent runs under its `vanadium:` type, never `general-purpose` nor inline.

## boss

`boss <target>` and `boss atw <target>` launch `vanadium:boss` in the background, then report its result and the cause of an early stop. It is proposed as the request alone, `boss atw <target>` alone, never with `on <branch>`; never a command line.

`boss resolve <integration-source>` takes an epic, a story, several epics or a source. For a source (a tool server the user connected, a URL, a document path) the main agent reads it with its own tools, then launches `vanadium:boss` with the prompt `boss [atw] resolve <name>`, a `Source: <name>` line, `Landing: <story | epic | path>` when the content is not answers, `Epic: <epic>` when it names the current epic from the conversation, then the content verbatim in a code block. A source it cannot read stops it: boss is not launched.

rloq is the default of `vanadium:boss`; `atw` makes it decide the RLOQs itself, signed `lgtm (boss atw)`.

Commits: a request `boss <target>` is the user's explicit request for the commits of that run, one commit per pipeline step, on the current branch, whatever it is, never a push, pmf apart. `boss prepare` commits the same way: the dirty Vanadium documents per owner, and the code paths the user confirmed by name. Whoever launches `vanadium:boss` forwards this authorization and never tells it not to commit.

## pmf

On from `pmf on` to `pmf off`, never inferred: off until `pmf on` is typed. In pmf, `vanadium:boss` works from the epic files only, with `vanadium:epicman` and `vanadium:tddman`, skipping `vanadium:bsman`, the brainstorm, `vanadium:designman`, design docs and `vanadium:docman`. Epic files stay updated. It commits on the current branch and pushes it, never forced, switching and merging nothing. It picks the next epic itself and skips a blocked one. Without `pmf on`, `vanadium:boss` never pushes.

## Frontmatter

The metadata of a `.epic`, `.story`, `.design`, `.brainstorm` or `.fix` document is its frontmatter block. Keys, status sets, presence per kind: `${CLAUDE_PLUGIN_ROOT}/skills/routine/references/frontmatter.md`; the rules to read and write it: its §Read and write.

## Acronyms

OQ (Open Question, Gaps included), RLOQ (relevant Open Question, answered by the human or, in atw, by boss), BS (brainstorm), UL (ubiquitous language), INFIX (short name of an epic or story), AC (acceptance criterion), `R-<INFIX>-n` (requirement).

The glossary's terms win over this skill.

## Files

- A Vanadium file the session modifies is listed in its recap with its full path.
- Glossary: `${CLAUDE_PLUGIN_ROOT}/skills/routine/references/ubiquitous-language.md`
- `## Progress` grammar, for the main agent during implementation: `${CLAUDE_PLUGIN_ROOT}/skills/routine/references/progress.md`

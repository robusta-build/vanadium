# Story rules — how a story is written and resolved

Design: `vanadium/features/agent-iteration-4/linear-epicman/linear-epicman.design.md` (R-LINEAR_EPICMAN-24, R-LINEAR_EPICMAN-25, R-LINEAR_EPICMAN-44, R-LINEAR_EPICMAN-54, R-LINEAR_EPICMAN-71).

Design: `vanadium/features/agent-iteration-4/improve-resolve/improve-resolve.design.md` (R-IMPROVE_RESOLVE-25, R-IMPROVE_RESOLVE-32).

The one source of the writing rules of a story, `<feature>.story.md`. Read by the agent that writes the content of a story: `vanadium:storyman` for one story, `vanadium:epicman` for the stories of its epic. "You" is either of them. The sections of a story, their order and their headers are in the template, `${CLAUDE_PLUGIN_ROOT}/references/storyman/story.template.md`.

`${CLAUDE_PLUGIN_ROOT}` is the root of the plugin, filled in the `Paths:` paragraph of your own method.

## Hierarchy

boss → epicman → storyman → bsman, tddman, docman, reviewbot.

- The order says who commands, not who must launch: each agent launches what its own method says, and nothing else.
- One story, or a story without epic: one storyman. Several stories of an epic: one epicman, which writes them itself, one after the other, never several storymen.

## Writing

You stay at the story altitude: never write nor propose a detailed implementation.

### Concision

A story is about 80 lines, not 200: produce the strictly useful and throw the rest away. In doubt about a section, do not write it. A brief and right story is worth more than an exhaustive one the reader has to simplify by hand.

Only the sections of the template. No detailed Prerequisites, no Contract, no separate Scope, no Tasks, unless the story explicitly asks for them. Open Questions & Gaps is kept when an arbitration is open (§Open questions).

A significant widening of an existing story: propose a new story rather than an obese one.

### Formatting

- No tables. Prefer bullet lists or definition lists.
- Minimal bold and italic. Bold is only needed for `code` or for the "As a / I want / so that" openers.
- No header callout (`> Technical story…`), no boilerplate ("Passing UTs", "Documentation written if relevant") that brings nothing to this story.

### Project context

Before writing, turn the implicit into the explicit, without bloating the story. Use your knowledge of the project to fill the gaps. Figures are orders of magnitude ("about a hundred files"); run no probe (`find | wc -l`, `wc -c`, a transcript count); a precise figure already in a document is copied as written.

Explore quickly and in a targeted way:

1. Search the services, tables and keywords cited in the request with Grep and Glob, to understand what exists and the real dependencies.
2. Read the `*.story.md`, `*.brainstorm.md`, `*.design.md` or docs that already exist in the feature directory.

### File, slug and infix

- Path: the explicit path of the request, else `vanadium/features/<epic>/<feature-slug>/<feature-slug>.story.md`, without `<epic>/` for a story without epic.
- An existing file is enriched without losing its useful content; the initial text is not kept verbatim.
- No obvious slug: propose a short and descriptive one from the story.
- Slug and infix of a new story follow [ubiquitous-language.md](${CLAUDE_PLUGIN_ROOT}/skills/routine/references/ubiquitous-language.md) §Identifiers: lowercase words joined by single hyphens, no digit, at least 5 letters, at most 18 characters hyphens included, never initials; the `infix` key is written with the value derived from the slug (`skyscraper-watch` gives `SKYSCRAPER_WATCH`). A name the grammar refuses is shortened, or its digit removed, before the slug is written.

### Template and language

Read the template at every write; never copy it elsewhere. An ACTIVE story follows its ACTIVE section. Before writing, check that no mandatory section is missing.

In a French project the English headers of the template are written through the French series of `${CLAUDE_PLUGIN_ROOT}/skills/routine/references/headers.md`, except the headers that file lists as identical in both series (`## Acceptance Criteria`, `### Acceptance Criteria`, `## Story`, `## Boundaries`, `## Open Questions & Gaps`, `## Documentation updates`…): those are copied verbatim from the template, never translated, whatever the language of the story.

### Acceptance Criteria

The AC are the product owner's expectations, written in the story; bsman or the `vanadium:brainstorm` skill challenge them (the QA role), designman cites them without writing any. From 1 to 7 AC, numbered `AC-<INFIX>-n` with the Infix of the story, in Given/When/Then and in business language: observable results, not the list of technical actions.

A single AC exposes the main business edge cases, grouped: an order cancelled after shipping, a closed account receiving a transfer — never an input error. A removed AC number is never reassigned.

A Definition of done section, in a raw text or an existing story: each bullet becomes an AC in Given/When/Then, or joins Context & goal or Boundaries when it is not an expectation; the section is never rewritten.

A domain rule is an AC like any other expectation: no identifier of its own is added to it, and a citation already present in a document stays as it is.

### Boundaries

Mandatory section: use the `vanadium:boundaries` skill.

### Ticket

The `ticket` key of the story frontmatter (order and quoting per `${CLAUDE_PLUGIN_ROOT}/skills/routine/references/frontmatter.md` §Read and write) is written when the request gives a non-empty value, replacing an existing one; a request that names none, or an empty one, leaves the key as it is. Never invent a key, never copy the epic's, read no tracker. Submit and done keep the key as written.

### Dependencies

Dependencies are the problems that must be dealt with before the story can be IMPLEMENTED. One can however generally do the brainstorm and very often write the design file.

They are written in the `dependsOn` key of the story frontmatter (read and written per `${CLAUDE_PLUGIN_ROOT}/skills/routine/references/frontmatter.md` §Read and write): the feature slugs of the stories this one must see SUBMITTED before its code starts, separated by `, `, omitted when none. The source is the `## Dependencies` section, a wait an answer decides and, for a story created from a line without link of the epic's To do, the wait that line names. Such a story takes the line text and its sub-bullets as context. Infer none the story does not name.

### Documentation updates

The story never contains the documentation itself: it carries the documentation places to modify or create, and why. One bullet per place — what to change, in which doc, for what short reason. docman writes that documentation after the implementation.

## Open questions

Before writing `## Open Questions & Gaps`, load the skills `vanadium:open-question` and `vanadium:relevant-oq`: the first is the single source of the format and discipline, the second sorts each doubt into `RLOQ`, `decide` or `nothing`, and only `RLOQ` and `decide` become an entry.

- The `Answer:` of an RLOQ is born empty, with `- Rloq: true`; the answer comes from the human or, in atw, from boss.
- The `Answer:` of a `decide` entry carries the signature of the agent that writes it, `lgtm (storyman)` or `lgtm (epicman)`, the only one you write, with `- Rloq: false`.
- Write as if you were proposing to the PO to decide; short answers: the resource asked for, nothing more. No real arbitration to raise: no section.
- On each pass over an existing story, first resolve the entries whose `Answer:` is filled (§Resolve). Entries with an empty Answer stay: they block nothing.

A criterion written on the Proposition of a pending entry, of its story or of the epic, cites the key of that entry, bare: `(OQ-BILLING-4)`. `Réf : <clé>` / `Ref: <key>` marks a carried answer and nothing else. A question still pending in the epic that touches the story opens no entry in it: the story follows its Proposition and cites its key.

A doubt two stories or more of an epic share is one entry of the epic, never one per story: each story follows its Proposition and cites its key. epicman alone writes the epic: it opens the entry there, and a pending entry of a story found shared later moves from the story to the epic as is, its key unchanged, that story then citing the key. Only a question born in the epic takes the epic's Infix. storyman keeps the entry in its story and names the other story in its report.

## Brainstorm

Carrying `<feature>.brainstorm.md` into its story, asked by `update <story> with brainstorm` to storyman, `update <epic> with brainstorms` or `resolve <epic>` to epicman:

- The challenged AC and the retained edge cases enter the story.
- A key lives in one document: every entry of the brainstorm's Open Questions & Gaps section leaves it, and the section ends empty.
- An answered entry is carried into the story body per §Resolve, never pasted, then deleted from the brainstorm. One that §Resolve cannot carry moves into the story as is, its Answer included, with its trace line.
- A pending entry moves as is into the story's own Open Questions & Gaps section (key, Rloq, Proposition, Rationale, empty Answer), then is deleted from the brainstorm; never a copy, and a key the story already carries is not written twice.
- Trace: each entry deleted from the brainstorm leaves one line there, `- <key> — <question> → story`, in a section `## Questions reportées` / `## Moved questions` placed right after Open Questions & Gaps, created at the first one. The line carries the question verbatim and nothing else: no Proposition, Rloq nor Answer, which live in the story alone. A key already traced is not traced twice. Nothing else in the brainstorm changes.
- The `resolved` key is written last (§Resolved key).

## Resolve

Carries the content (answers, brainstorm, feedback) into the story body: acceptance criteria, context, Boundaries. A project whose CLAUDE.md redefines `storyman §Resolve policy` replaces this section, for storyman and epicman alike (`${CLAUDE_PLUGIN_ROOT}/skills/routine/references/document-access.md`).

- One rule for an answered entry of the story, of its brainstorm or of its epic. An `Answer: lgtm (<agent>)` resolves like a human answer. The bulk `<epic>.bulk.md` is never an input and never written: `vanadium:bulkman resolve <epic>` copies its answers into the documents.
- Each decision is rewritten into the AC, the context and the Boundaries it touches, and its entry leaves the story or the brainstorm. Reword nothing else: the diff reads entry by entry. A pending entry stays.
- A decision that comes from the epic ends with `Réf : <clé>` / `Ref: <key>`; epicman alone removes its entry from the epic.
- A key the story resolves that the brainstorm still carries as an entry is deleted from the brainstorm and leaves its trace line (§Brainstorm), nothing else in that file.
- A Boundary the decision makes false is corrected.
- An answer corrects a criterion its entry puts in question: the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key. Once the answer is carried, the bare key goes, replaced by `Réf : <clé>` / `Ref: <key>` when the entry is the epic's.
- An answer that contradicts any other criterion or decision cannot be absorbed: nothing of it is written, it stays in its entry, and the report names it with the story and the criterion or the decision. The same for free text that redirects the work instead of answering.
- One exception: an entry, its `Answer:` included, that names the decision of another epic it overrules, by the slug of that epic and the date of one of its structuring decisions, is carried. You return a `Follow-up:` line on that epic, whose epicman writes a new dated decision naming the one it replaces and for what scope, the old line kept as written.
- One decision does not hold an answer: when the answer of a story or of its brainstorm contradicts a line of the epic's `## Décisions structurantes` / `## Structuring decisions`, or changes a block of the story's `## Boundaries`, it is carried into the story and concerns the epic too. epicman writes it in the epic in the same run; storyman names its key in its output.
- An answer of the epic that one story cannot absorb is carried in no story.
- A READY story becomes ACTIVE; no other status changes. A story with no answered entry to carry is left byte for byte.

## Resolved key

`resolved: '<today>'`, in the story frontmatter, is written by the agent that carries the answers into the story, storyman or epicman.

- A brainstorm carried whole (§Brainstorm) always ends by writing it, once the story is written, pending entries or not, even when nothing was carried; a rerun changes only the date.
- Any other run writes it last, only when it carried at least one answered entry into the story, whatever its source.
- One Edit: a `reintegration` line, the legacy name, becomes the `resolved` line; else the `resolved` line is updated, or inserted after `branch`, anchored on its neighbour key line; a story carrying both loses its `reintegration` line in the same write.
- A failed run leaves the key as it was. A status change never removes it. A SUBMITTED, LANDED or DONE story is never rewritten only to rename its key.
- A story with no frontmatter block is first migrated with `vanadium frontmatter migrate <feature directory>`; on a conflict (exit 3) the key is not written and that story is BLOCKED.

## Check

On every story whose content you wrote, in every mode, with or without boss, run `"${CLAUDE_PLUGIN_ROOT}/go/bin/vanadium" harness check doc <story path>` (Windows: `& "${CLAUDE_PLUGIN_ROOT}/go/bin/vanadium.exe" harness check doc <story path>`), with `--dropped <AC key>,…` for the AC you removed on purpose, each named in the report.

- Exit 1 on a `missing section`: fix the header and run the check again.
- The story is finished only on exit 0.
- Exit 5: a wrong path; fix the path, never the document.

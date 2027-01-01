---
name: open-question
description: Format and discipline for Open Questions and Gaps — the single mechanism for surfacing doubts, autonomous judgement calls and missing upstream pieces. To be loaded by epicman, storyman, brainstorm/bsman and designman, and by tddman for the review RLOQ only, whenever something needs an arbitration or cannot be resolved from the sources. Replaces the old *(to validate)* / *(defined autonomously)* inline markers, which are banned.
---

# Open Questions & Gaps

One mechanism for everything an agent cannot — or must not — settle alone. The document body stays clean and assertive; the doubt lives in ONE dedicated `## Open Questions & Gaps` section at the end of the file (epic, story, brainstorm, design doc).

**Inline markers are banned.** Never write `*(to validate)*`, `*(defined autonomously)*` or any equivalent flag inside the content. A statement worth flagging becomes an entry below; a statement not worth an entry is simply asserted.

## Gap vs Open Question

- **Gap** — something missing or contradictory upstream: an absent rule, an undefined UL term, an unknown interface, two incompatible requirements between story, brainstorm and design. Gaps are often blockers — usually to be lifted before implementation can proceed.
- **Open Question** — a real choice to arbitrate: two viable options, or a judgement call you made autonomously that they could plausibly override.

## Format

Two groups, never interleaved: **all Gaps first** (blockers read first), then the Open Questions. Every entry carries a key in its head line, `Gap-<INFIX>-n` or `OQ-<INFIX>-n`:

```
- Gap-FOO-1: <what is missing or contradictory, and where it should come from>
- Proposition: <how to fill or resolve it>
- Rationale: <why this resolution>
- Rloq: true
- Answer:

- OQ-FOO-2: <the question, one line>
- Proposition: <the single answer you recommend>
- Rationale: <the shortest argument that carries the decision>
- Rloq: true
- Answer:
```

`- Rloq:` sits between Rationale and Answer, with the separator of the entry's Rationale line, value `true` or `false`, lowercase: `true` for an entry `relevant-oq` sorted `RLOQ`, `false` for `decide`. Absent, it reads false.

If the section grows, `### Gaps` / `### Open Questions` subheadings may mark the two blocks; the order never changes.

## The key

The key is what lets an entry be found again by lookup instead of by matching its prose word for word. Without it the only identity is the source path plus the exact question text, which is why reformulating a question silently cuts it off from its source.

- `n` runs in a single sequence shared by both types inside one document: `Gap-FOO-1` followed by `OQ-FOO-2` is correct. A number is never reused inside its document, and an existing entry is never renumbered — the number belongs to the entry, not to its position.
- The Infix is the document's own: the epic's for an epic, the story's for a story, and the story's Infix quoted verbatim for a design doc or a brainstorm. A `.brainstorm.md` carries an explicit `infix` key in its frontmatter so its keys can be read without opening the story.
- The same Infix appearing in two documents is accepted. A key identifies an entry inside its own document; the source path tells the documents apart.
- A question moved from a story to its epic (§Lifecycle) keeps its key, whatever its Infix; its number is not given again in the story.
- Entries written before this format have no key, and no sweep migrates them. The owning agent adds the key on its next pass over the document, and no tool ever writes a key into a source document.

The grammar of an entry is the one this skill states: head line, field lines, `Answer:` states. Authors need nothing beyond the rules above.

## Rules

- One Proposition — commit to it. A considered alternative fits in one Rationale sentence; never a menu of options without a stance.
- `Answer:` is born EMPTY. Three writers fill it: the human, on any entry (see Lifecycle); boss in atw or pmf, on an RLOQ, `lgtm (boss atw)` for the Proposition, `lgtm (boss atw) : <option, one line>` for another; the entry's writer, on a `decide` choice, `lgtm (<agent>)`. Reading of a value, surrounding whitespace trimmed: `ok` or `lgtm`, any case, with at most one final `.` or `!` (spaces before it allowed), means "the Proposition is accepted as-is"; `lgtm (<agent>)` and `lgtm (boss atw)[ : <option>]` are signed acceptances (agents never sign `ok`); anything else is the human's own arbitration, free text, including `ok ?`, `ok mais …`, `ok : <option>`, `okay`, `oui`, `yes`, `ok (<agent>)`. An empty Answer means pending, nothing more.
- `- Rloq:` is written once, by the entry's author, when it writes the entry. Nobody rewrites it afterwards: not an answer (the human in the document, a tool that writes the `Answer:` line, `bulker resolve`), not a signature by boss, not the author's own update. An entry written without the line never gains it; its owner may still add its key.
- Ownership — a question lives in one document at a time: the one where it was born, until the agent that carries a brainstorm (storyman for one story, epicman for an epic) moves its entry into the story, or epicman moves into the epic the entry of a story that another story shares (§Lifecycle). Never copy an open entry from another document (story → brainstorm → design cloning is what made entries meaningless). A doubt that follows from an open upstream entry gets no entry: the body follows that entry's Proposition and cites its key (`OQ-FOO-2` in <path>).
- Be selective: the `relevant-oq` skill decides whether a doubt opens an entry, and how its head line is worded. Load it before writing the section.
- Nothing to raise? Omit the section entirely.

## Lifecycle

An entry has three states:

- pending: `Answer:` empty. A document with pending entries is a normal state, never a blocker for the rest of the workflow.
- answered: `Answer:` filled, by the human; by boss in atw or pmf, on an RLOQ; by the entry's writer, on a `decide` choice (`lgtm (<agent>)`).
- resolved: the answer carried into the document body (an assertion, or a dated decision; at epic level a structuring decision), the entry deleted. The question disappears; the decision remains.

`resolve` a document: carry each answered entry where it goes, then delete it from the document. Pending entries stay; a document with no answered entry is not written. An `Answer: lgtm (<agent>)` resolves like a human answer. The owners (storyman, designman, epicman) resolve their own document at every run, not only at submit time: sweep the section first. A brainstorm has no owner agent of its own: the agent that carries it, storyman for one story (`update <feature> with brainstorm`), epicman for the stories of an epic (`update <epic> with brainstorms`, `resolve <epic>`), carries its answers into the story body, moves its pending entries into the story's section, and leaves in the brainstorm one trace line per entry, `- <key> — <question> → story`, under `## Questions reportées` / `## Moved questions`. A trace line is not an entry: nobody answers, counts or resolves it. `update` names only an entry coming from outside the document: an event, a delivery, a brainstorm.

A question two stories or more of an epic share is one entry of the epic. epicman writes it there, or moves there, as is and with its key, the pending entry of the story where it was born; each story follows its Proposition and cites its key.

The human answers in the document, in the epic's bulk, or from a tool that writes the `Answer:` line. Such a tool writes `lgtm`, `ok` (meaning: §Rules) or the free text into the entry's empty `Answer:` line, unsigned, like an answer typed in an editor; `bulker resolve` copies a bulk answer verbatim into that same line. An Answer already filled in the document wins over the bulk.

An answer corrects a criterion its entry puts in question: the entry names the criterion or its rule, or the criterion was written on the entry's Proposition and cites its key. An answer the body cannot absorb (it contradicts a criterion its entry does not put in question, or another decision, unless its entry, the `Answer:` included, names the decision of another epic it overrules, by that epic's slug and the date of the decision), or free text that redirects the work instead of answering, resolves nothing: the entry stays and the agent's report names it.

Legacy: a `Note: lgtm` line found in an older document carries no information (it was prefilled by agents), treat it as an empty `Answer:`.

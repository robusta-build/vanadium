---
feature: epic-writing
infix: EPIC_WRITING
status: ACTIVE
dependsOn: ddd-definitions, domain-discovery
---

# Story : Epics written around the domains of the project

## Story

As Nicolas, I want epicman to write markedly better epics, built on Simplified DDD, so that an epic says which domains and aggregates it changes before saying which stories it holds.

## Context & goal

The epic names this story in one line: "a markedly better writing of the epics, built on Simplified DDD". What "better" means is not written anywhere yet. The open questions below ask it; the AC follow their Propositions and are rewritten once Nicolas has answered.

Once the domains and aggregates exist (ddd-definitions, domain-discovery), an epic can say which of them it creates or changes, which satellites it uses, which transactions it proposes. The epic template lives in `references/epicman/`, its writer is epicman.

If the answers rewrite more than the epic template and epicman, this story becomes an epic of its own (OQ-EPIC_WRITING-2).

## Acceptance Criteria

- AC-EPIC_WRITING-1 : Given a project with `vanadium/ddd/domains.md`, When epicman creates or restructures an epic, Then the epic names the domains it touches and the aggregates it creates or changes, each linked to its `aggregates.md` (per OQ-EPIC_WRITING-1)
- AC-EPIC_WRITING-2 : Given an epic that uses an aggregate of another domain, When epicman writes it, Then the aggregate is named as a satellite with its owner domain, and the transactions it implies are proposed, never imposed
- AC-EPIC_WRITING-3 : Given the business edge cases, When they are replayed, Then a project with one domain and no `aggregates.md` gets an epic naming that domain only, with no empty section ; an existing epic is changed only when epicman restructures it (per OQ-EPIC_WRITING-3) ; no word dropped by Simplified DDD appears in an epic

## Boundaries

No figure: only the app `vanadium` changes and nothing points into an app.

- CLI API of app `vanadium` — modified: the epic template and epicman write the domains, aggregates, satellites and transactions an epic touches

## Open Questions & Gaps

- OQ-EPIC_WRITING-1: What should a better epic say that today's epics do not: mainly the domains and aggregates it touches, or something else you have in mind (shorter context, clearer To do, other)?
- Proposition: a short section after the Feature Statement naming the domains touched, the aggregates created or changed, the satellites used and the transactions proposed; the rest of the template unchanged.
- Rationale: it is the part "built on Simplified DDD" can bring and that no epic carries today; anything else you want goes in your answer.
- Rloq: true
- Answer:

- OQ-EPIC_WRITING-2: Does this stay one story of this epic, limited to the epic template and epicman, or become an epic of its own?
- Proposition: one story, limited to the epic template and epicman; anything wider becomes a new epic written after this one.
- Rationale: the Proposition of the first question fits one template and one agent; a wider rewrite deserves its own To do.
- Rloq: true
- Answer:

- OQ-EPIC_WRITING-3: Are the existing epics rewritten in the new form, or only the new epics and those epicman restructures?
- Proposition: only new epics and those epicman restructures; no sweep over existing epics.
- Rationale: a sweep rewrites dozens of documents of several projects for no delivery.
- Rloq: true
- Answer:

## Documentation updates

- change the description of an epic in `skills/routine/references/ubiquitous-language.md` — why: an epic names its domains and aggregates

## Dependencies

- ddd-definitions: the words an epic uses.
- domain-discovery: the `domains.md` and `aggregates.md` an epic links.

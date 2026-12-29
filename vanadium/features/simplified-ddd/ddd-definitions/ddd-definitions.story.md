---
feature: ddd-definitions
infix: DDD_DEFINITIONS
status: ACTIVE
---

# Story : The Simplified DDD words, written in the skill `ddd`

## Story

As Nicolas, I want the words of Simplified DDD defined once in a skill `ddd` carried by the plugin, so that every agent, in every project, speaks of domains, aggregates and satellites the same way and never brings back the vocabulary of classic DDD.

## Context & goal

First story of the epic: the agents must know where they stand before a skill finds domains (domain-discovery) or an epic is written around them (epic-writing). Projects import the skills of the plugin, not this repository: the definitions live in the skill itself, never read from `vanadium/ubiquitous-language/vanadium.ul.md` nor from the README.

This repository's `vanadium.ul.md` says today that the words are "defined in this file by the epic `simplified-ddd`": that sentence becomes a link to the skill.

## The six words

Content decided by Nicolas, to be written in a few lines each:

- domain — a part of the business with its own UL file. A project starts with 1 to 3, more only when the initial request names them; a complex project of several months and several people ends with 7 or 8.
- aggregate — a composition of entities, modified preferably in a single transaction. It belongs to one domain and carries no version number by default. There is no root aggregate: there are only aggregates.
- satellite — an aggregate used in a domain other than its own.
- entity — an object with an ID saved in the base. The lowest level, almost never named in documents.
- transaction — aggregates work together through transactions; documents propose them, never impose them.
- bounded context — the boundary between domains, drawn in the LikeC4 block of `vanadium/ddd/domains.md` (element kind `domain`, one arrow per satellite from the domain that uses it to the domain that owns it), not discussed further.

Not used: value object, invariant (a rule is a rule), core, supporting and generic classes, root aggregate.

## Acceptance Criteria

- AC-DDD_DEFINITIONS-1 : Given the plugin installed in any project, with or without a `vanadium/` folder, When an agent loads the skill `ddd`, Then it reads the six words above, each defined in a few lines, without opening a file of this repository
- AC-DDD_DEFINITIONS-2 : Given the skill `ddd`, When Nicolas reads the definition of aggregate, Then it says composition of entities, modified preferably in one transaction, belonging to one domain, a satellite when used in another, no version number by default, and that no root aggregate exists
- AC-DDD_DEFINITIONS-3 : Given the skill `ddd`, When Nicolas reads transaction and bounded context, Then transactions are proposed and never imposed, and the bounded contexts are drawn in the LikeC4 block of `domains.md`, element kind `domain`, one arrow per satellite
- AC-DDD_DEFINITIONS-4 : Given this repository, When Nicolas opens `vanadium/ubiquitous-language/vanadium.ul.md`, Then it links the skill `ddd` for the words of Simplified DDD and carries no copy of their definitions
- AC-DDD_DEFINITIONS-5 : Given an agent that writes a document naming a domain, an aggregate, a satellite or a transaction, When it starts writing, Then it loads the skill `ddd` (agents per OQ-DDD_DEFINITIONS-1)
- AC-DDD_DEFINITIONS-6 : Given the business edge cases, When they are replayed, Then the skill names value object, invariant, core, supporting and generic classes and root aggregate in one line as not used, and defines none of them ; the plugin glossary `skills/routine/references/ubiquitous-language.md` keeps the words of the pipeline and copies no Simplified DDD definition ; the skill carries no former name of the plugin and names no other project of Nicolas nor its tools

## Boundaries

No figure: only the app `vanadium` changes and nothing points into an app.

- CLI API of app `vanadium` — modified: new skill `ddd`, internal to Vanadium, loaded by agents and not proposed as a command; this story writes its definitions, domain-discovery adds its method

## Open Questions & Gaps

- OQ-DDD_DEFINITIONS-1: Which agents load the skill `ddd` as soon as the definitions exist: none until domains are discovered, or the document writers whenever a document names a domain, an aggregate or a transaction?
- Proposition: epicman, storyman, designman and docman load it when the document they write names a domain, an aggregate, a satellite or a transaction; the other agents never load it.
- Rationale: the definitions exist so that the AI knows where it stands; the writers are the ones that could bring back classic DDD words, the coding agents read the documents.
- Rloq: true
- Answer:

## Documentation updates

- change the presentation of Simplified DDD in `vanadium/ubiquitous-language/vanadium.ul.md` — why: the definitions moved to the skill `ddd`
- change the list of skills in `README.md`, if it lists them — why: a new internal skill `ddd`

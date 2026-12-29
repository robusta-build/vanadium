---
feature: domain-discovery
infix: DOMAIN_DISCOVERY
status: ACTIVE
dependsOn: ddd-definitions
---

# Story : The skill `ddd` finds the domains and aggregates of a project

## Story

As Nicolas, I want the skill `ddd` to find the starting domains and aggregates of a project and write them in `vanadium/ddd/`, so that a project is shaped around its domains from its first weeks, and an imported project gets its domains without my drawing them by hand.

## Context & goal

The places exist since vanadium-folder: `vanadium/ddd/domains.md` (a `# Domains` title, one bullet per domain linking its `.ul.md`, read by `/vanadium:start`), `vanadium/ddd/<domain>/aggregates.md`, `vanadium/ubiquitous-language/<domain>.ul.md`. Every migrated project starts with one domain named after it and no `aggregates.md`. This story gives the skill `ddd` its method; the words come from ddd-definitions.

Three cases, decided by Nicolas, written very simply in the skill:

- A project started or imported without Vanadium documents: the compiler graph gives the types, the agent derives the domains and aggregates from it. No compiler: the agent searches the text alone. The agent never guesses types without the compiler when one is available.
- A project with its Vanadium documents: its domains are those of `vanadium/ddd/` and `vanadium/ubiquitous-language/`; the skill adds the aggregates it finds.
- In every case, what the code shows must agree with these documents.

No tree-sitter, no new executable. A domain is decided by Nicolas, never added by a documentation run: discovery runs on his request only (OQ-DOMAIN_DISCOVERY-1).

## Acceptance Criteria

- AC-DOMAIN_DISCOVERY-1 : Given a project with code and a compiler but no `vanadium/ddd/`, When Nicolas asks the skill `ddd` for its domains, Then the types come from the compiler graph, and `domains.md` lists 1 to 3 domains, each with its `.ul.md` created with a title and one line
- AC-DOMAIN_DISCOVERY-2 : Given a project with code and no compiler on the machine, When discovery runs, Then the domains come from a text search alone, and the report says the compiler graph was not used and why
- AC-DOMAIN_DISCOVERY-3 : Given an empty project and an initial request, When discovery runs, Then `domains.md` lists 1 to 3 domains, more only when the request names them, and no `aggregates.md` is written
- AC-DOMAIN_DISCOVERY-4 : Given a project whose `domains.md` already lists its domains, When discovery runs, Then the domain list is kept as written, and each domain where aggregates are found gets `vanadium/ddd/<domain>/aggregates.md` in the format of OQ-DOMAIN_DISCOVERY-2
- AC-DOMAIN_DISCOVERY-5 : Given a project with several domains and an aggregate used outside its own domain, When discovery writes `domains.md`, Then a LikeC4 block of element kind `domain` draws one arrow per satellite, from the domain that uses it to the domain that owns it, and the bullets stay as `/vanadium:start` reads them
- AC-DOMAIN_DISCOVERY-6 : Given the business edge cases, When they are replayed, Then the code and the documents disagree (an aggregate the code no longer has, a type matching no domain): nothing is written on that point and the report names each disagreement ; a domain with one aggregate only stays a domain ; an existing domain is never split nor renamed ; a `.ul.md` already present is kept byte for byte ; no root aggregate, value object nor version number is written

## Boundaries

No figure: only the app `vanadium` changes and nothing points into an app.

- CLI API of app `vanadium` — modified: the skill `ddd` gains the discovery method; it writes `vanadium/ddd/domains.md` (bullets unchanged, plus one LikeC4 block of the bounded contexts), `vanadium/ddd/<domain>/aggregates.md` and the `.ul.md` of a new domain. `/vanadium:start` and docman read these files and do not change.

## Open Questions & Gaps

- OQ-DOMAIN_DISCOVERY-1: What starts a domain discovery: Nicolas asking for it by name, or epicman on its own when a project has no `domains.md` or one domain only?
- Proposition: Nicolas's request only ("find the domains", "ddd discover"); epicman, meeting a project with one domain only, proposes the request in its report and writes nothing in `vanadium/ddd/`.
- Rationale: a domain is decided by Nicolas, never added by a run he did not ask for; a proposal in the report costs nothing.
- Rloq: true
- Answer:

- OQ-DOMAIN_DISCOVERY-2: What does `aggregates.md` hold: the aggregates alone, or also the satellites the domain uses and the transactions proposed between aggregates?
- Proposition: a `# Aggregates of <domain>` title, one bullet per aggregate `- <Aggregate> — <one line> — entities: <A>, <B>`, then a `## Satellites` list (aggregate, owner domain), then a `## Transactions` list of proposed transactions, each one line; the last two omitted when empty.
- Rationale: satellites and transactions are the two links between aggregates that steer code; one file per domain keeps them next to the aggregates they join.
- Rloq: true
- Answer:

## Documentation updates

- change the description of `vanadium/ddd/` in `skills/routine/references/ubiquitous-language.md` — why: `domains.md` carries a bounded contexts figure, `aggregates.md` gets a format
- change the `README.md` section on Simplified DDD, if one exists — why: how to ask for a discovery

## Dependencies

- ddd-definitions: the words the method uses, in the same skill.

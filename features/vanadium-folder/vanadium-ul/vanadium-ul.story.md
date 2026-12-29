---
feature: vanadium-ul
infix: VANADIUM_UL
status: ACTIVE
---

# Story : This repository's UL file, opening Simplified DDD

## Story

As Nicolas, I want this repository to carry its own `vanadium/ubiquitous-language/vanadium.ul.md`, listed by `vanadium/ddd/domains.md`, so that Simplified DDD has a place to be presented and the epic `simplified-ddd` a file to write its definitions in.

## Context & goal

The repository has no project UL today: its only glossary is the plugin glossary `skills/routine/references/ubiquitous-language.md`, which names the pipeline and stays where it is. Following the epic's decision on domains, the project starts with one domain named after it, `vanadium`, listed alone by `domains.md`, with no `aggregates.md`.

This story creates the two files and their place, nothing more. `vanadium.ul.md` opens with a short presentation of Simplified DDD: the few notions of DDD that steer code, kept by Nicolas after ten years of practice, the rest dropped. The words themselves (domain, aggregate, satellite, entity, transaction, bounded context) are written by the story ddd-definitions of the epic `simplified-ddd`. The README says nothing of it.

## Acceptance Criteria

- AC-VANADIUM_UL-1 : Given this repository, When Nicolas opens `vanadium/ubiquitous-language/vanadium.ul.md`, Then he reads in a few lines what Simplified DDD is and that its words come with the epic `simplified-ddd`
- AC-VANADIUM_UL-2 : Given this repository, When Nicolas opens `vanadium/ddd/domains.md`, Then it lists one domain, `vanadium`, linked to its UL file, and no `vanadium/ddd/vanadium/aggregates.md` exists
- AC-VANADIUM_UL-3 : Given a session started in this repository once domain-ul is delivered, When `/vanadium:start` loads the project context, Then it reads `vanadium.ul.md` as the UL of the domain `vanadium`
- AC-VANADIUM_UL-4 : Given the business edge cases, When they are replayed, Then the README carries no presentation of Simplified DDD ; the plugin glossary stays in `skills/routine/references/` and is neither moved nor copied into `vanadium.ul.md` ; neither file carries a former name of the plugin

## Boundaries

No API touched: two Markdown files of this repository, read through the change domain-ul makes to `/vanadium:start`.

## Open Questions & Gaps

- OQ-VANADIUM_UL-1: Does this story wait for domain-ul, which fixes the format of `domains.md` that start reads, or come first and set that format itself?
- Proposition: wait for domain-ul: `dependsOn: domain-ul`, and `domains.md` follows the format domain-ul fixes.
- Rationale: `domains.md` is read by start; two stories fixing its format would diverge, and domain-ul owns the reader.
- Rloq: true
- Answer: lgtm (boss atw)

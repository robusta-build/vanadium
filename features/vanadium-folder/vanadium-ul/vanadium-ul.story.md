---
feature: vanadium-ul
infix: VANADIUM_UL
status: ACTIVE
resolved: '2026-12-29'
dependsOn: domain-ul
---

# Story : This repository's UL file, opening Simplified DDD

## Story

As Nicolas, I want this repository to carry its own `vanadium/ubiquitous-language/vanadium.ul.md`, listed by `vanadium/ddd/domains.md`, so that Simplified DDD has a place to be presented and the epic `simplified-ddd` a file to write its definitions in.

## Context & goal

The repository has no project UL today: its only glossary is the plugin glossary `skills/routine/references/ubiquitous-language.md`, which names the pipeline and stays where it is. Following the epic's decision on domains, the project starts with one domain named after it, `vanadium`, listed alone by `domains.md`, with no `aggregates.md`.

This story waits for domain-ul, which owns the reader of `domains.md` in `/vanadium:start`: `domains.md` follows the format domain-ul fixes, one bullet `- vanadium — <one line> — [vanadium.ul.md](../ubiquitous-language/vanadium.ul.md)`.

It is coded right after domain-ul, before this repository's own migration: the two files exist when layout-migrate runs here, and layout-migrate keeps them byte for byte, as it keeps every file already under `vanadium/`. The story does not wait for projects-migration.

This story creates the two files and their place, nothing more. `vanadium.ul.md` opens with a short presentation of Simplified DDD: the few notions of DDD that steer code, kept by Nicolas after ten years of practice, the rest dropped. The words themselves (domain, aggregate, satellite, entity, transaction, bounded context) are written by the story ddd-definitions of the epic `simplified-ddd`. The words of the pipeline (story, RLOQ, bulk) stay in the plugin glossary, which `vanadium.ul.md` links. The README says nothing of it.

## Acceptance Criteria

- AC-VANADIUM_UL-1 : Given this repository, When Nicolas opens `vanadium/ubiquitous-language/vanadium.ul.md`, Then he reads in a few lines what Simplified DDD is, that its words come with the epic `simplified-ddd`, and a link to the plugin glossary for the words of the pipeline
- AC-VANADIUM_UL-2 : Given this repository, When Nicolas opens `vanadium/ddd/domains.md`, Then it lists one domain, `vanadium`, linked to its UL file, and no `vanadium/ddd/vanadium/aggregates.md` exists
- AC-VANADIUM_UL-3 : Given a session started in this repository once domain-ul is delivered, When `/vanadium:start` loads the project context, Then it prints neither a `vanadium/ddd/domains.md: absent` nor a `vanadium.ul.md: absent` line
- AC-VANADIUM_UL-4 : Given the business edge cases, When they are replayed, Then the README carries no presentation of Simplified DDD ; the plugin glossary stays in `skills/routine/references/` and none of its entries is copied into `vanadium.ul.md` ; neither file carries a former name of the plugin ; layout-migrate run afterwards on this repository leaves both files byte for byte and still migrates the rest of the repository

## Boundaries

No API touched: two Markdown files of this repository, read through the change domain-ul makes to `/vanadium:start`.

---
feature: vanadium-ul
infix: VANADIUM_UL
status: SUBMITTED
statusDate: '2026-12-29'
commit: '83f2290'
resolved: '2026-12-29'
dependsOn: domain-ul
---

# Story : This repository's UL file, opening Simplified DDD

## Story

As Nicolas, I want this repository to carry its own `vanadium/ubiquitous-language/vanadium.ul.md`, listed by `vanadium/ddd/domains.md`, so that Simplified DDD has a place to be presented and the epic `simplified-ddd` a file to write its definitions in.

## Context & goal

The repository starts with one domain, `vanadium`, listed alone by `domains.md` in the format domain-ul fixes, with no `aggregates.md`. `vanadium.ul.md` presents Simplified DDD in a few lines and links the plugin glossary for the words of the pipeline; the words of Simplified DDD come with the story ddd-definitions of the epic `simplified-ddd`. Both files land before this repository's own migration, which keeps them byte for byte.

## Delivered

### Requirements

- R-VANADIUM_UL-01 : `vanadium/ubiquitous-language/vanadium.ul.md` exists, opens with a `#` title naming the domain `vanadium`, then a few lines presenting Simplified DDD: the notions of DDD that steer code, kept by Nicolas after ten years of practice, the rest dropped.
- R-VANADIUM_UL-02 : the same file says its words (domain, aggregate, satellite, entity, transaction, bounded context) come with the epic `simplified-ddd`, and links the plugin glossary `skills/routine/references/ubiquitous-language.md` for the words of the pipeline. It carries no definition and no section waiting for one: ddd-definitions adds its own.
- R-VANADIUM_UL-03 : `vanadium/ddd/domains.md` is `# Domains`, then exactly one bullet: `- vanadium — <one line> — [vanadium.ul.md](../ubiquitous-language/vanadium.ul.md)`.
- R-VANADIUM_UL-04 : no `vanadium/ddd/vanadium/` folder, so no `aggregates.md`.
- R-VANADIUM_UL-21 : `README.md` and `skills/routine/references/ubiquitous-language.md` are not modified; no entry of the plugin glossary is copied into `vanadium.ul.md`.
- R-VANADIUM_UL-22 : neither file carries a former name of the plugin.
- R-VANADIUM_UL-41 : the files land after domain-ul and before layout-migrate runs on this repository; layout-migrate keeps them byte for byte (AC-LAYOUT_MIGRATE-7 in [layout-migrate](../layout-migrate/layout-migrate.story.md)).

### Acceptance Criteria

- AC-VANADIUM_UL-1 : Given this repository, When Nicolas opens `vanadium/ubiquitous-language/vanadium.ul.md`, Then he reads in a few lines what Simplified DDD is, that its words come with the epic `simplified-ddd`, and a link to the plugin glossary for the words of the pipeline
- AC-VANADIUM_UL-2 : Given this repository, When Nicolas opens `vanadium/ddd/domains.md`, Then it lists one domain, `vanadium`, linked to its UL file, and no `vanadium/ddd/vanadium/aggregates.md` exists
- AC-VANADIUM_UL-3 : Given a session started in this repository once domain-ul is delivered, When `/vanadium:start` loads the project context, Then it prints neither a `vanadium/ddd/domains.md: absent` nor a `vanadium.ul.md: absent` line
- AC-VANADIUM_UL-4 : Given the business edge cases, When they are replayed, Then the README carries no presentation of Simplified DDD ; the plugin glossary stays in `skills/routine/references/` and none of its entries is copied into `vanadium.ul.md` ; neither file carries a former name of the plugin ; layout-migrate run afterwards on this repository leaves both files byte for byte and still migrates the rest of the repository

## Boundaries

No API touched: two Markdown files of this repository, read through the change domain-ul makes to `/vanadium:start`.

## Decisions

- 2026-12-29 — AC-VANADIUM_UL-3 met by reading: both files sit where `/vanadium:start` reads them, the command was not run. Why: static files at the paths the domain-ul reader expects.
- 2026-12-29 — layout-migrate checked on a throwaway clone of this repository: both files kept byte for byte. Why: checks AC-VANADIUM_UL-4 without migrating the real repository.

## Dependencies

- domain-ul: format of `domains.md` and reader in `/vanadium:start` — lifted.

---
feature: vanadium-ul
infix: VANADIUM_UL
status: IMPLEMENTED
statusDate: '2026-12-29'
commit: '83f2290'
sources: '[story](vanadium-ul.story.md), [brainstorm](vanadium-ul.brainstorm.md), [epic](../vanadium-folder.epic.md)'
---

# Design: This repository's UL file, opening Simplified DDD

Status note: validated by boss atw

## Goal

Create two Markdown files at the root of this repository: `vanadium/ubiquitous-language/vanadium.ul.md`, a short presentation of Simplified DDD linking the plugin glossary, and `vanadium/ddd/domains.md`, listing the single domain `vanadium`. No code, no agent, no Go change. Why: [story](vanadium-ul.story.md).

## Boundaries

No API touched: two Markdown files read by `/vanadium:start` through the CLI API of app `vanadium` that domain-ul modifies.

## Technical Constraints

- Both files are plain Markdown, English, no hard wrap, no frontmatter.
- Relative links resolve from the file's own folder: from `vanadium/ubiquitous-language/` the plugin glossary is `../../skills/routine/references/ubiquitous-language.md`; from `vanadium/ddd/` the UL file is `../ubiquitous-language/vanadium.ul.md`.
- `domains.md` follows the format fixed by domain-ul ([story](../domain-ul/domain-ul.story.md) §Boundaries), which start parses: a `# Domains` title, then one bullet per domain.

## Requirements

Files:

- R-VANADIUM_UL-01: `vanadium/ubiquitous-language/vanadium.ul.md` exists, opens with a `#` title naming the domain `vanadium`, then a few lines presenting Simplified DDD: the notions of DDD that steer code, kept by Nicolas after ten years of practice, the rest dropped.
- R-VANADIUM_UL-02: the same file says its words (domain, aggregate, satellite, entity, transaction, bounded context) come with the epic `simplified-ddd`, and links the plugin glossary `skills/routine/references/ubiquitous-language.md` for the words of the pipeline. It carries no definition and no section waiting for one: ddd-definitions adds its own.
- R-VANADIUM_UL-03: `vanadium/ddd/domains.md` is `# Domains`, then exactly one bullet: `- vanadium — <one line> — [vanadium.ul.md](../ubiquitous-language/vanadium.ul.md)`.
- R-VANADIUM_UL-04: no `vanadium/ddd/vanadium/` folder, so no `aggregates.md`.

Untouched:

- R-VANADIUM_UL-21: `README.md` and `skills/routine/references/ubiquitous-language.md` are not modified; no entry of the plugin glossary is copied into `vanadium.ul.md`.
- R-VANADIUM_UL-22: neither file carries a former name of the plugin.

Order:

- R-VANADIUM_UL-41: the files land after domain-ul and before layout-migrate runs on this repository; layout-migrate keeps them byte for byte (AC-LAYOUT_MIGRATE-7 in [layout-migrate](../layout-migrate/layout-migrate.story.md)).

## Acceptance Criteria

- AC-VANADIUM_UL-1 : Given this repository, When Nicolas opens `vanadium/ubiquitous-language/vanadium.ul.md`, Then he reads in a few lines what Simplified DDD is, that its words come with the epic `simplified-ddd`, and a link to the plugin glossary for the words of the pipeline
- AC-VANADIUM_UL-2 : Given this repository, When Nicolas opens `vanadium/ddd/domains.md`, Then it lists one domain, `vanadium`, linked to its UL file, and no `vanadium/ddd/vanadium/aggregates.md` exists
- AC-VANADIUM_UL-3 : Given a session started in this repository once domain-ul is delivered, When `/vanadium:start` loads the project context, Then it prints neither a `vanadium/ddd/domains.md: absent` nor a `vanadium.ul.md: absent` line
- AC-VANADIUM_UL-4 : Given the business edge cases, When they are replayed, Then the README carries no presentation of Simplified DDD ; the plugin glossary stays in `skills/routine/references/` and none of its entries is copied into `vanadium.ul.md` ; neither file carries a former name of the plugin ; layout-migrate run afterwards on this repository leaves both files byte for byte and still migrates the rest of the repository

Edge cases to test:

- Both relative links resolve: the glossary link from `vanadium.ul.md`, the UL link from `domains.md`.
- A pipeline term (story, RLOQ, bulk) appears in `vanadium.ul.md` only through the link, never defined there.
- layout-migrate run on this repository afterwards does not report it as already migrated because `vanadium/` exists.

## Dependencies

- Depends on: domain-ul (format of `domains.md`, reader in `/vanadium:start`; AC-VANADIUM_UL-3 is checkable only once it is delivered).
- Blocks: the run of layout-migrate on this repository (projects-migration); ddd-definitions of the epic `simplified-ddd`, which writes its definitions in `vanadium.ul.md`.

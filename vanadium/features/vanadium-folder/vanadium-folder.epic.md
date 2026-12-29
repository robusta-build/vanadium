---
epic: vanadium-folder
infix: VANADIUM_FOLDER
version: MVP
module: plugin
---

# Epic : Every Vanadium file of a project lives in `./vanadium`

## Feature Statement

As Nicolas, I want the documents, the ubiquitous language and the configuration Vanadium keeps in a project gathered in one `./vanadium` folder at its root, with one UL file per domain, so that the Simplified DDD that follows has a place to live and the root of a project carries no more scattered Vanadium files.

## Context

First epic of the Simplified DDD workstream, Nicolas's long-term direction for Vanadium. It only moves things: the meaning of a domain, an aggregate or a satellite comes with the following epics.

Target layout, at the root of every project:

```
vanadium/
  vanadium.yaml                       project configuration (today ./vanadium.yaml)
  vanadium/features/                           epics and stories (today ./features), archives included
  ddd/
    domains.md                        the domains of the project
    <domain>/aggregates.md            the aggregates of one domain
  ubiquitous-language/
    <domain>.ul.md                    the UL of one domain (today ./ubiquitous-language.md)
```

Inventory of the plugin, `git grep` outside `vanadium/features/` and `go/bin/`, 2026-12-29:

- `vanadium/features/`: 558 occurrences in 110 files. In `go/`, 136 `Design:` header comments, 324 lines of tests and testdata, 32 lines of code and package docs; two hard-coded joins (`harness/stories.go` `featuresDir`, `hook/audit.go` `featureFolders`); the bulker reads the target it is given. Outside `go/`: agents 44 in 11 files (wkbot 13, donebot 11, boss 7), skills 7, evals 6, docs 4, commands 2, README 2.
- `ubiquitous-language.md`: 22 occurrences in 14 files. Most name the plugin glossary `skills/routine/references/ubiquitous-language.md`, which stays; the project UL is read by `/vanadium:start`, written by docman, cited by `docs/CLAUDE.template.md`, the schematic and boundaries skills.
- `vanadium.yaml`: 57 occurrences in 24 files, 49 of them in `go/` (`config.File`, joined to the project root).
- Inside `vanadium/features/` of this repository, 839 lines carry a `vanadium/features/` path.

The projects of `sky.yaml`, read on 2026-12-29:

- rooftop, infra, mts, chloe, stheno, pyramids, massmar, ubuntu-system: a root `vanadium/features/` (4 to 26 epics) and a root `ubiquitous-language.md` (28 to 228 lines).
- vanadium: `vanadium/features/` (14 epics, `beta-release` untracked), no root UL.
- No project has a `vanadium.yaml`. Every project but ubuntu-system has a `rooftop.yaml`, Skyscraper's project file, whose `features` and `context.ubiquitousLanguage` keys name the old paths.
- Open worktrees: mts 4, vanadium 3, pyramids 3, rooftop 2, massmar 2. Uncommitted files on 2026-12-29: infra 6, rooftop 1, vanadium 1.

Order and release:

- layout-docs, layout-executable and domain-ul rewrite the same agents and Go packages: they run one after the other on one branch and reach `develop` together, as the rename did.
- layout-migrate is a throwaway tool outside the plugin, projects-migration its use: all the projects of `sky.yaml` the same day, this repository included, `beta-release` with it, then the tool is deleted.

Skyscraper (module `skyscraper` of rooftop) reads the bulks under a root `vanadium/features/` hard-coded in its `state_model`: it breaks on the migrated projects until rooftop changes it.

Next epics of the workstream, written afterwards: `simplified-ddd`, which explains Simplified DDD to the agents; a DDD skill internal to Vanadium that finds the domains of a project; a small executable that turns LikeC4 blocks into images embedded in the Markdown, the LikeC4 source kept as a reference at the end of the document; a markedly better writing of the epics.

## Boundaries

Names are sketches, fixed by designman. Zoom: apps and modules. The migration tool is outside the plugin and crosses none of its APIs.

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
    description 'layout-docs, domain-ul'
  }
  go = module {
    #modified
    description 'layout-executable'
  }
  user = external 'Nicolas at a CLI'
  skyscraper = external 'Skyscraper (rooftop)'
  vanadium -> go 'CLI'
  user -> go 'CLI'
  skyscraper -> go 'CLI'
}
```

- CLI API of module `go` — modified: every command reads and writes the project under `vanadium/` (layout-executable), except `.harness-state.json` and `.harness-denied.jsonl`, which stay at the root; no new command
- CLI API of app `vanadium` — modified: `/vanadium:start` reads `vanadium/ddd/domains.md` and the `*.ul.md` of `vanadium/ubiquitous-language/` instead of `ubiquitous-language.md` (domain-ul); `domains.md` is a `# Domains` title and one bullet per domain linking its `.ul.md`; docman writes a `<domain>.ul.md`, never `domains.md`

## Done

- [layout-docs](layout-docs/layout-docs.story.md) — Agents, skills, routine, glossary, README, docs and CLAUDE template name the paths under `vanadium/` — submitted
- [layout-executable](layout-executable/layout-executable.story.md) — The executable reads and writes features, bulks and configuration under `vanadium/`; tests and testdata follow — submitted
- [domain-ul](domain-ul/domain-ul.story.md) — One UL file per domain under `vanadium/ubiquitous-language/`, listed by `ddd/domains.md`, read by start, written by docman — submitted
- [layout-migrate](layout-migrate/layout-migrate.story.md) — Throwaway deterministic tool outside the plugin: git mv, paths and `rooftop.yaml` keys rewritten, tested on one project — submitted
- [vanadium-ul](vanadium-ul/vanadium-ul.story.md) — This repository's `vanadium/ubiquitous-language/vanadium.ul.md`, introducing Simplified DDD, listed by `vanadium/ddd/domains.md` — submitted

## To do

- projects-migration — The nine projects of `sky.yaml` and their open branches migrated the same day, then the tool deleted — not-ready

## Structuring decisions

- 2026-12-29 — Vanadium turns toward a Simplified DDD, over several epics; this one only changes the layout of the projects. Decided by Nicolas.
- 2026-12-29 — Every Vanadium file of a project lives under one root folder named `vanadium/`, a name not open to discussion: `vanadium/features`, `vanadium/ddd` (`domains.md`, `<domain>/aggregates.md`), `vanadium/ubiquitous-language/<domain>.ul.md`, and the configuration file. Decided by Nicolas.
- 2026-12-29 — All the projects of `sky.yaml` are migrated at the same time. Decided by Nicolas.
- 2026-12-29 — No compatibility with the former layout: the agents and the executable read `vanadium/` only, as the rename read `vanadium` only. Decided by Nicolas.
- 2026-12-29 — This epic goes before harness-tuning; the untracked epic beta-release moves with the rest. Decided by Nicolas.
- 2026-12-29 — The projects migrate now, without waiting for Skyscraper: Skyscraper breaks on the migrated projects, accepted. Decided by Nicolas. Ref: Gap-VANADIUM_FOLDER-1
- 2026-12-29 — The migration rewrites the `features` and `context.ubiquitousLanguage` keys of `rooftop.yaml` immediately, whatever Skyscraper accepts. Decided by Nicolas. Ref: OQ-VANADIUM_FOLDER-2
- 2026-12-29 — The configuration file is `vanadium/vanadium.yaml`; only its folder changes. Decided by Nicolas. Ref: OQ-VANADIUM_FOLDER-3
- 2026-12-29 — A project starts with one domain named after it: `vanadium/ubiquitous-language/<project>.ul.md`, listed alone by `vanadium/ddd/domains.md`, no `aggregates.md`; the UL is split when it grows. Decided by Nicolas. Ref: OQ-VANADIUM_FOLDER-4
- 2026-12-29 — No migration command in the plugin and no migration by AI: layout-migrate is a deterministic in-house tool, outside the plugin and its distribution, tested on one project, run on the others, then deleted. Only Nicolas uses Vanadium and the layout stays fixed afterwards. Decided by Nicolas. Ref: OQ-VANADIUM_FOLDER-5
- 2026-12-29 — No SessionStart notice for a project still in the former layout. Decided by Nicolas. Ref: OQ-VANADIUM_FOLDER-6
- 2026-12-29 — Each branch kept open is migrated in its worktree right after its main branch; an abandoned branch is left as is. Decided by Nicolas. Ref: OQ-VANADIUM_FOLDER-7
- 2026-12-29 — This repository gets `vanadium/ubiquitous-language/vanadium.ul.md`, which presents Simplified DDD and carries Nicolas's DDD definitions; not the README. The plugin glossary stays in `skills/routine/references/`. Decided by Nicolas. Ref: OQ-VANADIUM_FOLDER-8
- 2026-12-29 — layout-migrate lives in `go/cmd/layout-migrate`, run with `go run`, deleted with its tests once projects-migration is done. The build compiles only `./cmd/vanadium` and `./cmd/launch`, so it never reaches `go/bin` nor the distribution. Decided by epicman. Ref: OQ-VANADIUM_FOLDER-9
- 2026-12-29 — `vanadium/ddd/domains.md` is a `# Domains` title, then one bullet per domain: `- <domain> — <one line> — [<domain>.ul.md](../ubiquitous-language/<domain>.ul.md)`. layout-migrate writes it, `/vanadium:start` reads it, simplified-ddd adds to it later. Decided by boss (atw). Ref: OQ-DOMAIN_UL-1
- 2026-12-29 — docman writes only `<domain>.ul.md`, never `domains.md`; the list of domains is written by layout-migrate, vanadium-ul and later simplified-ddd. A domain is decided by Nicolas, never added by a documentation run. Decided by boss (atw). Ref: Gap-DOMAIN_UL-1
- 2026-12-29 — The bulker is not a hard-coded `features` join: it reads only the target it is given, the agents that pass the path move in layout-docs. layout-executable keeps its bulker AC as a regression guard. Decided by boss (atw). Ref: Gap-LAYOUT_EXECUTABLE-1
- 2026-12-29 — `.harness-state.json` and `.harness-denied.jsonl` stay at the project root, untracked: runtime files, not documents, outside this epic. Decided by boss (atw). Ref: Gap-LAYOUT_EXECUTABLE-2
- 2026-12-29 — The executable names the `vanadium/` folder once, in Go package `config`, which `harness` and `hook` already import. Decided by boss (atw). Ref: OQ-LAYOUT_EXECUTABLE-5
- 2026-12-29 — layout-migrate keeps the files already under `vanadium/` byte for byte, writes `domains.md` and the `.ul.md` only when absent, and refuses, writing nothing, only when the destination of a moved file or folder exists. This repository gets vanadium-ul before its own migration. Decided by boss (atw). Ref: Gap-LAYOUT_MIGRATE-1
- 2026-12-29 — layout-migrate rewrites a bare `vanadium/features/` in code like any moved path, Skyscraper's in rooftop included, and lists every rewrite outside Markdown and YAML on its own in its report. Decided by boss (atw). Ref: OQ-LAYOUT_MIGRATE-2

## Out of scope

- Repairing Skyscraper on the migrated projects, in rooftop.
- What a domain, an aggregate or a satellite is, the content of `aggregates.md`, the DDD skill, the LikeC4-to-image executable and the epic writing: following epics.
- Splitting an existing UL into several domains.

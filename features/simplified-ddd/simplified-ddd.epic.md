---
epic: simplified-ddd
infix: SIMPLIFIED_DDD
version: MVP
dependsOn: vanadium-folder
module: plugin
---

# Epic : Simplified DDD, the domain model Vanadium writes and reads

## Feature Statement

As Nicolas, I want Vanadium to know a Simplified DDD (domains, aggregates, satellites, transactions) and to find the domains of a project itself, so that the agents shape a project around its domains over months without the vocabulary of classic DDD.

## Context

Second epic of the Simplified DDD workstream, after vanadium-folder, which creates the places: `vanadium/ddd/domains.md`, `vanadium/ddd/<domain>/aggregates.md`, `vanadium/ubiquitous-language/<domain>.ul.md`, and this repository's `vanadium/ubiquitous-language/vanadium.ul.md`. This epic writes what goes in them. Nicolas has practised DDD for ten years and finds the classic form overcomplicated: Simplified DDD keeps the few notions that steer code, and drops the rest.

The words of Simplified DDD:

- domain — a part of the business with its own UL file. A complex project of several months and several people ends with 7 or 8; a project starts with 1 to 3, more only when the initial prompt is precise enough to name them.
- aggregate — the unit a domain is built from: several entities that live and are saved together. The human is the aggregate; head, body and legs are its entities. It belongs to one domain.
- satellite — an aggregate used in a domain other than its own.
- entity — an object with an ID saved in the base, a Java object for instance. The lowest level, almost never named in documents.
- transaction — aggregates work together through transactions. The documents propose them, never impose them: most developers forget to think in transactions.
- bounded context — the boundary between domains, drawn in LikeC4, not discussed further.

The plugin glossary `skills/routine/references/ubiquitous-language.md` names the pipeline (story, epic, app, module, package) and stays where it is. A domain is no code unit: one module may serve several domains, one domain span several modules.

The LikeC4 figures of the `vanadium:boundaries` skill are read as source today. The image executable puts a rendered image at the top of the section and moves the LikeC4 source to the end of the document, as a reference.

Follows this epic: a markedly better writing of the epics.

## Boundaries

Names are sketches, fixed by designman. Zoom: apps and modules. The module `go` and the LikeC4 CLI follow the Proposition of OQ-SIMPLIFIED_DDD-4.

```likec4
specification {
  element app
  element module
  element external
  tag new
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
    description 'ddd-definitions, domain-discovery, likec4-image, epic-writing'
  }
  go = module {
    #modified
    description 'likec4-image'
  }
  user = external 'Nicolas at a CLI'
  likec4 = external 'LikeC4 CLI'
  vanadium -> go 'CLI'
  user -> go 'CLI'
  go -> likec4 'CLI'
}
```

- CLI API of app `vanadium` — modified: a skill `ddd`, internal to Vanadium, carries the Simplified DDD and finds the domains of a project (ddd-definitions, domain-discovery); the `boundaries` skill places the image first and the LikeC4 source at the end (likec4-image)
- CLI API of module `go` — modified: a command renders the LikeC4 blocks of a Markdown document to image files next to it and links them (likec4-image)

```
vanadium likec4 render <document.md>   0 images written | 1 usage | 3 a block LikeC4 rejects
```

## Done

## To do

- ddd-definitions — The Simplified DDD words written in `vanadium.ul.md` and carried by the plugin for every project — not-ready
  - Hand-off: the file and its place come from the story vanadium-ul of vanadium-folder; this story writes its DDD content. Not in the README.
- domain-discovery — Internal skill `ddd` finding the starting domains and aggregates of a project, writing `domains.md` and `aggregates.md` — not-ready
- likec4-image — Small executable, tuned by trials, rendering LikeC4 blocks to images in the Markdown, source kept at the end — not-ready
- epic-writing — A markedly better writing of the epics, built on Simplified DDD — not-ready

## Structuring decisions

- 2026-12-29 — Vanadium turns toward a Simplified DDD, its long-term direction; this epic follows vanadium-folder and goes before harness-tuning. Decided by Nicolas.
- 2026-12-29 — Order: the definitions first, so that the AI knows where it stands, then the DDD skill, then the LikeC4-to-image executable, then the epic writing. Decided by Nicolas.
- 2026-12-29 — The DDD definitions live in `vanadium/ubiquitous-language/vanadium.ul.md` of this repository, not in the README. Decided by Nicolas.
- 2026-12-29 — A complex project aims at 7 or 8 domains; a project starts with 1, 2 or 3 and projects itself into the unknown beyond them; the precision of the initial prompt decides the starting count, over 3 included. Decided by Nicolas.
- 2026-12-29 — An aggregate holds several entities and belongs to one domain; used in another domain it is a satellite there. Documents speak of aggregates and satellites, almost never of entities. Decided by Nicolas.
- 2026-12-29 — An aggregate carries no version number by default. Decided by Nicolas.
- 2026-12-29 — Aggregates work together through transactions; Vanadium proposes them, never forces them. Decided by Nicolas.
- 2026-12-29 — A bounded context is the boundary between domains, drawn in LikeC4 and not discussed further. Decided by Nicolas.
- 2026-12-29 — No value object, no "invariant" (a rule is a rule), no core, supporting or generic classes: choosing the developer's priorities is not Vanadium's job. Decided by Nicolas.
- 2026-12-29 — Tree-sitter is not used for domain discovery: it would mean building and distributing an executable. Decided by Nicolas.
- 2026-12-29 — The LikeC4 source stays at the end of the document, as a reference; the rendered image is what the reader sees. Decided by Nicolas.

## Open Questions & Gaps

- Gap-SIMPLIFIED_DDD-1: Nicolas's sentence arrived without its subject: "…, are the ones that write the aggregate to the base; even without a database there are always root aggregates, the cores of the domain". What does the subject name, and does "root aggregate" stay a word of Simplified DDD?
- Proposition: the subject is the root aggregates. A root aggregate is an aggregate that writes itself to the base, or to what stands for one; it is a core of its domain, and every domain has at least one. The word stays, next to aggregate and satellite.
- Rationale: the end of the sentence names root aggregates; reading another subject (repositories, services) would bring back a classic DDD word Nicolas drops.
- Rloq: true
- Answer:

- OQ-SIMPLIFIED_DDD-2: How does the DDD skill find the types of a project: a Sonnet agent searching the text, the compiler graph mixed with a Sonnet agent, or both?
- Proposition: a Sonnet agent searching the text by default, in every language; the compiler graph added when the project's toolchain already exposes it (`go list`, `tsc`, `javac` classpath), to confirm the dependencies between aggregates. Nothing new to install or distribute.
- Rationale: text search works on any project from day one; the compiler graph is exact but exists only per language.
- Rloq: true
- Answer:

- OQ-SIMPLIFIED_DDD-3: Where does the plugin carry the definitions for the user projects: read from this repository's `vanadium.ul.md`, or copied into the skill `ddd`?
- Proposition: written once, in `vanadium/ubiquitous-language/vanadium.ul.md`; the skill `ddd` reads it at `${CLAUDE_PLUGIN_ROOT}/vanadium/ubiquitous-language/vanadium.ul.md` and carries only the method. The plugin ships the repository whole.
- Rationale: one copy cannot drift; a copy in the skill would duplicate Nicolas's decision on the place of the definitions.
- Rloq: true
- Answer:

- OQ-SIMPLIFIED_DDD-4: In which language and package does the LikeC4-to-image executable ship, given the LikeC4 layout exists only in its Node toolchain?
- Proposition: a command of the existing Go executable, `vanadium likec4 render`, which calls the LikeC4 CLI (`npx likec4 export`) for the layout and writes the images and links itself; no new binary distributed, Node required on the machine that renders.
- Rationale: the Go executable is already built and distributed; rewriting the LikeC4 layout is out of reach, calling its CLI is not.
- Rloq: true
- Answer:

- OQ-SIMPLIFIED_DDD-5: How does `domains.md` draw the bounded contexts: a LikeC4 block of its own with an element kind `domain`, or the apps and modules figure of the boundaries skill?
- Proposition: a LikeC4 block of its own in `vanadium/ddd/domains.md`, element kind `domain`, one arrow per satellite from the domain that uses it to the domain that owns it; the boundaries figures keep their apps, modules and packages.
- Rationale: a domain is no code unit, mixing both zooms would break the one-zoom rule of the boundaries skill.
- Rloq: false
- Answer: lgtm (epicman)

## Out of scope

- Value objects, invariants, core, supporting and generic classes.
- Tree-sitter, and any new executable for domain discovery.
- Splitting an existing UL into several domains: the UL is split when it grows, per vanadium-folder.
- The content of the epic-writing story, detailed when its turn comes.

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

Names are sketches, fixed by designman. Zoom: apps and modules. The module `go` and the LikeC4 CLI follow the decision Ref: OQ-SIMPLIFIED_DDD-4.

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
    description 'ddd-definitions, domain-discovery, figure-render, epic-writing'
  }
  go = module {
    #modified
    description 'figure-render'
  }
  user = external 'Nicolas at a CLI'
  likec4 = external 'LikeC4 CLI'
  vanadium -> go 'CLI'
  user -> go 'CLI'
  go -> likec4 'CLI'
}
```

- CLI API of app `vanadium` — modified: a skill `ddd`, internal to Vanadium, carries the Simplified DDD and finds the domains of a project (ddd-definitions, domain-discovery); the `boundaries` skill places the image first and the LikeC4 source at the end (figure-render)
- CLI API of module `go` — modified: a command renders the LikeC4 blocks of a Markdown document to image files next to it and links them; rendering is optional, without Node the document keeps only the LikeC4 source (figure-render)

```
vanadium likec4 render <document.md>   0 images written, or none without Node | 1 usage | 3 a block LikeC4 rejects
```

## Done

## To do

- [ddd-definitions](ddd-definitions/ddd-definitions.story.md) — The Simplified DDD words written in the skill `ddd`, carried by the plugin for every project — not-ready
- [domain-discovery](domain-discovery/domain-discovery.story.md) — Internal skill `ddd` finding the starting domains and aggregates of a project, writing `domains.md` and `aggregates.md` — not-ready
- [figure-render](figure-render/figure-render.story.md) — Small executable, tuned by trials, rendering LikeC4 blocks to images in the Markdown, source kept at the end — not-ready
- [epic-writing](epic-writing/epic-writing.story.md) — A markedly better writing of the epics, built on Simplified DDD — not-ready

## Structuring decisions

- 2026-12-29 — Vanadium turns toward a Simplified DDD, its long-term direction; this epic follows vanadium-folder and goes before harness-tuning. Decided by Nicolas.
- 2026-12-29 — Order: the definitions first, so that the AI knows where it stands, then the DDD skill, then the LikeC4-to-image executable, then the epic writing. Decided by Nicolas.
- 2026-12-29 — A complex project aims at 7 or 8 domains; a project starts with 1, 2 or 3 and projects itself into the unknown beyond them; the precision of the initial prompt decides the starting count, over 3 included. Decided by Nicolas.
- 2026-12-29 — An aggregate holds several entities and belongs to one domain; used in another domain it is a satellite there. Documents speak of aggregates and satellites, almost never of entities. Decided by Nicolas.
- 2026-12-29 — An aggregate carries no version number by default. Decided by Nicolas.
- 2026-12-29 — Aggregates work together through transactions; Vanadium proposes them, never forces them. Decided by Nicolas.
- 2026-12-29 — A bounded context is the boundary between domains, drawn in LikeC4 and not discussed further. Decided by Nicolas.
- 2026-12-29 — No value object, no "invariant" (a rule is a rule), no core, supporting or generic classes: choosing the developer's priorities is not Vanadium's job. Decided by Nicolas.
- 2026-12-29 — Tree-sitter is not used for domain discovery: it would mean building and distributing an executable. Decided by Nicolas.
- 2026-12-29 — The LikeC4 source stays at the end of the document, as a reference; the rendered image is what the reader sees. Decided by Nicolas.
- 2026-12-29 — No root aggregate: there are only aggregates. An aggregate is a composition of entities, modified preferably in a single transaction. Decided by Nicolas. Ref: Gap-SIMPLIFIED_DDD-1
- 2026-12-29 — The DDD skill finds the types with the compiler by default, never the agent alone. Three cases: a project started or imported without Vanadium documents reads the compiler graph for the types and the agent derives the domains from it, and without a compiler the agent searches the text alone; a project with its Vanadium documents finds its domains in the domain and ubiquitous-language folders of `vanadium/`; in every case, what the code shows must agree with these documents. Written very simply. Decided by Nicolas. Ref: OQ-SIMPLIFIED_DDD-2
- 2026-12-29 — The LikeC4-to-image renderer is a command of the Go executable, `vanadium likec4 render`, calling the LikeC4 CLI; rendering is optional because of the Node dependency: without Node on the machine, the document keeps only the LikeC4 source, no image. A later rewrite of the LikeC4 rendering in Rust or Go, in Rooftop, stays possible. Decided by Nicolas. Ref: OQ-SIMPLIFIED_DDD-4
- 2026-12-29 — `vanadium/ddd/domains.md` draws the bounded contexts in a LikeC4 block of its own, element kind `domain`, one arrow per satellite from the domain that uses it to the domain that owns it; the boundaries figures keep their apps, modules and packages. Decided by epicman (lgtm). Ref: OQ-SIMPLIFIED_DDD-5
- 2026-12-29 — The Simplified DDD definitions live in the skill `ddd` itself: projects import the skills, not the Vanadium repository nor its README. Replaces the decision placing them in `vanadium/ubiquitous-language/vanadium.ul.md`. Decided by Nicolas. Ref: OQ-SIMPLIFIED_DDD-3

## Open Questions & Gaps

## Out of scope

- Value objects, invariants, core, supporting and generic classes.
- Tree-sitter, and any new executable for domain discovery.
- Splitting an existing UL into several domains: the UL is split when it grows, per vanadium-folder.
- The content of the epic-writing story, detailed when its turn comes.

---
feature: domain-ul
infix: DOMAIN_UL
status: SUBMITTED
statusDate: '2026-12-29'
commit: '2dc829c'
resolved: '2026-12-29'
dependsOn: layout-docs, layout-executable
---

# Story : One UL file per domain, read by start, written by docman

## Story

As Nicolas, I want the ubiquitous language of a project split into one `vanadium/ubiquitous-language/<domain>.ul.md` per domain, listed by `vanadium/ddd/domains.md`, so that `/vanadium:start` and docman work on the domains of the project instead of a single root `ubiquitous-language.md`.

## Context & goal

Third story of the epic on one branch, after layout-docs and layout-executable. `/vanadium:start` reads `vanadium/ddd/domains.md` and the domain UL files, docman writes terms in existing domain UL files only, and every text of the plugin that named the root `ubiquitous-language.md` names the new places; no compatibility with the former layout. What a domain means and the figure of `domains.md` come with the epic `simplified-ddd`.

## Delivered

### Requirements

- R-DOMAIN_UL-01: `commands/start.md` step 1 reads `README.md`, `vanadium/ddd/domains.md`, the UL file linked by each bullet, and every `vanadium/ubiquitous-language/*.ul.md`, each once; no root `ubiquitous-language.md`, no `*.archi.md`, nothing under `vanadium/features/`.
- R-DOMAIN_UL-02: start prints one `<path>: absent` line per missing `README.md`, `domains.md` or linked UL file, none for the folder, and creates nothing.
- R-DOMAIN_UL-03: the purpose is drawn from the files read, at most 3 lines, none when no file was read.
- R-DOMAIN_UL-04: the header comment of `commands/start.md` gains `Design: vanadium/features/vanadium-folder/domain-ul/domain-ul.design.md` and `Requirements: R-DOMAIN_UL-01, R-DOMAIN_UL-02, R-DOMAIN_UL-03`, in the format of its existing lines.
- R-DOMAIN_UL-21: `agents/docman.md` §What you write and §UL proposals place a plan term per the placement rule of §Boundaries.
- R-DOMAIN_UL-22: a term docman cannot place is proposed in the report with its reason; no file is created and `domains.md` is untouched.
- R-DOMAIN_UL-23: `agents/docman.md` §What you never write lists `vanadium/ddd/domains.md`, a new `*.ul.md` and a root `ubiquitous-language.md`; §Resolve policy names its writes as the domain UL files.
- R-DOMAIN_UL-41: `agents/fixman.md` reads the domain UL files `vanadium/ubiquitous-language/*.ul.md`, when they exist, for a domain term, and never writes a `*.ul.md` nor `vanadium/ddd/domains.md`.
- R-DOMAIN_UL-42: `skills/boundaries/SKILL.md` §In Vanadium names the plugin glossary `skills/routine/references/ubiquitous-language.md` for its vocabulary (app, module, package, API) and the domain UL files for the domain names of types and interfaces.
- R-DOMAIN_UL-43: `skills/schematic/SKILL.md`, description and rule 4, takes its symbols from the domain UL files.
- R-DOMAIN_UL-44: the `/vanadium:start` line of `vanadium.archi.md` states the CLI API of §Boundaries; the implementation rewrites it, since docman never writes an archi file.
- R-DOMAIN_UL-45: a bare `ubiquitous-language.md` that means the plugin glossary (`go/internal/bulker/README.md`, the `§Identifiers` citation) names its path `skills/routine/references/ubiquitous-language.md`, so that the AC-DOMAIN_UL-4 search reads unambiguously.
- R-DOMAIN_UL-46: `docs/CLAUDE.template.md` names `vanadium/ddd/domains.md` and the `vanadium/ubiquitous-language/` folder in its Structure paragraph and its Mandatory Documentation list; `docs/agents.md` §/vanadium:start states the CLI API of §Boundaries. Both are the story's documentation plan, written by docman after the implementation.

### Acceptance Criteria

- AC-DOMAIN_UL-1 : Given a project with `vanadium/ddd/domains.md` listing one domain and its `vanadium/ubiquitous-language/<project>.ul.md`, When Nicolas runs `/vanadium:start`, Then start reads `README.md`, `domains.md` and every `*.ul.md` of the folder, prints the purpose of the project, and still reads nothing in `vanadium/features/`.
- AC-DOMAIN_UL-2 : Given a shipped feature whose documentation plan names a term for an existing `vanadium/ubiquitous-language/<domain>.ul.md`, or a project of one domain whose plan names a term without a domain file, When docman runs, Then the term is written in that file, or in the only domain file, in the style of its entries; no root `ubiquitous-language.md` is created and `domains.md` is untouched.
- AC-DOMAIN_UL-3 : Given a new project set up from `docs/CLAUDE.template.md`, When Nicolas reads it, Then it names `vanadium/ddd/domains.md` and the `vanadium/ubiquitous-language/` folder as the place of the UL and of the mandatory reading, never a root `ubiquitous-language.md`.
- AC-DOMAIN_UL-4 : Given the plugin, When Nicolas searches it outside `vanadium/features/` for `ubiquitous-language.md`, Then the only hits name the plugin glossary `skills/routine/references/ubiquitous-language.md`; the boundaries, schematic, fixman and `vanadium.archi.md` texts name the domain UL files.
- AC-DOMAIN_UL-5 : Given the business edge cases, When they are replayed, Then a project still in the former layout gets `vanadium/ddd/domains.md: absent` from start and its root `ubiquitous-language.md` is not read; a domain listed without its UL file gets one `<path>: absent` line and no file is created; `domains.md` present without the `vanadium/ubiquitous-language/` folder gets one `absent` line per listed file and none for the folder; a UL file the list does not name is still read; a plan that names a domain file that does not exist, or names no domain file in a project of several domains, gets the term proposed in docman's report, no file created and `domains.md` untouched; a plan written before the migration that still names the root `ubiquitous-language.md` creates no root file and follows the same two rules.

## Boundaries

```likec4
specification {
  element app
  element external
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
  }
  user = external 'Nicolas at a CLI'
  user -> vanadium 'CLI'
}
```

- CLI API of app `vanadium` — modified

```
/vanadium:start            no argument
reads    README.md, vanadium/ddd/domains.md, vanadium/ubiquitous-language/*.ul.md
stdout   the purpose of the project, at most 3 lines
         one line `<path>: absent` per missing file, never created
writes   nothing
```

Start reads `vanadium/ddd/domains.md` and the `<domain>.ul.md` files. Docman writes terms in existing `<domain>.ul.md` files only, never `domains.md`; `domains.md` is written by layout-migrate, vanadium-ul and, later, simplified-ddd. Minimal format of `domains.md`, written by layout-migrate and read by start:

```
# Domains

- <domain> — <one line> — [<domain>.ul.md](../ubiquitous-language/<domain>.ul.md)
```

One bullet per domain; `simplified-ddd` adds its figure later without changing the bullets.

## Decisions

- 2026-12-29 — `vanadium/ddd/domains.md` is a `# Domains` title, then one bullet per domain linking its `.ul.md`. Why: one format shared by layout-migrate, start and simplified-ddd. Ref: OQ-DOMAIN_UL-1
- 2026-12-29 — Docman writes only existing `<domain>.ul.md` files, never `domains.md` nor a new domain file; a term it cannot place is proposed in its report. Why: a domain is decided by Nicolas, never added by a documentation run. Ref: Gap-DOMAIN_UL-1
- 2026-12-29 — No fallback to the former layout: the root `ubiquitous-language.md` is neither read by start nor written by docman. Why: layout-migrate moves the projects the same day.

## Documentation updates

- changed the `/vanadium:start` paragraph in docs/agents.md
- changed the UL lines and the mandatory reading list in docs/CLAUDE.template.md

## Dependencies

- layout-docs: lifted
- layout-executable: lifted

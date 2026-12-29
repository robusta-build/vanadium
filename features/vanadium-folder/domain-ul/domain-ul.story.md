---
feature: domain-ul
infix: DOMAIN_UL
status: ACTIVE
resolved: '2026-12-29'
dependsOn: layout-docs, layout-executable
---

# Story : One UL file per domain, read by start, written by docman

## Story

As Nicolas, I want the ubiquitous language of a project split into one `vanadium/ubiquitous-language/<domain>.ul.md` per domain, listed by `vanadium/ddd/domains.md`, so that `/vanadium:start` and docman work on the domains of the project instead of a single root `ubiquitous-language.md`.

## Context & goal

Third story of the epic on one branch, after layout-docs and layout-executable. Those two move `features/` and `vanadium.yaml` under `vanadium/`; this one changes the shape of the UL, not only its path: one root file becomes a folder of domain files plus a list of domains.

A project starts with one domain named after it, `vanadium/ubiquitous-language/<project>.ul.md`, listed alone by `vanadium/ddd/domains.md`, no `aggregates.md`. What a domain means and the figure of `domains.md` come with the epic `simplified-ddd`; here the plugin only reads and writes the new places. No compatibility with the root `ubiquitous-language.md`.

Docman writes terms in the domain UL files only; it never creates a domain, neither a `<domain>.ul.md` nor a bullet of `domains.md`. Storyman's documentation plan keeps its format: naming a domain UL file waits for simplified-ddd, and a plan that names none targets the only domain of the project.

This story rewrites every occurrence of the project UL in the agents, skills and docs, wording included; layout-docs leaves them untouched.

## Where the project UL is named today

About twenty occurrences outside `features/`; the plugin glossary `skills/routine/references/ubiquitous-language.md` stays and is out of scope.

- `commands/start.md`: reads `README.md` and `ubiquitous-language.md` at the root.
- `agents/docman.md`: the only writer of a UL term, in `ubiquitous-language.md`.
- `agents/fixman.md`: never writes `ubiquitous-language.md`.
- `docs/CLAUDE.template.md`: the UL file and the mandatory reading list.
- `skills/boundaries`, `skills/schematic`: terms and symbols come from `ubiquitous-language.md`.
- `docs/agents.md`: the start paragraph.
- `vanadium.archi.md`: the `/vanadium:start` line; layout-docs only changes its `features/` and `vanadium.yaml` paths.

## Acceptance Criteria

- AC-DOMAIN_UL-1 : Given a project with `vanadium/ddd/domains.md` listing one domain and its `vanadium/ubiquitous-language/<project>.ul.md`, When Nicolas runs `/vanadium:start`, Then start reads `README.md`, `domains.md` and every `*.ul.md` of the folder, prints the purpose of the project, and still reads nothing in `vanadium/features/`.
- AC-DOMAIN_UL-2 : Given a shipped feature whose documentation plan names a term for an existing `vanadium/ubiquitous-language/<domain>.ul.md`, or a project of one domain whose plan names a term without a domain file, When docman runs, Then the term is written in that file, or in the only domain file, in the style of its entries; no root `ubiquitous-language.md` is created and `domains.md` is untouched.
- AC-DOMAIN_UL-3 : Given a new project set up from `docs/CLAUDE.template.md`, When Nicolas reads it, Then it names `vanadium/ddd/domains.md` and the `vanadium/ubiquitous-language/` folder as the place of the UL and of the mandatory reading, never a root `ubiquitous-language.md`.
- AC-DOMAIN_UL-4 : Given the plugin, When Nicolas searches it outside `features/` for `ubiquitous-language.md`, Then the only hits name the plugin glossary `skills/routine/references/ubiquitous-language.md`; the boundaries, schematic, fixman and `vanadium.archi.md` texts name the domain UL files.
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
         one line `<file>: absent` per missing file, never created
writes   nothing
```

Start reads `vanadium/ddd/domains.md` and the `<domain>.ul.md` files. Docman writes terms in existing `<domain>.ul.md` files only, never `domains.md`; `domains.md` is written by layout-migrate, vanadium-ul and, later, simplified-ddd. Minimal format of `domains.md`, written by layout-migrate and read by start:

```
# Domains

- <domain> — <one line> — [<domain>.ul.md](../ubiquitous-language/<domain>.ul.md)
```

One bullet per domain; `simplified-ddd` adds its figure later without changing the bullets.

## Documentation updates

- change the `/vanadium:start` paragraph in docs/agents.md — why: start reads `domains.md` and the domain UL files instead of `ubiquitous-language.md`
- change the UL lines and the mandatory reading list in docs/CLAUDE.template.md — why: the UL lives under `vanadium/ubiquitous-language/`, listed by `vanadium/ddd/domains.md`
- change the `/vanadium:start` line in vanadium.archi.md — why: start reads `domains.md` and the domain UL files, not the root `ubiquitous-language.md`

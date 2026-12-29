---
feature: domain-ul
infix: DOMAIN_UL
status: ACTIVE
dependsOn: layout-docs, layout-executable
---

# Story : One UL file per domain, read by start, written by docman

## Story

As Nicolas, I want the ubiquitous language of a project split into one `vanadium/ubiquitous-language/<domain>.ul.md` per domain, listed by `vanadium/ddd/domains.md`, so that `/vanadium:start` and docman work on the domains of the project instead of a single root `ubiquitous-language.md`.

## Context & goal

Third story of the epic on one branch, after layout-docs and layout-executable. Those two move `features/` and `vanadium.yaml` under `vanadium/`; this one changes the shape of the UL, not only its path: one root file becomes a folder of domain files plus a list of domains.

A project starts with one domain named after it, `vanadium/ubiquitous-language/<project>.ul.md`, listed alone by `vanadium/ddd/domains.md`, no `aggregates.md`. What a domain means and the figure of `domains.md` come with the epic `simplified-ddd`; here the plugin only reads and writes the new places. No compatibility with the root `ubiquitous-language.md`.

## Where the project UL is named today

About twenty occurrences outside `features/`; the plugin glossary `skills/routine/references/ubiquitous-language.md` stays and is out of scope.

- `commands/start.md`: reads `README.md` and `ubiquitous-language.md` at the root.
- `agents/docman.md`: the only writer of a UL term, in `ubiquitous-language.md`.
- `agents/fixman.md`: never writes `ubiquitous-language.md`.
- `docs/CLAUDE.template.md`: the UL file and the mandatory reading list.
- `skills/boundaries`, `skills/schematic`: terms and symbols come from `ubiquitous-language.md`.
- `docs/agents.md`: the start paragraph.

## Acceptance Criteria

- AC-DOMAIN_UL-1 : Given a project with `vanadium/ddd/domains.md` listing one domain and its `vanadium/ubiquitous-language/<project>.ul.md`, When Nicolas runs `/vanadium:start`, Then start reads `README.md`, `domains.md` and every `*.ul.md` of the folder, prints the purpose of the project, and still reads nothing in `vanadium/features/`.
- AC-DOMAIN_UL-2 : Given a shipped feature whose documentation plan names a term for `vanadium/ubiquitous-language/<domain>.ul.md`, When docman runs, Then the term is written in that file, in the style of its entries, and no root `ubiquitous-language.md` is created.
- AC-DOMAIN_UL-3 : Given a new project set up from `docs/CLAUDE.template.md`, When Nicolas reads it, Then it names `vanadium/ddd/domains.md` and the `vanadium/ubiquitous-language/` folder as the place of the UL and of the mandatory reading, never a root `ubiquitous-language.md`.
- AC-DOMAIN_UL-4 : Given the plugin, When Nicolas searches it outside `features/` for `ubiquitous-language.md`, Then the only hits name the plugin glossary `skills/routine/references/ubiquitous-language.md`; the boundaries, schematic and fixman texts name the domain UL files.
- AC-DOMAIN_UL-5 : Given the business edge cases, When they are replayed, Then a project still in the former layout gets `vanadium/ddd/domains.md: absent` from start and its root `ubiquitous-language.md` is not read; a domain listed without its UL file gets one `<path>: absent` line and no file is created; a UL file the list does not name is still read; a documentation plan that names a term without its domain file, in a project of several domains, gets the term proposed in docman's report, not written.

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

The files `vanadium/ddd/domains.md` and `<domain>.ul.md` are read by start, written by docman and, at migration, by layout-migrate: their minimal format is OQ-DOMAIN_UL-1.

## Open Questions & Gaps

- OQ-DOMAIN_UL-1: What does `vanadium/ddd/domains.md` carry before `simplified-ddd` defines it, given that layout-migrate writes it and start reads it?
- Proposition: a `# Domains` title and one bullet per domain, `- <domain> — <one line> — [<domain>.ul.md](../ubiquitous-language/<domain>.ul.md)`; `simplified-ddd` adds its figure later without changing the bullets.
- Rationale: a format another program writes (layout-migrate) and the plugin reads; the lightest list that names each domain and its file.
- Rloq: true
- Answer: lgtm (boss atw)

- OQ-DOMAIN_UL-2: Which story rewrites the UL occurrences of the agents, skills and docs: layout-docs, which renames paths, or domain-ul?
- Proposition: domain-ul, every occurrence of the project UL; layout-docs leaves them untouched.
- Rationale: one file becoming a folder plus a list changes the wording, not only the path; the three stories share one branch, so the split costs nothing to undo.
- Rloq: false
- Answer: lgtm (storyman)

## Documentation updates

- change the `/vanadium:start` paragraph in docs/agents.md — why: start reads `domains.md` and the domain UL files instead of `ubiquitous-language.md`
- change the UL lines and the mandatory reading list in docs/CLAUDE.template.md — why: the UL lives under `vanadium/ubiquitous-language/`, listed by `vanadium/ddd/domains.md`

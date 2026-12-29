---
feature: domain-ul
infix: DOMAIN_UL
status: IMPLEMENTED
statusDate: '2026-12-29'
commit: '2dc829c'
sources: '[story](domain-ul.story.md), [brainstorm](domain-ul.brainstorm.md), [epic](../vanadium-folder.epic.md)'
---

# Design: one UL file per domain, read by start, written by docman

Status note: validated by boss atw

## Goal

`/vanadium:start` reads `vanadium/ddd/domains.md` and the `*.ul.md` files of `vanadium/ubiquitous-language/` instead of the root `ubiquitous-language.md`; docman places a UL term in an existing domain UL file and never creates a domain; every text of the plugin that names the project UL names the new places. Why: [story](domain-ul.story.md).

This design assumes layout-docs and layout-executable are already on the branch: `vanadium/features/` is written `vanadium/features/` everywhere below.

## Boundaries

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  start = package 'start' {
    #modified
  }
  agents = package 'agents' {
    #modified
  }
  boundaries = package 'boundaries' {
    #modified
  }
  schematic = package 'schematic' {
    #modified
  }
  user = external 'Nicolas at a CLI'
  boss = external 'storyman submit, boss'
  user -> start 'CLI'
  boss -> agents 'CLI'
}
```

Packages of app `vanadium`. `boundaries`, `schematic` and fixman in `agents` change their wording only, no API.

- CLI API of package `start` — modified

```
/vanadium:start            no argument
reads    README.md
         vanadium/ddd/domains.md
         each UL file linked by a bullet of domains.md
         every vanadium/ubiquitous-language/*.ul.md (Glob), each file once
never    a root ubiquitous-language.md, *.archi.md, anything under vanadium/features/
stdout   the purpose of the project, at most 3 lines, none when no file was read
         one line `<path>: absent` per missing file among: README.md,
         vanadium/ddd/domains.md, each linked UL file; never one for the folder
writes   nothing, creates no missing file
```

Path of a linked UL file: the link target of the bullet, resolved against `vanadium/ddd/` (`../ubiquitous-language/<domain>.ul.md` gives `vanadium/ubiquitous-language/<domain>.ul.md`). Bullet grammar: the story §Boundaries, fixed by the epic (Ref OQ-DOMAIN_UL-1 in the epic).

- CLI API of agent `vanadium:docman`, package `agents` — modified: where a UL term of the plan lands

```
vanadium:docman <story | feature>
writes   a term named by a plan bullet, in the style of the existing entries, into:
           the plan's vanadium/ubiquitous-language/<domain>.ul.md, when it exists
           the only domain UL file, when the plan names no domain file
             or names the root ubiquitous-language.md, and the project has one domain
never    creates a *.ul.md, writes vanadium/ddd/domains.md, creates a root ubiquitous-language.md
report   UL — <term>: <definition>. Evidence: <file:line> → <path written>
         UL — <term>: <definition>. Evidence: <file:line> → proposed: <reason>
```

The domains of the project are the bullets of `vanadium/ddd/domains.md`, the declared source that start reads too, never the files of the UL folder. "The only domain UL file" is the file linked by the single bullet, when it exists. Every other case is a proposal: named file absent, several bullets, no bullet, `domains.md` absent. A UL file no bullet links is read by start, never written by docman.

Rules kept across the two APIs:

- No domain is created by a plugin run: neither a `<domain>.ul.md` nor a bullet of `domains.md`. Writers of `domains.md`: layout-migrate, vanadium-ul, later simplified-ddd.
- No fallback to the former layout: the root `ubiquitous-language.md` is neither read by start nor written by docman, even when it exists.

## Technical Constraints

- start is a Markdown command run by the main session model: one Read call per file, as today, plus one Glob on `vanadium/ubiquitous-language/*.ul.md`. Glob on a missing folder returns no match and no error, which gives "no line for the folder" without a special case.
- start reads `domains.md` before the UL files: the linked paths come from its bullets. A file both linked and globbed is read once.
- No size limit on what start reads (brainstorm §8): one domain per project today.
- The `description` of `skills/schematic/SKILL.md` is in the skill listing of every session: its rewrite keeps the same length or less.
- No former name of the plugin in a rewritten line.

## Requirements

### Start

- R-DOMAIN_UL-01: `commands/start.md` step 1 reads `README.md`, `vanadium/ddd/domains.md`, the UL file linked by each bullet, and every `vanadium/ubiquitous-language/*.ul.md`, each once; no root `ubiquitous-language.md`, no `*.archi.md`, nothing under `vanadium/features/`.
- R-DOMAIN_UL-02: start prints one `<path>: absent` line per missing `README.md`, `domains.md` or linked UL file, none for the folder, and creates nothing.
- R-DOMAIN_UL-03: the purpose is drawn from the files read, at most 3 lines, none when no file was read.
- R-DOMAIN_UL-04: the header comment of `commands/start.md` gains `Design: vanadium/features/vanadium-folder/domain-ul/domain-ul.design.md` and `Requirements: R-DOMAIN_UL-01, R-DOMAIN_UL-02, R-DOMAIN_UL-03`, in the format of its existing lines.

### Docman

- R-DOMAIN_UL-21: `agents/docman.md` §What you write and §UL proposals place a plan term per the placement rule of §Boundaries.
- R-DOMAIN_UL-22: a term docman cannot place is proposed in the report with its reason; no file is created and `domains.md` is untouched.
- R-DOMAIN_UL-23: `agents/docman.md` §What you never write lists `vanadium/ddd/domains.md`, a new `*.ul.md` and a root `ubiquitous-language.md`; §Resolve policy names its writes as the domain UL files.

### Texts that name the project UL

- R-DOMAIN_UL-41: `agents/fixman.md` reads the domain UL files `vanadium/ubiquitous-language/*.ul.md`, when they exist, for a domain term, and never writes a `*.ul.md` nor `vanadium/ddd/domains.md`.
- R-DOMAIN_UL-42: `skills/boundaries/SKILL.md` §In Vanadium names the plugin glossary `skills/routine/references/ubiquitous-language.md` for its vocabulary (app, module, package, API) and the domain UL files for the domain names of types and interfaces.
- R-DOMAIN_UL-43: `skills/schematic/SKILL.md`, description and rule 4, takes its symbols from the domain UL files.
- R-DOMAIN_UL-44: the `/vanadium:start` line of `vanadium.archi.md` states the CLI API of §Boundaries; the implementation rewrites it, since docman never writes an archi file.
- R-DOMAIN_UL-45: a bare `ubiquitous-language.md` that means the plugin glossary (`go/internal/bulker/README.md`, the `§Identifiers` citation) names its path `skills/routine/references/ubiquitous-language.md`, so that the AC-DOMAIN_UL-4 search reads unambiguously.
- R-DOMAIN_UL-46: `docs/CLAUDE.template.md` names `vanadium/ddd/domains.md` and the `vanadium/ubiquitous-language/` folder in its Structure paragraph and its Mandatory Documentation list; `docs/agents.md` §/vanadium:start states the CLI API of §Boundaries. Both are the story's documentation plan, written by docman after the implementation.

## Acceptance Criteria

- AC-DOMAIN_UL-1 : Given a project with `vanadium/ddd/domains.md` listing one domain and its `vanadium/ubiquitous-language/<project>.ul.md`, When Nicolas runs `/vanadium:start`, Then start reads `README.md`, `domains.md` and every `*.ul.md` of the folder, prints the purpose of the project, and still reads nothing in `vanadium/features/`.
- AC-DOMAIN_UL-2 : Given a shipped feature whose documentation plan names a term for an existing `vanadium/ubiquitous-language/<domain>.ul.md`, or a project of one domain whose plan names a term without a domain file, When docman runs, Then the term is written in that file, or in the only domain file, in the style of its entries; no root `ubiquitous-language.md` is created and `domains.md` is untouched.
- AC-DOMAIN_UL-3 : Given a new project set up from `docs/CLAUDE.template.md`, When Nicolas reads it, Then it names `vanadium/ddd/domains.md` and the `vanadium/ubiquitous-language/` folder as the place of the UL and of the mandatory reading, never a root `ubiquitous-language.md`.
- AC-DOMAIN_UL-4 : Given the plugin, When Nicolas searches it outside `vanadium/features/` for `ubiquitous-language.md`, Then the only hits name the plugin glossary `skills/routine/references/ubiquitous-language.md`; the boundaries, schematic, fixman and `vanadium.archi.md` texts name the domain UL files.
- AC-DOMAIN_UL-5 : Given the business edge cases, When they are replayed, Then a project still in the former layout gets `vanadium/ddd/domains.md: absent` from start and its root `ubiquitous-language.md` is not read; a domain listed without its UL file gets one `<path>: absent` line and no file is created; `domains.md` present without the `vanadium/ubiquitous-language/` folder gets one `absent` line per listed file and none for the folder; a UL file the list does not name is still read; a plan that names a domain file that does not exist, or names no domain file in a project of several domains, gets the term proposed in docman's report, no file created and `domains.md` untouched; a plan written before the migration that still names the root `ubiquitous-language.md` creates no root file and follows the same two rules.

Edge cases to test:

- Former layout (root `ubiquitous-language.md`, no `vanadium/`): start prints `vanadium/ddd/domains.md: absent` and does not read the root file.
- A domain listed without its UL file: one `<path>: absent` line, no file created.
- `domains.md` present, no `vanadium/ubiquitous-language/` folder: one `absent` line per listed file, none for the folder.
- A UL file in the folder that `domains.md` does not list: start reads it.
- Plan names a domain UL file that does not exist: term proposed, no file, `domains.md` untouched.
- Plan names no domain file, project of several domains: term proposed.
- Plan names the root `ubiquitous-language.md`, project of one domain: term written in the only domain file, no root file.

## Dependencies

- Depends on: layout-docs, layout-executable (same branch, `vanadium/` paths in place); the `domains.md` format of the epic (Ref OQ-DOMAIN_UL-1).
- Blocks: vanadium-ul.

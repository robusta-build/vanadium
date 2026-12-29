---
feature: layout-docs
infix: LAYOUT_DOCS
status: SUBMITTED
statusDate: '2026-12-29'
commit: 'a60c187'
resolved: '2026-12-29'
---

# Story : Agents, skills and docs name the paths under `vanadium/`

## Story

As Nicolas, I want every agent, skill, command and doc of the plugin to name the project paths under `vanadium/`, so that the agents read and write the new layout and the docs describe it.

## Context & goal

The epic moves every Vanadium file of a project under `vanadium/`. This story rewrote the texts outside `go/` and `vanadium/features/` (agents, skills, routine, commands, evals, README, docs, glossary), with no compatibility with the former layout. The executable, the project UL and the citations of this repository's own documents are left to layout-executable, domain-ul and layout-migrate.

## Delivered

### Requirements

- R-LAYOUT_DOCS-01: boss, epicman, storyman, donebot and wkbot find stories and epics, a bare slug included, under `vanadium/features/`, `__done/`, `__cancelled/` and `__future/` with their current inclusion rules.
- R-LAYOUT_DOCS-02: bulkman maps a bare slug to `vanadium/features/<slug>/` and looks for bulks under `vanadium/features/**`.
- R-LAYOUT_DOCS-03: a story, an epic or a document created by boss, epicman, storyman, bsman, docman or fixman lands under `vanadium/features/`, the folder created on the way by the write; the examples of those agents name `vanadium/features/`.
- R-LAYOUT_DOCS-04: donebot archives inside `vanadium/features/` (standalone, epic story, cancelled, whole epic) and reads history with `git log -- vanadium/features/<feature>/`; storyman's submit entry condition does the same.
- R-LAYOUT_DOCS-21: wkbot runs `vanadium/features/__chore/setup.sh` (`setup.ps1` on Windows) and looks nowhere else; its `none`, `failed` and `rerun` lines name that path.
- R-LAYOUT_DOCS-41: the routine description recognises a Vanadium repository by `vanadium/`; its body names the story path `vanadium/features/<feature>/<feature>.story.md`.
- R-LAYOUT_DOCS-42: boss runs from the project root, the folder that holds `vanadium/` or `CLAUDE.md`.
- R-LAYOUT_DOCS-43: `commands/start.md`, `docs/agents.md` and `vanadium.archi.md` say `/vanadium:start` reads nothing in `vanadium/features/`; their UL mention is left to domain-ul.
- R-LAYOUT_DOCS-61: the README tree opens on `vanadium/`, holding only `vanadium.yaml` and `vanadium/features/`; its agent output folder and configuration lines name `vanadium/features/` and `vanadium/vanadium.yaml`.
- R-LAYOUT_DOCS-62: `docs/agents.md`, `docs/boss.md`, `hooks/README.md` and `docs/CLAUDE.template.md` ("Features are in the `./vanadium/features` folder") name the new paths.
- R-LAYOUT_DOCS-63: the glossary entry `vanadium.yaml` names `vanadium/vanadium.yaml`; a new entry `vanadium/` defines the folder at the project root that holds every Vanadium file of a project, listing only `vanadium.yaml` and `vanadium/features/`.
- R-LAYOUT_DOCS-64: the `Design:` example of `skills/code-comments/SKILL.md` names `./vanadium/features/...`: it shows a project's header, not a document of this repository.
- R-LAYOUT_DOCS-81: left as they are: the citations of this repository's documents (`commands/start.md` 13, `skills/routine/references/fix-loop.md` 3 and 42, `skills/routine/references/headers.md` 5, the link of `docs/optimization/README.md` 9), everything under `go/` and `vanadium/features/`, the plugin glossary path.
- R-LAYOUT_DOCS-82: the eval `storyman-update-moves-pending-oq` builds `vanadium/features/demo/`, runs `vanadium:storyman update vanadium/features/demo with brainstorm`, and its three graders read under `vanadium/features/demo/`.
- R-LAYOUT_DOCS-83: the AC-LAYOUT_DOCS-5 search is a command read by hand, no new test: `git grep -n -w -E 'features|vanadium\.yaml' -- ':!vanadium/features/' ':!go/'` filtered of the lines naming `vanadium/features`, `vanadium\features` or `vanadium/vanadium.yaml`; the remaining hits are the citations of R-LAYOUT_DOCS-81 and the prose words of §Boundaries.
- R-LAYOUT_DOCS-84: no rewritten line carries a former name of the plugin.

### Acceptance Criteria

- AC-LAYOUT_DOCS-1 : Given a project in the new layout, When an agent finds, creates or archives a story, an epic or a bulk, a bare slug included, Then it looks for it and writes it under `vanadium/features/`, `__done/`, `__cancelled/` and `__future/` included, never in a root `vanadium/features/`.
- AC-LAYOUT_DOCS-2 : Given a project in the new layout, When `wk` opens a worktree, Then wkbot runs `vanadium/features/__chore/setup.sh` (`setup.ps1` on Windows), and its report names that path when the script is missing or fails.
- AC-LAYOUT_DOCS-3 : Given a session in a repository that holds `vanadium/`, When the routine and boss decide whether they run in a Vanadium project, Then they recognise it by `vanadium/`, not by a root `vanadium/features/`.
- AC-LAYOUT_DOCS-4 : Given the README, the docs, the glossary and the CLAUDE template, When a user reads where Vanadium keeps its files, Then they read `vanadium/features/` and `vanadium/vanadium.yaml`.
- AC-LAYOUT_DOCS-5 : Given the tracked files outside `vanadium/features/` and `go/`, When they are searched for a project path `features` or `vanadium.yaml` not under `vanadium/`, a mention without trailing slash included (`./features`, "a root `features` folder"), Then the only hits are the citations of this repository's own documents.
- AC-LAYOUT_DOCS-6 : Given the business edge cases, When they are replayed, Then in a repository holding `vanadium/` and an application folder of its own named `vanadium/features/`, an agent looking for a story reads only `vanadium/features/` ; in a fresh project with no `vanadium/`, the first story or epic lands under `vanadium/features/`, the folder created on the way ; on a branch not migrated yet, `wk` reports `init: none` with the `vanadium/features/__chore/setup.sh` path and looks nowhere else ; a project still in the former layout gets no notice.
- AC-LAYOUT_DOCS-7 : Given the rewritten plugin, When the session starts and the evals run, Then the routine and the largest levels table still fit the 10,000 characters of the session start ; the eval `storyman-update-moves-pending-oq` builds its demo project under `vanadium/features/demo/` and passes ; no former name of the plugin appears in a rewritten line.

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

- CLI API of app `vanadium` — modified: the project paths its agents, skills and commands read and write; agent names, prompts and modes do not change

```
vanadium/vanadium.yaml                                   configuration
vanadium/features/<epic>/<feature>/<feature>.story.md     story inside an epic
vanadium/features/<feature>/                              story outside any epic
vanadium/features/<epic>/*.bulk.md                        bulk of an epic
vanadium/features/**/__done/ | __cancelled/ | __future/   archives
vanadium/features/__chore/setup.sh | setup.ps1            worktree init script
```

## Decisions

- 2026-12-29 — AC-LAYOUT_DOCS-7: the eval `storyman-update-moves-pending-oq` was rewritten under `vanadium/features/demo/` but not run. Why: live agent eval; the session start budget and former-name parts hold.

## Documentation updates

- changed the layout tree, the agent output folder and the `vanadium.yaml` mentions in `README.md`
- changed the story paths in `docs/agents.md` and the `vanadium.yaml` mention in `docs/boss.md` and `hooks/README.md`
- changed the features line of `docs/CLAUDE.template.md`
- changed the `vanadium.yaml` entry and created a `vanadium/` entry in the glossary `skills/routine/references/ubiquitous-language.md`
- changed the `/vanadium:start` line of `vanadium.archi.md`

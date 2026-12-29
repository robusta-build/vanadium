---
feature: layout-docs
infix: LAYOUT_DOCS
status: ACTIVE
resolved: '2026-12-29'
---

# Story : Agents, skills and docs name the paths under `vanadium/`

## Story

As Nicolas, I want every agent, skill, command and doc of the plugin to name the project paths under `vanadium/`, so that the agents read and write the new layout and the docs describe it.

## Context & goal

The epic moves every Vanadium file of a project under `vanadium/`: `vanadium/features/` and `vanadium/vanadium.yaml`. This story rewrites the texts: about forty occurrences of `features/` in eleven agents (donebot, wkbot and boss the most), a few in the skills, the routine, the commands and the evals, and the `vanadium.yaml` mentions of the README, the glossary, the routine and the docs. No compatibility with the former layout.

Left to the other stories of the epic:

- the executable, its tests, its testdata and every file under `go/`, Markdown docs included (README, archi notes): layout-executable, so the two diffs stay apart;
- the project UL, `ubiquitous-language.md` at the project root, read by start and written by docman: domain-ul. The plugin glossary `skills/routine/references/ubiquitous-language.md` keeps its path;
- the citations of this repository's own documents (`Design: features/...` headers, links to an epic): they point to files that move only when this repository is migrated, and layout-migrate rewrites them then.

layout-docs, layout-executable and domain-ul run one after the other on one branch and reach `develop` together.

No new eval: a path rewrite changes no behaviour, so diff review, the AC-LAYOUT_DOCS-5 search and the existing eval `storyman-update-moves-pending-oq` cover it.

## Acceptance Criteria

- AC-LAYOUT_DOCS-1 : Given a project in the new layout, When an agent finds, creates or archives a story, an epic or a bulk, a bare slug included, Then it looks for it and writes it under `vanadium/features/`, `__done/`, `__cancelled/` and `__future/` included, never in a root `features/`.
- AC-LAYOUT_DOCS-2 : Given a project in the new layout, When `wk` opens a worktree, Then wkbot runs `vanadium/features/__chore/setup.sh` (`setup.ps1` on Windows), and its report names that path when the script is missing or fails.
- AC-LAYOUT_DOCS-3 : Given a session in a repository that holds `vanadium/`, When the routine and boss decide whether they run in a Vanadium project, Then they recognise it by `vanadium/`, not by a root `features/`.
- AC-LAYOUT_DOCS-4 : Given the README, the docs, the glossary and the CLAUDE template, When a user reads where Vanadium keeps its files, Then they read `vanadium/features/` and `vanadium/vanadium.yaml`.
- AC-LAYOUT_DOCS-5 : Given the tracked files outside `features/` and `go/`, When they are searched for a project path `features` or `vanadium.yaml` not under `vanadium/`, a mention without trailing slash included (`./features`, "a root `features` folder"), Then the only hits are the citations of this repository's own documents.
- AC-LAYOUT_DOCS-6 : Given the business edge cases, When they are replayed, Then in a repository holding `vanadium/` and an application folder of its own named `features/`, an agent looking for a story reads only `vanadium/features/` ; in a fresh project with no `vanadium/`, the first story or epic lands under `vanadium/features/`, the folder created on the way ; on a branch not migrated yet, `wk` reports `init: none` with the `vanadium/features/__chore/setup.sh` path and looks nowhere else ; a project still in the former layout gets no notice.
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

## Documentation updates

- change the layout tree, the agent output folder and the `vanadium.yaml` mentions in `README.md` — why: first place a user learns the layout
- change the story paths in `docs/agents.md` and the `vanadium.yaml` mention in `docs/boss.md` and `hooks/README.md` — why: they name the old paths
- change the features line of `docs/CLAUDE.template.md` — why: a new project copies it
- change the `vanadium.yaml` entry and create a `vanadium/` entry in the glossary `skills/routine/references/ubiquitous-language.md` — why: the folder becomes a Vanadium term
- change the project paths in `vanadium.archi.md` — why: it names the old layout

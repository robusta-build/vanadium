---
feature: layout-docs
infix: LAYOUT_DOCS
status: IMPLEMENTED
statusDate: '2026-12-29'
commit: 'a60c187'
sources: '[story](layout-docs.story.md), [brainstorm](layout-docs.brainstorm.md), [epic](../vanadium-folder.epic.md)'
---

# Design: agents, skills and docs name the paths under `vanadium/`

Status note: validated by boss atw

## Goal

A text rewrite of app `vanadium` outside `go/` and `vanadium/features/`: every project path `features/...` becomes `vanadium/features/...`, every project `vanadium.yaml` becomes `vanadium/vanadium.yaml`, and the routine and boss recognise a project by `vanadium/`. No fallback to the former layout, no new eval. Why: [story](layout-docs.story.md).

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

- CLI API of app `vanadium` — modified: the project paths its agents, skills and commands read and write. Agent names, prompts, modes, report formats unchanged.

```
vanadium/vanadium.yaml                                   configuration
vanadium/features/<epic>/<feature>/<feature>.story.md     story inside an epic
vanadium/features/<feature>/                              story outside any epic
vanadium/features/<epic>/*.bulk.md                        bulk of an epic
vanadium/features/**/__done/ | __cancelled/ | __future/   archives
vanadium/features/__chore/setup.sh | setup.ps1            worktree init script
```

Client code per path, the files that carry it today (`git grep` of 2026-12-29, nine agents, not eleven):

- lookup of a story or an epic: `agents/boss.md` (lines 18, 120, 134, 161, 384), `agents/epicman.md` (28, 145, 146), `agents/wkbot.md` (53, 64, 65, 80, 81), `agents/donebot.md` (18, 19)
- creation: `agents/boss.md` (121), `agents/storyman.md` (154, 306), `agents/bsman.md` (91), `agents/docman.md` (41), `agents/fixman.md` (45)
- archives and history: `agents/donebot.md` (33 to 37, 57, 78, 79), `agents/storyman.md` (106): `git log -- vanadium/features/<feature>/`
- bulk: `agents/bulkman.md` (21, 22); the path it resolves is the target given to `vanadium bulker`, which joins no `features` folder
- project recognition: `skills/routine/SKILL.md` (description, line 19), `agents/boss.md` (105), `commands/start.md` (19), `docs/agents.md` (195), `vanadium.archi.md` (129)
- worktree init: `agents/wkbot.md` (200 to 224), `docs/agents.md` (138)
- configuration: `README.md` (53, 151), `docs/boss.md` (196), `hooks/README.md` (9), glossary `skills/routine/references/ubiquitous-language.md` (12)
- user layout: `README.md` (27, 42), `docs/agents.md` (21), `docs/CLAUDE.template.md` (26), `skills/code-comments/SKILL.md` (20, a `Design:` example of a project)
- eval: `evals/storyman-update-moves-pending-oq/prompt.md` (9, 26, 44) and its three graders

wkbot reports, the only strings of the API that carry a path:

```
init: none: no vanadium/features/__chore/setup.sh            (Windows: none: no vanadium/features/__chore/setup.ps1)
init: failed (exit <n>): <last stderr line>
rerun: cd <worktree> && bash vanadium/features/__chore/setup.sh <main>
       (PowerShell: Set-Location <worktree>; pwsh -File vanadium/features/__chore/setup.ps1 <main>)
```

Rules of the API:

- One location: no text names a root `vanadium/features/` or a root `vanadium.yaml` as a place to read, write or fall back to; a project in the former layout gets no notice.
- An application folder `vanadium/features/` of the project itself is never read by an agent: every lookup is rooted at `vanadium/features/`, the `find` and `Get-ChildItem` roots of wkbot included (`<main>/vanadium/features`, `<main>\vanadium\features`).
- The archive folder names, their skip rules and the legacy `_done/` keep their meaning, relative to `vanadium/features/`.
- A prose word "features" (`agents/donebot.md` 10, `docs/CLAUDE.template.md` 13, `skills/commit/SKILL.md` 18) is not a path and stays.

## Technical Constraints

- Session start budget: the hook injects the body of `skills/routine/SKILL.md` plus the levels table, capped at 10,000 runes (`contextCap`, `go/internal/hook/hook.go`). The body gains 9 characters (line 19); `TestTheRoutineLeavesRoomForTheLargestLevelsTable` in `go/internal/hook/rename_test.go` is the gate, run from `go/` with `go test ./internal/hook/`. The description swaps `vanadium/features/` for `vanadium/`, same length.
- PowerShell lines of wkbot use the backslash separator and keep the `-notmatch '\\__done\\'` filter; only the root changes.
- Split layout on the branch: until layout-executable lands, the binary built on the main checkout still reads a root `vanadium/features/` and a root `vanadium.yaml`. Accepted by the epic: the three stories reach `develop` together and nothing reads the new texts before projects-migration.

## Requirements

Lookup and archives:

- R-LAYOUT_DOCS-01: boss, epicman, storyman, donebot and wkbot find stories and epics, a bare slug included, under `vanadium/features/`, `__done/`, `__cancelled/` and `__future/` with their current inclusion rules.
- R-LAYOUT_DOCS-02: bulkman maps a bare slug to `vanadium/features/<slug>/` and looks for bulks under `vanadium/features/**`.
- R-LAYOUT_DOCS-03: a story, an epic or a document created by boss, epicman, storyman, bsman, docman or fixman lands under `vanadium/features/`, the folder created on the way by the write; the examples of those agents name `vanadium/features/`.
- R-LAYOUT_DOCS-04: donebot archives inside `vanadium/features/` (standalone, epic story, cancelled, whole epic) and reads history with `git log -- vanadium/features/<feature>/`; storyman's submit entry condition does the same.

Worktree:

- R-LAYOUT_DOCS-21: wkbot runs `vanadium/features/__chore/setup.sh` (`setup.ps1` on Windows) and looks nowhere else; its `none`, `failed` and `rerun` lines name that path.

Recognition:

- R-LAYOUT_DOCS-41: the routine description recognises a Vanadium repository by `vanadium/`; its body names the story path `vanadium/features/<feature>/<feature>.story.md`.
- R-LAYOUT_DOCS-42: boss runs from the project root, the folder that holds `vanadium/` or `CLAUDE.md`.
- R-LAYOUT_DOCS-43: `commands/start.md`, `docs/agents.md` and `vanadium.archi.md` say `/vanadium:start` reads nothing in `vanadium/features/`; their UL mention is left to domain-ul.

User docs:

- R-LAYOUT_DOCS-61: the README tree opens on `vanadium/`, holding only `vanadium.yaml` and `vanadium/features/`; its agent output folder and configuration lines name `vanadium/features/` and `vanadium/vanadium.yaml`.
- R-LAYOUT_DOCS-62: `docs/agents.md`, `docs/boss.md`, `hooks/README.md` and `docs/CLAUDE.template.md` ("Features are in the `./vanadium/features` folder") name the new paths.
- R-LAYOUT_DOCS-63: the glossary entry `vanadium.yaml` names `vanadium/vanadium.yaml`; a new entry `vanadium/` defines the folder at the project root that holds every Vanadium file of a project, listing only `vanadium.yaml` and `vanadium/features/`.
- R-LAYOUT_DOCS-64: the `Design:` example of `skills/code-comments/SKILL.md` names `./vanadium/features/...`: it shows a project's header, not a document of this repository.

Guards:

- R-LAYOUT_DOCS-81: left as they are: the citations of this repository's documents (`commands/start.md` 13, `skills/routine/references/fix-loop.md` 3 and 42, `skills/routine/references/headers.md` 5, the link of `docs/optimization/README.md` 9), everything under `go/` and `vanadium/features/`, the plugin glossary path.
- R-LAYOUT_DOCS-82: the eval `storyman-update-moves-pending-oq` builds `vanadium/features/demo/`, runs `vanadium:storyman update vanadium/features/demo with brainstorm`, and its three graders read under `vanadium/features/demo/`.
- R-LAYOUT_DOCS-83: the AC-LAYOUT_DOCS-5 search is a command read by hand, no new test: `git grep -n -w -E 'features|vanadium\.yaml' -- ':!vanadium/features/' ':!go/'` filtered of the lines naming `vanadium/features`, `vanadium\features` or `vanadium/vanadium.yaml`; the remaining hits are the citations of R-LAYOUT_DOCS-81 and the prose words of §Boundaries.
- R-LAYOUT_DOCS-84: no rewritten line carries a former name of the plugin.

## Acceptance Criteria

- AC-LAYOUT_DOCS-1 : Given a project in the new layout, When an agent finds, creates or archives a story, an epic or a bulk, a bare slug included, Then it looks for it and writes it under `vanadium/features/`, `__done/`, `__cancelled/` and `__future/` included, never in a root `vanadium/features/`.
- AC-LAYOUT_DOCS-2 : Given a project in the new layout, When `wk` opens a worktree, Then wkbot runs `vanadium/features/__chore/setup.sh` (`setup.ps1` on Windows), and its report names that path when the script is missing or fails.
- AC-LAYOUT_DOCS-3 : Given a session in a repository that holds `vanadium/`, When the routine and boss decide whether they run in a Vanadium project, Then they recognise it by `vanadium/`, not by a root `vanadium/features/`.
- AC-LAYOUT_DOCS-4 : Given the README, the docs, the glossary and the CLAUDE template, When a user reads where Vanadium keeps its files, Then they read `vanadium/features/` and `vanadium/vanadium.yaml`.
- AC-LAYOUT_DOCS-5 : Given the tracked files outside `vanadium/features/` and `go/`, When they are searched for a project path `features` or `vanadium.yaml` not under `vanadium/`, a mention without trailing slash included (`./features`, "a root `features` folder"), Then the only hits are the citations of this repository's own documents.
- AC-LAYOUT_DOCS-6 : Given the business edge cases, When they are replayed, Then in a repository holding `vanadium/` and an application folder of its own named `vanadium/features/`, an agent looking for a story reads only `vanadium/features/` ; in a fresh project with no `vanadium/`, the first story or epic lands under `vanadium/features/`, the folder created on the way ; on a branch not migrated yet, `wk` reports `init: none` with the `vanadium/features/__chore/setup.sh` path and looks nowhere else ; a project still in the former layout gets no notice.
- AC-LAYOUT_DOCS-7 : Given the rewritten plugin, When the session starts and the evals run, Then the routine and the largest levels table still fit the 10,000 characters of the session start ; the eval `storyman-update-moves-pending-oq` builds its demo project under `vanadium/features/demo/` and passes ; no former name of the plugin appears in a rewritten line.

Edge cases to test:

- A repository with `vanadium/` and an application folder `vanadium/features/`: a story lookup lists only `vanadium/features/`.
- A fresh project with no `vanadium/`: the first story or epic lands under `vanadium/features/`.
- A bulk called by a bare slug: bulkman resolves `vanadium/features/<slug>/`.
- A branch not migrated yet: `wk` reports `init: none: no vanadium/features/__chore/setup.sh`.
- A project still in the former layout: no notice.

## Dependencies

- Depends on: none.
- Blocks: layout-executable (`dependsOn: layout-docs`), then domain-ul, on the same branch; layout-migrate rewrites the citations of R-LAYOUT_DOCS-81 when this repository migrates.
- Hands to domain-ul: the README tree and the glossary entry `vanadium/` of R-LAYOUT_DOCS-61 and R-LAYOUT_DOCS-63 list only `vanadium.yaml` and `vanadium/features/`; domain-ul adds `ubiquitous-language/` and `ddd/` to the same tree and entry.

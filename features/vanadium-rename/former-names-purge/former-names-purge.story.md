---
feature: former-names-purge
infix: FORMER_NAMES_PURGE
status: ACTIVE
resolved: '2026-12-27'
---

# Story : No former name left outside features/

## Story

As the publisher of Vanadium, I want the names `rbc`, `rb-compound` and `compound` gone from the code and the docs, with no compatibility kept, so that the product ships under one name only.

## Context & goal

The four stories of the epic renamed the product but kept bridges to the former names: `RBC-` licenses valid for good, the former version key still read, `rbc.yaml` named at session start, the `renames` entry of the marketplace, a former-names search with allowed places. Nicolas is the only user and reinstalls by hand: the bridges protect nobody. Decided by Nicolas on 2026-12-27.

Scope: every tracked file outside `features/`, tests and testdata included, about 40 files plus `go/bin`. `features/` stays as history, no folder renamed. The former names are `rbc`, `RBC`, `rb-compound`, `rb compound`, `RB_COMPOUND` and `compound`, in any case.

## Reversed decisions

Decided by Nicolas on 2026-12-27; the SUBMITTED stories are not reopened, epicman logs the reversal in the epic.

- license-prefix: `RBC-` numbers stay valid → refused, only `VAN-` is valid.
- executable-formats: `rbc` still read as former version key → no longer read, frontmatter and YAML bulk; `vanadium config init` refuses on a leftover `rbc.yaml` (OQ-EXECUTABLE_FORMATS-1) → `rbc.yaml` is unknown to the program; `rooftop.yaml` keeps `rb-compound` (D7) → `name: vanadium`, infix `VANADIUM`.
- plugin-names: the `renames` entry and the former-names search with allowed places → entry removed; the search allows no place outside `features/`.
- Epic decisions of 2026-12-21 reversed: OQ-VANADIUM_RENAME-4 (former key read), OQ-VANADIUM_RENAME-5 (`RBC-` valid for good), OQ-VANADIUM_RENAME-8 (`rbc.yaml` named), OQ-VANADIUM_RENAME-9 (`renames` kept for good), OQ-VANADIUM_RENAME-11 (allowed places).

## Acceptance Criteria

- AC-FORMER_NAMES_PURGE-1 : Given every tracked file outside `features/`, tests, testdata and `go/bin` included, When the test suite runs, Then no former name appears, in any case and even inside a word (`rbcYaml`, `IsRbc`), in the name of any file nor in the content of a text file; a binary file (`go/bin`, `assets/agents.png`) is checked by its name only, its content being covered by clean sources and the rebuild of AC-6; the guard test fails as soon as one appears, without writing any former name as a literal in its own code.
- AC-FORMER_NAMES_PURGE-2 : Given a license number starting with `RBC-`, When an interactive session starts, Then it is refused like any other wrong prefix, and the plugin option, the README and `vanadium.archi.md` give `VAN-` as the only form.
- AC-FORMER_NAMES_PURGE-3 : Given a project or a document written with the former names (an `rbc.yaml`, a frontmatter or a YAML bulk with the former version key), When Vanadium runs, Then it reads none of them as Vanadium data and never mentions them: `vanadium frontmatter check` gives a document carrying only the former version key the same version-key findings as a document with no version key, plus the unknown-key warning any foreign key gets, which echoes the key as the user wrote it; and the README says nothing of `rbc.yaml`.
- AC-FORMER_NAMES_PURGE-4 : Given the plugin manifests, When Nicolas reinstalls `vanadium@robusta-build` by hand, Then the marketplace declares no rename, every agent and skill answers to `vanadium:`, and the welcome message no longer says "formerly named rbc".
- AC-FORMER_NAMES_PURGE-5 : Given `docs/optimization`, When `measure.py` runs, Then it strips no former prefix, and the agents cost column carries a Vanadium name (`vanadiumAgentsUSD`) in the script, `method.md` and the headers of the CSV data; `history.md` no longer speaks of `rbc.yaml`.
- AC-FORMER_NAMES_PURGE-6 : Given the version to release, When the release check (R-RENAME_RELEASE-22) runs again on the committed head, Then it passes with `go/bin` rebuilt, and `rooftop.yaml` reads `name: vanadium`, infix `VANADIUM`, as the project name alone.
- AC-FORMER_NAMES_PURGE-7 : Given the business edge cases, When they are replayed, Then a distributed file that pointed into a `features/` path holding a former name (`compound-plugins-epic` in `agents/boss.md`, `skills/routine/references/headers.md`) points to a neutral example instead; a bulker test corpus copied from a `features/` document gets neutral text in place of its former names and the bulker tests pass unchanged on it; an agent whose type starts with the former plugin prefix (an old plugin still installed) is treated by the Vanadium hooks as a foreign agent, with no special pass; an audit journal line written by the former plugin in a user project stays as written and is not counted as a Vanadium agent; `assets/agents.png`, if it cannot be regenerated, is reported and does not stop the story; `features/` keeps its former names and folders untouched.

## Boundaries

```likec4
specification {
  element app
  element module
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
  }
  go = module {
    #modified
  }
  vanadium -> go 'CLI'
}
```

- CLI API of app `vanadium` — modified: one license prefix, no rename declared

```
/plugin install vanadium@robusta-build      marketplace.json: no `renames` entry
/plugin configure vanadium@robusta-build    license_number: VAN-XXXXX-XXXXX-XXXXX-C only
vanadium:<agent or skill> <request>
```

- CLI API of module `go` — modified: the former names are no longer read nor named

Client code: the hooks, agents and skills of app `vanadium`, the user.

```
vanadium hook                     license VAN only; session start names no former project file
vanadium config init | check      a leftover former project file is neither refused nor named
vanadium bulker resolve <target>  reads the version key `vanadium` only
vanadium frontmatter              reads the version key `vanadium` only
```

The guard is a test of module `go`: internal code, no API changed.

## Documentation updates

- change §License of `README.md` — why: `VAN-` only, no `rbc.yaml`, no former name.
- change `vanadium.archi.md` and `.claude-plugin/plugin.json` (description of `license_number`) — why: `RBC-` no longer valid.
- change `go/internal/bulker/BULK-FORMAT.md` — why: the former version key is no longer read.
- change `skills/routine/references/headers.md`, `frontmatter.md`, `ubiquitous-language.md` and `agents/boss.md` — why: former names and pointers into former-name `features/` paths.
- change `docs/optimization/method.md` and `history.md` — why: renamed cost column, no `rbc.yaml`.

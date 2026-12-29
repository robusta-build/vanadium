---
feature: former-names-purge
infix: FORMER_NAMES_PURGE
status: SUBMITTED
statusDate: '2026-12-27'
commit: '6e0ffff'
resolved: '2026-12-27'
---

# Story : No former name left outside vanadium/features/

## Story

As the publisher of Vanadium, I want the names `rbc`, `rb-compound` and `compound` gone from the code and the docs, with no compatibility kept, so that the product ships under one name only.

## Context & goal

The four earlier stories of the epic kept bridges to the former names (`RBC-` licenses, the former version key, `rbc.yaml`, the `renames` entry, allowed places in the former-names search). Nicolas is the only user and reinstalls by hand, so on 2026-12-27 he had them all removed from every tracked file outside `vanadium/features/`. `vanadium/features/` stays as history.

## Delivered

### Requirements

- R-FORMER_NAMES_PURGE-01: One test in `go/internal/formernames` fails on any former name, any case, substring, in the path of every tracked file outside `vanadium/features/` and in the content of every text file among them.
- R-FORMER_NAMES_PURGE-02: The guard and every test that needs a former name build it from `formernames.Abbrev`, `Word` or `Repository`; no `_test.go`, testdata or JSON file writes one.
- R-FORMER_NAMES_PURGE-03: The self-test of the guard feeds it synthetic paths and contents built from the helpers: a hit inside a word, in upper case, in a path, and a binary content passed over.
- R-FORMER_NAMES_PURGE-04: A test fixture whose subject is not the former name gets neutral text: `rbcYaml` → `configYaml` in `trace_test.go`, `/opt/rb compound` → `/opt/my project` in `atw_test.go`.
- R-FORMER_NAMES_PURGE-21: `licensePrefixes` becomes the single prefix `VAN`; the prefix reason reads `it does not start with VAN`, golden `lic-refused-prefix.json` rewritten.
- R-FORMER_NAMES_PURGE-22: The `RBC-` cases leave `testdata/cases.json`; the Go tests that keep them build the number from `Abbrev()` and expect `refused`, reason `prefix`.
- R-FORMER_NAMES_PURGE-41: `version.FormerKey` is deleted; `frontmatter.legacyNames` keeps `reintegration` only; `config.decode` skips `version.Key` only.
- R-FORMER_NAMES_PURGE-42: `bulker` deletes `formerKey` and `versionKeyed`; a former key falls into the unknown-key path of `parseYAMLBulk` and of the entries.
- R-FORMER_NAMES_PURGE-43: `config.Former`, `FormerLine`, `FormerFile`, `ErrFormer`, `hook.Deps.Former` and the former-file branches of `cmd/vanadium/config.go` are deleted; a leftover former file changes no output.
- R-FORMER_NAMES_PURGE-44: The welcome message drops "the plugin formerly named rbc".
- R-FORMER_NAMES_PURGE-61: `marketplace.json` loses its `renames` map; `plugin.json`, README §License and `vanadium.archi.md` give `VAN-` as the only form, the README line on the older versions' reminder deleted.
- R-FORMER_NAMES_PURGE-62: `BULK-FORMAT.md`, `frontmatter.md` and `ubiquitous-language.md` drop the former version key and the `renames` map.
- R-FORMER_NAMES_PURGE-63: `agents/boss.md` and `headers.md` replace their `vanadium/features/` pointers holding a former name by a neutral example (`boss atw my-epic — feat/my-epic`).
- R-FORMER_NAMES_PURGE-64: In the bulker corpora (`testdata/corpus`, `testdata/resolve/in`, `testdata/resolve/out`), `Compound` → `Vanadium` and `compound-cli` → `vanadium-cli`: same length, so offsets and line numbers hold and the expected outputs stay byte-identical apart from the replaced words.
- R-FORMER_NAMES_PURGE-65: `measure.py` keeps `vanadium:` as its only prefix and names its column `vanadiumAgentsUSD`, also in `method.md` and the headers of the three `windows.csv`; `method.md` names the rows folder without former name; `history.md` no longer names the former project file.
- R-FORMER_NAMES_PURGE-66: `rooftop.yaml` reads `name: vanadium`, `infix: VANADIUM`.
- R-FORMER_NAMES_PURGE-81: `go/bin` is rebuilt (`go run ./cmd/build`) from the purged sources, then the release check of R-RENAME_RELEASE-21 runs on the committed head: `claude plugin validate .`, `go test ./...`, `go run ./cmd/build check`, each exit 0.

### Acceptance Criteria

- AC-FORMER_NAMES_PURGE-1 : Given every tracked file outside `vanadium/features/`, When the test suite runs, Then no former name appears, in any case and even inside a word, in any file name nor in the content of a text file; the guard test writes no former name as a literal.
- AC-FORMER_NAMES_PURGE-2 : Given a license number starting with `RBC-`, When an interactive session starts, Then it is refused like any other wrong prefix, and the plugin option, the README and `vanadium.archi.md` give `VAN-` as the only form.
- AC-FORMER_NAMES_PURGE-3 : Given a project or a document written with the former names, When Vanadium runs, Then it reads none of them as Vanadium data and never mentions them; the former version key gets the unknown-key warning of any foreign key, and the README says nothing of `rbc.yaml`.
- AC-FORMER_NAMES_PURGE-4 : Given the plugin manifests, When Nicolas reinstalls `vanadium@robusta-build` by hand, Then the marketplace declares no rename, every agent and skill answers to `vanadium:`, and the welcome message no longer says "formerly named rbc".
- AC-FORMER_NAMES_PURGE-5 : Given `docs/optimization`, When `measure.py` runs, Then it strips no former prefix, the agents cost column is `vanadiumAgentsUSD` in the script, `method.md` and the CSV headers, and `history.md` no longer speaks of `rbc.yaml`.
- AC-FORMER_NAMES_PURGE-6 : Given the version to release, When the release check (R-RENAME_RELEASE-22) runs again on the committed head, Then it passes with `go/bin` rebuilt, and `rooftop.yaml` reads `name: vanadium`, infix `VANADIUM`.
- AC-FORMER_NAMES_PURGE-7 : Given the business edge cases, When they are replayed, Then distributed pointers into former-name `vanadium/features/` paths point to a neutral example; the bulker corpora get neutral text and their tests pass unchanged; an agent with the former plugin prefix is a foreign agent for the hooks; a former audit journal line stays as written and is not counted; `assets/agents.png` is reported if not regenerated; `vanadium/features/` keeps its former names.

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

## Decisions

- 2026-12-27 — license-prefix: `RBC-` numbers no longer valid, only `VAN-`. Why: no user to protect.
- 2026-12-27 — executable-formats: the former version key is no longer read (frontmatter, YAML bulk), `rbc.yaml` is unknown to the program (reverses OQ-EXECUTABLE_FORMATS-1), `rooftop.yaml` names the project `vanadium` (reverses D7). Why: same.
- 2026-12-27 — plugin-names: the `renames` entry is removed and the former-names search allows no place outside `vanadium/features/`. Why: same.
- 2026-12-27 — reverses the epic decisions OQ-VANADIUM_RENAME-4, -5, -8, -9 and -11; the SUBMITTED stories are not reopened. Why: decided by Nicolas.
- 2026-12-27 — `assets/agents.png` carries no former name and is not regenerated. Why: release check of boss on 6e0ffff.

## Documentation updates

- changed §License of `README.md`: `VAN-` only, no `rbc.yaml`.
- changed `vanadium.archi.md` and `.claude-plugin/plugin.json` (description of `license_number`): `RBC-` no longer valid.
- changed `go/internal/bulker/BULK-FORMAT.md`: the former version key is no longer read.
- changed `skills/routine/references/headers.md`, `frontmatter.md`, `ubiquitous-language.md` and `agents/boss.md`: no former name, neutral example in place of former-name `vanadium/features/` paths.
- changed `docs/optimization/method.md` and `history.md`: column `vanadiumAgentsUSD`, no `rbc.yaml`.

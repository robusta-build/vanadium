---
feature: former-names-purge
infix: FORMER_NAMES_PURGE
status: IMPLEMENTED
statusDate: '2026-12-27'
commit: '6e0ffff'
sources: '[story](former-names-purge.story.md), [brainstorm](former-names-purge.brainstorm.md), [epic](../vanadium-rename.epic.md)'
---

# Design: No former name left outside vanadium/features/

Status note: validated by boss atw

## Goal

Delete the compatibility bridges of the four earlier stories (`RBC-` prefix, former version key, former project file, `renames`, allowed places) and every former name outside `vanadium/features/`, then lock the result with one guard test in `go/internal/formernames` that holds no former name as a literal. Why: [story](former-names-purge.story.md).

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
/plugin install vanadium@robusta-build      marketplace.json: the `renames` map deleted
/plugin configure vanadium@robusta-build    license_number: VAN-XXXXX-XXXXX-XXXXX-C, the only form described
vanadium:<agent or skill> <request>         welcome message: "Welcome to Vanadium: https://www.robusta.build/vanadium. …"
```

- CLI API of module `go` — modified: the former names are neither read nor named

Client code: the hooks, agents and skills of app `vanadium`, the user.

```
vanadium hook                     a license number not starting with VAN is refused, reason "it does not start with VAN"; session start names no former file
vanadium config init | check      a leftover former project file is ignored: no refusal, no line; exit codes unchanged
vanadium frontmatter migrate|check  the version key is `vanadium` only; a former key is an unknown key, kept byte for byte; check gives it the findings of a missing version key plus the unknown-key warning, echoing the key as written
vanadium bulker resolve <target>  the version key is `vanadium` only; a former key at the root or in an entry is an unknown key, kept with its YAML value
```

- library API of package `config` in module `go` — modified: `FormerFile`, `ErrFormer`, `Former`, `FormerLine` deleted; `Init` returns `ErrExists` or an I/O error only
- library API of package `version` in module `go` — modified: `FormerKey` deleted; `Key` stays
- library API of package `hook` in module `go` — modified: field `Deps.Former` deleted, with `formerConfig` of `cmd/vanadium`
- library API of package `formernames` in module `go` — new: test support, the single source of the former names for the guard and the six packages whose tests need one; imported by `_test.go` files only

```ts
/** each decoded from a hex string at call time; lowercase */
function Abbrev(): string      // the three-letter former executable name
function Word(): string        // the former product word
function Repository(): string  // Abbrev()[0:2] + "-" + Word()
```

Client code, in a test of package `hook`:

```ts
import { formernames } from 'go/internal/formernames';

const formerBoss = formernames.Abbrev() + ':boss';
assertSilent(t, dir, formerAgent(tool('SubagentHandback', { message: 'done' }), formerBoss));
const formerLicense = formernames.Abbrev().toUpperCase() + '-12345-ABCDE-6789Z-T';
```

Guard mechanism, in `formernames_test.go`:

- Hex encoding: `726263` and `636f6d706f756e64`. The hex alphabet `[0-9a-f]` cannot spell a former name (each holds an `r`, `o`, `m`, `p`, `u` or `n`), so the guard scans its own file and every client test with no exception.
- Two tokens cover the six former names: every compound form contains `Word()`. Match: lowercased path and lowercased content, plain substring (`rbcYaml`, `IsRbc`, `RB_COMPOUND` hit).
- Files: `git ls-files -z`, minus the `vanadium/features/` prefix. Binary: a NUL byte in the first 8000 bytes (git's heuristic); a binary is checked by its path only.
- Report: one line per hit, `<path>: <file name | first matching line, cut to 120 bytes>`.
- Deleted: `place`, `formerName`, the place lists, `featuresPath`, `inBinary`, and the tests of allowed places and word boundaries.

## Technical Constraints

- Go `internal/`: package `formernames` is reachable from module `go` only; a test-only import is never linked into `go/bin`.
- `go/go.sum` carries base64 hashes: a case-insensitive `rbc` can appear by chance after a dependency bump, roughly once in 40 bumps. The guard then fails like on any hit; no allowed place is added (story, Reversed decisions).

## Requirements

Guard:

- R-FORMER_NAMES_PURGE-01: One test in `go/internal/formernames` fails on any former name, any case, substring, in the path of every tracked file outside `vanadium/features/` and in the content of every text file among them.
- R-FORMER_NAMES_PURGE-02: The guard and every test that needs a former name build it from `formernames.Abbrev`, `Word` or `Repository`; no `_test.go`, testdata or JSON file writes one.
- R-FORMER_NAMES_PURGE-03: The self-test of the guard feeds it synthetic paths and contents built from the helpers: a hit inside a word, in upper case, in a path, and a binary content passed over.
- R-FORMER_NAMES_PURGE-04: A test fixture whose subject is not the former name gets neutral text: `rbcYaml` → `configYaml` in `trace_test.go`, `/opt/rb compound` → `/opt/my project` in `atw_test.go`.

License:

- R-FORMER_NAMES_PURGE-21: `licensePrefixes` becomes the single prefix `VAN`; the prefix reason reads `it does not start with VAN`, golden `lic-refused-prefix.json` rewritten.
- R-FORMER_NAMES_PURGE-22: The `RBC-` cases leave `testdata/cases.json`; the Go tests that keep them build the number from `Abbrev()` and expect `refused`, reason `prefix`.

Formats:

- R-FORMER_NAMES_PURGE-41: `version.FormerKey` is deleted; `frontmatter.legacyNames` keeps `reintegration` only; `config.decode` skips `version.Key` only.
- R-FORMER_NAMES_PURGE-42: `bulker` deletes `formerKey` and `versionKeyed`; a former key falls into the unknown-key path of `parseYAMLBulk` and of the entries.
- R-FORMER_NAMES_PURGE-43: `config.Former`, `FormerLine`, `FormerFile`, `ErrFormer`, `hook.Deps.Former` and the former-file branches of `cmd/vanadium/config.go` are deleted; a leftover former file changes no output.
- R-FORMER_NAMES_PURGE-44: The welcome message drops "the plugin formerly named rbc".

Manifests and docs:

- R-FORMER_NAMES_PURGE-61: `marketplace.json` loses its `renames` map; `plugin.json`, README §License and `vanadium.archi.md` give `VAN-` as the only form, the README line on the older versions' reminder deleted.
- R-FORMER_NAMES_PURGE-62: `BULK-FORMAT.md`, `frontmatter.md` and `ubiquitous-language.md` drop the former version key and the `renames` map.
- R-FORMER_NAMES_PURGE-63: `agents/boss.md` and `headers.md` replace their `vanadium/features/` pointers holding a former name by a neutral example (`boss atw my-epic — feat/my-epic`).
- R-FORMER_NAMES_PURGE-64: In the bulker corpora (`testdata/corpus`, `testdata/resolve/in`, `testdata/resolve/out`), `Compound` → `Vanadium` and `compound-cli` → `vanadium-cli`: same length, so offsets and line numbers hold and the expected outputs stay byte-identical apart from the replaced words.
- R-FORMER_NAMES_PURGE-65: `measure.py` keeps `vanadium:` as its only prefix and names its column `vanadiumAgentsUSD`, also in `method.md` and the headers of the three `windows.csv`; `method.md` names the rows folder without former name; `history.md` no longer names the former project file.
- R-FORMER_NAMES_PURGE-66: `rooftop.yaml` reads `name: vanadium`, `infix: VANADIUM`.

Release:

- R-FORMER_NAMES_PURGE-81: `go/bin` is rebuilt (`go run ./cmd/build`) from the purged sources, then the release check of R-RENAME_RELEASE-21 runs on the committed head: `claude plugin validate .`, `go test ./...`, `go run ./cmd/build check`, each exit 0.

## Acceptance Criteria

- AC-FORMER_NAMES_PURGE-1 : Given every tracked file outside `vanadium/features/`, tests, testdata and `go/bin` included, When the test suite runs, Then no former name appears, in any case and even inside a word (`rbcYaml`, `IsRbc`), in the name of any file nor in the content of a text file; a binary file (`go/bin`, `assets/agents.png`) is checked by its name only, its content being covered by clean sources and the rebuild of AC-6; the guard test fails as soon as one appears, without writing any former name as a literal in its own code.
- AC-FORMER_NAMES_PURGE-2 : Given a license number starting with `RBC-`, When an interactive session starts, Then it is refused like any other wrong prefix, and the plugin option, the README and `vanadium.archi.md` give `VAN-` as the only form.
- AC-FORMER_NAMES_PURGE-3 : Given a project or a document written with the former names (an `rbc.yaml`, a frontmatter or a YAML bulk with the former version key), When Vanadium runs, Then it reads none of them as Vanadium data and never mentions them: `vanadium frontmatter check` gives a document carrying only the former version key the same version-key findings as a document with no version key, plus the unknown-key warning any foreign key gets, which echoes the key as the user wrote it; and the README says nothing of `rbc.yaml`.
- AC-FORMER_NAMES_PURGE-4 : Given the plugin manifests, When Nicolas reinstalls `vanadium@robusta-build` by hand, Then the marketplace declares no rename, every agent and skill answers to `vanadium:`, and the welcome message no longer says "formerly named rbc".
- AC-FORMER_NAMES_PURGE-5 : Given `docs/optimization`, When `measure.py` runs, Then it strips no former prefix, and the agents cost column carries a Vanadium name (`vanadiumAgentsUSD`) in the script, `method.md` and the headers of the CSV data; `history.md` no longer speaks of `rbc.yaml`.
- AC-FORMER_NAMES_PURGE-6 : Given the version to release, When the release check (R-RENAME_RELEASE-22) runs again on the committed head, Then it passes with `go/bin` rebuilt, and `rooftop.yaml` reads `name: vanadium`, infix `VANADIUM`, as the project name alone.
- AC-FORMER_NAMES_PURGE-7 : Given the business edge cases, When they are replayed, Then a distributed file that pointed into a `vanadium/features/` path holding a former name (`compound-plugins-epic` in `agents/boss.md`, `skills/routine/references/headers.md`) points to a neutral example instead; a bulker test corpus copied from a `vanadium/features/` document gets neutral text in place of its former names and the bulker tests pass unchanged on it; an agent whose type starts with the former plugin prefix (an old plugin still installed) is treated by the Vanadium hooks as a foreign agent, with no special pass; an audit journal line written by the former plugin in a user project stays as written and is not counted as a Vanadium agent; `assets/agents.png`, if it cannot be regenerated, is reported and does not stop the story; `vanadium/features/` keeps its former names and folders untouched.

Edge cases to test:

- A frontmatter carrying only the former version key: no version read, the key kept byte for byte on migrate; check reports the missing-version findings plus one unknown-key warning naming the key as written.
- A YAML bulk carrying the former key at the root and in an entry: no version read, the key kept as an unknown key on rewrite.
- A leftover former project file next to no `vanadium.yaml`: `config init` writes `vanadium.yaml`, `config check` and session start print what they print with no file.
- An agent type `Abbrev() + ":tddman"` or `Repository() + ":boss"`: classified `Other` by the hooks, no ATW guard, no pass.
- An audit journal line whose agent is `Abbrev() + ":tddman"`: kept as written, not counted as a Vanadium agent.
- A call to `<old plugin path>/go/bin/` + `Abbrev()` + ` bulker resolve …`: not journaled.

## Dependencies

- Depends on: the four SUBMITTED stories of the epic, whose bridges it deletes.
- Supersedes: R-RENAME_RELEASE-44 (rooftop.yaml at step 4), done here by R-FORMER_NAMES_PURGE-66.

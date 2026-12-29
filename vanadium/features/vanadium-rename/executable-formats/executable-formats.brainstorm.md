---
feature: executable-formats
infix: EXECUTABLE_FORMATS
---

# Brainstorm : The executable and its file formats are called vanadium

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdict per AC:

- AC-EXECUTABLE_FORMATS-1: testable, sufficient. The five platforms are the five binaries of `go/bin` (darwin amd64 and arm64, linux amd64, windows amd64 and arm64) behind the launchers `rbc` and `rbc.exe`. "The version of the last release tag" is the guard against the silent failure of the module path: today the build links `github.com/robusta-build/rb-compound/go/internal/rbcversion.version`, a test of `cmd/build` can assert the new path. Only the platform of the test machine runs for real; the others are checked by their build.
- AC-EXECUTABLE_FORMATS-2: testable, sufficient. "Those of the `vanadium bulker` commands included" covers the second silent failure: the audit recognises the program name `rbc` in `go/internal/hook/audit_shell.go`. The journal lives in the plugin data folder (`$CLAUDE_PLUGIN_DATA/rbc-audit`, and `rbc-audit/live` for the trace), not in the project.
- AC-EXECUTABLE_FORMATS-3: testable, sufficient, business language. It leaves open what an agent does with an `rbc` key when it rewrites a document; the routine's frontmatter rule (an agent never writes the version key) answers it, proposed below as an edge case.
- AC-EXECUTABLE_FORMATS-4: testable; it tests the operating system more than Vanadium, which is the point: no alias, nothing written. Accepted.
- AC-EXECUTABLE_FORMATS-5: testable, sufficient. Its consequence on the audit is not said: proposed below.
- AC-EXECUTABLE_FORMATS-6: testable, technical rather than business, accepted because the epic chose this test as the protection of each story (OQ-VANADIUM_RENAME-11). "File names included" reaches `go/cmd/rbc/`, `rbc.sh`, `rbc.archi.md` and the binaries; see OQ-EXECUTABLE_FORMATS-2. The search for `rbc` is case-sensitive and word-bounded, separate from the `RBC` search of license-prefix, as the license-prefix brainstorm decided.
- AC-EXECUTABLE_FORMATS-7: testable; four edge cases, each replayable on its own.

Business edge cases proposed to storyman:

- Given a story whose frontmatter carries `rbc: 0.1.0`, When storyman rewrites its body, Then the key stays `rbc` as found; it becomes `vanadium` only when the executable rewrites the block.
- Given a project with an `rbc.yaml` that turns the audit on and no `vanadium.yaml`, When a session works in it, Then nothing is journaled, and the session-start message names `rbc.yaml` and asks to rename it.
- Given a project with only an `rbc.yaml`, When the user runs `vanadium config init`, Then no `vanadium.yaml` is written and a line names `rbc.yaml` and asks to rename it. See OQ-EXECUTABLE_FORMATS-1.
- Given a former plugin folder still on the machine, When a session calls its `rbc bulker`, Then the audit journals nothing for it. See OQ-EXECUTABLE_FORMATS-3.

---

## 1. Product Role

**Problem:** After plugin-names, the plugin is `vanadium` but its executable, project file, audit folder, version key and Go module path still say `rbc`.

**Decision (autonomous):** A rename in one block, with a read-compatibility for the former version key. It is not an alias for `rbc`, not a migration of existing files (`rbc.yaml` is named, not moved; `rbc-audit/` is left in place), not a change of any subcommand, flag or exit code.

**Rationale:** The epic already decided no alias and a named `rbc.yaml`; only the version key needs to be read under both names.

---

## 2. Target Audience

**Problem:** Who meets the executable's name.

**Decision (autonomous):** Three clients: the plugin's own hooks, agents and skills (12 calls in `hooks/hooks.json`, boss, bulkman, storyman, skill `frontmatter`); the user who types `vanadium` or reads its messages; the external client that calls `go/bin/rbc` and reads the YAML bulk.

**Rationale:** These are the clients the story's Boundaries name.

---

## 3. Core Problem

**Problem:** Two names for one product, and two renames that fail silently: the audit's program name and the module path linked by the build.

**Decision (autonomous):** Rename everything at once and protect the two silent failures by AC-EXECUTABLE_FORMATS-1 and AC-EXECUTABLE_FORMATS-2.

**Rationale:** A part left behind stops the hooks or writes `0.0.0-dev` in every document.

---

## 4. Unique Value Proposition

**Problem:** Why rename the formats instead of only the executable.

**Options considered:**
- Rename the executable only, keep the key `rbc`: no format change, but the bank's brand stays in every user document.
- Rename the key too, read `rbc` as the former name: one name everywhere, former documents still valid.

**Decision (autonomous):** Rename the key, read both.

**Rationale:** Decided by the epic (OQ-VANADIUM_RENAME-4); no frontmatter of this repository carries the key yet, every user's will after publication.

---

## 5. Functional Scope

**Decision (autonomous):** In: `go/bin` and its launchers, messages, `vanadium.yaml` and the naming of a left `rbc.yaml`, `vanadium-audit/` (journal and live trace), the version key in frontmatter, project file and YAML bulk 0.3, the Go module path and the build's version link, the callers (hooks, agents, skill `frontmatter`), the search for former names extended to `rbc` and `rb-compound`, the documentation the story lists. Out: the plugin name (plugin-names), the license prefix (license-prefix), the GitHub repository rename and the release (rename-release), documents in `vanadium/features/` (OQ-VANADIUM_RENAME-10).

**Rationale:** Matches the epic's split.

---

## 6. Core Features

### Feature: Executable `vanadium`

**Capability:** `go/bin/vanadium` (`vanadium.exe`) and its five platform binaries answer under the new name, with the same subcommands, flags and exit codes; `vanadium version` carries the release version.

**Acceptance Criteria:** AC-EXECUTABLE_FORMATS-1, AC-EXECUTABLE_FORMATS-4 (from the story), accepted.

**Test Approach:** Go tests of `cmd/build` (binary names, version link on the new module path), CLI tests of the existing subcommands under the new name, one hook test calling the launcher.

---

### Feature: Project file `vanadium.yaml`

**Capability:** The configuration is read from `vanadium.yaml` only; an `rbc.yaml` is named at session start and by `vanadium config check` (exit 1), and none of its settings apply.

**Acceptance Criteria:** AC-EXECUTABLE_FORMATS-5, AC-EXECUTABLE_FORMATS-7 (second and third cases), accepted.
- Proposed to storyman: Given an `rbc.yaml` with the audit on and no `vanadium.yaml`, When a session works, Then nothing is journaled and the session-start message names the file.
- Proposed to storyman: Given only an `rbc.yaml`, When `vanadium config init` runs, Then nothing is written and a line names `rbc.yaml` (OQ-EXECUTABLE_FORMATS-1).

**Test Approach:** Unit tests of package `config` (both files, one file each, `rbc` key inside `vanadium.yaml`), CLI tests of `config check` and `config init`, a hook test at session start.

---

### Feature: Audit folder `vanadium-audit/`

**Capability:** The journal and the live trace go to `vanadium-audit/` in the plugin data folder; the `vanadium bulker` commands are recognised by their program name.

**Acceptance Criteria:** AC-EXECUTABLE_FORMATS-2 (from the story), accepted.
- Proposed to storyman: Given a former plugin folder on the machine, When a session calls its `rbc bulker`, Then nothing is journaled for it (OQ-EXECUTABLE_FORMATS-3).

**Test Approach:** Hook tests replaying a session with a `vanadium bulker` command, the full path and the bare name, comparing the journal lines with the current ones.

---

### Feature: Version key `vanadium` and YAML bulk 0.3

**Capability:** The executable writes `vanadium` first in every block it writes, reads `rbc` as its former name, keeps one key once rewritten; the YAML bulk goes to 0.3 at the first run.

**Acceptance Criteria:** AC-EXECUTABLE_FORMATS-3, AC-EXECUTABLE_FORMATS-7 (first and fourth cases), accepted.
- Proposed to storyman: Given a frontmatter with `rbc: 0.1.0`, When an agent rewrites the document, Then the key stays `rbc` until the executable rewrites the block.

**Test Approach:** Table-driven tests of `frontmatter` (migrate, check) and `bulker` (gather, resolve, refresh) on fixtures with `rbc`, `vanadium`, both, none; a two-run test for the 0.2 to 0.3 rewrite.

---

### Feature: Search for former names

**Capability:** The test created by plugin-names also searches `rbc` alone and `rb-compound`, file names included, with its list of allowed places.

**Acceptance Criteria:** AC-EXECUTABLE_FORMATS-6 (from the story), accepted.

**Test Approach:** The Go test itself; a deliberate `rbc` in an unlisted file must fail it.

---

## 7. Critical Edge Cases

**Decision (autonomous):** AC-EXECUTABLE_FORMATS-7 covers the format cases. Four additions are proposed in the AC challenge: an agent rewriting an `rbc` frontmatter, the audit of a project still on `rbc.yaml`, `config init` next to an `rbc.yaml`, and a call to a former plugin folder.

**Rationale:** Each comes from a rule the story or the routine already states; none is an input error.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** Unchanged: no network, same performance, binaries rebuilt reproducibly with their fingerprint. The JSON report keeps `version: 2`.

**Rationale:** The story changes names, not behaviour.

---

## 9. External Dependencies

**Decision (autonomous):** Claude Code runs `hooks/hooks.json` and provides `CLAUDE_PLUGIN_DATA`; the external client reads the YAML bulk and switches on its own (out of scope per the epic). Nothing imports the Go module from GitHub, so the module path changes before the repository rename.

**Rationale:** Stated by the epic; no new dependency.

---

## 10. Major Risks

- A caller left on `go/bin/rbc`: a hook or an agent stops. Mitigation: AC-EXECUTABLE_FORMATS-6 and the one-block rule.
- The module path not updated in the build's version link: `0.0.0-dev` written everywhere. Mitigation: AC-EXECUTABLE_FORMATS-1, a test of `cmd/build`.
- The audit history split: the plugin data folder changes with the plugin name already, so lines before the rename sit in a folder nobody reads. Accepted by the story ("neither read nor deleted").
- The serving checkout loses its executable if the rename happens there. Mitigation: the epic's linked worktree (OQ-VANADIUM_RENAME-12).

**Decision (autonomous):** No protection beyond the story's ACs.

**Rationale:** Each risk already has a test or an epic decision.

---

## 11. Boundaries

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  vanadium = app 'Vanadium'
  go = module {
    #modified
  }
  user = external 'Claude Code user'
  clientTool = external 'external client'
  vanadium -> go 'CLI'
  user -> go 'CLI'
  clientTool -> go 'CLI'
}
```

- CLI API of module `go` — modified: the executable `go/bin/rbc` becomes `go/bin/vanadium`; the files it writes (frontmatter, `vanadium.yaml`, YAML bulk) carry the version key `vanadium` first

Client code: `hooks/hooks.json`, agents `boss`, `bulkman`, `storyman`, skill `frontmatter` of app `vanadium`; the user; the external client.

```
vanadium version                       stdout: vanadium <os>/<arch> <version> <sources prefix>
vanadium config init [<project>]       writes vanadium.yaml; refuses when rbc.yaml is left (OQ-EXECUTABLE_FORMATS-1)
vanadium config check [<project>]      0 valid | 1 invalid vanadium.yaml, or rbc.yaml left
vanadium hook                          audit lines in $CLAUDE_PLUGIN_DATA/vanadium-audit
vanadium frontmatter migrate|check     writes `vanadium`, reads `rbc`
vanadium bulker <target> --yaml        YAML bulk 0.3
vanadium bulker resolve <target>       reads 0.2 and 0.3, writes 0.3
```

Internal code behind it, free for designman: `cmd/rbc` (entry point), `cmd/build` (binary names, version link), `cmd/launch` (`rbc.sh`), packages `config` (`File`), `audit` (`folder`), `trace` (live folder), `hook` (program name), `rbcversion` (`Key`), `frontmatter` and `bulker` (key lists).

**Decision (autonomous):** No new boundary; the dependency goes from the plugin, the user and the external client to the executable, one way.

**Rationale:** The story's Boundaries match the code; only names and the read of the former key change.

---

## Open Questions & Gaps

## Moved questions

- OQ-EXECUTABLE_FORMATS-1 — Must `vanadium config init` refuse to write when an `rbc.yaml` is left, rather than create a fresh `vanadium.yaml` beside it? → story
- OQ-EXECUTABLE_FORMATS-2 — Are the internal names carrying `rbc` renamed too: the entry point folder, the launcher script, its architecture note, the version package? → story
- OQ-EXECUTABLE_FORMATS-3 — Does the audit still recognise the program name `rbc`, for a former plugin folder left on the machine? → story

## Next Steps

- `storyman update executable-formats with brainstorm`: carry the four proposed edge cases and the answers, move OQ-EXECUTABLE_FORMATS-1 into the story.
- designman on executable-formats once plugin-names is coded: it creates the search for former names this story extends.

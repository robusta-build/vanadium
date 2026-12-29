---
feature: plugin-names
infix: PLUGIN_NAMES
---

# Brainstorm : The plugin, its agents and its texts say Vanadium

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdict per AC:

- AC-PLUGIN_NAMES-1: testable for its hook part (an `agent_type` `vanadium:<agent>` is classified as a plugin agent, gets its level row and its audit line). The launch by bare name is Claude Code's resolution, checked by hand only. Sufficient, business language.
- AC-PLUGIN_NAMES-2: testable by the existing ATW guard tests replayed under the new prefix, boss included (`rbc:boss` is matched by exact name today, not by prefix). Sufficient.
- AC-PLUGIN_NAMES-3: testable, and the strongest AC of the story: it pins the routine and the largest levels table together under the cap. Sufficient.
- AC-PLUGIN_NAMES-4: testable, but `claude plugin validate .` needs the Claude Code CLI, absent from the Go suite: a manual or CI check, to say so in the story.
- AC-PLUGIN_NAMES-5: testable and sufficient. The search for "Compound" has to be case-sensitive, otherwise `rb-compound`, left to executable-formats, and the ordinary English word fail it (OQ-PLUGIN_NAMES-1).
- AC-PLUGIN_NAMES-6: testable on the measure script, which knows `rbc:` and `rb-compound:` today. Sufficient.
- AC-PLUGIN_NAMES-7: five edge cases in one AC, each testable, none traceable on its own: a failing test cannot name which one broke. Proposed to storyman: one AC per edge case.

Business edge cases missing, proposed to storyman:

- Given an existing user who already saw the welcome message under `rbc`, When the first session after the rename starts, Then the welcome shows once more, under the name Vanadium (the marker lives in the plugin's data folder, which follows the plugin's name; OQ-PLUGIN_NAMES-3).
- Given a user whose license number is configured under `rbc@robusta-build`, When the plugin becomes `vanadium@robusta-build` through the `renames` entry, Then the number still applies and no free-version reminder appears (OQ-PLUGIN_NAMES-4).
- Given a rule taken out of the routine to make room, When an agent needs it, Then it finds it in a reference file the routine names; no rule disappears in the shortening.
- Given an ATW run opened under `rbc:boss` in a session started before the update, When a session of the renamed plugin starts in the same project, Then that run does not bind the new session.

---

## 1. Product Role

**Problem:** Two names ("Compound", `rbc`) collide with another plugin and a bank's brand, before the submission to the plugin directory.

**Decision (autonomous):** This story is the name a user types and reads in a session: plugin identifier, agent and skill prefix, routine skill name, messages, documentation. It is not the executable, the project file, the license prefix nor the release.

**Rationale:** The epic cuts the rename in four; this story is the block the hook cannot be separated from.

---

## 2. Target Audience

**Problem:** Who meets the new name first.

**Decision (autonomous):** Claude Code users of the plugin, from a first install to Nicolas's daily sessions; the external client only through the journal values `agent` and `launcher`.

**Rationale:** The executable path, the client's real contract, changes in executable-formats.

---

## 3. Core Problem

**Problem:** One product, three names; and a routine already over the context cap once renamed.

**Decision (autonomous):** Solve both in one block: rename and shorten the routine so it holds the largest levels table.

**Rationale:** The rename alone pushes the routine past 10,000 characters, where nothing is injected.

---

## 4. Unique Value Proposition

**Decision (autonomous):** One name to learn, final before the directory; as a side effect, projects with agent levels get their levels table back at session start.

**Rationale:** The table is dropped today as soon as one level is set; the shortening fixes a live defect.

---

## 5. Functional Scope

**Decision (autonomous):** In: the names listed in the story's "Names that change", the shortened routine, the search test for former names with its allowed places, the measure script, the rebuilt `go/bin`. Out: what the story leaves to executable-formats, license-prefix and rename-release, and the documents in `vanadium/features/`.

**Rationale:** Scope already drawn by the story and the epic; nothing to add.

---

## 6. Core Features

### Feature: Agents recognised under `vanadium:`

**Capability:** The hook classifies, guards, levels and audits the plugin's agents under the new prefix.

**Acceptance Criteria:** AC-PLUGIN_NAMES-1, AC-PLUGIN_NAMES-2
- Proposed to storyman: Given an ATW run opened under `rbc:boss` before the update, When a renamed session starts, Then that run does not bind it.

**Test Approach:** Go unit tests of the hook, replayed under `vanadium:` (classification, boss by exact name, status and run report guards, audit lines); one manual run of boss atw in the worktree.

---

### Feature: Session start under the cap

**Capability:** The routine, renamed `vanadium:routine` and shortened, plus the whole levels table, fit in the context cap.

**Acceptance Criteria:** AC-PLUGIN_NAMES-3, AC-PLUGIN_NAMES-7 (routine room, single load by `/vanadium:start`)
- Proposed to storyman: Given a rule taken out of the routine, When an agent needs it, Then a reference file named by the routine holds it.
- Proposed to storyman: Given an existing user who saw the welcome, When the first renamed session starts, Then the welcome shows once more under Vanadium.

**Test Approach:** Go test that builds the session context with all 14 agents overridden, for this checkout and for a plugin folder with a long installed path, and fails over the cap.

---

### Feature: Plugin identity and migration entry

**Capability:** Both manifests name `vanadium`, displayed "Vanadium"; the marketplace manifest maps `rbc` to `vanadium`.

**Acceptance Criteria:** AC-PLUGIN_NAMES-4
- Proposed to storyman: Given a license number configured under `rbc@robusta-build`, When the plugin is renamed, Then the number still applies.

**Test Approach:** `claude plugin validate .` run by hand or in CI; the real install trial stays in rename-release.

---

### Feature: No former name left

**Capability:** A test of the Go suite searches tracked files outside `vanadium/features/` for the former names, with its list of allowed places.

**Acceptance Criteria:** AC-PLUGIN_NAMES-5, AC-PLUGIN_NAMES-7 (paths into `vanadium/features/`, old fixtures, old audit lines)

**Test Approach:** Go test over `git ls-files`, file names included; each allowed place listed one by one.

---

### Feature: Cost measure across prefixes

**Capability:** The measure of `docs/optimization` counts `rb-compound:`, `rbc:` and `vanadium:` sessions, one line per agent.

**Acceptance Criteria:** AC-PLUGIN_NAMES-6

**Test Approach:** The script run on a sample of transcripts under the three prefixes.

---

## 7. Critical Edge Cases

**Decision (autonomous):** The four business edge cases of the Acceptance Criteria challenge go to storyman: second welcome, license number across the rename, rule taken out of the routine, ATW run opened under the former name.

**Rationale:** Each is a situation an existing user meets on the day of the update; AC-PLUGIN_NAMES-7 covers only the repository side.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** The 10,000-character cap of Claude Code is the one hard constraint: routine, first line, expanded plugin paths and largest table together, with the margin the story gives (about 9,000 for the routine). No security or cost change.

**Rationale:** Past the cap the routine is not injected at all, without an error the user sees.

---

## 9. External Dependencies

**Decision (autonomous):** Claude Code: the `renames` map of the marketplace manifest, `claude plugin validate`, the context cap, the plugin data folder and the stored license option, all keyed by the plugin's name.

**Rationale:** Every user-visible risk of the story sits in how Claude Code treats a renamed plugin.

---

## 10. Major Risks

- Existing installs lose the plugin if the `renames` entry misbehaves: mitigated by shipping all stories at once and the trial of rename-release.
- Guards silently off if one `rbc:` survives in the hook: covered by AC-PLUGIN_NAMES-2 and the search test.
- A licensed user downgraded to the free version after the update (OQ-PLUGIN_NAMES-4).
- The serving checkout renamed by mistake: the work stays in the linked worktree (OQ-VANADIUM_RENAME-12 of the epic).

**Decision (autonomous):** No extra mitigation in this story beyond the entries below.

**Rationale:** The epic's order and release already carry the large risks.

---

## 11. Boundaries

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

- CLI API of app `vanadium` (the plugin `rbc` today) — modified: identifier `vanadium@robusta-build`, prefix `vanadium:`, command `/vanadium:start`, skill `routine` (folder `skills/compound-routine` today)

```
/plugin install vanadium@robusta-build
/vanadium:start                            loads vanadium:routine only when the context lacks its first line
vanadium:<agent or skill> <request>
```

- CLI API of module `go` — modified: `rbc hook` reads and writes the new names; invocation, exit codes and JSON shape unchanged. Names in place: `bossType`, `compoundPrefix` (package `hook`, `atw.go`), `header` and `skillPath` (`hook.go`), the level rows (`levels.go`).

Client code: the hooks of app `vanadium`.

```
stdin    agent_type vanadium:<agent>           former prefix no longer recognised (OQ-PLUGIN_NAMES-2)
stdout   first line  vanadium:routine is loaded below; do not load it again with the Skill tool.
         level row   - vanadium:<agent>: <model>, <effort>
journal  agent, launcher = vanadium:<agent>; lines already written stay as they are
```

The measure script of `docs/optimization` is a client of the transcripts, not an app nor a module: its prefix list changes, no boundary.

---

## Open Questions & Gaps

## Moved questions

- OQ-PLUGIN_NAMES-1 — Is the search for "Compound" case-sensitive, leaving `rb-compound` and the ordinary word "compound" to pass? → story
- OQ-PLUGIN_NAMES-2 — Does the hook still recognise the former prefix `rbc:` on its input, or only `vanadium:`? → story
- OQ-PLUGIN_NAMES-3 — An existing user sees the welcome message a second time after the rename, since its marker follows the plugin's name: accept it or prevent it? → story
- OQ-PLUGIN_NAMES-4 — Does a license number configured under the former plugin name survive the rename, checked where: this story or the install trial of rename-release? → story

## Next Steps

- `rbc:storyman update plugin-names with brainstorm`: split AC-PLUGIN_NAMES-7, add the four edge cases, note that AC-PLUGIN_NAMES-4 is a manual or CI check, move OQ-PLUGIN_NAMES-3 and -4 into the story.
- `rbc:designman` on plugin-names: what leaves the routine and where it goes, the search test and its allowed places.
- Add the license number check to the install trial of rename-release.

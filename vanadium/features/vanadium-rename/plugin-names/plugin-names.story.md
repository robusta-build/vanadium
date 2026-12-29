---
feature: plugin-names
infix: PLUGIN_NAMES
status: SUBMITTED
statusDate: '2026-12-27'
commit: 'ee61b9b'
resolved: '2026-12-27'
---

# Story : The plugin, its agents and its texts say Vanadium

## Story

As a Claude Code user, I want the plugin, its agents, its skills and its texts to carry the single name Vanadium, so that I learn one name and call every agent by it.

## Context & goal

The plugin `rbc@robusta-build` becomes `vanadium@robusta-build`: manifests with their `renames` entry, prefix `vanadium:`, skill `routine`, texts without "Compound". The hook recognises only `vanadium:`, and the routine is shortened so that it and the largest levels table fit the 10,000 characters Claude Code accepts at session start. A test of the Go suite keeps the former names in their listed places.

## Delivered

### Requirements

- R-PLUGIN_NAMES-01: `bossType` is `vanadium:boss` and the plugin prefix is `vanadium:`; the caller class `CompoundAgent` is renamed `PluginAgent`, the constant `compoundPrefix` is renamed `pluginPrefix`.
- R-PLUGIN_NAMES-02: An event whose `agent_type` starts `rbc:` is classified `Other`, `rbc:boss` included.
- R-PLUGIN_NAMES-03: The levels table writes its rows `- vanadium:<agent>: <model>, <effort>`; its header and footer lines are unchanged.
- R-PLUGIN_NAMES-04: The header constant is `vanadium:routine is loaded below; do not load it again with the Skill tool.` and the skill path is `skills/routine/SKILL.md`; the error of a routine over the cap names `routine`.
- R-PLUGIN_NAMES-05: The welcome message names Vanadium, announces the rename from `rbc` in one clause, and links `https://www.robusta.build/vanadium`; its marker name `welcome-shown` is unchanged.
- R-PLUGIN_NAMES-06: The free-version reminder starts `Vanadium is the free version`.
- R-PLUGIN_NAMES-07: The hook tests replay classification, Boss by exact name, status guard, run report guards, turn-end guard and audit lines under `vanadium:`, and one test per guard shows an `rbc:` type let through.
- R-PLUGIN_NAMES-08: A test of package `audit` appends a `vanadium:` line to a journal already holding an `rbc:` line, and finds that first line byte for byte.
- R-PLUGIN_NAMES-09: A test of package `hook` gives a run state owned by session A, an event of session B with type `vanadium:boss`: no guard blocks.
- R-PLUGIN_NAMES-10: `go/bin` is rebuilt by `go run ./cmd/build` and `go run ./cmd/build check` exits 0 on the committed tree.
- R-PLUGIN_NAMES-21: `skills/compound-routine/` moves to `skills/routine/` with `git mv`; its frontmatter `name` is `routine`, its description names Vanadium.
- R-PLUGIN_NAMES-22: The six rules of §Frontmatter of the routine (Block, Read, Create, Change, Status change, No block) move to a section `## Read and write` of `references/frontmatter.md`; the routine keeps one line naming that file and section.
- R-PLUGIN_NAMES-23: The red-test-impossible stop of the fix cycle (three solutions, the outside-ATW clause) moves to `references/fix-loop.md` §Rules, whose opening line then names the main agent as a reader outside ATW; the routine keeps one sentence naming that file.
- R-PLUGIN_NAMES-24: Every citation of `SKILL.md §Frontmatter` of the routine (agents boss, storyman, designman, epicman, bsman, tddman, fixman, donebot, wkbot, skill `brainstorm`) points to `references/frontmatter.md` §Read and write.
- R-PLUGIN_NAMES-25: A test of package `hook` builds the session context of the real `skills/routine/SKILL.md` for this checkout's root and for a root of 120 characters, joins the largest levels table (every agent of `config.Agents()` overridden, each row at its longest model and effort wording), and fails above 10,000 characters.
- R-PLUGIN_NAMES-26: A test of package `hook` reads `commands/start.md` and fails unless it holds the header line verbatim.
- R-PLUGIN_NAMES-27: `commands/start.md` documents `/vanadium:start` and loads `vanadium:routine` only when the context lacks the header line.
- R-PLUGIN_NAMES-41: `plugin.json` and `marketplace.json` name the plugin `vanadium`, display "Vanadium", describe it as Vanadium; `marketplace.json` carries `renames` `rbc` → `vanadium`.
- R-PLUGIN_NAMES-42: Every `rbc:<name>` outside `vanadium/features/` becomes `vanadium:<name>`, the `tools` lines of the agents included; "RB Compound", "Compound", `RB_compound` and "RBC" naming the product become "Vanadium".
- R-PLUGIN_NAMES-43: Go identifiers and comments carrying "Compound" are renamed: a Compound document is a Vanadium document (`hasCompoundSuffix` → `hasDocumentSuffix`), a Compound sub-agent a plugin agent; test names follow.
- R-PLUGIN_NAMES-44: `rb-compound.archi.md` is renamed `vanadium.archi.md` with `git mv`, its links in `go/go.archi.md` and `hooks/hooks.archi.md` follow.
- R-PLUGIN_NAMES-45: A relative path into `vanadium/features/` keeps its former name and still resolves to its file; no document of `vanadium/features/` is edited by this story but its own.
- R-PLUGIN_NAMES-61: A new package `formernames` of module `go`, a doc file and one test, lists the tracked files of the repository with `git ls-files -z` from the repository root, skips the paths under `vanadium/features/`, and searches each path and each file's content, binaries of `go/bin` included.
- R-PLUGIN_NAMES-62: Its patterns, RE2, case-sensitive: `RB Compound`, `Compound`, `compound-routine`, `rbc:[a-z]`. A hit inside a relative path that starts `vanadium/features/` passes.
- R-PLUGIN_NAMES-63: Shape, extended by executable-formats and license-prefix: one entry per former name, `{name, pattern, places}`, `places` a list of exact repository-relative paths with a one-line reason each, no glob, no directory.
- R-PLUGIN_NAMES-64: The first places: the test's own source; `go/internal/audit/audit_test.go` (journal lines written under `rbc:`); the hook tests that show an `rbc:` type let through; each fixture of `go/internal/bulker/testdata` and `evals/` copied from a document written before the rename, listed one by one; `docs/optimization/method.md` and the glossary entry of the rename, if they cite a former name followed by a name.
- R-PLUGIN_NAMES-65: The failure message lists one line per hit outside its places: `<path>: <name>: <first matching line, or "file name">`.
- R-PLUGIN_NAMES-81: `docs/optimization/measure.py` strips the prefixes `vanadium:`, `rbc:` and `rb-compound:`, in that order, before grouping: an agent has one line whatever its prefix; its function `compound` is renamed `plugin_agent`.
- R-PLUGIN_NAMES-82: §Scope of `docs/optimization/method.md` names the three prefixes.

### Acceptance Criteria

- AC-PLUGIN_NAMES-1 : Given a session with the plugin, When the user names an agent, with the prefix `vanadium:` or without it, Then the same agent as before launches, with the same model levels, guards and audit lines, which name it `vanadium:<agent>`.
- AC-PLUGIN_NAMES-2 : Given a boss run in atw, When a sub-agent ends without its status or its run report, or boss ends its turn before the run is over, Then the hook sends it back to work, as it did under the former name.
- AC-PLUGIN_NAMES-3 : Given a project whose `rbc.yaml` overrides every agent, When a session starts, Then it holds the whole routine, once, under the name `vanadium:routine`, and the whole levels table, with no warning, and the welcome message and the free-version reminder say Vanadium; a user who saw the welcome under `rbc` sees it once more, under Vanadium.
- AC-PLUGIN_NAMES-4 : Given the renamed plugin, When Claude Code lists it, Then it is displayed as "Vanadium" under the identifier `vanadium@robusta-build`, and `claude plugin validate .` accepts both manifests, `renames` entry included, a check run by hand or in CI, outside the Go suite.
- AC-PLUGIN_NAMES-5 : Given every tracked file outside `vanadium/features/`, file names included, When the test suite runs, Then a search for "RB Compound", "Compound" (case-sensitive, so `rb-compound` and the English word pass), `compound-routine` and `rbc:` followed by a name finds them only in the places that read or explain them, listed one by one in the test, and fails as soon as one appears elsewhere.
- AC-PLUGIN_NAMES-6 : Given sessions run under `rb-compound:`, `rbc:` and `vanadium:`, When the cost measure of `docs/optimization` covers them, Then all are counted, and an agent has one line whatever its prefix.
- AC-PLUGIN_NAMES-7 : Given the business edge cases, When they are replayed, Then a path into `vanadium/features/` that carries a former name is kept and still leads to its file ; a test fixture copied from a document written before the rename is kept as written ; a routine that no longer leaves room for the largest levels table fails the test suite, for an installed plugin's folder as well as for this checkout ; `/vanadium:start` does not load the routine a second time when the session already holds it ; audit lines already written under `rbc:` are not rewritten ; an ATW run opened under `rbc:boss` before the update does not bind a session of the renamed plugin ; a rule taken out of the routine to make room is found in a reference file the routine names.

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

- CLI API of app `vanadium` (the plugin) — modified: what the user types in a session

```
/plugin install vanadium@robusta-build
/plugin configure vanadium@robusta-build
/vanadium:start
vanadium:<agent or skill> <request>        the prefix stays optional for an agent
claude --agent vanadium:boss "<request>"
```

- CLI API of module `go` — modified: the names `rbc hook` reads and writes; its invocation, exit codes and JSON shape do not change

Client code: the hooks of app `vanadium`.

```
stdin    agent_type `vanadium:<agent>` is one of the plugin's agents; the former prefix `rbc:` is no longer recognised
stdout   session context, first line: vanadium:routine is loaded below; do not load it again with the Skill tool.
         then the whole routine, then the whole levels table, one row per overridden agent:
                                      - vanadium:<agent>: <model>, <effort>
         messages:                    welcome and free-version reminder, under the name Vanadium
journal  `agent` and `launcher` hold vanadium:<agent>
```

## Decisions

- 2026-12-27 — The hook recognises only `vanadium:` on its input; journal lines already written under `rbc:` are read as they are. Why: Claude Code passes the installed plugin's name.
- 2026-12-27 — An existing user sees the welcome message once more, under Vanadium, announcing the rename. Why: its marker follows the plugin's data folder.
- 2026-12-27 — The routine is shortened by moving the §Frontmatter rules to `references/frontmatter.md` and the red-test stop to `references/fix-loop.md`. Why: the routine and the largest levels table must hold in 10,000 characters.
- 2026-12-27 — Left to the next stories: `rbc` as executable and `rbc.yaml` (executable-formats), the `RBC-` license numbers (license-prefix), the README section for existing users and the license check on a real install (rename-release).
- 2026-12-27 — AC-PLUGIN_NAMES-1 (launch by bare name), -4 and -6 are checked by hand; AC-PLUGIN_NAMES-1 is left to Nicolas after the release.

## Documentation updates

- changed the title, the opening, §Install, the features tree, the §Price link and §License in `README.md`
- changed the plugin and marketplace entries and created the `routine` entry in the glossary, `skills/routine/references/ubiquitous-language.md`
- renamed `rb-compound.archi.md` to `vanadium.archi.md`, with its links in `go/go.archi.md` and `hooks/hooks.archi.md`
- changed the header line, the routine path, the agent prefix and the room kept for the levels table in `go/internal/hook/hook.archi.md`
- changed the scope of the measure in `docs/optimization/method.md`
- changed the names in `docs/agents.md`, `docs/boss.md` and `docs/CLAUDE.template.md`
- changed the routine path in `go/README.md`, the agents and the product name in `go/internal/bulker/README.md` and `go/internal/harness/README.md`

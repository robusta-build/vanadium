---
feature: plugin-names
infix: PLUGIN_NAMES
status: IMPLEMENTED
statusDate: '2026-12-27'
commit: 'ee61b9b'
sources: '[story](plugin-names.story.md), [brainstorm](plugin-names.brainstorm.md), [epic](../vanadium-rename.epic.md)'
---

# Design: the plugin, its agents and its texts say Vanadium

Status note: validated by boss atw

## Goal

The plugin `rbc` becomes `vanadium`: manifests with their `renames` entry, agent and skill prefix `vanadium:`, skill `compound-routine` renamed `routine`, every "Compound" of the texts outside `vanadium/features/` renamed Vanadium. Package `hook` of module `go` recognises only `vanadium:`, and the routine is shortened so that it and the largest levels table fit the 10,000 characters of session start. A new test of the Go suite keeps the former names in their listed places. Why: [story](plugin-names.story.md).

## Boundaries

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
  }
  go = module {
    #modified
  }
  user = external 'Claude Code user'
  user -> vanadium 'CLI'
  vanadium -> go 'CLI'
}
```

- CLI API of app `vanadium` (the plugin, `rbc` today) — modified: identifier, prefix, routine skill, manifests

Client code: the Claude Code user, Claude Code reading the manifests.

```
/plugin install vanadium@robusta-build
/plugin configure vanadium@robusta-build
/vanadium:start                             loads vanadium:routine with the Skill tool only when the context lacks
                                            the line `vanadium:routine is loaded below; do not load it again with the Skill tool.`
vanadium:<agent or skill> <request>         the prefix stays optional for an agent
claude --agent vanadium:boss "<request>"
```

Manifests, a format Claude Code reads:

```
.claude-plugin/plugin.json        name "vanadium", display name "Vanadium"; userConfig license_number unchanged
.claude-plugin/marketplace.json   plugins[0].name "vanadium"; renames { "rbc": "vanadium" }, kept for good
                                  error: `claude plugin validate .` exits non-zero on either file
```

Rules:

- An agent's `tools` line names the agents it launches as `Agent(vanadium:<agent>, …)`; a launch under `rbc:` fails on the renamed plugin, so none is left.
- Skill `routine` lives in `skills/routine/`; its references keep their file names, under `${CLAUDE_PLUGIN_ROOT}/skills/routine/references/`.

- CLI API of module `go`, subcommand `rbc hook` — modified: the names it reads and writes; invocation, exit codes and JSON shape unchanged

Client code: the hooks of app `vanadium` (`hooks/hooks.json`).

```
stdin    agent_type "vanadium:boss"          → Boss: ATW guards of the main session and the Boss
         agent_type "vanadium:<agent>"       → plugin agent: status guard, run report, levels table on SubagentStart
         agent_type "rbc:<agent>"            → other agent: no guard, no report, no levels table
stdout   SessionStart additionalContext:
           vanadium:routine is loaded below; do not load it again with the Skill tool.
           <body of skills/routine/SKILL.md, ${CLAUDE_PLUGIN_ROOT} expanded>
           Agent levels (rbc.yaml). On each Agent call, pass `model` and `effort` from this table; …
           - vanadium:<agent>: <model>, <effort>        one row per overridden agent
           Other agents: model and effort of the session.
         systemMessage:
           welcome  "Welcome to Vanadium: https://www.robusta.build/vanadium. …"   once per CLAUDE_PLUGIN_DATA
           reminder "Vanadium is the free version, for noncommercial use. Commercial license: https://robusta.build"
journal  agent, launcher = agent_type as received: "vanadium:<agent>"; lines already written are never read back nor rewritten
exit 1   stderr "rbc hook: context of <n> characters exceeds 10000; routine loads by its description"   routine alone over the cap
warning  systemMessage "rbc.yaml: levels table over the 10000 characters of the context; agent levels not injected"
```

Rules:

- Classification reads the exact type `vanadium:boss`, then the prefix `vanadium:`. `rbc:` and `rb-compound:` are not recognised (epic decision of 2026-12-27).
- An ATW run binds by its `owner` session, not by a prefix: a run claimed by a session of the former plugin does not bind a session of the renamed one, whose `session_id` differs. Nothing changes in package `harness`.
- The lines that start `rbc hook:` and `rbc:` then a space, and the name `rbc.yaml`, stay for executable-formats; the reminder of a refused license number keeps its `rbc: ` head for the same reason.

## Technical Constraints

- The cap is counted in runes (`utf8.RuneCountInString`) on the context string, after `${CLAUDE_PLUGIN_ROOT}` expansion, three occurrences today. An installed plugin's folder is `~/.claude/plugins/cache/robusta-build/vanadium/<commit or version>`, about 106 characters with a 40-character commit: the budget test uses a fixed root of 120 characters, the same verdict on every machine.
- Measured on this checkout: the routine renamed without shortening is 10,108 characters for a 44-character root, 10,336 for a 120-character root. The largest table is 982 characters plus its joining newline. The routine therefore holds at most 9,017 characters at a 120-character root; executable-formats takes 5 more (`vanadium.yaml`), which the test measures from the code, not from a constant.
- `CLAUDE_PLUGIN_DATA` follows the plugin's name: the welcome marker and the audit folder start empty under `vanadium`. The second welcome is accepted (story, Context & goal); the journal lines written under `rbc` stay in the former data folder.
- `git ls-files -z`: paths carry non-ASCII names (`é-note.story.md` in `bulker/testdata`); the search reads them NUL-separated, never through a shell.
- `claude plugin validate .` needs the `claude` CLI: AC-PLUGIN_NAMES-4 is a check by hand or in CI, outside `go test ./...`.
- The golden fixtures of package `hook` (`testdata/golden/*.json`, `cap-10000.json` and `cap-10001.json` included) embed the header line: they are regenerated, and the two cap fixtures rebuilt to 10,000 and 10,001 characters with the new header, 4 characters shorter.

## Requirements

Package `hook` of module `go`:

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

Routine and session start:

- R-PLUGIN_NAMES-21: `skills/compound-routine/` moves to `skills/routine/` with `git mv`; its frontmatter `name` is `routine`, its description names Vanadium.
- R-PLUGIN_NAMES-22: The six rules of §Frontmatter of the routine (Block, Read, Create, Change, Status change, No block) move to a section `## Read and write` of `references/frontmatter.md`; the routine keeps one line naming that file and section.
- R-PLUGIN_NAMES-23: The red-test-impossible stop of the fix cycle (three solutions, the outside-ATW clause) moves to `references/fix-loop.md` §Rules, whose opening line then names the main agent as a reader outside ATW; the routine keeps one sentence naming that file.
- R-PLUGIN_NAMES-24: Every citation of `SKILL.md §Frontmatter` of the routine (agents boss, storyman, designman, epicman, bsman, tddman, fixman, donebot, wkbot, skill `brainstorm`) points to `references/frontmatter.md` §Read and write.
- R-PLUGIN_NAMES-25: A test of package `hook` builds the session context of the real `skills/routine/SKILL.md` for this checkout's root and for a root of 120 characters, joins the largest levels table (every agent of `config.Agents()` overridden, each row at its longest model and effort wording), and fails above 10,000 characters.
- R-PLUGIN_NAMES-26: A test of package `hook` reads `commands/start.md` and fails unless it holds the header line verbatim.
- R-PLUGIN_NAMES-27: `commands/start.md` documents `/vanadium:start` and loads `vanadium:routine` only when the context lacks the header line.

Plugin identity and texts:

- R-PLUGIN_NAMES-41: `plugin.json` and `marketplace.json` name the plugin `vanadium`, display "Vanadium", describe it as Vanadium; `marketplace.json` carries `renames` `rbc` → `vanadium`.
- R-PLUGIN_NAMES-42: Every `rbc:<name>` outside `vanadium/features/` becomes `vanadium:<name>`, the `tools` lines of the agents included; "RB Compound", "Compound", `RB_compound` and "RBC" naming the product become "Vanadium".
- R-PLUGIN_NAMES-43: Go identifiers and comments carrying "Compound" are renamed: a Compound document is a Vanadium document (`hasCompoundSuffix` → `hasDocumentSuffix`), a Compound sub-agent a plugin agent; test names follow.
- R-PLUGIN_NAMES-44: `rb-compound.archi.md` is renamed `vanadium.archi.md` with `git mv`, its links in `go/go.archi.md` and `hooks/hooks.archi.md` follow.
- R-PLUGIN_NAMES-45: A relative path into `vanadium/features/` keeps its former name and still resolves to its file; no document of `vanadium/features/` is edited by this story but its own.

Search for former names:

- R-PLUGIN_NAMES-61: A new package `formernames` of module `go`, a doc file and one test, lists the tracked files of the repository with `git ls-files -z` from the repository root, skips the paths under `vanadium/features/`, and searches each path and each file's content, binaries of `go/bin` included.
- R-PLUGIN_NAMES-62: Its patterns, RE2, case-sensitive: `RB Compound`, `Compound`, `compound-routine`, `rbc:[a-z]`. A hit inside a relative path that starts `vanadium/features/` passes.
- R-PLUGIN_NAMES-63: Shape, extended by executable-formats and license-prefix: one entry per former name, `{name, pattern, places}`, `places` a list of exact repository-relative paths with a one-line reason each, no glob, no directory.
- R-PLUGIN_NAMES-64: The first places: the test's own source; `go/internal/audit/audit_test.go` (journal lines written under `rbc:`); the hook tests that show an `rbc:` type let through; each fixture of `go/internal/bulker/testdata` and `evals/` copied from a document written before the rename, listed one by one; `docs/optimization/method.md` and the glossary entry of the rename, if they cite a former name followed by a name.
- R-PLUGIN_NAMES-65: The failure message lists one line per hit outside its places: `<path>: <name>: <first matching line, or "file name">`.

Cost measure:

- R-PLUGIN_NAMES-81: `docs/optimization/measure.py` strips the prefixes `vanadium:`, `rbc:` and `rb-compound:`, in that order, before grouping: an agent has one line whatever its prefix; its function `compound` is renamed `plugin_agent`.
- R-PLUGIN_NAMES-82: §Scope of `docs/optimization/method.md` names the three prefixes.

## Acceptance Criteria

- AC-PLUGIN_NAMES-1 : Given a session with the plugin, When the user names an agent, with the prefix `vanadium:` or without it, Then the same agent as before launches, with the same model levels, guards and audit lines, which name it `vanadium:<agent>`.
- AC-PLUGIN_NAMES-2 : Given a boss run in atw, When a sub-agent ends without its status or its run report, or boss ends its turn before the run is over, Then the hook sends it back to work, as it did under the former name.
- AC-PLUGIN_NAMES-3 : Given a project whose `rbc.yaml` overrides every agent, When a session starts, Then it holds the whole routine, once, under the name `vanadium:routine`, and the whole levels table, with no warning, and the welcome message and the free-version reminder say Vanadium; a user who saw the welcome under `rbc` sees it once more, under Vanadium.
- AC-PLUGIN_NAMES-4 : Given the renamed plugin, When Claude Code lists it, Then it is displayed as "Vanadium" under the identifier `vanadium@robusta-build`, and `claude plugin validate .` accepts both manifests, `renames` entry included, a check run by hand or in CI, outside the Go suite.
- AC-PLUGIN_NAMES-5 : Given every tracked file outside `vanadium/features/`, file names included, When the test suite runs, Then a search for "RB Compound", "Compound" (case-sensitive, so `rb-compound` and the English word pass), `compound-routine` and `rbc:` followed by a name finds them only in the places that read or explain them, listed one by one in the test, and fails as soon as one appears elsewhere.
- AC-PLUGIN_NAMES-6 : Given sessions run under `rb-compound:`, `rbc:` and `vanadium:`, When the cost measure of `docs/optimization` covers them, Then all are counted, and an agent has one line whatever its prefix.
- AC-PLUGIN_NAMES-7 : Given the business edge cases, When they are replayed, Then a path into `vanadium/features/` that carries a former name is kept and still leads to its file ; a test fixture copied from a document written before the rename is kept as written ; a routine that no longer leaves room for the largest levels table fails the test suite, for an installed plugin's folder as well as for this checkout ; `/vanadium:start` does not load the routine a second time when the session already holds it ; audit lines already written under `rbc:` are not rewritten ; an ATW run opened under `rbc:boss` before the update does not bind a session of the renamed plugin ; a rule taken out of the routine to make room is found in a reference file the routine names.

AC-PLUGIN_NAMES-1 (launch by bare name), -4 and -6 are checked by hand; the rest runs in `go test ./...`.

Edge cases to test:

- A path into `vanadium/features/` carrying `compound-routine` or `rbc:<name>` passes the search and resolves to its file.
- A fixture copied from a pre-rename document keeps `rbc:` and "Compound", listed as a place.
- The routine plus the largest table pass 10,000 characters at a 120-character root while passing at the checkout root: the suite fails.
- `commands/start.md` and the hook header diverge: the suite fails.
- A journal holding an `rbc:tddman` line gains a `vanadium:` line: the first line is unchanged.
- A run owned by a session of the former plugin, an event of a new session typed `vanadium:boss`: not bound.
- An event typed `rbc:boss` or `rbc:tddman` on the renamed hook: no guard, no report, no levels table.
- Each rule taken out of the routine is found in the reference file and section the routine names.
- A user who saw the welcome under `rbc` sees it once more, under Vanadium.

## Dependencies

- Blocks: [executable-formats](../executable-formats/executable-formats.story.md), [license-prefix](../license-prefix/license-prefix.story.md) (both extend the search of R-PLUGIN_NAMES-63), [rename-release](../rename-release/rename-release.story.md).

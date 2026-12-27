---
feature: plugin-names
infix: PLUGIN_NAMES
status: ACTIVE
resolved: '2026-12-27'
---

# Story : The plugin, its agents and its texts say Vanadium

## Story

As a Claude Code user, I want the plugin, its agents, its skills and its texts to carry the single name Vanadium, so that I learn one name and call every agent by it.

## Context & goal

First story of the epic: it changes what the user types and reads in a session. A plugin's name is its identifier in every install, so it has to be final before the plugin directory sees it.

The manifests, the agents, the skill folder, the Go hook and the rebuilt `go/bin` change together. The hook recognises the plugin's agents by the prefix `rbc:`: with the plugin renamed and the hook left as it is, the ATW guards, the run reports and the agent levels stop without an error.

The text of the routine is shortened in this story. Claude Code accepts 10,000 characters from a hook at session start, for the routine and the agent levels table of the project together:

- The routine takes 9,902 characters today and about 10,200 once renamed. Alone over the limit, it is not injected at all.
- The table is already dropped today, with a warning, as soon as a project sets one level in `rbc.yaml`: the main session then launches the agents without their levels.
- The largest table the code can write, all 14 agents overridden, is 982 characters under the new prefix, 987 once executable-formats has renamed `rbc.yaml`. The routine, its first line and the plugin's paths included, therefore holds in about 9,000 characters: some 1,200 come out of it.

The hook recognises only `vanadium:` on its input: Claude Code passes the installed plugin's name, and journal lines already written are read as they are.

An existing user sees the welcome message once more after the rename, since its marker follows the plugin's name: it names Vanadium and announces the rename.

The code is written in a linked worktree (OQ-VANADIUM_RENAME-12 of the epic).

## Names that change

- plugin `rbc@robusta-build` → `vanadium@robusta-build`, displayed "Vanadium"; the marketplace manifest declares `rbc` renamed to `vanadium` in its `renames` map
- agents and skills `rbc:<name>` → `vanadium:<name>`, command `/rbc:start` → `/vanadium:start`
- skill `compound-routine` → `routine`, its folder and every path to its references included
- "RB Compound" and "Compound" → "Vanadium" in the agents, skills, templates, documentation, code and messages; so do `RB_compound` and "RBC" where they name the product
- `rb-compound.archi.md` → `vanadium.archi.md`
- product page, in the README and the welcome message → `https://www.robusta.build/vanadium`

Left to the next stories, and unchanged here:

- executable-formats: `rbc` alone, `rbc.yaml`, the version key and the error lines, both written `rbc:` then a space, and `rb-compound` as repository address and Go module path
- license-prefix: the `RBC-` numbers and the messages about their prefix
- rename-release: the README section for existing users, the trial on a real install, which checks that a license number configured under `rbc@robusta-build` still applies; if Claude Code drops it, Nicolas configures it again, with no README migration step for it

## Acceptance Criteria

- AC-PLUGIN_NAMES-1 : Given a session with the plugin, When the user names an agent, with the prefix `vanadium:` or without it, Then the same agent as before launches, with the same model levels, guards and audit lines, which name it `vanadium:<agent>`.
- AC-PLUGIN_NAMES-2 : Given a boss run in atw, When a sub-agent ends without its status or its run report, or boss ends its turn before the run is over, Then the hook sends it back to work, as it did under the former name.
- AC-PLUGIN_NAMES-3 : Given a project whose `rbc.yaml` overrides every agent, When a session starts, Then it holds the whole routine, once, under the name `vanadium:routine`, and the whole levels table, with no warning, and the welcome message and the free-version reminder say Vanadium; a user who saw the welcome under `rbc` sees it once more, under Vanadium.
- AC-PLUGIN_NAMES-4 : Given the renamed plugin, When Claude Code lists it, Then it is displayed as "Vanadium" under the identifier `vanadium@robusta-build`, and `claude plugin validate .` accepts both manifests, `renames` entry included, a check run by hand or in CI, outside the Go suite.
- AC-PLUGIN_NAMES-5 : Given every tracked file outside `features/`, file names included, When the test suite runs, Then a search for "RB Compound", "Compound" (case-sensitive, so `rb-compound` and the English word pass), `compound-routine` and `rbc:` followed by a name finds them only in the places that read or explain them, listed one by one in the test, and fails as soon as one appears elsewhere.
- AC-PLUGIN_NAMES-6 : Given sessions run under `rb-compound:`, `rbc:` and `vanadium:`, When the cost measure of `docs/optimization` covers them, Then all are counted, and an agent has one line whatever its prefix.
- AC-PLUGIN_NAMES-7 : Given the business edge cases, When they are replayed, Then a path into `features/` that carries a former name is kept and still leads to its file ; a test fixture copied from a document written before the rename is kept as written ; a routine that no longer leaves room for the largest levels table fails the test suite, for an installed plugin's folder as well as for this checkout ; `/vanadium:start` does not load the routine a second time when the session already holds it ; audit lines already written under `rbc:` are not rewritten ; an ATW run opened under `rbc:boss` before the update does not bind a session of the renamed plugin ; a rule taken out of the routine to make room is found in a reference file the routine names.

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

- CLI API of app `vanadium` (the plugin, `rbc` today) — modified: what the user types in a session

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

## Documentation updates

- change the title, the opening, §Install, the section on the documents, the link of §Price and the configure commands of §License in `README.md` — why: product name, identifier and product page
- change the title and the entries on the plugin, the marketplace and the routine in the glossary, `ubiquitous-language.md` of the routine skill — why: one meaning per word, under the new name
- change `rb-compound.archi.md`, renamed `vanadium.archi.md`, and the links to it in `go/go.archi.md` and `hooks/hooks.archi.md` — why: it names the app and its commands
- change the header line, the path of the routine, the agent prefix and the room kept for the levels table in `go/internal/hook/hook.archi.md` — why: it describes the hook's API
- change the scope of the measure in `docs/optimization/method.md` — why: `vanadium:` counts next to the former prefixes
- change the names in `docs/agents.md`, `docs/boss.md` and `docs/CLAUDE.template.md` — why: they cite `rbc:` agents and commands
- change the path of the routine's references in `go/README.md`, the agents and "Compound" in `go/internal/bulker/README.md`, "Compound documents" in `go/internal/harness/README.md` — why: they name the product, its agents or the routine skill (R-PLUGIN_NAMES-42)

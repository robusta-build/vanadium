---
epic: vanadium-rename
infix: VANADIUM_RENAME
version: MVP
module: plugin
---

# Epic : RB Compound becomes Vanadium

## Feature Statement

As the publisher of RB Compound, I want the product to be called Vanadium wherever a user or a program meets its name, so that it reaches the plugin directory under a final name that is its own.

## Context

"Compound" is very close to another well-known plugin, and `rbc` is a bank's brand. A plugin's name is its identifier in every install: it has to be final before the submission to Anthropic's plugin directory. The image: a small dose of vanadium makes steel much stronger; the product does the same for Claude, by settling doubts before the code.

`vanadium` is the single word for the plugin, the executable, the project file and the version key. Unchanged: the agents' own names (boss, storyman, tddman…), the marketplace `robusta-build`, the subcommands of the executable, the document types and their `R-`, `AC-`, `OQ-` keys.

Outside `vanadium/features/` and `go/bin/`, `rbc` appears about 1,100 times in some 140 files, "Compound" and `rb-compound` in some 70 files each.

Order and release:

- The stories run one after the other, in the order of To do: they rewrite the same files (agents, hook, README, glossary).
- They stay on one branch and reach `main` together, at the release: an install without a tag follows `main`, and stories shipped one by one would make users and the external client migrate twice.
- plugin-names is one block: the manifests, the agents, the skill folder, the Go hook and the rebuilt `go/bin`. The hook recognises the agents by the prefix `rbc:`; renamed without it, the plugin loses its guards, run reports and agent levels without an error.
- plugin-names also shortens the routine: 9,902 characters at session start today, about 10,200 once renamed, for a limit of 10,000 past which nothing is injected. The shortened text leaves room for the agent levels table of a project, already dropped today for lack of room. This is done here, not in the epic `agent-iteration-4`.
- executable-formats is one block too: `go/bin`, `hooks/hooks.json` and the agents and skills that call `go/bin/rbc` by its path. The Go module path changes there, without waiting for the repository to be renamed: nothing imports the module from GitHub.
- The marketplace manifest declares no `renames` entry: former-names-purge removed it, Nicolas reinstalls `vanadium@robusta-build` by hand.
- former-names-purge comes last: it removes every bridge to the former names the four others kept, outside `vanadium/features/`.
- license-prefix comes after the two others: it completes the search for former names they create and extend. It changes the Go hook, so it rebuilds `go/bin` too.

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
    description 'plugin-names, license-prefix, rename-release, former-names-purge'
  }
  go = module {
    #modified
    description 'plugin-names, executable-formats, license-prefix, former-names-purge'
  }
  user = external 'Claude Code user'
  clientTool = external 'external client'
  vanadium -> go 'CLI'
  user -> go 'CLI'
  clientTool -> go 'CLI'
}
```

- CLI API of app `vanadium` (the plugin, `rbc` today) — modified: what the user types in a session

```
/plugin marketplace add robusta-build/vanadium
/plugin install vanadium@robusta-build
/plugin configure vanadium@robusta-build     license_number: VAN-… only
/vanadium:start
vanadium:<agent or skill> <request>
```

- CLI API of module `go` — modified: the executable is `vanadium`; subcommands, flags and exit codes stay those of `rbc`

Client code: the hooks, agents and skills of app `vanadium`, the user, the external client.

```
vanadium version                  stdout: vanadium <os>/<arch> <version> <sources prefix>
vanadium config init              writes vanadium.yaml, first key `vanadium: <version>`; a leftover former project file is neither refused nor named
vanadium config check             a leftover former project file is not named
vanadium bulker <target> --yaml   writes the YAML bulk, format 0.3: version key `vanadium`
vanadium bulker resolve <target>  reads the version key `vanadium` only
```

The frontmatter, `vanadium.yaml` and the YAML bulk are formats other programs read: the version key in first position is part of the contract.

## Done

- [plugin-names](plugin-names/plugin-names.story.md) — Plugin `vanadium`: prefix of agents and skills, `routine` skill, `/vanadium:start`, messages, documentation, no more "Compound" — submitted
- [executable-formats](executable-formats/executable-formats.story.md) — Executable `vanadium`, project file, audit folder, version key, YAML bulk 0.3, Go module path; former version key still read — submitted
- [license-prefix](license-prefix/license-prefix.story.md) — New license numbers start with `VAN-`; numbers already issued as `RBC-` stay valid for good — submitted
- [rename-release](rename-release/rename-release.story.md) — Existing users move to `vanadium` by a marketplace update; README pinning example, repository rename, release — submitted
- [former-names-purge](former-names-purge/former-names-purge.story.md) — No `rbc`, `rb-compound` or `compound` left outside `vanadium/features/`: only `VAN-` licenses, no former key read, no `renames` entry — submitted

## To do

## Structuring decisions

- 2026-12-21 — The product is called "Vanadium", one word, with neither "RB" nor "Robusta" in it. Within our products, Vanadium means this one and nothing else. Decided by Nicolas.
- 2026-12-21 — The prefix is `vanadium`, not `v`: plugin `vanadium@robusta-build`, agents and skills `vanadium:<name>`, command `/vanadium:start`. Why: the user can already type an agent's name without any prefix, so a long one costs nothing. Decided by Nicolas, replacing his earlier choice of `v`.
- 2026-12-21 — No dedicated domain name: the product lives on the publisher's website. Decided by Nicolas.
- 2026-12-21 — The README and the welcome message both point to `https://www.robusta.build/vanadium`, served by the website before the release. Why: today they point to two addresses, both under the former name. Decided by Nicolas. Ref: Gap-VANADIUM_RENAME-1
- 2026-12-21 — The executable is `vanadium`, the project file `vanadium.yaml`, the audit folder `vanadium-audit/`. Why: `v` is the command of another language's compiler. Decided by Nicolas. Ref: OQ-VANADIUM_RENAME-2
- 2026-12-21 — The command `rbc` disappears at once, without an alias. Why: the installed plugin's folder carries its name, so the external client has to change its path anyway. Decided by Nicolas. Ref: OQ-VANADIUM_RENAME-3
- 2026-12-21 — The version key becomes `vanadium` in the frontmatter, the project file and the YAML bulk, whose format goes from 0.2 to 0.3; `rbc` is still read as its former name. Why: no frontmatter of this repository carries the key yet, every user's documents will after publication. Decided by Nicolas. Ref: OQ-VANADIUM_RENAME-4
- 2026-12-21 — New license numbers start with `VAN-`, issued by the website only once this version is released; `RBC-` numbers stay valid for good. Why: three letters keep the length and the check character, and older versions of the plugin refuse any prefix but `RBC`. Decided by Nicolas. Ref: OQ-VANADIUM_RENAME-5
- 2026-12-21 — "Compound" disappears: Vanadium routine, Vanadium documents, and the skill `compound-routine` becomes `vanadium:routine`. Why: one product needs one name to learn. Decided by Nicolas. Ref: OQ-VANADIUM_RENAME-6
- 2026-12-21 — Nicolas renames the GitHub repository `robusta-build/vanadium` just before the release; the Go module path follows. Why: the install command shows the repository's name, and GitHub redirects the former address as long as no new repository takes it. Decided by Nicolas. Ref: OQ-VANADIUM_RENAME-7
- 2026-12-21 — An `rbc.yaml` left in a project is no longer read; the session start and `vanadium config check` name it and ask to rename it. Why: ignored in silence, it would lose its agent levels and its mandatory ticket. Decided by storyman, not by Nicolas. Ref: OQ-VANADIUM_RENAME-8
- 2026-12-21 — Existing users move by a marketplace update: the manifest declares `rbc` renamed to `vanadium` in its `renames` map, an entry kept for good. Why: Claude Code provides this map for a changed plugin name. Decided by storyman, not by Nicolas. Ref: OQ-VANADIUM_RENAME-9
- 2026-12-21 — The documents already written in `vanadium/features/` keep the former names; an ACTIVE story takes the new ones at its next update. Why: they record what was true when they were written. Decided by storyman, not by Nicolas. Ref: OQ-VANADIUM_RENAME-10
- 2026-12-21 — The automated search for former names is created in plugin-names, as a test of the Go suite, with its list of allowed places; executable-formats and license-prefix each add the names they retire, rename-release runs it complete. Why: each story protects what it has just renamed. Decided by epicman, not by Nicolas. Ref: OQ-VANADIUM_RENAME-11
- 2026-12-21 — The stories are coded in a linked worktree; the checkout that serves the plugin to Nicolas's sessions keeps the former names until the release. Why: renaming a folder or the executable there would stop the agents and hooks doing the work. Decided by epicman, not by Nicolas. Ref: OQ-VANADIUM_RENAME-12
- 2026-12-22 — The epic waits for the story improve-resolve of agent-iteration-4, which itself waits for linear-epicman: `dependsOn: improve-resolve` carries the earlier wait of OQ-AGENT_ITER_FOUR-2. Why: improve-resolve rewrites the same resolve rules of `agents/boss.md` and `agents/epicman.md`; started in between, the rename would rewrite them under it. Decided by boss atw, not by Nicolas. Ref: OQ-IMPROVE_RESOLVE-7
- 2026-12-27 — The rename starts now, before linear-epicman, improve-resolve, boss-fix and the work on harness2; the epic waits for nothing. Replaces the decisions of 2026-12-22 (OQ-AGENT_ITER_FOUR-2, OQ-IMPROVE_RESOLVE-7) and of 2026-12-24 on the order. Why: the chain linear-epicman → improve-resolve → boss-fix holds back a rename wanted today; the stories of agent-iteration-4 still to code are written with the new names. Decided by Nicolas.
- 2026-12-27 — The hook recognises only the prefix `vanadium:` on its input, `rbc:` no longer; journal lines already written are read as they are. Decided by boss atw, not by Nicolas. Ref: OQ-PLUGIN_NAMES-2
- 2026-12-27 — rename-release ships no README migration section; it changes only the pinning example. Why: Nicolas is the only user and the `renames` map does the move. Decided by boss atw, not by Nicolas. Ref: Gap-RENAME_RELEASE-3
- 2026-12-27 — `vanadium config init` refuses when an `rbc.yaml` is left in the project: exit 1, one line naming the file, nothing written. Decided by boss atw, not by Nicolas. Ref: OQ-EXECUTABLE_FORMATS-1
- 2026-12-27 — Every former name (`rbc`, `rb-compound`, `compound`, in any case) disappears outside `vanadium/features/`, with no compatibility kept: `RBC-` licenses refused, the former version key no longer read, `rbc.yaml` unknown to the program, no `renames` entry in the marketplace, the former-names search allows no place outside `vanadium/features/`, `rooftop.yaml` names the project `vanadium`. `vanadium/features/` keeps its former names and folders. Replaces the decisions of 2026-12-21 OQ-VANADIUM_RENAME-4, -5, -8, -9, -11 and of 2026-12-27 OQ-EXECUTABLE_FORMATS-1; carried by the story former-names-purge, the SUBMITTED stories are not reopened. Why: Nicolas is the only user and reinstalls by hand, the bridges protect nobody. Decided by Nicolas.

## Out of scope

- The website and the infrastructure.
- The external client, which switches to `vanadium` when it takes this version.
- The submission to the plugin directory: epic `plugin-directory`, which waits for this one.
- The trademark search and filing.

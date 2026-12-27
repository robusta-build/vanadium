---
feature: executable-formats
infix: EXECUTABLE_FORMATS
status: ACTIVE
resolved: '2026-12-27'
dependsOn: plugin-names
---

# Story : The executable and its file formats are called vanadium

## Story

As a user of Vanadium, or as the author of a tool that calls it, I want the executable, the files it writes and their version key to carry the product's name, so that I meet one name everywhere and my existing documents keep working.

## Context & goal

After plugin-names, the plugin is `vanadium` but its executable, its project file and its formats still say `rbc`. This story renames them:

- executable `go/bin/rbc` → `go/bin/vanadium`, with its platform binaries and its messages; `rbc` disappears at once, without an alias
- project file `rbc.yaml` → `vanadium.yaml`; the former file is no longer read, but named by a message
- audit folder `rbc-audit/` → `vanadium-audit/`; a journal already in `rbc-audit/` stays in place, neither read nor deleted, and new lines go to `vanadium-audit/`
- version key `rbc` → `vanadium` in the frontmatter, the project file and the YAML bulk, whose format goes from 0.2 to 0.3; `rbc` is still read as its former name
- Go module path → `github.com/robusta-build/vanadium/go`; the repository address in the documentation follows

It is one block: `go/bin`, the 12 calls of `hooks/hooks.json`, the agents (boss, bulkman, storyman) and the skill `frontmatter`, which call the executable by its path. A part left behind stops the hooks or the agents.

Two parts fail without an error when they are forgotten:

- the audit recognises the plugin's own commands by the program name `rbc`
- the build links the version through the Go module path: with the former path, the executable reports `0.0.0-dev` and writes it in every document

The internal names follow, so that the search for former names lists no place for nothing: entry point `go/cmd/vanadium`, launcher `vanadium.sh`, its note `vanadium.archi.md`, package `rbcversion` renamed `version`. The audit recognises only the program name `vanadium`: a call to the `rbc` of a former plugin folder is the former product's action.

## YAML bulk: from 0.2 to 0.3

What changes in `<epic>.bulk.yaml`:

- the first key of the file: `rbc` → `vanadium`, the version of the executable that wrote it
- in each entry, the version of the source document: `rbc` → `vanadium`, whichever of the two names the source carries; same place, still absent when the source has none

A 0.2 file is rewritten in 0.3 at the first run, even when nothing else changed; the following runs write nothing.

Nothing else changes: file name, other keys, order, quoting, refusals, exit codes, JSON report (`version: 2`). The file carries no format number: a client recognises 0.3 by the key `vanadium`.

What an external client gets while it has not switched:

- It calls `<plugin folder>/go/bin/rbc`: the file no longer exists, and the installed folder has changed name too. A POSIX shell gives exit 127 and "no such file or directory"; a program that launches it directly gets the system's file-not-found error. Vanadium prints nothing and nothing is written. `bulker` itself only returns 0 to 4.
- It calls a folder of the former plugin still on the machine: the former executable answers, exit 0, writes `rbc` first and keeps `vanadium` as an unknown key. The next run of `vanadium` leaves only `vanadium`.
- It hands a 0.2 file to `vanadium bulker resolve`: exit 0, no warning, its answers are copied.
- It looks for `rbc` in a 0.3 file: the key is absent, without an error. To read both formats, it reads `vanadium`, else `rbc`.

To switch, it changes the path of the executable and the name of the version key. A file in format 0.1 stays refused (exit 3 in `resolve`, 1 in a gathering); the message now names `vanadium bulker <target> --yaml`.

## Acceptance Criteria

- AC-EXECUTABLE_FORMATS-1 : Given the plugin on one of its five platforms, When a user, a hook, an agent or a skill calls the executable, Then it answers as `vanadium` in its output and messages, `vanadium version` gives the version of the last release tag, and every subcommand keeps its flags and exit codes.
- AC-EXECUTABLE_FORMATS-2 : Given a project whose `vanadium.yaml` turns the audit on, When a session works in it, Then `vanadium-audit/` receives the same lines as before the rename, those of the `vanadium bulker` commands included.
- AC-EXECUTABLE_FORMATS-3 : Given a document or a YAML bulk written before the rename, answers filled or not, When an agent or the executable reads or rewrites it, Then it is neither refused nor reported, its content and Answers are kept, and once rewritten by the executable it carries the version key once per block or entry, as `vanadium`.
- AC-EXECUTABLE_FORMATS-4 : Given an external client that still calls `rbc` in the installed plugin, When it runs its command, Then the call fails visibly with the system's "file not found", exit 127 in a POSIX shell, and no document changes.
- AC-EXECUTABLE_FORMATS-5 : Given a project that still has an `rbc.yaml`, When a session starts, `vanadium config check` or `vanadium config init` runs, Then a message names the file and asks to rename it `vanadium.yaml`, `vanadium config check` fails with exit 1 and one line as for an invalid file, `vanadium config init` fails with exit 1 and one line and writes nothing, and none of its settings apply until then, the audit included: nothing is journaled.
- AC-EXECUTABLE_FORMATS-6 : Given every tracked file outside `features/`, file names included, When the test suite runs, Then the search for former names also covers `rbc` alone and `rb-compound`, finds them only in the listed places that read or explain them, and fails as soon as one appears elsewhere. Ref: OQ-VANADIUM_RENAME-11
- AC-EXECUTABLE_FORMATS-7 : Given the business edge cases, When they are replayed, Then a document or a bulk that carries both version keys is accepted and keeps only `vanadium` once rewritten ; an `rbc.yaml` renamed by hand is valid as it is, its `rbc` version key included ; an `rbc.yaml` next to a `vanadium.yaml` is still named, and only `vanadium.yaml` applies ; a 0.2 bulk whose sources have not changed becomes 0.3 at the first run, and the second run writes nothing ; an agent that rewrites the body of a document carrying `rbc` leaves the key as found, it becomes `vanadium` only when the executable rewrites the block ; a call to the `rbc bulker` of a former plugin folder still on the machine is not journaled.

## Boundaries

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

- CLI API of module `go` — modified: the executable is `vanadium` (`vanadium.exe` on Windows), in `go/bin/` of the plugin

Client code: the hooks, agents and skills of app `vanadium`, the user, the external client.

```
vanadium version                       stdout: vanadium <os>/<arch> <version> <sources prefix>
vanadium config init [<project>]       writes vanadium.yaml, first key `vanadium: <version>` | 1 rbc.yaml left: one line, nothing written
vanadium config check [<project>]      0 valid | 1 invalid vanadium.yaml, or rbc.yaml left: one line on stdout
vanadium frontmatter migrate <target>  writes the version key `vanadium`
vanadium frontmatter check <target>    no finding on `vanadium` nor on `rbc`
vanadium bulker <target> --yaml        writes the YAML bulk, format 0.3
vanadium bulker resolve <target>       reads formats 0.2 and 0.3, rewrites the bulk in 0.3
```

The other subcommands, flags and exit codes are those of `rbc`. The frontmatter, `vanadium.yaml` and the YAML bulk are formats other programs read: the version key in first position is part of the contract.

```yaml
vanadium: 0.2.0
epic: "crane-watch"
questions:
  - source: "crane-feed/crane-feed.story.md"
    key: "OQ-CRANE_FEED-3"
    question: "Which feed wins on a tie?"
    answer: "The newest."
    vanadium: 0.1.0-rc.3
```

## Documentation updates

- change the format to 0.3 in `go/internal/bulker/BULK-FORMAT.md`: both version keys, `rbc` read as the former name — why: the external client relies on it
- change the version key, its order and its former name in `frontmatter.md` of the routine skill — why: other programs read the frontmatter
- change the executable, `vanadium.yaml`, the audit folder, §External clients and the repository address in `README.md` — why: commands and paths a user copies
- change the entries `rbc.yaml`, `rbc-audit`, version key and marketplace in `ubiquitous-language.md` of the routine skill — why: one meaning per word, under the new names
- change the executable's name and path in `go/README.md`, `go/go.archi.md`, the archi file of the entry point (`go/cmd/vanadium`), `go/internal/bulker/README.md`, `go/internal/harness/README.md`, `hooks/README.md`, `hooks/hooks.archi.md`, `docs/boss.md` and the archi file at the root — why: they give the commands to run

## Dependencies

- Dep 1: plugin-names, for the plugin name `vanadium`, the routine skill's folder and the search for former names that this story extends.

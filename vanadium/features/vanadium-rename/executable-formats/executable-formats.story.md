---
feature: executable-formats
infix: EXECUTABLE_FORMATS
status: SUBMITTED
statusDate: '2026-12-27'
commit: '260abbd'
resolved: '2026-12-27'
---

# Story : The executable and its file formats are called vanadium

## Story

As a user of Vanadium, or as the author of a tool that calls it, I want the executable, the files it writes and their version key to carry the product's name, so that I meet one name everywhere and my existing documents keep working.

## Context & goal

The executable `go/bin/rbc` becomes `go/bin/vanadium`, without an alias, in one block with `hooks/hooks.json` and the agents and skills that call it. The project file becomes `vanadium.yaml` (a left `rbc.yaml` is named, never read), the audit folder `vanadium-audit/`, the version key `vanadium` with `rbc` read as its former name, the YAML bulk goes to 0.3, and the Go module path becomes `github.com/robusta-build/vanadium/go`. The former-names search also covers `rbc` alone and `rb-compound`.

## Delivered

### Requirements

- R-EXECUTABLE_FORMATS-01: `go/bin` holds `vanadium`, `vanadium.exe` and `vanadium-<os>-<arch>[.exe]` for the five platforms, and no file named `rbc*`.
- R-EXECUTABLE_FORMATS-02: `vanadium version` prints `vanadium <os>/<arch> <version> <sources prefix>`, `<version>` being the last release tag without its `v`; a test of `cmd/build` asserts the `-X` path uses the module path of `go.mod` and package `version`.
- R-EXECUTABLE_FORMATS-03: every message, usage line and launcher error of the executable says `vanadium` where it said `rbc`; subcommands, flags, exit codes and stdout formats are unchanged.
- R-EXECUTABLE_FORMATS-04: the module path is `github.com/robusta-build/vanadium/go`; the entry point is `go/cmd/vanadium`, the launcher script `vanadium.sh`, the version package `go/internal/version`.
- R-EXECUTABLE_FORMATS-21: the configuration is read from `vanadium.yaml` only; an `rbc.yaml` is never read, so alone it applies no setting and leaves the audit off.
- R-EXECUTABLE_FORMATS-22: a left `rbc.yaml` is named by one line, `rbc.yaml: no longer read, rename it vanadium.yaml`, at session start (system message), by `config check` (stdout, exit 1, checked before `vanadium.yaml`) and by `config init` (stderr, exit 1, nothing written).
- R-EXECUTABLE_FORMATS-23: next to a `vanadium.yaml`, a left `rbc.yaml` is still named and `vanadium.yaml` alone applies.
- R-EXECUTABLE_FORMATS-24: `config init` writes `vanadium: <version>` first; the decoder accepts the top-level keys `vanadium` and `rbc`, so an `rbc.yaml` renamed by hand is valid as it is.
- R-EXECUTABLE_FORMATS-41: the journal and the live trace go to `$CLAUDE_PLUGIN_DATA/vanadium-audit/` and `vanadium-audit/live`, with the lines of today.
- R-EXECUTABLE_FORMATS-42: the shell reader journals the bulker commands of the program name `vanadium` only; a call to `rbc` writes no line.
- R-EXECUTABLE_FORMATS-61: the version key is `vanadium`, first in each frontmatter block, `vanadium.yaml` and YAML bulk the executable writes; `rbc` is read as its legacy name, `vanadium` winning when both are present.
- R-EXECUTABLE_FORMATS-62: a block or entry rewritten by the executable carries the key once, as `vanadium`; `frontmatter check` reports neither key, alone or together.
- R-EXECUTABLE_FORMATS-63: the YAML bulk 0.3 writes `vanadium` as its first key and, per entry, the source's version read through `Lookup("vanadium")`, absent when the source has none; every other byte rule of 0.2 is unchanged, JSON report `version: 2` included.
- R-EXECUTABLE_FORMATS-64: `bulker` and `bulker resolve` read 0.2 and 0.3 without warning, rewrite a 0.2 file in 0.3 at the first run and write nothing at the second; a 0.1 file stays refused, its message naming `vanadium bulker <target> --yaml`.
- R-EXECUTABLE_FORMATS-81: `hooks/hooks.json`, agents `boss`, `bulkman`, `storyman`, skill `frontmatter` and the documentation of the story's plan call `go/bin/vanadium` (`vanadium.exe` on Windows), in the same commit as `go/bin`.
- R-EXECUTABLE_FORMATS-82: the former-names test of plugin-names also searches `rbc` (case-sensitive, word-bounded, separate from the `RBC` search of license-prefix) and `rb-compound`, over the text of tracked files outside `vanadium/features/` and over every tracked file name; the binaries of `go/bin` are searched by file name only, never by their bytes, which compile the sources already searched; allowed places, listed one by one: the readers of the former key and file (`version.FormerKey`, `config.FormerFile`, `frontmatter` legacy names, `bulker` root-key read), the `renames` entry of the marketplace manifest, `docs/optimization` (reads the former prefixes of transcripts), the documents that explain the former names, and `rooftop.yaml`, whose project name `rb-compound` keys the skyscraper registry and moves with the repository rename of rename-release.
- R-EXECUTABLE_FORMATS-83: the root note `rb-compound.archi.md` becomes `vanadium.archi.md`, its links follow; the repository address in the documentation becomes `robusta-build/vanadium`.

### Acceptance Criteria

- AC-EXECUTABLE_FORMATS-1 : Given the plugin on one of its five platforms, When a user, a hook, an agent or a skill calls the executable, Then it answers as `vanadium` in its output and messages, `vanadium version` gives the version of the last release tag, and every subcommand keeps its flags and exit codes.
- AC-EXECUTABLE_FORMATS-2 : Given a project whose `vanadium.yaml` turns the audit on, When a session works in it, Then `vanadium-audit/` receives the same lines as before the rename, those of the `vanadium bulker` commands included.
- AC-EXECUTABLE_FORMATS-3 : Given a document or a YAML bulk written before the rename, answers filled or not, When an agent or the executable reads or rewrites it, Then it is neither refused nor reported, its content and Answers are kept, and once rewritten by the executable it carries the version key once per block or entry, as `vanadium`.
- AC-EXECUTABLE_FORMATS-4 : Given an external client that still calls `rbc` in the installed plugin, When it runs its command, Then the call fails visibly with the system's "file not found", exit 127 in a POSIX shell, and no document changes.
- AC-EXECUTABLE_FORMATS-5 : Given a project that still has an `rbc.yaml`, When a session starts, `vanadium config check` or `vanadium config init` runs, Then a message names the file and asks to rename it `vanadium.yaml`, `vanadium config check` fails with exit 1 and one line as for an invalid file, `vanadium config init` fails with exit 1 and one line and writes nothing, and none of its settings apply until then, the audit included: nothing is journaled.
- AC-EXECUTABLE_FORMATS-6 : Given every tracked file outside `vanadium/features/`, file names included, When the test suite runs, Then the search for former names also covers `rbc` alone and `rb-compound`, finds them only in the listed places that read or explain them, and fails as soon as one appears elsewhere. Ref: OQ-VANADIUM_RENAME-11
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

- changed the format to 0.3 in `go/internal/bulker/BULK-FORMAT.md`: both version keys, `rbc` read as the former name, 0.3 recognised by the key `vanadium`
- changed the version key, its order and its former name in `frontmatter.md` of the routine skill
- changed the executable, `vanadium.yaml`, the audit folder, §External clients and the repository address in `README.md`
- changed the entries `vanadium.yaml`, `vanadium-audit`, version key and marketplace in `ubiquitous-language.md` of the routine skill
- changed the executable's name and path in `go/README.md`, `go/go.archi.md`, `go/cmd/vanadium/vanadium.archi.md`, `go/internal/bulker/README.md`, `go/internal/harness/README.md`, `hooks/README.md`, `hooks/hooks.archi.md`, `docs/boss.md` and `vanadium.archi.md`

## Dependencies

- Dep 1: plugin-names, for the plugin name `vanadium`, the routine skill's folder and the search for former names that this story extends — lifted

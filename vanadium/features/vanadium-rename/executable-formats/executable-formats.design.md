---
feature: executable-formats
infix: EXECUTABLE_FORMATS
status: IMPLEMENTED
statusDate: '2026-12-27'
commit: '260abbd'
sources: '[story](executable-formats.story.md), [brainstorm](executable-formats.brainstorm.md), [epic](../vanadium-rename.epic.md)'
---

# Design: the executable and its file formats are called vanadium

Status note: validated by boss atw

## Goal

Module `go` renames its executable, platform binaries, project file, audit folder, version key and module path from `rbc` to `vanadium`, in one block with the 12 calls of `hooks/hooks.json`, the agents boss, bulkman, storyman and the skill `frontmatter`. The former version key `rbc` stays readable through the legacy-name mechanism of package `frontmatter`, the YAML bulk goes to 0.3, a left `rbc.yaml` is named and never read. The former-names test of [plugin-names](../plugin-names/plugin-names.story.md) gains `rbc` alone and `rb-compound`. Why: [story](executable-formats.story.md).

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

- CLI API of module `go` — modified: `${CLAUDE_PLUGIN_ROOT}/go/bin/vanadium` (`vanadium.exe` on Windows); `go/bin/rbc` and `go/bin/rbc.exe` are deleted, no alias

Client code: `hooks/hooks.json` (12 calls), agents `boss`, `bulkman`, `storyman`, skill `frontmatter`, the user, the external client.

```
vanadium version                       0  stdout: vanadium <os>/<arch> <version> <sources prefix>
vanadium config init [<project>]       0  writes vanadium.yaml, stdout: its path
                                       1  rbc.yaml left: stderr `rbc.yaml: no longer read, rename it vanadium.yaml`, nothing written
                                       1  vanadium.yaml exists: stderr `vanadium.yaml exists: <path>`
vanadium config check [<project>]      0  valid or absent vanadium.yaml, no rbc.yaml
                                       1  rbc.yaml left (checked first): stdout `rbc.yaml: no longer read, rename it vanadium.yaml`
                                       1  invalid vanadium.yaml: stdout `vanadium.yaml: <reason>`
vanadium config show|get               reads vanadium.yaml only; source word `vanadium.yaml` (was `rbc.yaml`)
vanadium hook [--audit]                journal and live trace under $CLAUDE_PLUGIN_DATA/vanadium-audit/
vanadium frontmatter migrate <target>  a rewritten block carries `vanadium: <version>` first, `rbc` removed
vanadium frontmatter check <target>    `vanadium` and `rbc` both Optional, together included: no finding
vanadium bulker <target> --yaml        writes format 0.3
vanadium bulker resolve <target>       reads 0.2 and 0.3, rewrites the bulk in 0.3; 0.1 refused (exit 3) naming `vanadium bulker <target> --yaml`
```

Every other subcommand, flag, exit code and stdout format is the one of `rbc`; messages and usage lines say `vanadium` where they said `rbc`. A call to `go/bin/rbc` fails in the operating system (exit 127 in a POSIX shell), Vanadium never runs.

Formats written, read by other programs:

```yaml
# frontmatter of a .story/.design/.epic/.brainstorm/.fix: first key, once per block
vanadium: 0.2.0          # read: `vanadium`, else `rbc`; both present: `vanadium` wins, rewrite keeps `vanadium` only

# vanadium.yaml: first key written by `config init`; a file with `rbc:` or both keys is valid
vanadium: 0.2.0

# <epic>.bulk.yaml, format 0.3: first key, and per entry the source's version key, renamed
vanadium: 0.2.0
epic: "crane-watch"
questions:
  - source: "crane-feed/crane-feed.story.md"
    key: "OQ-CRANE_FEED-3"
    question: "Which feed wins on a tie?"
    vanadium: 0.1.0-rc.3   # the source's `vanadium`, else its `rbc`; absent when the source has neither
```

Zoom below: the packages of module `go` that change their API. Pseudo code in TypeScript, Go names.

- library API of package `version` in module `go` — modified: renamed from `rbcversion`, folder `go/internal/version`

Client code: packages `config`, `bulker`, `frontmattercmd`, entry point `cmd/vanadium`.

```ts
type Version = string;            // semver without the v: "0.1.0-rc.3"
const Key = "vanadium";           // version key written first in every YAML document the Go writes
const FormerKey = "rbc";          // read, never written
const Dev: Version = "0.0.0-dev";

interface VersionApi {
  /** the version cmd/build linked in with -X github.com/robusta-build/vanadium/go/internal/version.version; Dev when none */
  Current(): Version;
}
```

```ts
import { version } from "github.com/robusta-build/vanadium/go/internal/version";

b.WriteString(version.Key + ": " + version.Current() + "\n");
```

- library API of package `config` in module `go` — modified

Client code: entry point `cmd/vanadium` (subcommand `config`, hook wiring), packages `hook`, `harness`.

```ts
const File = "vanadium.yaml";
const FormerFile = "rbc.yaml";
const FromFile: Source = "vanadium.yaml";
const ErrFormer: error;             // "rbc.yaml left"

interface ConfigApi {
  /** reads <root>/vanadium.yaml only; rbc.yaml is never read, alone it gives an empty Config: nothing applies, audit off */
  Load(root: string): [Config, error];
  /** path of an rbc.yaml at root; false when absent */
  Former(root: string): [string, boolean];
  /** "rbc.yaml: no longer read, rename it vanadium.yaml" */
  FormerLine(): string;
  /** refuses with ErrFormer when Former(root), before any write; else ErrExists or the written path, as today */
  Init(root: string, content: string): [string, error];
  /** prefix is File: "vanadium.yaml: <reason>" */
  Line(err: error): string;
}
```

Rules: the decoder skips the top-level keys `vanadium` and `rbc` alike. An `rbc.yaml` next to a `vanadium.yaml` changes nothing to `Load`; only `Former` sees it.

- library API of package `hook` in module `go` — modified

Client code: entry point `cmd/vanadium` (`hookCommand`).

```ts
type Deps = {
  Config: (cwd: string) => [Config, error];      // unchanged
  Former: (cwd: string) => [string, boolean];    // new: config.Former(config.Root(cwd)); nil: no warning
  AuditConfig: (dir: string) => [Config, error]; // unchanged, reads vanadium.yaml only
  // … Env, Open, Audit, Version, Trace
};
```

Rules: at SessionStart, and in the guard path that injects the levels table, `levels` adds `config.FormerLine()` to the system message when `Former` finds a file; the table of a `vanadium.yaml` still applies. The shell reader recognises the program name `vanadium` only (`programName` strips the path and `.exe`): `rbc bulker` of a former plugin folder writes no line.

- library API of package `frontmatter` in module `go` — modified

Client code: packages `frontmattercmd`, `bulker`, `harness`.

```ts
/** Keys(): the 14 known keys, `vanadium` first in place of `rbc` */
/** Aliases("vanadium") = ["vanadium", "rbc"]; Lookup("vanadium") reads `vanadium`, else `rbc` */
interface FrontmatterApi {
  Keys(): string[];
  Aliases(key: string): string[];
}
```

Rules: `legacyNames` gains `vanadium: [rbc]`. `Migrate` writes `version.Key` and deletes `FormerKey` on each block it rewrites; a block with nothing else to migrate is not rewritten for the key alone: `rbc` stays readable for good. An agent never writes the key: a body rewrite keeps the bytes of the block, `rbc` included.

- library API of package `platform` in module `go` — modified

```ts
interface Platform {
  /** "vanadium-<os>-<arch>", ".exe" on windows (was "rbc-…") */
  FileName(): string;
}
```

Internal code renamed with no API change: entry point `go/cmd/rbc` → `go/cmd/vanadium` (note `rbc.archi.md` → `vanadium.archi.md`), launcher script `go/cmd/launch/rbc.sh` → `vanadium.sh`, `cmd/build` constants (launchers `vanadium`, `vanadium.exe`, entry `./cmd/vanadium`, `versionVar`), `audit.folder` = `vanadium-audit`, `trace.liveDir` = `vanadium-audit/live`, the version keys of package `bulker` (root key, entry extras, `rebuiltKeys`, `- Yaml:` line of the markdown form), the root note `rb-compound.archi.md` → `vanadium.archi.md`. Module path `github.com/robusta-build/vanadium/go` in `go.mod` and every import.

## Technical Constraints

- Go 1.23, no cgo, five platforms. `-X` takes the full import path of the variable: `cmd/build` links `github.com/robusta-build/vanadium/go/internal/version.version`; a stale path builds without error and gives `0.0.0-dev`.
- The work runs in the linked worktree (epic, OQ-VANADIUM_RENAME-12): the serving checkout keeps `go/bin/rbc` until the release.
- `go/bin` is rebuilt by `cmd/build` in the same commit as the sources: seven files plus `fingerprint.txt`, all named `vanadium*`; the `rbc*` files are deleted, `build check` passes on the new set.
- `programName` lowercases and strips `.exe`: `Vanadium.exe` and `/abs/path/vanadium` are recognised.
- Nothing imports the module from GitHub: the module path changes before the repository rename.
- `$CLAUDE_PLUGIN_DATA` already moves with the plugin name (plugin-names); `rbc-audit/` there or in an older data folder is neither read nor deleted.

## Requirements

Executable and build:

- R-EXECUTABLE_FORMATS-01: `go/bin` holds `vanadium`, `vanadium.exe` and `vanadium-<os>-<arch>[.exe]` for the five platforms, and no file named `rbc*`.
- R-EXECUTABLE_FORMATS-02: `vanadium version` prints `vanadium <os>/<arch> <version> <sources prefix>`, `<version>` being the last release tag without its `v`; a test of `cmd/build` asserts the `-X` path uses the module path of `go.mod` and package `version`.
- R-EXECUTABLE_FORMATS-03: every message, usage line and launcher error of the executable says `vanadium` where it said `rbc`; subcommands, flags, exit codes and stdout formats are unchanged.
- R-EXECUTABLE_FORMATS-04: the module path is `github.com/robusta-build/vanadium/go`; the entry point is `go/cmd/vanadium`, the launcher script `vanadium.sh`, the version package `go/internal/version`.

Project file:

- R-EXECUTABLE_FORMATS-21: the configuration is read from `vanadium.yaml` only; an `rbc.yaml` is never read, so alone it applies no setting and leaves the audit off.
- R-EXECUTABLE_FORMATS-22: a left `rbc.yaml` is named by one line, `rbc.yaml: no longer read, rename it vanadium.yaml`, at session start (system message), by `config check` (stdout, exit 1, checked before `vanadium.yaml`) and by `config init` (stderr, exit 1, nothing written).
- R-EXECUTABLE_FORMATS-23: next to a `vanadium.yaml`, a left `rbc.yaml` is still named and `vanadium.yaml` alone applies.
- R-EXECUTABLE_FORMATS-24: `config init` writes `vanadium: <version>` first; the decoder accepts the top-level keys `vanadium` and `rbc`, so an `rbc.yaml` renamed by hand is valid as it is.

Audit:

- R-EXECUTABLE_FORMATS-41: the journal and the live trace go to `$CLAUDE_PLUGIN_DATA/vanadium-audit/` and `vanadium-audit/live`, with the lines of today.
- R-EXECUTABLE_FORMATS-42: the shell reader journals the bulker commands of the program name `vanadium` only; a call to `rbc` writes no line.

Version key and YAML bulk:

- R-EXECUTABLE_FORMATS-61: the version key is `vanadium`, first in each frontmatter block, `vanadium.yaml` and YAML bulk the executable writes; `rbc` is read as its legacy name, `vanadium` winning when both are present.
- R-EXECUTABLE_FORMATS-62: a block or entry rewritten by the executable carries the key once, as `vanadium`; `frontmatter check` reports neither key, alone or together.
- R-EXECUTABLE_FORMATS-63: the YAML bulk 0.3 writes `vanadium` as its first key and, per entry, the source's version read through `Lookup("vanadium")`, absent when the source has none; every other byte rule of 0.2 is unchanged, JSON report `version: 2` included.
- R-EXECUTABLE_FORMATS-64: `bulker` and `bulker resolve` read 0.2 and 0.3 without warning, rewrite a 0.2 file in 0.3 at the first run and write nothing at the second; a 0.1 file stays refused, its message naming `vanadium bulker <target> --yaml`.

Callers and search:

- R-EXECUTABLE_FORMATS-81: `hooks/hooks.json`, agents `boss`, `bulkman`, `storyman`, skill `frontmatter` and the documentation of the story's plan call `go/bin/vanadium` (`vanadium.exe` on Windows), in the same commit as `go/bin`.
- R-EXECUTABLE_FORMATS-82: the former-names test of plugin-names also searches `rbc` (case-sensitive, word-bounded, separate from the `RBC` search of license-prefix) and `rb-compound`, over the text of tracked files outside `vanadium/features/` and over every tracked file name; the binaries of `go/bin` are searched by file name only, never by their bytes, which compile the sources already searched; allowed places, listed one by one: the readers of the former key and file (`version.FormerKey`, `config.FormerFile`, `frontmatter` legacy names, `bulker` root-key read), the `renames` entry of the marketplace manifest, `docs/optimization` (reads the former prefixes of transcripts), the documents that explain the former names, and `rooftop.yaml`, whose project name `rb-compound` keys the skyscraper registry and moves with the repository rename of rename-release.
- R-EXECUTABLE_FORMATS-83: the root note `rb-compound.archi.md` becomes `vanadium.archi.md`, its links follow; the repository address in the documentation becomes `robusta-build/vanadium`.

## Acceptance Criteria

- AC-EXECUTABLE_FORMATS-1 : Given the plugin on one of its five platforms, When a user, a hook, an agent or a skill calls the executable, Then it answers as `vanadium` in its output and messages, `vanadium version` gives the version of the last release tag, and every subcommand keeps its flags and exit codes.
- AC-EXECUTABLE_FORMATS-2 : Given a project whose `vanadium.yaml` turns the audit on, When a session works in it, Then `vanadium-audit/` receives the same lines as before the rename, those of the `vanadium bulker` commands included.
- AC-EXECUTABLE_FORMATS-3 : Given a document or a YAML bulk written before the rename, answers filled or not, When an agent or the executable reads or rewrites it, Then it is neither refused nor reported, its content and Answers are kept, and once rewritten by the executable it carries the version key once per block or entry, as `vanadium`.
- AC-EXECUTABLE_FORMATS-4 : Given an external client that still calls `rbc` in the installed plugin, When it runs its command, Then the call fails visibly with the system's "file not found", exit 127 in a POSIX shell, and no document changes.
- AC-EXECUTABLE_FORMATS-5 : Given a project that still has an `rbc.yaml`, When a session starts, `vanadium config check` or `vanadium config init` runs, Then a message names the file and asks to rename it `vanadium.yaml`, `vanadium config check` fails with exit 1 and one line as for an invalid file, `vanadium config init` fails with exit 1 and one line and writes nothing, and none of its settings apply until then, the audit included: nothing is journaled.
- AC-EXECUTABLE_FORMATS-6 : Given every tracked file outside `vanadium/features/`, file names included, When the test suite runs, Then the search for former names also covers `rbc` alone and `rb-compound`, finds them only in the listed places that read or explain them, and fails as soon as one appears elsewhere. Ref: OQ-VANADIUM_RENAME-11
- AC-EXECUTABLE_FORMATS-7 : Given the business edge cases, When they are replayed, Then a document or a bulk that carries both version keys is accepted and keeps only `vanadium` once rewritten ; an `rbc.yaml` renamed by hand is valid as it is, its `rbc` version key included ; an `rbc.yaml` next to a `vanadium.yaml` is still named, and only `vanadium.yaml` applies ; a 0.2 bulk whose sources have not changed becomes 0.3 at the first run, and the second run writes nothing ; an agent that rewrites the body of a document carrying `rbc` leaves the key as found, it becomes `vanadium` only when the executable rewrites the block ; a call to the `rbc bulker` of a former plugin folder still on the machine is not journaled.

Edge cases to test:

- A frontmatter or bulk entry carrying both `rbc` and `vanadium` with different values: read as `vanadium`, rewritten with `vanadium` only.
- A 0.3 bulk rewritten by a former plugin folder (`rbc` first, `vanadium` kept as an unknown key): the next `vanadium bulker` run leaves `vanadium` only.
- A project with only an `rbc.yaml` that turns the audit on: nothing journaled, the session-start message names the file.
- `config init` next to an `rbc.yaml` alone: exit 1, no `vanadium.yaml` created.
- A storyman body rewrite of a story carrying `rbc: 0.1.0`: the key stays `rbc`.
- A `vanadium bulker` command called by its full plugin path and by its bare name: both journaled; `rbc bulker` by a former folder path: not journaled.

## Dependencies

- Depends on: plugin-names (plugin name, routine skill folder, former-names test this story extends).
- Blocks: license-prefix, rename-release.

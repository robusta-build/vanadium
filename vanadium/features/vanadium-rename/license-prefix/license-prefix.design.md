---
feature: license-prefix
infix: LICENSE_PREFIX
status: IMPLEMENTED
statusDate: '2026-12-27'
commit: 'bee815d'
sources: '[story](license-prefix.story.md), [brainstorm](license-prefix.brainstorm.md), [epic](../vanadium-rename.epic.md)'
---

# Design: two accepted license prefixes, VAN and RBC

Status note: validated by boss atw

## Goal

The session-start check of the subcommand `hook` accepts a license number that starts with `VAN` or `RBC`, then checks length, characters and check character on the body alone, as today. The manifest, the README and the architecture note give `VAN-` as the form, `RBC-` as still valid, and the search for former names gains `RBC` with its own list of places. Why: [story](license-prefix.story.md).

This design is written against the state left by plugin-names and executable-formats: plugin `vanadium`, executable `go/bin/vanadium` and its platform binaries, architecture note `vanadium.archi.md`, reminder lines headed `vanadium:`.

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

- CLI API of app `vanadium` — modified: the option `license_number` of `.claude-plugin/plugin.json` documents two prefixes; its key, `sensitive` flag and absence of `default` are unchanged

```
/plugin configure vanadium@robusta-build
  license_number: VAN-XXXXX-XXXXX-XXXXX-C, or RBC-XXXXX-XXXXX-XXXXX-C   optional, masked
claude plugin configure vanadium@robusta-build --values-stdin   {"license_number": "<number>"}
```

The `description` of the option reads: `Commercial license number, VAN-XXXXX-XXXXX-XXXXX-C. A number in RBC-XXXXX-XXXXX-XXXXX-C stays valid. Leave empty for noncommercial use.`

- CLI API of module `go` — modified: the subcommand `hook`, event `SessionStart`, source `startup`

Client code: the hooks of app `vanadium` (`hooks/hooks.json`).

```
vanadium hook                         stdin: SessionStart event
  env CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER
        normalised: Unicode spaces and dashes removed, upper case
        accepted:   VAN or RBC, then 15 characters of 0-9A-Z, then 1 Luhn mod 36 check character of those 15
  env CLAUDE_CODE_ENTRYPOINT, CI      interactive test, unchanged
  exit 0
  stdout  {"systemMessage": "<welcome>\n<reminder>"}   reminder only when the number is absent or refused, and the draw succeeds
```

Refusal reasons, checked in this order, the first failing one wins, identical for both prefixes:

```
prefix     it starts with neither VAN nor RBC          (new text; was "it does not start with RBC")
length     wrong number of characters                  (19 after normalisation, prefix included)
character  a character outside 0-9 and A-Z
check      wrong check character
```

Reminder of a refused number: `vanadium: the configured license number is refused (<reason>). This is the free version, for noncommercial use. Commercial license: https://robusta.build` (head and URL as plugin-names leaves them). The number, normalised or raw, and any fragment of its body never appear in stdout.

Guarantees of the check, unchanged by this story: no network, no date, no table of sold numbers, never a non-zero exit, never a panic. A license is identified by its body: `RBC-<body>` and `VAN-<body>` are the same license.

The check lives in package `hook` of module `go` (`go/internal/hook/license.go`): today one constant `licensePrefix` and the reason table `reasonWords`. Both are internal code; the CLI above is the only contract.

## Technical Constraints

- Go 1.23, no cgo (`go/go.mod`, `go/README.md`). The executables are committed: `go run ./cmd/build build` rebuilds the platform binaries and `fingerprint.txt` in the same commit as the Go change, otherwise the hook keeps refusing `VAN`.
- Both prefixes are three letters: the total length (19) and the body offset (3) stay constants; no prefix-length arithmetic is added.
- Versions published before this one refuse `VAN` with the reason `it does not start with RBC`: nothing in this version can change that, only the README can name it.

## Requirements

Check:

- R-LICENSE_PREFIX-01: After normalisation, a number starting with `VAN` or `RBC` passes the prefix check; any other start is refused with reason `prefix`.
- R-LICENSE_PREFIX-02: The checks after the prefix (19 characters, `0-9A-Z`, Luhn mod 36 on the 15-character body) are the same for both prefixes and give the same reasons.
- R-LICENSE_PREFIX-03: The check character covers the body only, so `VAN-<body>` is accepted whenever `RBC-<body>` is; no date, network or list of numbers enters the check.
- R-LICENSE_PREFIX-04: The `prefix` reason reads `it starts with neither VAN nor RBC`; a refused reminder never shows the number nor a fragment of its body, for either prefix.
- R-LICENSE_PREFIX-05: The draw (startup only, interactive only, one in 40, nothing blocked) is unchanged.

Documentation in the product:

- R-LICENSE_PREFIX-21: The `description` of `license_number` in `.claude-plugin/plugin.json` gives `VAN-XXXXX-XXXXX-XXXXX-C` and says that a number in `RBC-` stays valid.
- R-LICENSE_PREFIX-22: §License of `README.md` gives the form `VAN-XXXXX-XXXXX-XXXXX-C`, says `RBC-` numbers stay valid, that a `VAN-` number needs this version or a later one, and quotes the reason `it does not start with RBC` of older versions with the instruction to update the plugin.
- R-LICENSE_PREFIX-23: `RBC` used as the product's name (today `## RBC Documents` and the line on boss in `README.md`, the refusal of `deliver` in `agents/boss.md`) is replaced by Vanadium wherever plugin-names left it.

Search for former names and build:

- R-LICENSE_PREFIX-41: The search for former names created by plugin-names gains a search for `RBC`, case-sensitive and whole word, separate from the search for `rbc`, with its own list of places; its shape (pattern, places, failure message) follows the one plugin-names defines.
- R-LICENSE_PREFIX-42: The places of `RBC`, each listed by path: `go/internal/hook/license.go`, `go/internal/hook/license_test.go`, `go/internal/hook/hook_test.go`, `go/internal/hook/testdata/cases.json`, `go/internal/hook/testdata/golden/lic-refused-prefix.json`, `.claude-plugin/plugin.json`, `README.md`, `vanadium.archi.md`, each platform binary of `go/bin` that carries the string, and the search's own source if the plugin-names rule lists it. Any other tracked file outside `vanadium/features/`, file names included, fails the suite.
- R-LICENSE_PREFIX-43: `go/bin` and `go/bin/fingerprint.txt` are rebuilt in the same change; `go run ./cmd/build check` passes.

## Acceptance Criteria

- AC-LICENSE_PREFIX-1 : Given a license number issued as `RBC-…`, When an interactive session starts, Then it is accepted with no reminder, for good.
- AC-LICENSE_PREFIX-2 : Given a license number issued as `VAN-…`, When an interactive session starts, Then it is accepted with no reminder, whatever its case, spaces and dashes.
- AC-LICENSE_PREFIX-3 : Given a number with any other prefix, When an interactive session starts, Then it is refused, the reminder says that it starts with neither `VAN` nor `RBC`, and the number itself is not shown.
- AC-LICENSE_PREFIX-4 : Given a customer who wants to enter a number, When he reads the `license_number` field of the plugin or the License section of the README, Then both give the form `VAN-XXXXX-XXXXX-XXXXX-C` and say that a number in `RBC-` stays valid.
- AC-LICENSE_PREFIX-5 : Given every tracked file outside `vanadium/features/`, file names included, When the test suite runs, Then the search for former names also covers `RBC`, case-sensitive and as a whole word, separate from the search for `rbc` and with its own list of places, finds it only where the former license prefix is checked, tested or explained, each place listed in the test, the committed executables of `go/bin` included, and fails as soon as it appears elsewhere.
- AC-LICENSE_PREFIX-6 : Given the business edge cases, When they are replayed, Then a `VAN-` number with a wrong length, character or check character is refused with the same reason as an `RBC-` one ; an `RBC-` number retyped with `VAN-` in front is accepted as the same license, the check character not covering the prefix ; a customer who enters a `VAN-` number in a version older than the rename, and sees the reminder say that the number does not start with `RBC`, finds that message in the README with the instruction to update the plugin.

Edge cases to test:

- A `VAN-` number with a wrong length, a wrong character, or a wrong check character: refused with the reason an `RBC-` number gets.
- `RBC-12345-ABCDE-6789Z-T` retyped as `VAN-12345-ABCDE-6789Z-T`: accepted, no reminder even when the draw is forced.
- A `VAN-` number in lower case, with Unicode dashes or spaces, or a leading byte order mark: accepted like its `RBC-` twin.
- A refused `VAN-` number with the draw forced: the reminder holds neither the number nor a fragment of its body.
- `RBC` written in an unlisted tracked file: the suite fails.

## Dependencies

- Depends on: [plugin-names](../plugin-names/plugin-names.story.md) (plugin name, reminder head, search for former names and its shape, `vanadium.archi.md`), [executable-formats](../executable-formats/executable-formats.story.md) (executable and binary names in `go/bin`, search for `rbc` from which `RBC` stays separate).
- Blocks: [rename-release](../rename-release/rename-release.story.md), which runs the search complete. The website issues `VAN-` numbers only after the release (epic, structuring decision of 2026-12-21).

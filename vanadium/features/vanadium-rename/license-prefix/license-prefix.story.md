---
feature: license-prefix
infix: LICENSE_PREFIX
status: SUBMITTED
statusDate: '2026-12-27'
commit: 'bee815d'
resolved: '2026-12-27'
---

# Story : New license numbers start with VAN-, RBC- numbers stay valid

## Story

As a customer with a commercial license, I want my number to be accepted whether it starts with `VAN-` or `RBC-`, so that the rename to Vanadium never brings back the free-version reminder.

## Context & goal

New license numbers start with `VAN-`; numbers already sold in `RBC-` stay valid for good, and both spellings of one body are the same license, since the check character covers the body only. The website issues `VAN-` numbers only once this version is released, because older versions refuse any prefix but `RBC`.

## Delivered

### Requirements

- R-LICENSE_PREFIX-01: After normalisation, a number starting with `VAN` or `RBC` passes the prefix check; any other start is refused with reason `prefix`.
- R-LICENSE_PREFIX-02: The checks after the prefix (19 characters, `0-9A-Z`, Luhn mod 36 on the 15-character body) are the same for both prefixes and give the same reasons.
- R-LICENSE_PREFIX-03: The check character covers the body only, so `VAN-<body>` is accepted whenever `RBC-<body>` is; no date, network or list of numbers enters the check.
- R-LICENSE_PREFIX-04: The `prefix` reason reads `it starts with neither VAN nor RBC`; a refused reminder never shows the number nor a fragment of its body, for either prefix.
- R-LICENSE_PREFIX-05: The draw (startup only, interactive only, one in 40, nothing blocked) is unchanged.
- R-LICENSE_PREFIX-21: The `description` of `license_number` in `.claude-plugin/plugin.json` gives `VAN-XXXXX-XXXXX-XXXXX-C` and says that a number in `RBC-` stays valid.
- R-LICENSE_PREFIX-22: §License of `README.md` gives the form `VAN-XXXXX-XXXXX-XXXXX-C`, says `RBC-` numbers stay valid, that a `VAN-` number needs this version or a later one, and quotes the reason `it does not start with RBC` of older versions with the instruction to update the plugin.
- R-LICENSE_PREFIX-23: `RBC` used as the product's name (today `## RBC Documents` and the line on boss in `README.md`, the refusal of `deliver` in `agents/boss.md`) is replaced by Vanadium wherever plugin-names left it.
- R-LICENSE_PREFIX-41: The search for former names created by plugin-names gains a search for `RBC`, case-sensitive and whole word, separate from the search for `rbc`, with its own list of places; its shape (pattern, places, failure message) follows the one plugin-names defines.
- R-LICENSE_PREFIX-42: The places of `RBC`, each listed by path: `go/internal/hook/license.go`, `go/internal/hook/license_test.go`, `go/internal/hook/hook_test.go`, `go/internal/hook/testdata/cases.json`, `go/internal/hook/testdata/golden/lic-refused-prefix.json`, `.claude-plugin/plugin.json`, `README.md`, `vanadium.archi.md`, each platform binary of `go/bin` that carries the string, and the search's own source if the plugin-names rule lists it. Any other tracked file outside `vanadium/features/`, file names included, fails the suite.
- R-LICENSE_PREFIX-43: `go/bin` and `go/bin/fingerprint.txt` are rebuilt in the same change; `go run ./cmd/build check` passes.

### Acceptance Criteria

- AC-LICENSE_PREFIX-1 : Given a license number issued as `RBC-…`, When an interactive session starts, Then it is accepted with no reminder, for good.
- AC-LICENSE_PREFIX-2 : Given a license number issued as `VAN-…`, When an interactive session starts, Then it is accepted with no reminder, whatever its case, spaces and dashes.
- AC-LICENSE_PREFIX-3 : Given a number with any other prefix, When an interactive session starts, Then it is refused, the reminder says that it starts with neither `VAN` nor `RBC`, and the number itself is not shown.
- AC-LICENSE_PREFIX-4 : Given a customer who wants to enter a number, When he reads the `license_number` field of the plugin or the License section of the README, Then both give the form `VAN-XXXXX-XXXXX-XXXXX-C` and say that a number in `RBC-` stays valid.
- AC-LICENSE_PREFIX-5 : Given every tracked file outside `vanadium/features/`, file names included, When the test suite runs, Then the search for former names also covers `RBC`, case-sensitive and as a whole word, separate from the search for `rbc` and with its own list of places, finds it only where the former license prefix is checked, tested or explained, each place listed in the test, the committed executables of `go/bin` included, and fails as soon as it appears elsewhere.
- AC-LICENSE_PREFIX-6 : Given the business edge cases, When they are replayed, Then a `VAN-` number with a wrong length, character or check character is refused with the same reason as an `RBC-` one ; an `RBC-` number retyped with `VAN-` in front is accepted as the same license, the check character not covering the prefix ; a customer who enters a `VAN-` number in a version older than the rename, and sees the reminder say that the number does not start with `RBC`, finds that message in the README with the instruction to update the plugin.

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

- CLI API of app `vanadium` — modified: the option `license_number` accepts two prefixes

```
/plugin configure vanadium@robusta-build
  license_number: VAN-XXXXX-XXXXX-XXXXX-C, or RBC-XXXXX-XXXXX-XXXXX-C
```

- CLI API of module `go` — modified: the subcommand `hook`, at session start

Client code: the hooks of app `vanadium`.

```
vanadium hook
  env CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER   VAN or RBC, 15 characters, 1 check character
  exit 0, stdout                            systemMessage: the reminder, only when the number is absent or refused
```

## Documentation updates

- changed the form of the number in §License of `README.md`: `VAN-` for new numbers, `RBC-` still valid, the reason "does not start with RBC" of older versions with the instruction to update the plugin
- changed the option `license_number` and the order of the license check in `vanadium.archi.md`: `VAN` or `RBC`, check character on the body

## Dependencies

- Dep 1: plugin-names creates the search for former names, executable-formats extends it; this story completes it — lifted

---
feature: license-prefix
infix: LICENSE_PREFIX
status: ACTIVE
resolved: '2026-12-27'
dependsOn: plugin-names, executable-formats
---

# Story : New license numbers start with VAN-, RBC- numbers stay valid

## Story

As a customer with a commercial license, I want my number to be accepted whether it starts with `VAN-` or `RBC-`, so that the rename to Vanadium never brings back the free-version reminder.

## Context & goal

The product becomes Vanadium, and so does the prefix of the license numbers it sells: `VAN-` for the new ones. A number already sold never expires, so `RBC-` stays accepted for good.

The plugin reads the number at session start, on the machine, without a server. It checks the prefix, the length, the characters, then the check character, which is computed only on what follows the prefix. `VAN` has three letters like `RBC`: only the prefix check changes. A license is identified by what follows its prefix: `RBC-` and `VAN-` are two spellings of the same license, so the website draws the bodies of `VAN-` numbers outside those already sold as `RBC-`. Without a valid number, about one interactive session in 40 shows a reminder and nothing is blocked; the criteria below force that draw.

The versions of the plugin already published refuse any prefix but `RBC`. The website therefore issues `VAN-` numbers only once this version is released.

The hook runs the committed executables: `go/bin` is rebuilt in the same change.

Out of scope: issuing the numbers, on the website's side; whether a number already entered follows the plugin's new name, observed in rename-release.

## Acceptance Criteria

- AC-LICENSE_PREFIX-1 : Given a license number issued as `RBC-…`, When an interactive session starts, Then it is accepted with no reminder, for good.
- AC-LICENSE_PREFIX-2 : Given a license number issued as `VAN-…`, When an interactive session starts, Then it is accepted with no reminder, whatever its case, spaces and dashes.
- AC-LICENSE_PREFIX-3 : Given a number with any other prefix, When an interactive session starts, Then it is refused, the reminder says that it starts with neither `VAN` nor `RBC`, and the number itself is not shown.
- AC-LICENSE_PREFIX-4 : Given a customer who wants to enter a number, When he reads the `license_number` field of the plugin or the License section of the README, Then both give the form `VAN-XXXXX-XXXXX-XXXXX-C` and say that a number in `RBC-` stays valid.
- AC-LICENSE_PREFIX-5 : Given every tracked file outside `features/`, file names included, When the test suite runs, Then the search for former names also covers `RBC`, case-sensitive and as a whole word, separate from the search for `rbc` and with its own list of places, finds it only where the former license prefix is checked, tested or explained, each place listed in the test, the committed executables of `go/bin` included, and fails as soon as it appears elsewhere.
- AC-LICENSE_PREFIX-6 : Given the business edge cases, When they are replayed, Then a `VAN-` number with a wrong length, character or check character is refused with the same reason as an `RBC-` one ; an `RBC-` number retyped with `VAN-` in front is accepted as the same license, the check character not covering the prefix ; a customer who enters a `VAN-` number in a version older than the rename, and sees the reminder say that the number does not start with `RBC`, finds that message in the README with the instruction to update the plugin.

With `RBC` added, the search covers every former name. `RBC` used as the product's name, today in the README and in the agent boss, is replaced by Vanadium if the previous stories left any.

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

- change the form of the number in §License of `README.md` — why: new numbers start with `VAN-` and need this version or a later one, an older version refuses them with the reason "does not start with RBC", `RBC-` numbers stay valid
- change the option `license_number` and the order of the license check in `rb-compound.archi.md`, under its new name — why: both describe `RBC` as the only prefix

## Dependencies

- Dep 1: plugin-names creates the search for former names, executable-formats extends it; this story completes it.

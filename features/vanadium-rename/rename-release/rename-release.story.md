---
feature: rename-release
infix: RENAME_RELEASE
status: SUBMITTED
statusDate: '2026-12-27'
commit: '35f5ba2'
resolved: '2026-12-27'
dependsOn: plugin-names, executable-formats, license-prefix
---

# Story : Vanadium is released under its new name

## Story

As the publisher and only user of the plugin, I want to release it as `vanadium` in a few ordered steps, so that my own sessions, the repository and the website all move to the new name.

## Context & goal

The other three stories rename the product on the epic branch, and this one publishes it under the tag `v0.1.0-rc.4`. Nicolas is the only user of `rbc`, and there is no return to `rbc`: a break is repaired on `vanadium`. The agent part is done. The six steps below, done by hand, are left to Nicolas.

## Release sequence

By the agent, done: README pinned to `robusta-build/vanadium#v0.1.0-rc.4`, then the release check passed on the branch head (all three commands exit 0).

Left to Nicolas, by hand, in this order. Each step starts once the check of the previous one passes.

1. Make sure the website serves the product page. Check: `https://www.robusta.build/vanadium` opens.
2. Close the Claude Code sessions, merge the branch into `main` in the checkout that serves them, tag `v0.1.0-rc.4` and rebuild `go/bin` as the README says. Check: the release check passes on the tagged commit.
3. Update the marketplace, then correct his two personal skills outside this repository: `compound-update`, which updates `rbc@robusta-build`, and `start`, which calls `rbc:start`. Enter again, with `/plugin configure vanadium@robusta-build`, the license number and the settings that did not follow. Check: in a new session `/plugin` lists `vanadium` displayed "Vanadium" and not `rbc`, `/vanadium:start` and `/start` answer, and the license number configured under `rbc` still applies.
4. Rename the GitHub repository to `robusta-build/vanadium` and point the checkout's `origin` to it. On `main`, rename the project of `rooftop.yaml` to `vanadium` and remove `rooftop.yaml` from the allowed places of the former-names search (`go/internal/formernames`). Check: `git fetch` answers at the new address, the former address redirects to it, and the release check passes on `main`.
5. Push `main` and the tag. Check: the tags page of `robusta-build/vanadium` lists `v0.1.0-rc.4`.
6. Let the website issue `VAN-` numbers and the external client take this version. Check: a `VAN-` number issued by the website is accepted at session start.

## Delivered

### Requirements

- R-RENAME_RELEASE-01: §Versions of `README.md` shows the pinning example `/plugin marketplace add robusta-build/vanadium#v0.1.0-rc.4` and links the tags page `https://github.com/robusta-build/vanadium/tags`.
- R-RENAME_RELEASE-02: `README.md` carries no `rb-compound` after this change; a place of the search for former names that covered only these lines leaves its list.
- R-RENAME_RELEASE-21: The release check is three commands, each exit 0: `claude plugin validate .` at the root, `go test ./...` and `go run ./cmd/build check` in `go/`. The search for former names runs inside the Go suite with the names of the three other stories; this story adds no name to it.
- R-RENAME_RELEASE-22: The agent runs the check on the branch head once the README change is committed; Nicolas runs it again on the tagged commit at step 2, before any push.
- R-RENAME_RELEASE-23: The display name "Vanadium" is checked twice: by the agent, in the manifests `claude plugin validate .` accepts; by Nicolas, in `/plugin` at step 3, the only place Claude Code displays it.
- R-RENAME_RELEASE-41: No code, script or alias for `rbc` is added; the agent's only changes on the epic branch are R-RENAME_RELEASE-01 and -02, and the only later change is R-RENAME_RELEASE-44.
- R-RENAME_RELEASE-42: A check failing on the tagged commit is fixed on the branch, the tag `v0.1.0-rc.4` moves onto the fixed commit, and nothing is pushed before it passes.
- R-RENAME_RELEASE-43: A break found after the push is repaired on `vanadium` under a new tag; the marketplace never points back to `rbc`.
- R-RENAME_RELEASE-44: At step 4, on `main`, Nicolas sets the project name of `rooftop.yaml` to `vanadium` and removes `rooftop.yaml` from the allowed places of the former-names test; the release check passes on `main` before the push of step 5.

### Acceptance Criteria

- AC-RENAME_RELEASE-1 : Given Nicolas's install of `rbc`, When he updates the marketplace after the merge and opens a session, Then the plugin loads as `vanadium` without a new install, `rbc` is no longer listed, and the license number configured under `rbc` still applies.
- AC-RENAME_RELEASE-4 : Given the version to release, When it is checked, Then `claude plugin validate .`, the test suite and `go run ./cmd/build check` pass, Claude Code displays the plugin `vanadium` as "Vanadium", and the complete search for the former names finds them only in the places listed in the test.
- AC-RENAME_RELEASE-7 : Given the business edge cases, When they are replayed, Then a license number or a setting that did not follow the new name is entered again once with `/plugin configure vanadium@robusta-build` and is still set in the next session ; an install the update leaves under `rbc` is replaced by a manual install of `vanadium`, and the sequence goes on ; a release check failing on the tagged commit moves the tag onto the fixed commit, and nothing is pushed before it passes ; a break found after the push is repaired by a new tag of `vanadium`, never by a return to `rbc`.

## Boundaries

- CLI API of app `vanadium` — modified: the address of the marketplace, and the update that changes the name of the install

Client code: the Claude Code user.

```
/plugin marketplace add robusta-build/vanadium
/plugin marketplace update robusta-build         an installed rbc@robusta-build becomes vanadium@robusta-build
/plugin configure vanadium@robusta-build         license number entered again if it did not follow
```

## Decisions

- 2026-12-21 — No other install to protect, no return to `rbc`: a break is repaired by a fix on `vanadium`. Why: Nicolas is the only user. Ref: OQ-RENAME_RELEASE-1
- 2026-12-27 — The release carries the tag `v0.1.0-rc.4`. Why: the final version number belongs to the submission to the plugin directory. Ref: OQ-RENAME_RELEASE-2
- 2026-12-27 — `rooftop.yaml` keeps `rb-compound` until step 4, then moves to `vanadium` and leaves the allowed places of the former-names search. Why: it keys the skyscraper registry, outside the repository. Ref: OQ-EXECUTABLE_FORMATS-1
- 2026-12-27 — An install left under `rbc` by the update is replaced by a manual install of `vanadium`; the `renames` entry stays for future users. Why: Claude Code documents neither `renames` on a `directory` marketplace nor whether the license number follows.
- 2026-12-27 — Submitted with AC-RENAME_RELEASE-1, AC-RENAME_RELEASE-7 and the display check of AC-RENAME_RELEASE-4 left to Nicolas's steps by hand. Why: they need the merge, the tag and a new session, outside the agent's part.

## Documentation updates

- changed the pinning example and the tags page link in §Versions of `README.md`

## Dependencies

- Dep 1: plugin-names, executable-formats and license-prefix submitted on the epic branch — lifted
- Dep 2: the website serves `https://www.robusta.build/vanadium`; it blocks the steps by hand, not the agent's part.

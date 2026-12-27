---
feature: rename-release
infix: RENAME_RELEASE
status: IMPLEMENTED
statusDate: '2026-12-27'
commit: '35f5ba2'
sources: '[story](rename-release.story.md), [brainstorm](rename-release.brainstorm.md), [epic](../vanadium-rename.epic.md)'
---

# Design: release of Vanadium under its new name

Status note: validated by boss atw

## Goal

The agent part of the release: the README points to `robusta-build/vanadium` and its tag `v0.1.0-rc.4`, then the release check runs complete on the branch head. No program, script or alias is added; the six steps by hand stay those of the [story](rename-release.story.md#release-sequence).

## Boundaries

The only changed element is app `vanadium`, whose client is a human at the CLI; nothing points into an app, so the section is the definition alone. Module `go` only runs the release check, unchanged by this story.

- CLI API of app `vanadium` — modified: the address of the marketplace, and the update that changes the name of the install

Client code: the Claude Code user.

```
/plugin marketplace add robusta-build/vanadium             after step 4; former address redirected by GitHub
/plugin marketplace add robusta-build/vanadium#v0.1.0-rc.4 pinned, the README example
/plugin marketplace update robusta-build                   an installed rbc@robusta-build becomes vanadium@robusta-build
                                                           failure: install left under rbc → /plugin install vanadium@robusta-build
/plugin configure vanadium@robusta-build                   license_number entered again when it did not follow
/plugin                                                    lists vanadium, displayed "Vanadium"; rbc not listed
/vanadium:start
```

The rename rests on `.claude-plugin/marketplace.json`: plugin `vanadium`, map `renames` with `rbc` → `vanadium`, written by plugin-names and kept for good (epic decision of 2026-12-21, OQ-VANADIUM_RENAME-9). This story reads it and does not rewrite it.

The project name of `rooftop.yaml`, read by skyscraper outside the repository, goes from `rb-compound` to `vanadium` by hand at step 4; no API of this repository changes with it.

## Technical Constraints

- The marketplace `robusta-build` of Nicolas's install is a `directory` source; sessions run a cached copy (`~/.claude/plugins/cache/robusta-build/<plugin>/<commit>`). A merge into `main` changes nothing before `/plugin marketplace update`, and a new name is checked in a new session only.
- Claude Code documents neither `renames` on a `directory` source nor whether a `sensitive` option (`license_number`) follows the rename. Only the install trial of step 3 shows it; the fallback is in the story's Context & goal.
- `go run ./cmd/build check` compares `go/bin/` in `HEAD` with the working-tree sources: it runs on a committed tree, and passes on the tagged commit only once the rebuilt `go/bin` is committed under that tag.
- `claude plugin validate .` needs the `claude` CLI on the PATH of the machine running the check.
- `rooftop.yaml` keeps `rb-compound` until step 4: the name keys the project in the skyscraper registry, outside the repository, and moves with the repository rename (OQ-EXECUTABLE_FORMATS-1). Until then it is an allowed place of the former-names search (R-EXECUTABLE_FORMATS-82).
- GitHub redirects `robusta-build/rb-compound` to `robusta-build/vanadium` as long as no repository takes the former name.

## Requirements

README:

- R-RENAME_RELEASE-01: §Versions of `README.md` shows the pinning example `/plugin marketplace add robusta-build/vanadium#v0.1.0-rc.4` and links the tags page `https://github.com/robusta-build/vanadium/tags`.
- R-RENAME_RELEASE-02: `README.md` carries no `rb-compound` after this change; a place of the search for former names that covered only these lines leaves its list.

Release check:

- R-RENAME_RELEASE-21: The release check is three commands, each exit 0: `claude plugin validate .` at the root, `go test ./...` and `go run ./cmd/build check` in `go/`. The search for former names runs inside the Go suite with the names of the three other stories; this story adds no name to it.
- R-RENAME_RELEASE-22: The agent runs the check on the branch head once the README change is committed; Nicolas runs it again on the tagged commit at step 2, before any push.
- R-RENAME_RELEASE-23: The display name "Vanadium" is checked twice: by the agent, in the manifests `claude plugin validate .` accepts; by Nicolas, in `/plugin` at step 3, the only place Claude Code displays it.

Release sequence:

- R-RENAME_RELEASE-41: No code, script or alias for `rbc` is added; the agent's only changes on the epic branch are R-RENAME_RELEASE-01 and -02, and the only later change is R-RENAME_RELEASE-44.
- R-RENAME_RELEASE-42: A check failing on the tagged commit is fixed on the branch, the tag `v0.1.0-rc.4` moves onto the fixed commit, and nothing is pushed before it passes.
- R-RENAME_RELEASE-43: A break found after the push is repaired on `vanadium` under a new tag; the marketplace never points back to `rbc`.
- R-RENAME_RELEASE-44: At step 4, on `main`, Nicolas sets the project name of `rooftop.yaml` to `vanadium` and removes `rooftop.yaml` from the allowed places of the former-names test; the release check passes on `main` before the push of step 5.

## Acceptance Criteria

- AC-RENAME_RELEASE-1 : Given Nicolas's install of `rbc`, When he updates the marketplace after the merge and opens a session, Then the plugin loads as `vanadium` without a new install, `rbc` is no longer listed, and the license number configured under `rbc` still applies.
- AC-RENAME_RELEASE-4 : Given the version to release, When it is checked, Then `claude plugin validate .`, the test suite and `go run ./cmd/build check` pass, Claude Code displays the plugin `vanadium` as "Vanadium", and the complete search for the former names finds them only in the places listed in the test.
- AC-RENAME_RELEASE-7 : Given the business edge cases, When they are replayed, Then a license number or a setting that did not follow the new name is entered again once with `/plugin configure vanadium@robusta-build` and is still set in the next session ; an install the update leaves under `rbc` is replaced by a manual install of `vanadium`, and the sequence goes on ; a release check failing on the tagged commit moves the tag onto the fixed commit, and nothing is pushed before it passes ; a break found after the push is repaired by a new tag of `vanadium`, never by a return to `rbc`.

AC-RENAME_RELEASE-1 and -7 are checked by hand during the sequence; the automated part is AC-RENAME_RELEASE-4 without the display.

Edge cases to test:

- A license number dropped by the rename, entered once with `/plugin configure vanadium@robusta-build`, is still set in the next session.
- The update leaves the install under `rbc`: a manual install of `vanadium@robusta-build` replaces it and the sequence goes on.
- The release check fails on the tagged commit: the tag moves onto the fixed commit, nothing pushed before it passes.
- The former address `robusta-build/rb-compound` is called after step 4: GitHub redirects it to `robusta-build/vanadium`.
- A break found after the push: a new tag of `vanadium`, never a return to `rbc`.

## Dependencies

- Depends on: plugin-names (manifests, `renames` entry, display name, search for former names), executable-formats and license-prefix (their names in the search), all submitted on the epic's branch, the allowed places of the search listed by executable-formats; the website serving `https://www.robusta.build/vanadium` for the steps by hand.
- Blocks: the epic `plugin-directory`.

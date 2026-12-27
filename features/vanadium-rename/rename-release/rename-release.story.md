---
feature: rename-release
infix: RENAME_RELEASE
status: ACTIVE
resolved: '2026-12-27'
dependsOn: plugin-names, executable-formats, license-prefix
---

# Story : Vanadium is released under its new name

## Story

As the publisher and only user of the plugin, I want to release it as `vanadium` in a few ordered steps, so that my own sessions, the repository and the website all move to the new name.

## Context & goal

The three other stories rename the product on one branch; nothing of it is public yet. This one publishes it.

Decided by Nicolas on 2026-12-21: he is the only user of `rbc`, so there is no other install to protect. There is no return to `rbc`: whatever breaks is repaired by a fix on `vanadium`. Ref: OQ-RENAME_RELEASE-1

The marketplace manifest declares `rbc` renamed to `vanadium`, so his install changes name without being reinstalled. Claude Code documents neither this map on a `directory` marketplace, his case, nor whether the license number, a masked value, follows. The install trial of step 3 checks both: a license number dropped is configured again by Nicolas; an install left under `rbc` is replaced by a manual install of `vanadium`, which passes the release, and the `renames` entry stays for future users.

The release carries the tag `v0.1.0-rc.4`; the final version number belongs to the submission to the plugin directory. Ref: OQ-RENAME_RELEASE-2

`rooftop.yaml` keeps the project name `rb-compound` until the repository rename: it keys the skyscraper registry, outside the repository. It moves to `vanadium` with the repository, at step 4, and leaves the allowed places of the former-names search. Ref: OQ-EXECUTABLE_FORMATS-1

Out of scope: the website, the external client, the submission to the plugin directory, a README migration section, since no other user has an install to migrate.

## Release sequence

By an agent, on the branch of the epic: change the README, then run the release check (AC-RENAME_RELEASE-4).

By Nicolas, by hand, in this order; a step starts once the check of the previous one passes.

1. Make sure the website serves the product page. Check: `https://www.robusta.build/vanadium` opens.
2. Close the Claude Code sessions, merge the branch into `main` in the checkout that serves them, tag `v0.1.0-rc.4` and rebuild `go/bin` as the README says. Check: the release check passes on the tagged commit.
3. Update the marketplace, then correct his two personal skills, outside this repository: `compound-update`, which updates `rbc@robusta-build`, and `start`, which calls `rbc:start`. Enter again the license number and the settings that did not follow, with `/plugin configure vanadium@robusta-build`. Check: in a new session `/plugin` lists `vanadium` and not `rbc`, `/vanadium:start` and `/start` answer, and the license number configured under `rbc` still applies.
4. Rename the GitHub repository to `robusta-build/vanadium` and point the checkout's `origin` to it. On `main`, rename the project of `rooftop.yaml` to `vanadium` and remove `rooftop.yaml` from the allowed places of the former-names search. Check: `git fetch` answers at the new address, the former address redirects to it, and the release check passes on `main`.
5. Push `main` and the tag. Check: the tags page of `robusta-build/vanadium` lists `v0.1.0-rc.4`.
6. Let the website issue `VAN-` numbers and the external client take this version; this order alone keeps any `VAN-` number from existing before the push, no test of this repository sees the website. Check: a `VAN-` number issued by the website is accepted at session start.

## Acceptance Criteria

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

## Documentation updates

- change the pinning example and the tags page link in §Versions of `README.md` — why: both point to `rb-compound`, whose tag serves `rbc`

## Dependencies

- Dep 1: plugin-names, executable-formats and license-prefix are submitted on the same branch; the `renames` entry comes from plugin-names, the complete search for former names from license-prefix.
- Dep 2: the website serves `https://www.robusta.build/vanadium`; it blocks the steps by hand, not the agent's part.

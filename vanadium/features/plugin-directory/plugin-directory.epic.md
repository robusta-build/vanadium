---
epic: plugin-directory
infix: PLUGIN_DIRECTORY
version: MVP
dependsOn: vanadium-rename
module: plugin
---

# Epic : Vanadium in Anthropic's plugin directory

## Feature Statement

As the publisher of Vanadium, I want the plugin listed in Anthropic's official plugin directory, so that Claude users find it and install it from there before any advertising starts.

## Context

The directory is one catalog for claude.ai, Cowork and Claude Code. Nicolas submits a "Plugin bundle" from the developer portal, `claude.ai/directory/manage`; every version is then validated and scanned, and some are read by an Anthropic reviewer. A plugin added from the directory loads in Claude Code as `vanadium@synced`, next to the installs made from our own marketplace.

Checked on 2026-12-21, on a clean export of the repository and against the official pages below:

- Stops the validation: the five executables of `go/bin/` weigh 5.35 to 5.60 MiB, for a limit of 5 MiB per file. Probably also `text eol=lf` in `.gitattributes`: the page refuses attributes that rewrite file contents, without naming this one.
- Holds a version until a reviewer clears it: compiled executables, any file over 256 KiB that is neither an image nor a font, a hook script that runs another file, more than 512 files. We have 818, 403 of them in `vanadium/features/`. A hold is not a refusal, but it can come back on each version.
- Missing: `version` and an icon (the only two warnings of the local validator, which fails with `--strict`), a support contact, a security contact, troubleshooting, a README that says what the hooks do.
- At a reviewer's discretion: the license reminder, since the policy refuses software that serves advertisements, and the way the README presents pmf. No written rule covers the second.

The limit of 5 MiB is met by a smaller build. The sort function of `go/internal/bulker/collate.go` alone brings in about 1.5 MiB of language tables; without it, the five executables weigh 3.84 to 4.08 MiB. The other two ways are out: the limit applies per file, so one bundle per platform changes nothing, and the directory asks for code to be shipped in the plugin, not downloaded.

Order, and what can start before `vanadium-rename` is finished:

- package-limits starts now and reaches `main` before the rename branch rebuilds `go/bin`.
- listing-manifest and support-pages start now with new files (icon, security and troubleshooting pages). Their changes to `plugin.json` and `README.md` wait for the rename, which rewrites both.
- plugin-folder waits for the rename: it moves the files the rename edits.
- directory-review comes last. The portal does not let a submission change repository or folder: the repository is renamed and the plugin is in its final folder before Nicolas submits.
- `dependsOn` covers the whole epic, so `boss` in pmf skips it until the rename is done; package-limits is launched by its name.

Official pages. A story that relies on a limit cites its page and reads it again, since the rules can change:

- [Plugin pre-submission checklist](https://claude.com/docs/plugins/pre-submission-checklist.md): limits, blocking findings, holds
- [Submit your plugin](https://claude.com/docs/plugins/submit.md): portal steps, versions, appeal
- [Publish to the directory](https://claude.com/docs/directory/publish.md): who can submit
- [Software Directory Policy](https://support.claude.com/en/articles/13145358-anthropic-software-directory-policy): content rules, support and security contacts
- [Plugin feature support across platforms](https://claude.com/docs/plugins/platform-support.md): what loads in chat, Cowork and Claude Code
- [Plugin manifest reference](https://code.claude.com/docs/en/plugins/manifest-reference.md): `version` and the listing fields

## Boundaries

The CLI of module `go` stays as it is: only its size and its place in the repository change.

- CLI API of app `vanadium` (the plugin, `rbc` today) — modified by listing-manifest, support-pages and plugin-folder: the folder the directory scans and the user installs

```
<plugin folder>/                 its own folder of the repository; vanadium/features/ stays outside
  .claude-plugin/plugin.json     adds version, supportUrl, documentationUrl
  .claude-plugin/icon.png        square, 512 to 2048 px, under 2 MB
  README.md  LICENSE  SECURITY.md
  agents/  commands/  hooks/  references/  skills/
  go/                            sources and go/bin/; never a bin/ at the top level, chat and Cowork refuse it

vanadium@robusta-build           installed from our marketplace, whose `source` names the folder
vanadium@synced                  added from the directory
```

## Done

## To do

- package-limits — Every executable under 5 MiB, and a `.gitattributes` the directory accepts — not-ready
  - Starts now. Keep the order of the bulk: `collate_test.go` freezes it.
  - Lead for `.gitattributes`: `-text` forbids any conversion, so files committed with LF keep it.
  - The build check fails when an executable goes over the limit again.
- listing-manifest — Icon, version and listing fields of the manifest, and a release procedure that raises the version — not-ready
  - The icon starts now. The portal takes it once, at the first save or submission: it is on `main` before Nicolas opens a draft.
  - Once `version` is set, users stay on it until it is raised: commits on `main` no longer reach them. The README says the opposite today.
  - The manifest, the git tag and the executable carry the same number (OQ-PLUGIN_DIRECTORY-4).
- support-pages — README and support pages a reviewer expects: hooks, troubleshooting, support, security, pmf and license wording — not-ready
  - The security and troubleshooting pages start now, under the new name; the README part waits for the rename.
  - The README becomes the text of the listing. It says what each hook runs, reads and writes, that the hook makes no network call, what the audit journal keeps, and that pmf pushes.
  - The policy asks for three working examples of use.
  - License number: the documented command names `@robusta-build`; check what a `vanadium@synced` user types.
  - The epic `agent-cost` plans two more messages at session start (`start-reminders`): the page covers them if they ship first.
- plugin-folder — The plugin in its own folder of the repository, without `vanadium/features/`, under 512 files, checked by the strict validator — not-ready
  - Waits for the rename and for OQ-PLUGIN_DIRECTORY-3. 415 files remain today without `vanadium/features/`, the Go sources and their tests included.
  - The images and pages the README links to are in the folder, or linked by a full address.
  - An existing install from our marketplace still updates after the move.
  - Ends with `claude plugin validate --profile directory --strict` passing on a clean export.
- directory-review — Nicolas submits the plugin, answers the review and publishes the first version — not-ready
  - Nicolas only: paid plan, GitHub account connected with push access. On a Team or Enterprise plan, an Owner submits. The listing belongs to the organization that submits.
  - The portal's Validate button runs every check without submitting, the name included; the local command covers part of them.
  - To choose in the portal: the branch or tag the directory follows (on `main`, every push is scanned as a version), automatic publishing, and the apps where the plugin is listed. Chat ignores agents and hooks outside the unified Claude experience, and there is no executable for Linux ARM.
  - Review time is not fixed. A rejection is appealed before any edit or resubmission, otherwise the appeal is lost.

## Structuring decisions

- 2026-12-21 — The plugin is listed in Anthropic's official directory before any advertising. Decided by Nicolas.
- 2026-12-21 — The submission waits for the epic `vanadium-rename`; the preparation starts before it, except where a name is involved. Why: a plugin's name is its identifier in every install. Decided by Nicolas.
- 2026-12-21 — A story that depends on a limit of the directory cites the official page it comes from. Why: the rules can change between the preparation and the submission.
- 2026-12-22 — Support goes through the GitHub issues of the repository and a `vanadium@` address, security reports through a dedicated `security@` or `safety@` address, both created at Robusta Build. The manifest carries a support link in `supportUrl` and has no security field; the contact email of the submission form is for Anthropic, not for users. Why: Nicolas's personal address appears nowhere, and the policy (§3 B) asks for verified contacts for product and security concerns without imposing an email or a GitHub link. Decided by Nicolas. Ref: Gap-PLUGIN_DIRECTORY-1
- 2026-12-22 — The plugin keeps its compiled Go executables and accepts the review they can trigger at each version. The Go sources stay in the plugin, and the launcher checks the hash of the executable before running it. If, in use, the review wait blocks the releases, the executables give way to Node scripts, never Python. Why: the executables are the safest; Python is too risky, and Node blocks the users who do not have it. Decided by Nicolas. Ref: OQ-PLUGIN_DIRECTORY-2
- 2026-12-22 — The plugin gets its own folder in the repository; `vanadium/features/` stays public in the repository, outside what is installed. Why: `vanadium/features/` has nothing to do on users' machines, and the directory scans and installs only the plugin's folder. Decided by Nicolas. Ref: OQ-PLUGIN_DIRECTORY-3
- 2026-12-22 — The first version in the directory is `0.1.0`. Why: the last tag is `v0.1.0-rc.3`, and the formats have just changed with the rename. Decided by Nicolas. Ref: OQ-PLUGIN_DIRECTORY-4

## Out of scope

- Advertising, and comparative evaluations against other plugins.
- The trademark search and filing.
- The website.
- The rename itself: epic `vanadium-rename`.

---
feature: rename-release
infix: RENAME_RELEASE
---

# Brainstorm : Vanadium is released under its new name

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Facts read on the machine, which frame the verdicts:

- The marketplace `robusta-build` is a `directory` source pointing at the checkout; the plugin runs from a cached copy taken at the last update (`~/.claude/plugins/cache/robusta-build/rbc/<commit>`). A merge into `main` changes nothing in running sessions until the marketplace update.
- The GitHub address therefore plays no part in Nicolas's own install: step 4 only serves `origin` and the future users of `/plugin marketplace add robusta-build/vanadium`.
- Tags `v0.1.0-rc.1` to `v0.1.0-rc.3` exist; `v0.1.0-rc.4` is free.

Verdicts:

- AC-RENAME_RELEASE-1: testable by hand only, in a new session after step 3, and sufficient for the name. It rests on the `renames` map behaving the same for a `directory` marketplace as for a GitHub one, which Claude Code does not document; the fallback is OQ-RENAME_RELEASE-4. Business language: yes.
- AC-RENAME_RELEASE-4: testable and mostly automated (validate, Go suite, `go run ./cmd/build check`, the complete search for former names). The display "Vanadium" is a manual check. Sufficient. Written in commands rather than business words, acceptable for a developer tool whose users type those commands.
- AC-RENAME_RELEASE-7: three edge cases in one criterion; "replayed" names no action, so it cannot fail cleanly. The third clause (no `VAN-` number before the push) is a website rule, out of scope of the repository: it is checked by the order of steps 5 and 6, never by a test here. Split proposed below; OQ-RENAME_RELEASE-5 records the test owner.

Business edge cases proposed to storyman:

- Given the release check fails on the tagged commit at step 2, When Nicolas fixes it on the branch, Then the tag moves onto the fixed commit and nothing is pushed until the check passes.
- Given the marketplace update leaves the install under `rbc`, When Nicolas opens a new session, Then he uninstalls `rbc`, installs `vanadium@robusta-build`, enters the license number again, and the sequence goes on (OQ-RENAME_RELEASE-4).
- Given the repository renamed at step 4, When someone calls the former address `robusta-build/rb-compound`, Then GitHub redirects to `robusta-build/vanadium`, and no repository is ever created under the former name.
- Given a license number that did not follow the new name, When Nicolas enters it once with `/plugin configure vanadium@robusta-build`, Then it is still set in the next session (first clause of AC-RENAME_RELEASE-7, alone).
- Given a break found after the push, When it is repaired, Then the repair is a new tag of `vanadium`, and the marketplace never points back to `rbc` (second clause, alone).
- Given the external client still on the former executable between steps 3 and 6, When a session starts through it, Then the failure is accepted until step 6, and no `VAN-` number exists yet (third clause, alone).

---

## 1. Product Role

**Problem:** The three other stories rename everything on one branch; nothing is public. Something has to publish it without breaking the publisher's own sessions.

**Decision (autonomous):** This story is a release procedure: one agent part (README pinning example, release check) and six manual steps by Nicolas, each gated by a check. It is not a migration tool, not an alias, not a compatibility layer for `rbc`.

**Rationale:** Nicolas is the only user (story decision of 2026-12-21); a procedure with checks is the lightest thing that protects one install.

---

## 2. Target Audience

**Problem:** Who meets the release.

**Decision (autonomous):** One persona, Nicolas, publisher and only user, expert, working from a local `directory` marketplace. Future users of `/plugin marketplace add robusta-build/vanadium` are served by the new address but get no migration path, since none exists to migrate.

**Rationale:** The story decides there is no other install to protect.

---

## 3. Core Problem

**Problem:** Moving a live install, two personal skills, a repository and a tag to a new name in an order where each step can be verified, without a return to `rbc`.

**Decision (autonomous):** The core problem is ordering, not tooling: the checks between steps carry the safety.

**Rationale:** Every step is a one-line action; the risk is doing one before the previous one holds.

---

## 4. Unique Value Proposition

**Options considered:**
- Uninstall `rbc`, install `vanadium`: always works, loses the license number and settings for sure.
- Marketplace update with the `renames` map: keeps the install, may keep the settings.

**Decision (autonomous):** The `renames` map first, reinstall as fallback.

**Rationale:** It is the path Claude Code provides for a renamed plugin, and it is the one future renames will reuse.

---

## 5. Functional Scope

**Decision (autonomous):**

- In: README pinning example in §Versions, the complete release check, tag `v0.1.0-rc.4`, rebuilt `go/bin`, marketplace update, the two personal skills (`compound-update`, `start`), license re-entry, repository rename, push of `main` and the tag.
- Out: the website, the external client, the submission to the plugin directory, a README migration section (Gap-RENAME_RELEASE-3), any `rbc` alias.

**Rationale:** The story lists the same scope; the migration section is the only point where story and epic disagree.

---

## 6. Core Features

### Feature: README pinning example

**Capability:** §Versions of `README.md` shows `robusta-build/vanadium#v0.1.0-rc.4` instead of `robusta-build/rb-compound#v0.1.0-rc.3`.

**Acceptance Criteria:** AC-RENAME_RELEASE-4 (the complete search for former names allows no `rb-compound` left in the README outside its listed places).

**Test Approach:** Covered by the Go test of the complete search for former names.

---

### Feature: Release check

**Capability:** One run on the version to release: `claude plugin validate .`, the Go suite, `go run ./cmd/build check`, the complete search for former names, the display name "Vanadium".

**Acceptance Criteria:** AC-RENAME_RELEASE-4, sufficient.
- Proposed to storyman: Given the check fails on the tagged commit, When Nicolas fixes it, Then the tag moves and nothing is pushed before the check passes.

**Test Approach:** Automated commands run by the agent on the branch, then by Nicolas on the tagged commit; the display name checked by eye in `/plugin`.

---

### Feature: Install moves to the new name

**Capability:** `/plugin marketplace update robusta-build` turns `rbc@robusta-build` into `vanadium@robusta-build` without a new install.

**Acceptance Criteria:** AC-RENAME_RELEASE-1; first clause of AC-RENAME_RELEASE-7.
- Proposed to storyman: Given the update leaves the install under `rbc`, When Nicolas opens a session, Then he reinstalls `vanadium` by hand and the sequence goes on.

**Test Approach:** Manual, in a new session: `/plugin` lists `vanadium` and not `rbc`, `/vanadium:start` and `/start` answer, the license number is set.

---

### Feature: Repository and tag published

**Capability:** The repository answers at `robusta-build/vanadium`, the checkout's `origin` points to it, `main` and `v0.1.0-rc.4` are pushed.

**Acceptance Criteria:** No AC of its own; steps 4 and 5 carry their checks. Second clause of AC-RENAME_RELEASE-7.
- Proposed to storyman: Given the repository renamed, When the former address is called, Then GitHub redirects it and no repository takes the former name.

**Test Approach:** Manual: `git fetch` at the new address, the tags page lists the tag.

---

### Feature: `VAN-` numbers after the push

**Capability:** The website issues `VAN-` numbers only once this version is pushed.

**Acceptance Criteria:** Third clause of AC-RENAME_RELEASE-7, a rule of the website.

**Test Approach:** Step order only: step 6 starts after the check of step 5 (OQ-RENAME_RELEASE-5).

---

## 7. Critical Edge Cases

**Decision (autonomous):** The six edge cases of the Acceptance Criteria challenge, the most important being the `renames` map not applied to a `directory` marketplace and a check failing on the tagged commit.

**Rationale:** They are the two points where the sequence can stop half-way with no step back.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**

- Security: the license number is a masked value, entered by Nicolas only, never written in the repository or a document.
- Cost and performance: none.
- Compliance: the `renames` entry stays for good in the marketplace manifest (epic decision).

**Rationale:** Nothing else is at stake in a one-person release.

---

## 9. External Dependencies

**Decision (autonomous):** Claude Code (marketplace update, `renames` map, `/plugin configure`), GitHub (repository rename and redirect), the website (product page before step 1, `VAN-` numbers after step 5), Nicolas's personal skills in `~/.claude/skills`, outside the repository.

**Rationale:** Listed by the story; the only undocumented behaviour is the `renames` map on a `directory` source and the masked value.

---

## 10. Major Risks

**Decision (autonomous):**

- Technical: the `renames` map is not applied to a `directory` marketplace, or the masked license number is dropped. Mitigation: reinstall and re-entry, already in step 3.
- Product: a session opened between steps 2 and 3 still runs the cached `rbc` copy; harmless, since the cache is only replaced by the update, but the new name is checked in a new session only.
- Adoption: none, one user.

**Rationale:** The cached install removes the risk of a half-renamed running session; what remains is Claude Code behaviour nobody documents.

---

## 11. Boundaries

The changed element is the app `vanadium` and its only client is a human at the CLI; an arrow into an app is not drawn, so the section is the definition alone. Module `go` only runs the release check, unchanged by this story.

- CLI API of app `vanadium` — modified: the marketplace address and the update that renames the install

Client code: the Claude Code user. The address and the `renames` entry live in `.claude-plugin/marketplace.json`, today `rbc` with no `renames`; plugin-names writes the entry.

```
/plugin marketplace add robusta-build/vanadium         new address, after step 4
/plugin marketplace update robusta-build               rbc@robusta-build becomes vanadium@robusta-build
/plugin configure vanadium@robusta-build               license number re-entered if it did not follow
/vanadium:start
```

The personal skills `compound-update` and `start` are client code outside the project; their change is a manual step, not a boundary of the repository.

---

## Open Questions & Gaps

## Moved questions

- Gap-RENAME_RELEASE-3 — The epic announces a README migration section for this story, the story only changes the pinning example; does the release ship a migration section? → story
- OQ-RENAME_RELEASE-4 — If the marketplace update leaves the install under `rbc`, does a manual reinstall of `vanadium` pass the release, or block it? → story
- OQ-RENAME_RELEASE-5 — Is the rule "no `VAN-` number before the push" checked by a test of this repository or by the step order alone? → story

## Next Steps

- Run `rbc:storyman update rename-release with brainstorm`: split AC-RENAME_RELEASE-7, add the proposed edge cases, carry the answers.
- Gap-RENAME_RELEASE-3 answered: epicman corrects the To do line of the epic.
- Then `rbc:designman` on rename-release, after plugin-names, executable-formats and license-prefix are submitted.

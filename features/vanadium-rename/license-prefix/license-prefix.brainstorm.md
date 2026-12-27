---
feature: license-prefix
infix: LICENSE_PREFIX
---

# Brainstorm : New license numbers start with VAN-, RBC- numbers stay valid

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdict per AC:

- AC-LICENSE_PREFIX-1: testable, sufficient, business language. "For good" is tested as the absence of any date or network in the check, which the current check already satisfies.
- AC-LICENSE_PREFIX-2: testable and sufficient; case, spaces and dashes reuse the normalisation already in place (Unicode dashes and spaces included).
- AC-LICENSE_PREFIX-3: testable; the reminder text is fixed by the AC and the "number not shown" clause extends the existing secrecy test.
- AC-LICENSE_PREFIX-4: testable by reading two places, the `license_number` description in the plugin manifest and §License of the README.
- AC-LICENSE_PREFIX-5: testable, technical by nature, consistent with the sibling ACs of plugin-names and executable-formats. The committed binaries of `go/bin` carry the prefix as a string: they belong to the places "where the former license prefix is checked".
- AC-LICENSE_PREFIX-6: testable; it bundles three edge cases, each replayable on its own. The second one makes a license's identity its body, the prefix being a spelling.

Business edge cases proposed to storyman:

- Given a customer who moves back to a tag older than the rename with a `VAN-` number, When an interactive session starts, Then the reminder may appear with the reason "it does not start with RBC", and the README names that message so he recognises it and updates.
- Given a `VAN-` number whose body is the body of an `RBC-` number already sold, When it is entered, Then the plugin accepts it like the `RBC-` one: two customers would share one license. See OQ-LICENSE_PREFIX-1.

---

## 1. Product Role

**Problem:** The rename to Vanadium changes the prefix of new license numbers without breaking the ones already sold.

**Decision (autonomous):** A local acceptance rule: two accepted prefixes, `VAN` and `RBC`, everything else in the check unchanged. It is not a licensing server, not a migration of numbers, not a change of the reminder's frequency.

**Rationale:** Only the prefix check differs; the rest of the check is already right.

---

## 2. Target Audience

**Problem:** Who meets the license number.

**Decision (autonomous):** Commercial customers entering a number through `/plugin configure` or `claude plugin configure --values-stdin`; noncommercial users only see the reminder text change.

**Rationale:** The number is optional; only paying customers type it.

---

## 3. Core Problem

**Problem:** Without this story, a `VAN-` number issued by the website is refused and the free-version reminder comes back for a paying customer.

**Decision (autonomous):** Accept `VAN-` before the website issues it, and keep `RBC-` forever.

**Rationale:** The epic already fixed the order: the website issues `VAN-` only after this version is released.

---

## 4. Unique Value Proposition

**Problem:** Why a second prefix rather than reissuing numbers.

**Options considered:**
- Accept both prefixes: no action from customers.
- Reissue every number as `VAN-`: customers must re-enter a number, and the old versions refuse it.

**Decision (autonomous):** Accept both prefixes.

**Rationale:** Zero customer effort, and three letters keep the length and the check character.

---

## 5. Functional Scope

**Decision (autonomous):** In: the prefix check of the hook, the reminder's prefix reason, the manifest's option description, §License of the README, the architecture note, the search for former names extended with `RBC`, the rebuilt `go/bin`, and the remaining "RBC" used as the product's name. Out: issuing numbers on the website, the fate of a stored number across the plugin rename (rename-release), the reminder's frequency and URL.

**Rationale:** Matches the story's out-of-scope lines and the epic's split.

---

## 6. Core Features

### Feature: Two accepted prefixes

**Capability:** The session-start check accepts a number starting with `VAN` or `RBC`, then checks length, characters and the check character on the body only.

**Acceptance Criteria:** AC-LICENSE_PREFIX-1, AC-LICENSE_PREFIX-2, AC-LICENSE_PREFIX-6 (from the story), all accepted as written.
- Proposed to storyman: Given a `VAN-` number whose body is that of an `RBC-` number already sold, When it is entered, Then it is accepted: the website keeps one series of bodies for both prefixes.

**Test Approach:** Table-driven unit tests on the license reader (valid and refused cases per prefix, same reasons), plus one hook test with a `VAN-` number and a forced draw.

---

### Feature: Prefix refusal reason

**Capability:** A number with any other prefix is refused; the reminder says it starts with neither `VAN` nor `RBC`, without showing the number.

**Acceptance Criteria:** AC-LICENSE_PREFIX-3 (from the story), accepted.

**Test Approach:** Unit test on the reason text; the existing secrecy test extended with a `VAN-` number and its fragments.

---

### Feature: Documented number form

**Capability:** The manifest's `license_number` description and the README give the form `VAN-XXXXX-XXXXX-XXXXX-C`, say `RBC-` stays valid, and that a `VAN-` number needs this version or a later one.

**Acceptance Criteria:** AC-LICENSE_PREFIX-4, third clause of AC-LICENSE_PREFIX-6 (from the story), accepted.
- Proposed to storyman: Given a customer back on a tag older than the rename with a `VAN-` number, When the reminder says "it does not start with RBC", Then the README names that message and tells him to update.

**Test Approach:** Manual reading at review, plus the Go suite asserting the manifest description carries both forms.

---

### Feature: Search for former names covers RBC

**Capability:** The test created by plugin-names and extended by executable-formats also searches `RBC`, with its list of allowed places.

**Acceptance Criteria:** AC-LICENSE_PREFIX-5 (from the story), accepted.

**Test Approach:** The Go test itself; a deliberate `RBC` in an unlisted file must fail it.

---

## 7. Critical Edge Cases

**Decision (autonomous):** The story's AC-LICENSE_PREFIX-6 covers the domain cases (wrong `VAN-` number, `RBC-` retyped as `VAN-`, old version). Two additions are proposed to storyman in the AC challenge: the old-version message named in the README, and the shared series of bodies.

**Rationale:** Both follow from facts the story states: old versions refuse `VAN`, the check character ignores the prefix.

---

## 8. Non-Functional Constraints

**Decision (autonomous):** Unchanged: no network, no server, no expiry, the number in no output, the reminder only in interactive sessions at startup. Performance is negligible.

**Rationale:** The story only touches the prefix; every other guarantee stays as it is.

---

## 9. External Dependencies

**Decision (autonomous):** Claude Code `userConfig` passing `CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER` (unchanged), and the website issuing `VAN-` numbers only after the release.

**Rationale:** The website timing is the only external condition, and the epic already states it.

---

## 10. Major Risks

- Website issues `VAN-` too early: customers on older versions see the reminder. Mitigation: the epic's ordering decision, and the README.
- Body collision between prefixes: two customers share a license. See OQ-LICENSE_PREFIX-1.
- The search for `RBC` hits the committed binaries and every test fixture; its list of places grows. Mitigation: `go/bin` and the license tests listed as places where the prefix is checked.
- `go/bin` not rebuilt: the hook keeps refusing `VAN`. Mitigation: the story already requires the rebuild in the same change.

**Decision (autonomous):** No extra protection beyond the story's ACs.

**Rationale:** Each risk has an owner already: the epic, the tests, or OQ-LICENSE_PREFIX-1.

---

## 11. Boundaries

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

- CLI API of app `vanadium` (the plugin, `rbc` until plugin-names lands) — modified: the option `license_number` of `.claude-plugin/plugin.json` documents two prefixes

```
/plugin configure vanadium@robusta-build
  license_number: VAN-XXXXX-XXXXX-XXXXX-C, or RBC-XXXXX-XXXXX-XXXXX-C
```

- CLI API of module `go` — modified: the subcommand `hook`, at session start; the check lives in package `hook` (`go/internal/hook/license.go`, today one constant prefix `RBC` and a reason table), internal code that the story leaves free

Client code: the hooks of app `vanadium`.

```
vanadium hook
  env CLAUDE_PLUGIN_OPTION_LICENSE_NUMBER   VAN or RBC, 15 characters, 1 check character
  exit 0, stdout                            systemMessage: the reminder, only when the number is absent or refused
```

**Decision (autonomous):** No new boundary; the dependency goes from the plugin's hooks to the executable, one way.

**Rationale:** The story's boundaries match the code; only internal code of package `hook` changes behind the existing CLI.

---

## Open Questions & Gaps

## Moved questions

- OQ-LICENSE_PREFIX-1 — Must the website draw `VAN-` bodies outside those already sold as `RBC-`, since the plugin treats both spellings as one license? → story
- OQ-LICENSE_PREFIX-2 — Does the search for `RBC` match case-sensitively and as a whole word, separate from the search for `rbc`? → story

## Next Steps

- `storyman update license-prefix with brainstorm`: carry the two proposed edge cases and the answers, move OQ-LICENSE_PREFIX-1 into the story.
- designman on license-prefix once plugin-names and executable-formats have fixed the search's file scope and the plugin name.

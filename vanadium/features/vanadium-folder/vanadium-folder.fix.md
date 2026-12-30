---
owner: vanadium-folder.epic.md
infix: VANADIUM_FOLDER
status: CLOSED
---

# Fix : Every Vanadium file of a project lives in `./vanadium`

## FIX-VANADIUM_FOLDER-1 — Marketing page added by the migration names former names (P1)

### Problem

`go test ./...` must stay green, no former name being allowed outside `vanadium/features/`. Since commit 31b4180, which added `marketing/addedvalue.md`, TestNoFormerNameOutsideFeatures fails on that page.

### Context

    --- FAIL: TestNoFormerNameOutsideFeatures (0.30s)
        formernames_test.go:89: former names outside features/:
            marketing/addedvalue.md: Plugin Claude Code : agents, [...] S'appelait RB Compound.
    255:- Epics : frontmatter, compound-plugins-epic
    265:- Epics : frontmatter, compound-plugins-epic
    267:- Source : [...] `vanadium/features/__done/compound-plugins-epic/compound-plugins.fix.md`

The test reports the first hit of a file only; lines 255, 265 and 267 come from a grep. Line 11 is a history mention of the former name, the three others name the archived epic `compound-plugins-epic` and its path. Seen during the boss atw run of boss-fix, whose own packages are green.

### Fix proposal

- Candidate: reword the four marketing lines; line 11 drops or rephrases the history mention.
- Candidate: rename the archived epic `compound-plugins-epic`; touches every link to it under `vanadium/features/__done/`.
- Candidate: exempt archived slugs in the test; weakens the former-names-purge rule outside `vanadium/features/`.

- Retained (Nicolas, 2026-12-29): reword and rename. Line 11 drops the history mention; the archived epic becomes `plugins-epic` (`plugins.epic.md`, `plugins.fix.md`), every path to it rewritten. Commit ab9307d.
- Fixed: 2026-12-30

# Decisions and questions — vanadium-rename

Log written by boss. Line format: `agents/boss.md` §Decision register.

## 2026-12-27 — boss atw vanadium-rename, on epic/agent-iteration-4

- D1 — atw OQ-PLUGIN_NAMES-3 — plugin-names.brainstorm.md — decided: an existing user sees the welcome message once more after the rename, accepted. Why: it names Vanadium and announces the rename once; preventing it couples the hook to the former plugin's data folder. Cost-if-wrong: reversible-in-story. Confidence: high.
- D2 — atw Gap-RENAME_RELEASE-3 — rename-release.brainstorm.md — decided: no README migration section; epicman corrects the To do line of the epic. Why: Nicolas is the only user (OQ-RENAME_RELEASE-1) and the `renames` map does the move. Cost-if-wrong: reversible-in-epic. Confidence: high.
- D3 — atw OQ-PLUGIN_NAMES-4 — plugin-names.brainstorm.md — decided: the survival of a configured license number is checked in the install trial of rename-release, the edge case written in plugin-names; if Claude Code drops it, Nicolas configures it again, no README text. Why: only a real install shows it, and D2 removes the migration section. Cost-if-wrong: reversible-in-epic. Confidence: medium.
- D4 — atw OQ-LICENSE_PREFIX-1 — license-prefix.brainstorm.md — decided: the website draws `VAN-` bodies outside those already sold as `RBC-`, one series for both prefixes; nothing changes in the plugin. Why: the check character ignores the prefix by design, so a shared body would be a shared license. Cost-if-wrong: reversible-in-story. Confidence: high.
- D5 — atw OQ-RENAME_RELEASE-4 — rename-release.brainstorm.md — decided: if the marketplace update leaves the install under `rbc`, a manual reinstall of `vanadium` passes the release; the finding goes to the story's Decisions. Why: there is no return to `rbc`, blocking would leave no plugin. Cost-if-wrong: reversible-in-story. Confidence: high.
- D6 — atw OQ-EXECUTABLE_FORMATS-1 — executable-formats.brainstorm.md — decided: `vanadium config init` refuses when an `rbc.yaml` is left: exit 1, one line naming it and asking to rename it, nothing written. Why: a fresh template beside it would silently replace the user's real settings, the loss the epic avoids by naming `rbc.yaml`. Cost-if-wrong: reversible-in-story. Confidence: high.

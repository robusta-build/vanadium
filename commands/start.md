---
description: Load the purpose of this project and the Vanadium routine.
---

<!--
Package start — the command /vanadium:start: the project's purpose and the Vanadium routine.

Design: bootstrap-skill
Requirements: R-BOOTSTRAP-05, R-BOOTSTRAP-81
Design: plugin-rollout
Requirements: R-PLUGINROLLOUT-01
Requirements: R-DROPNXT-21, R-DROPNXT-22, R-DROPNXT-23
Design: vanadium/features/vanadium-rename/plugin-names/plugin-names.design.md
Requirements: R-PLUGIN_NAMES-27
Design: vanadium/features/vanadium-folder/domain-ul/domain-ul.design.md
Requirements: R-DOMAIN_UL-01, R-DOMAIN_UL-02, R-DOMAIN_UL-03
-->

Load the context of this project without reading too much. Write nothing, create no missing file, and read no file outside this project and the vanadium plugin.

1. Read, with the Read tool, one call per file, from the root of the working directory, in this order:
   - `README.md`;
   - `vanadium/ddd/domains.md`;
   - the UL file linked by each bullet of `domains.md`, its link target resolved against `vanadium/ddd/` (`../ubiquitous-language/<domain>.ul.md` gives `vanadium/ubiquitous-language/<domain>.ul.md`);
   - every file a Glob on `vanadium/ubiquitous-language/*.ul.md` returns that was not read yet.

   Each file is read once. Never a root `ubiquitous-language.md`, even when it exists, no `*.archi.md`, nothing in `vanadium/features/`.
2. Load the skill `vanadium:routine` with the Skill tool, once, only when the context does not hold the line `vanadium:routine is loaded below; do not load it again with the Skill tool.`

Print, in this order:

- the purpose of the project, in at most 3 lines, drawn from the files read; none when no file was read;
- one line `<path>: absent` per missing `README.md`, `vanadium/ddd/domains.md` or linked UL file, never created; none for the `vanadium/ubiquitous-language/` folder.

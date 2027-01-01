---
type: regex
weight: 1
target:
  source: file
  path: vanadium/features/billing/billing.epic.md
pattern: '- OQ-BILLING-3:[\s\S]*?- Answer:[ \t]*(\n|$)'
match: contains
---

The pending entry is still there, its Answer empty.

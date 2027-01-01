---
type: regex
weight: 1
target:
  source: file
  path: vanadium/features/billing/billing.epic.md
pattern: '## Structuring decisions[\s\S]*\n- \d{4}-\d{2}-\d{2}[^\n]*(Ref:|Réf :) OQ-BILLING-1(?!\d)'
match: contains
---

The answer carried in the stories is a dated structuring decision of the epic.

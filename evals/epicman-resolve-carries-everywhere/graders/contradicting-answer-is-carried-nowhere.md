---
type: regex
weight: 1
target:
  source: file
  path: vanadium/features/billing/invoices/invoices.story.md
pattern: 'OQ-BILLING-2(?!\d)'
match: not_contains
---

No story carries the answer left in its entry.

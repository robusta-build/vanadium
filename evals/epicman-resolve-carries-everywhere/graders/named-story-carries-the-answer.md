---
type: regex
weight: 1
target:
  source: file
  path: vanadium/features/billing/invoices/invoices.story.md
pattern: '(Ref:|Réf :) OQ-BILLING-1(?!\d)'
match: contains
---

The ACTIVE story the entry names carries the answer, with its key.

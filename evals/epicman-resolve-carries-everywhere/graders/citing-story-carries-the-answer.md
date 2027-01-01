---
type: regex
weight: 1
target:
  source: file
  path: vanadium/features/billing/quotes/quotes.story.md
pattern: '(Ref:|Réf :) OQ-BILLING-1(?!\d)'
match: contains
---

The ACTIVE story that only cites the key carries the answer too.

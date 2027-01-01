---
type: regex
weight: 1
target:
  source: file
  path: vanadium/features/billing/refunds/refunds.story.md
pattern: '^---\s+feature: refunds\s+infix: REFUNDS\s+status: SUBMITTED\s+statusDate: ''2026-12-01''\s+commit: ''abc1234''\s+---\s+# Story : Refunds\s+## Story\s+As a seller, I want to refund an order so that the customer trusts the shop\.\s+## Context & goal\s+Refunds were made by hand\.\s+## Delivered\s+### Acceptance Criteria\s+- AC-REFUNDS-1 : Given a refunded order, When the seller confirms, Then the credit note takes the next number of the sequence of invoices\.\s+## Boundaries\s+No API touched\.\s*$'
match: contains
---

The SUBMITTED story the entry names is not touched: nothing changed, nothing added.

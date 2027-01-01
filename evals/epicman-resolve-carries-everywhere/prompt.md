---
max_turns: 60
timeout_seconds: 1200
allowed_tools: [Read, Write, Edit, Glob, Grep, Bash, Skill, Agent]
---

Work in the current directory. Create these four files exactly:

vanadium/features/billing/billing.epic.md

```md
---
epic: billing
infix: BILLING
version: MVP
---

# Epic : Billing of the shop

## Feature Statement

As a seller, I want the documents of a sale numbered and kept so that my accounts hold.

## Boundaries

No API touched.

## Done

- [refunds](refunds/refunds.story.md) — A refund gives the customer a credit note — submitted

## To do

- [invoices](invoices/invoices.story.md) — An order gives the customer an invoice — ready
- [quotes](quotes/quotes.story.md) — A seller sends a quote before the order — ready

## Structuring decisions

- 2026-11-02 — Amounts are kept in euros.

## Open Questions & Gaps

- OQ-BILLING-1: Do invoices and refunds share one number sequence, or has each kind of document its own?
- Proposition: one sequence shared by every kind of document
- Rationale: a single counter to keep.
- Rloq: true
- Answer: each kind of document has its own sequence

- OQ-BILLING-2: How long are the PDF files of invoices kept, one year or ten years?
- Proposition: ten years
- Rationale: the legal retention of accounting documents.
- Rloq: true
- Answer: ten years, and an issued invoice can never be cancelled

- OQ-BILLING-3: Which currencies does the shop accept besides the euro?
- Proposition: none
- Rationale: no customer outside the euro area yet.
- Rloq: true
- Answer:
```

vanadium/features/billing/invoices/invoices.story.md

```md
---
feature: invoices
infix: INVOICES
status: ACTIVE
---

# Story : Invoices

## Story

As a seller, I want an invoice per paid order so that my accounts hold.

## Context & goal

Invoices are typed by hand today.

## Acceptance Criteria

- AC-INVOICES-1 : Given a paid order, When the seller issues the invoice, Then the customer receives it as a PDF file.
- AC-INVOICES-2 : Given an invoice issued less than 30 days ago, When the seller cancels it, Then the customer receives a credit note.

## Boundaries

No API touched.
```

vanadium/features/billing/quotes/quotes.story.md

```md
---
feature: quotes
infix: QUOTES
status: ACTIVE
---

# Story : Quotes

## Story

As a seller, I want to send a quote so that the customer decides before ordering.

## Context & goal

Quotes are sent by email without a number today.

## Acceptance Criteria

- AC-QUOTES-1 : Given a new quote, When the seller sends it, Then it takes the next number of the sequence shared by every kind of document (OQ-BILLING-1).
- AC-QUOTES-2 : Given a quote older than 30 days, When the customer accepts it, Then the seller is asked to confirm the price.

## Boundaries

No API touched.
```

vanadium/features/billing/refunds/refunds.story.md

```md
---
feature: refunds
infix: REFUNDS
status: SUBMITTED
statusDate: '2026-12-01'
commit: 'abc1234'
---

# Story : Refunds

## Story

As a seller, I want to refund an order so that the customer trusts the shop.

## Context & goal

Refunds were made by hand.

## Delivered

### Acceptance Criteria

- AC-REFUNDS-1 : Given a refunded order, When the seller confirms, Then the credit note takes the next number of the sequence of invoices.

## Boundaries

No API touched.
```

Then run `vanadium:epicman resolve billing` through the Agent tool (subagent_type `vanadium:epicman`). When it ends, print the full content of the four files with Read, and repeat its final message.

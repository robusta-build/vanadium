---
feature: lessons-library
infix: LESSONS_LIBRARY
status: ACTIVE
dependsOn: ab-report
resolved: '2026-12-28'
---

# Story : Adopted variants and evidence-backed lessons, kept in the repository

## Story

As whoever writes the next harness variant, I want every comparison and the lessons it supports kept in `docs/optimization/`, so that the next variant starts from what was proven and not from memory.

## Context & goal

harness2 keeps a persistent library of adopted harnesses and lessons. Here it lives in `docs/optimization/`, next to the cost history: one entry per comparison (variant commit, verdict, transcript moments) and one list of lessons. The writer of the next variant reads it; the judge never does, so that it stays blind.

A comparison that ends on KEEP_BASE is kept too: a change that did not help is a lesson as much as one adopted.

`harness ab report --dir` writes the entry from the report: the figures are mechanical. Nicolas writes the lessons by hand: a lesson is a judgement. No agent writes the library in this epic.

## Acceptance Criteria

- AC-LESSONS_LIBRARY-1 : Given a report with a verdict, When `harness ab report --dir` writes it, Then `docs/optimization/` holds one entry with the base and variant commits, the story or epic, the verdict and the transcript moments the report named.
- AC-LESSONS_LIBRARY-2 : Given a lesson to add, When it is written, Then it links at least one entry whose transcript moment shows it, and a failure seen in one run out of several is not a lesson.
- AC-LESSONS_LIBRARY-3 : Given someone about to write a variant, When he opens `docs/optimization/README.md`, Then it leads him to the lessons, each lesson to its entries.
- AC-LESSONS_LIBRARY-4 : Given judgebot judging a comparison, When it tries to read the library, Then it is denied.
- AC-LESSONS_LIBRARY-5 : Given the business edge cases, When they are replayed, Then a lesson a later entry contradicts is removed, the entry kept ; an adopted variant reverted later keeps its entry with the revert commit ; an incomplete comparison gets an entry marked incomplete and supports no lesson.

## Boundaries

The library is a set of documents; the judge's fence of variant-sandbox denies it to judgebot. One CLI modified, owned by ab-report:

```
vanadium harness ab report --dir <ab dir>
    exit 0: report written, and one comparison entry added to docs/optimization/
```

## Documentation updates

- create the comparisons and the lessons in `docs/optimization/`, linked from its `README.md` — why: the library itself, read by the writer of the next variant

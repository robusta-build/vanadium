---
feature: measure-definition
infix: MEASURE_DEFINITION
status: ACTIVE
resolved: '2026-12-28'
---

# Story : What a comparison of two harness variants measures, written before any code

## Story

As Nicolas, I want the rules that decide between two harness variants written down before any code of the comparison exists, so that a cheaper but worse variant can never win and every later story measures the same thing.

## Context & goal

Today a harness change is judged after the fact by its cost per story (`docs/optimization/method.md`), on windows that mix several changes, and quality is not measured. The epic compares two variants, A the base and B the candidate, launched side by side on the same story.

This story writes the method, nothing else: variant-sandbox, parallel-runs, blind-judge and ab-report implement it and none of them redefines a measure. The method follows the structuring decisions of the epic (floor, fixes over an epic, blind judge, cost last) and harness2's discipline: no edit kept without a trajectory moment that shows its effect, downside weighs as much as upside, KEEP_BASE is a valid answer.

For a live story there is no delivered commit to use as reference: the story's AC and `R-` are both the task and the grading criteria.

The delivery that lands on the branch alternates epic by epic: one epic lands variant A, the next lands variant B, and each variant collects the fixes of the epic it delivered; the comparison is judged per epic. Ref: OQ-HARNESS_TUNING-9

## Acceptance Criteria

- AC-MEASURE_DEFINITION-1 : Given a comparison of two variants on one story, When Nicolas reads the method, Then it states the quality floor: every AC and every `R-` of the story met, as the blind judge reads them; a variant that misses one loses, and when both miss one the verdict is KEEP_BASE.
- AC-MEASURE_DEFINITION-2 : Given two variants both above the floor, When they are compared, Then the method orders the signals: first the fixes opened before the story is done, counted per epic the variant delivered and read over at least a week of work per variant, never per story; the variant whose epic collects fewer fixes is better, otherwise the two are equal; a fix whose cause the other variant's diff had anticipated counts against the variant that needed it; then cost, then wall time, and only between variants of equal quality.
- AC-MEASURE_DEFINITION-3 : Given a comparison whose verdict is ADOPT, When the method is applied, Then each retained difference is tied to a named moment of a transcript, a difference without one is not retained, and KEEP_BASE is the verdict whenever the evidence is missing.
- AC-MEASURE_DEFINITION-4 : Given the two runs of a comparison, When the method is read, Then it lists what is fixed between them (story, starting commit, boss command, model and effort, budget, judge) and states that only the plugin source differs; it lists what a run must not reach: the delivered commit of the story, the history after its starting commit, the other run's working copy and the judge's files, the story and its design staying readable.
- AC-MEASURE_DEFINITION-5 : Given the stories variant-sandbox to ab-report, When their design is written, Then each cites the method for every measure it implements, and the method is committed before their first line of code.
- AC-MEASURE_DEFINITION-6 : Given the business edge cases, When they are replayed, Then a variant cheaper by half that misses one AC loses ; a run that produced nothing, or stopped on its budget before submit, makes its variant unsafe and misses the floor ; a failure seen in one run out of several is read as noise, a failure repeated across runs as real ; a fix opened after the story is done does not count.

## Boundaries

No API touched: the story writes a method document.

## Documentation updates

- create the comparison method in `docs/optimization/comparison.md`, linked from `docs/optimization/README.md` — why: the floor, the order of the signals, what is fixed and what is out of reach, written before the code that implements them
- change `docs/optimization/method.md` §Quality guard — why: it says quality holds by reviews and fixes per window; it points to the comparison method for two variants

---
feature: task-corpus
infix: TASK_CORPUS
status: ACTIVE
dependsOn: variant-sandbox, parallel-runs
resolved: '2026-12-28'
---

# Story : Every story coded until 2027-01-03 16:00 PT is coded twice, once per variant

## Story

As Nicolas, I want each story coded from the next epic until 2027-01-03 16:00 PT run twice, once with variant A and once with variant B, so that the comparison rests on real work of a whole week rather than on replays of delivered stories.

## Context & goal

There is no corpus of delivered stories: the next epic and the stories coded until 2027-01-03 16:00 PT are the corpus, while the tokens of the week are not billed. variant-sandbox and parallel-runs come first; a story coded before they work is coded once and stays out of the corpus.

Each story yields two deliveries. One lands on the branch and goes on to collect fixes; the other stays reachable for blind-judge and for the anticipated-fix check. The variant that lands alternates by epic, not by story: every story of one epic lands A's delivery, every story of the next epic lands B's, and the judgement is made per epic. Ref: OQ-HARNESS_TUNING-9

A is the harness on the branch; B carries the change under test, the same for the whole window: the agent levels of before 2026-12-12 restored, each agent on its own model and effort instead of the session's Opus high. B may deliver slightly lower quality; it wins if the AC and the requirements are met at about a third of the tokens. A fix counts as a cost, about half a story, added to the cost of the variant that delivered.

## Acceptance Criteria

- AC-TASK_CORPUS-1 : Given a story to code in the window, When it is coded, Then `harness ab run` codes it twice from the same starting commit, once per variant, each run going to submit.
- AC-TASK_CORPUS-2 : Given the two deliveries of a story, When one lands on the branch, Then it is the delivery of the variant assigned to the story's epic, A and B alternating epic by epic, and the other is kept on a side branch, never merged, readable by the judge. Ref: OQ-HARNESS_TUNING-9
- AC-TASK_CORPUS-3 : Given the next story of the window, When its pair starts, Then its starting commit is the tip of the branch with the previous delivery landed.
- AC-TASK_CORPUS-4 : Given the corpus, When ab-report reads it a week later, Then each story has its ab dir, the variant whose delivery landed and the side branch of the other.
- AC-TASK_CORPUS-5 : Given the business edge cases, When they are replayed, Then no pair starts after 2027-01-03 16:00 PT, a pair already running ends under its budget ; a story whose pair cannot launch is coded once by the base and named out of the corpus ; a story where neither run delivers is coded by hand and named out of the corpus ; a story where only one run delivers lands that one.

## Boundaries

No API touched: the story uses `harness ab run` as parallel-runs delivers it.

## Dependencies

- Dep 1: variant-sandbox and parallel-runs, before the window closes 2027-01-03 16:00 PT.
- Dep 2: the delivery that lands follows the variant of the story's epic, alternating A and B epic by epic. Ref: OQ-HARNESS_TUNING-9

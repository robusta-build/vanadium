---
feature: review-rounds
infix: REVIEW_ROUNDS
status: SUBMITTED
statusDate: '2026-12-29'
commit: 'ae73c81'
resolved: '2026-12-29'
---

# Story : How many problems reviewbot raises at each round

## Story

As Nicolas, I want the cost analytics to count the objections reviewbot raises at each round of a review, so that I see what the reviews find, and whether the later rounds are worth their cost.

## Context & goal

The measure of `docs/optimization` counted the Reviews and the refused ones, not the problems they find nor the round they come out at. It now reads the Reviews and their prompts from the transcripts, chains them into rounds per story, and counts the objections; it recognises a Vanadium agent by its bare name after any plugin prefix. The transcripts are deleted after 30 days, so the baseline and the windows were measured and saved before 2026-12-31.

## What is counted

- Round: a Review launched without replies is round 1 of a review of the story; each Review launched with tddman's replies is the next round of the same review. Rounds follow the story, identified by its path inside the repository, not the tddman nor the worktree that launched them.
- Raised: an objection counts once, in the round where it is `new`.
- Kept, withdrawn: what becomes of it in each following round. A withdrawn line names no judgement: it takes the one the objection had. A withdrawn objection counts as corrected or as argued away, read from tddman's reply.
- Left open: an objection tddman never answers (no evidence, or still kept after his second reply) counts apart, by judgement and grave, in the last round that holds it.
- Judgement: conformity, quality, security or performance. Grave is counted apart, on top of the judgement, with the mark of each round.
- Reviews of the older form have two judgements and no grave mark. The form is read in the Review, not deduced from its date.
- Counted apart: a hand-back that is not a Review (reviewbot blocked), and a Review whose objection lines cannot be read without ambiguity; no objection is guessed.

## Delivered

### Requirements

- R-REVIEW_ROUNDS-01: A Vanadium agent is recognised by its bare name after any plugin prefix; the baseline run gives back the saved cost columns of `data/baseline-2026-12-03/windows.csv` unchanged.
- R-REVIEW_ROUNDS-02: Each reviewbot hand-back is read with its prompt and classified as a Review of the four-judgement form, of the older form, or counted apart.
- R-REVIEW_ROUNDS-03: Reviews are chained into rounds per story key, across worktrees, from every transcript on disk.
- R-REVIEW_ROUNDS-04: Objections are counted raised, kept, corrected, argued away and left open, by judgement, with grave apart, per window and round.
- R-REVIEW_ROUNDS-05: Security, performance and grave are empty, not zero, on rows without four-judgement Reviews.
- R-REVIEW_ROUNDS-21: `measure.py` writes `reviews.csv` and the `objectionsRaised` column of windows.csv.
- R-REVIEW_ROUNDS-22: `--detail` writes the per-story CSV, outside the repository; nothing written in the repository names a story or a project.
- R-REVIEW_ROUNDS-23: `--reviews-only` writes reviews.csv without touching windows.csv nor agents.csv; `--cut` cuts uneven windows.
- R-REVIEW_ROUNDS-41: Before 2026-12-31, reviews.csv is saved in `data/baseline-2026-12-03/` (with windows.csv rewritten) and in `data/by-change/` (reviews only, cut at 2026-11-30, 2026-12-08, 2026-12-12).
- R-REVIEW_ROUNDS-42: `method.md`, `README.md` and `history.md` change per the story's Documentation updates.

### Acceptance Criteria

- AC-REVIEW_ROUNDS-1 : Given a period, When Nicolas runs the measure, Then he reads, for each round, the number of Reviews and the objections raised, kept, withdrawn (corrected or argued away) and left open, by judgement, and how many are grave ; the total raised stands next to the Reviews and the refused ones of the period.
- AC-REVIEW_ROUNDS-2 : Given a story reviewed in three rounds, the last one launched by another tddman, When the period is measured, Then its Reviews count in rounds 1, 2 and 3, and an objection raised in round 1 and kept in round 2 counts as raised once.
- AC-REVIEW_ROUNDS-3 : Given Reviews of the older form, When they are counted, Then conformity and quality have their figures, and security, performance and grave are empty, not zero ; a period that mixes both forms says on how many Reviews these three rest.
- AC-REVIEW_ROUNDS-4 : Given the baseline 2026-12-03 → 2026-12-17 and the windows of `history.md` that hold Reviews, When they are measured before 2026-12-31, Then the counts are saved in `docs/optimization/data`, those of the baseline add up to its 411 Reviews, what is counted apart included, and the cost figures already saved do not change.
- AC-REVIEW_ROUNDS-5 : Given a period, When Nicolas asks for the detail, Then he gets a plain CSV kept outside the repository, one line per window, story and round, whose sums give the saved counts again once the recordings are gone ; nothing written in the repository names a story or a project.
- AC-REVIEW_ROUNDS-6 : Given the business edge cases, When they are replayed, Then a story reviewed again from the start opens a new round 1 ; a relaunch after a hand-back that is not a Review is round 1, the hand-back counted apart ; a follow-up relaunched with the same replies after an unreadable Review sits in the same round ; a review continued in another worktree keeps its rounds ; a review begun before the period keeps its round numbers, and each Review counts in the period of its own date ; a follow-up Review whose first rounds are already deleted has an unknown round, not round 1 ; a Review launched by hand counts like the others ; a Review without objection counts as a Review with zero.
- AC-REVIEW_ROUNDS-7 : Given objections followed across rounds, When they are counted, Then an objection grave in round 1 and kept without the mark in round 2 is grave in round 1 only ; an objection answered by tddman but missing from the follow-up Review counts as kept.

## Boundaries

```likec4
specification {
  element package
  element external
  tag modified
}
model {
  nicolas = external 'Nicolas (terminal)'
  optimization = package 'docs/optimization' {
    #modified
  }
  nicolas -> optimization 'CLI'
}
```

- CLI API of package `docs/optimization` in app `vanadium` — modified

Client code: Nicolas at the terminal. The story cost-baseline of agent-cost takes the counting rule over from `method.md`, not from the script.

```
python3 measure.py <start> <end> [--step <days> | --cut <date>…] [--out <dir>] [--rows <file.csv.gz>] [--detail <file>] [--reviews-only]
    <dir>/windows.csv   one more column: objectionsRaised (baseline only)
    <dir>/reviews.csv   new, one line per window and round (round unknown included)
    --detail file       new, outside the repository, plain CSV: the same counts per window, story and round; never read back
reads:  the Claude Code transcripts of the machine, prompts of the Reviews included
```

## Decisions

- 2026-12-29 — the baseline Reviews add up to 412 (399 Reviews + 13 counted apart), not 411: one reviewbot run started 2026-12-16 23:59:27 and handed back 2026-12-17 00:00:39, and the saved agents.csv already counts 412 runs. Some windows of `by-change/` and `weekly/` differ by one for the same reason. Why: a run and its Review fall on either side of a window edge; the gap is written in §Limits of `method.md`.
- 2026-12-29 — `by-change/` and `weekly/` get reviews.csv only, through `--reviews-only`. Why: their first transcripts are deleted, and rewriting their windows.csv would change saved costs.

## Documentation updates

- changed §Cost in `docs/optimization/method.md`: a Vanadium agent is recognised by its bare name after any plugin prefix
- changed §Quality guard, §Columns of windows.csv, §Limits and §Reproduce, and created §Columns of reviews.csv, in `docs/optimization/method.md`
- changed §Where it stands and §Files in `docs/optimization/README.md`: 610 objections raised on the baseline, the new files and options
- changed §Measured windows in `docs/optimization/history.md`: objections per round next to the Reviews of each window

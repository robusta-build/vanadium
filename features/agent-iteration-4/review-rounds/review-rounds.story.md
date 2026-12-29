---
feature: review-rounds
infix: REVIEW_ROUNDS
status: ACTIVE
resolved: '2026-12-29'
---

# Story : How many problems reviewbot raises at each round

## Story

As Nicolas, I want the cost analytics to count the objections reviewbot raises at each round of a review, so that I see what the reviews find, and whether the later rounds are worth their cost.

## Context & goal

The measure of `docs/optimization` gives two figures on reviews: how many there were, and how many were refused. On the baseline, 411 Reviews and 273 refused: nothing says how many problems that makes, how serious, nor at which round they came out.

Everything needed is already recorded, and no agent writes anything more. Each Review hands back its objections one per line, and the prompt of a follow-up Review carries tddman's replies. About 500 Reviews are on disk, on some 180 stories, and all but a couple read without ambiguity. The measure recognises a Vanadium agent by its bare name after any plugin prefix: the recordings made before the rename read again, no former name is written, and the cost columns match the saved figures again. Ref: Gap-REVIEW_ROUNDS-1

The recordings do not last: Claude Code deletes them after 30 days. The first Reviews, of 2026-12-01, go around 2026-12-31, those of the baseline from 2027-01-02. The raw rows saved with the baseline hold no Review text, so the story keeps that deadline: the baseline and the windows are measured before 2026-12-31. Raising Claude Code's retention on the measuring machine and copying the Review transcripts outside the repository is left to Nicolas, outside the story. Ref: OQ-REVIEW_ROUNDS-2

## What is counted

- Round: a Review launched without replies is round 1 of a review of the story; each Review launched with tddman's replies is the next round of the same review. Rounds follow the story, identified by its path inside the repository, not the tddman nor the worktree that launched them.
- Raised: an objection counts once, in the round where it is `new`.
- Kept, withdrawn: what becomes of it in each following round. A withdrawn line names no judgement: it takes the one the objection had. A withdrawn objection counts as corrected or as argued away, read from tddman's reply.
- Left open: an objection tddman never answers (no evidence, or still kept after his second reply) counts apart, by judgement and grave, in the last round that holds it. Ref: OQ-REVIEW_ROUNDS-3
- Judgement: conformity, quality, security or performance. Grave is counted apart, on top of the judgement, with the mark of each round.
- Reviews of the older form have two judgements and no grave mark. The form is read in the Review, not deduced from its date: almost all those of 2026-12-12 still have it.
- Counted apart: a hand-back that is not a Review (reviewbot blocked), and a Review whose objection lines cannot be read without ambiguity; no objection is guessed. Ref: OQ-REVIEW_ROUNDS-4

## Acceptance Criteria

- AC-REVIEW_ROUNDS-1 : Given a period, When Nicolas runs the measure, Then he reads, for each round, the number of Reviews and the objections raised, kept, withdrawn (corrected or argued away) and left open, by judgement, and how many are grave ; the total raised stands next to the Reviews and the refused ones of the period.
- AC-REVIEW_ROUNDS-2 : Given a story reviewed in three rounds, the last one launched by another tddman, When the period is measured, Then its Reviews count in rounds 1, 2 and 3, and an objection raised in round 1 and kept in round 2 counts as raised once.
- AC-REVIEW_ROUNDS-3 : Given Reviews of the older form, When they are counted, Then conformity and quality have their figures, and security, performance and grave are empty, not zero ; a period that mixes both forms says on how many Reviews these three rest.
- AC-REVIEW_ROUNDS-4 : Given the baseline 2026-12-03 → 2026-12-17 and the windows of `history.md` that hold Reviews, When they are measured before 2026-12-31, Then the counts are saved in `docs/optimization/data`, those of the baseline add up to its 411 Reviews, what is counted apart included, and the cost figures already saved do not change.
- AC-REVIEW_ROUNDS-5 : Given a period, When Nicolas asks for the detail, Then he gets a plain CSV kept outside the repository, one line per window, story and round, whose sums give the saved counts again once the recordings are gone ; nothing written in the repository names a story or a project. Ref: OQ-REVIEW_ROUNDS-5
- AC-REVIEW_ROUNDS-6 : Given the business edge cases, When they are replayed, Then a story reviewed again from the start opens a new round 1 ; a relaunch after a hand-back that is not a Review is round 1, the hand-back counted apart ; a follow-up relaunched with the same replies after an unreadable Review sits in the same round ; a review continued in another worktree keeps its rounds ; a review begun before the period keeps its round numbers, and each Review counts in the period of its own date ; a follow-up Review whose first rounds are already deleted has an unknown round, not round 1 ; a Review launched by hand counts like the others ; a Review without objection counts as a Review with zero.
- AC-REVIEW_ROUNDS-7 : Given objections followed across rounds, When they are counted, Then an objection grave in round 1 and kept without the mark in round 2 is grave in round 1 only ; an objection answered by tddman but missing from the follow-up Review counts as kept.

## Boundaries

The names of files, options and columns are sketches, set by designman.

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
python3 measure.py <start> <end> [--step <days> | --cut <date>…] [--out <dir>] [--rows <file.csv.gz>] [--detail <file>] [--reviews-only]   (new options: --cut, --detail, --reviews-only)
    <dir>/windows.csv   one more column: objections raised
    <dir>/reviews.csv   new, one line per window and round (round unknown included): Reviews, Reviews with four judgements,
                        counted apart, raised | kept | corrected | argued away | left open by judgement, grave
    --detail file       new, outside the repository, plain CSV: the same counts per window, story and round; never read back
reads:  the Claude Code transcripts of the machine, prompts of the Reviews included
```

## Documentation updates

- change §Cost in `docs/optimization/method.md` — why: a Vanadium agent is recognised by its bare name after any plugin prefix
- change §Quality guard, §Columns of windows.csv, §Limits and §Reproduce in `docs/optimization/method.md` — why: the counting rule of rounds and objections, left open and counted apart, the new files and columns, the older form of the Reviews; §Reproduce names the command that measures the uneven windows of `by-change/` with `--cut <date>` and `--reviews-only`
- change §Where it stands and §Files in `docs/optimization/README.md` — why: objections of the baseline, the new files
- change §Measured windows in `docs/optimization/history.md` — why: objections per round next to the Reviews of each window

## Dependencies

None. The story is measured before 2026-12-31, when the first Reviews are deleted.

---
feature: review-rounds
infix: REVIEW_ROUNDS
status: IMPLEMENTED
statusDate: '2026-12-29'
commit: 'ae73c81'
sources: 'review-rounds.story.md, review-rounds.brainstorm.md, ../agent-iteration-4.epic.md'
---

# Design: objections per review round in the cost measure

Status note: validated by boss atw

## Goal

`docs/optimization/measure.py` reads reviewbot's Reviews and their prompts from the transcripts, chains them into rounds per story, and counts the objections raised, kept, withdrawn and left open per window and round. It recognises a Vanadium agent by its bare name after any plugin prefix, so the baseline reads again. Why: [story](review-rounds.story.md).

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

Client code: Nicolas at the terminal. The story cost-baseline of agent-cost reads the counting rule in `method.md`, not the script.

```
python3 measure.py <start> <end> [--step <days> | --cut <date> ...] [--out <dir>] [--rows <file.csv.gz>]
                   [--detail <file.csv>] [--reviews-only]

  --cut <date>      new, repeatable: cuts the period at each date; exclusive with --step (argparse error, exit 2)
  --detail <file>   new: plain CSV outside the repository, never read back
  --reviews-only    new: writes <dir>/reviews.csv (and --detail) only; windows.csv and agents.csv untouched,
                    no cost computed; stdout reviews.csv instead of windows.csv

  <dir>/windows.csv   one more column, after reviewsRefused: objectionsRaised
  <dir>/reviews.csv   new, one line per window and round, rounds ascending, `unknown` last
  stdout              windows.csv, or reviews.csv with --reviews-only
  exit                0 done, 2 usage
```

Columns of `reviews.csv`:

```
start, end            the window, as in windows.csv
round                 1, 2, 3 … or unknown
reviews               Reviews read in this round
reviewsFourJudgements Reviews of the four-judgement form among them
countedApart          hand-backs that are not a Review, and Reviews not readable without ambiguity
<state><Judgement>    state in raised, kept, corrected, arguedAway, leftOpen;
                      Judgement in Conformity, Quality, Security, Performance   (20 columns)
raisedGrave, keptGrave, leftOpenGrave
```

- `reviews + countedApart`, summed over the rounds of a window, equals `reviewbotRuns` of that window.
- `objectionsRaised` of windows.csv equals the sum of the `raised*` columns of the window.
- `*Security`, `*Performance` and `*Grave` are empty when `reviewsFourJudgements` is 0; otherwise they count the four-judgement Reviews only.
- `--detail` file: columns `start, end, story, round` then the columns of reviews.csv after `round`; `story` is the story key (below). Summed per window and round, it gives reviews.csv again.

Rules of the count, in the internal code of `measure.py`:

- Vanadium agent: the part of `attributionAgent` after its last `:`, when it is one of the bare names. `PLUGINS` goes, no former name is written. Decided in the story, §Context & goal.
- Review: the hand-back of a reviewbot run (as today) and its prompt, the first `user` message of its subagent transcript.
- Form: four judgement lines (`conformity`, `quality`, `security`, `performance`) is the four-judgement form; `conformity` and `quality` alone is the older form. No judgement line: not a Review, counted apart. Judgement lines of neither form, or an objection line (`- O<n> …`) outside the grammar of reviewbot's final message, or an id twice: unreadable, counted apart.
- Objection line: `- O<n> <judgement>[ grave] new|kept: …` or `- O<n> withdrawn`. Prompt lines: `Objection O<n> <judgement>[ grave]: …` and `Reply O<n>: …`.
- Story key: the story path of the prompt, relative to the `cwd` of the reviewbot run, normalised. Two worktrees of one repository give the same key; no git call, so a deleted worktree keeps its key.
- Rounds, per story key, Reviews and counted-apart hand-backs in time order, read from every transcript on disk whatever the period:
  - a prompt without `Reply` line: round 1, a new review;
  - a prompt with `Reply` lines after a counted-apart hand-back with the same `Objection`/`Reply` lines: the same round;
  - any other prompt with `Reply` lines: the round of the previous Review of the story plus 1; no previous Review on disk, or a previous round unknown: `unknown`.
- Each Review and hand-back counts in the window of its first timestamp.
- States, per objection id inside a review:
  - raised: once, in the round where its line says `new`, with that line's judgement and mark;
  - kept: a `kept` line, with that line's mark; or an id with a `Reply` in the prompt but no line in the Review, with the judgement of its `Objection` line, not grave;
  - corrected / arguedAway: a `withdrawn` line, the judgement of its `Objection` line (else of its last Review line), never grave; corrected when its `Reply` starts with `corrected:`, otherwise argued away;
  - leftOpen: a `new` or `kept` objection of a readable Review whose id has no `Reply` in the next Review of the review, or that has no next Review; counted in that round, with its judgement and that round's mark.

## Technical Constraints

- Python 3 standard library only, one script, as today.
- Transcripts are deleted after 30 days: the Reviews of 2026-12-01 go around 2026-12-31, those of the baseline from 2027-01-02. Deadline set in the story, §Context & goal.
- The transcripts of 2026-11-16 → 2026-11-29 are already deleted: rewriting windows.csv of `by-change/` or `weekly/` would change their saved costs. Those folders get reviews.csv only, through `--reviews-only`; `objectionsRaised` lands in windows.csv of the baseline alone, and `history.md` quotes the raised total from reviews.csv.
- The uneven windows of `by-change/` come from one run with a repeatable `--cut`, the command quoted in §Reproduce of `method.md`.
- Reading the Reviews ignores the period start (rounds begun earlier keep their numbers); the cost rows keep their current filter.

## Requirements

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

## Acceptance Criteria

- AC-REVIEW_ROUNDS-1 : Given a period, When Nicolas runs the measure, Then he reads, for each round, the number of Reviews and the objections raised, kept, withdrawn (corrected or argued away) and left open, by judgement, and how many are grave ; the total raised stands next to the Reviews and the refused ones of the period.
- AC-REVIEW_ROUNDS-2 : Given a story reviewed in three rounds, the last one launched by another tddman, When the period is measured, Then its Reviews count in rounds 1, 2 and 3, and an objection raised in round 1 and kept in round 2 counts as raised once.
- AC-REVIEW_ROUNDS-3 : Given Reviews of the older form, When they are counted, Then conformity and quality have their figures, and security, performance and grave are empty, not zero ; a period that mixes both forms says on how many Reviews these three rest.
- AC-REVIEW_ROUNDS-4 : Given the baseline 2026-12-03 → 2026-12-17 and the windows of `history.md` that hold Reviews, When they are measured before 2026-12-31, Then the counts are saved in `docs/optimization/data`, those of the baseline add up to its 411 Reviews, what is counted apart included, and the cost figures already saved do not change.
- AC-REVIEW_ROUNDS-5 : Given a period, When Nicolas asks for the detail, Then he gets a plain CSV kept outside the repository, one line per window, story and round, whose sums give the saved counts again once the recordings are gone ; nothing written in the repository names a story or a project. Ref: OQ-REVIEW_ROUNDS-5
- AC-REVIEW_ROUNDS-6 : Given the business edge cases, When they are replayed, Then a story reviewed again from the start opens a new round 1 ; a relaunch after a hand-back that is not a Review is round 1, the hand-back counted apart ; a follow-up relaunched with the same replies after an unreadable Review sits in the same round ; a review continued in another worktree keeps its rounds ; a review begun before the period keeps its round numbers, and each Review counts in the period of its own date ; a follow-up Review whose first rounds are already deleted has an unknown round, not round 1 ; a Review launched by hand counts like the others ; a Review without objection counts as a Review with zero.
- AC-REVIEW_ROUNDS-7 : Given objections followed across rounds, When they are counted, Then an objection grave in round 1 and kept without the mark in round 2 is grave in round 1 only ; an objection answered by tddman but missing from the follow-up Review counts as kept.

Edge cases to test:

- An agent recorded under a former plugin prefix counts as a Vanadium agent.
- A story reviewed again from the start opens a new round 1.
- A relaunch after a BLOCKED hand-back is round 1; the hand-back is counted apart in round 1.
- A follow-up with the same replies after an unreadable Review sits in the same round.
- A review continued in another worktree keeps its rounds.
- A review begun before the period keeps its round numbers; each Review counts in the window of its own date.
- A follow-up whose first rounds are deleted has round `unknown`.
- A Review launched by hand (no `Mode: atw`) counts like the others.
- A Review without objection counts as a Review with zero.
- Grave in round 1, kept unmarked in round 2: grave in round 1 only.
- Answered but missing from the follow-up Review: kept.
- An objection never answered, in the last Review of its review: left open in that round.
- An older-form Review: security, performance and grave empty; a mixed window gives `reviewsFourJudgements`.

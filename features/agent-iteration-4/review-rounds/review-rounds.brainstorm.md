---
feature: review-rounds
infix: REVIEW_ROUNDS
---

# Brainstorm : How many problems reviewbot raises at each round

Participants: bsman (autonomous)

> **Note:** All axes completed autonomously by bsman. Decisions are flagged with **Decision (autonomous):** for review.

## Acceptance Criteria challenge

Verdict per AC of the story:

- AC-REVIEW_ROUNDS-1: testable and in business language. Sufficient, except for objections that leave the exchange without a last word (unanswered by tddman), see OQ-REVIEW_ROUNDS-3.
- AC-REVIEW_ROUNDS-2: testable, a precise scenario. Sufficient.
- AC-REVIEW_ROUNDS-3: testable; "empty, not zero" is the right rule. Sufficient.
- AC-REVIEW_ROUNDS-4: testable, but not reachable with the measure as it stands: since 2026-12-27 it no longer recognises the agents recorded before the plugin rename, so it finds none of the baseline's 411 Reviews (Gap-REVIEW_ROUNDS-1). Its deadline also depends on the retention of the recordings (OQ-REVIEW_ROUNDS-2).
- AC-REVIEW_ROUNDS-5: testable (grep the repository for a story slug or a project name). Sufficient.
- AC-REVIEW_ROUNDS-6: testable, one scenario per case. Missing cases below.

Business edge cases proposed to storyman:

- Given tddman relaunches reviewbot after a hand-back that is not a Review, When the period is counted, Then the relaunch is round 1 and the first hand-back is counted apart; it opens no review.
- Given a follow-up Review relaunched with the same replies after an unreadable one, When it is counted, Then it counts in the same round as the unreadable one, not in the next.
- Given an objection marked grave in round 1 and kept without the mark in round 2, When the rounds are counted, Then it is grave in round 1 only: the gravity of each round is the mark of that round.
- Given an objection tddman does not answer (no evidence, or still kept after his second reply), When the next round is counted, Then it is neither kept nor withdrawn (see OQ-REVIEW_ROUNDS-3).
- Given an objection answered by tddman but missing from the follow-up Review, When it is counted, Then it counts as kept: the Review is at fault, not the author.
- Given a story whose review continues in another worktree of the same project, When the period is counted, Then its rounds continue: the story is identified by its path inside the repository, not by the checkout.
- Given a Review whose objection lines cannot be read without ambiguity, When it is counted, Then it is counted apart with the hand-backs that are not Reviews (OQ-REVIEW_ROUNDS-4).

---

## 1. Product Role

**Problem:** The quality guard of the cost measure says how many Reviews were refused, not what they found nor whether round 2 and 3 earn their cost.

**Decision (autonomous):** An extension of the existing measure of `docs/optimization`: counts read from the recordings already on disk. It is not a review dashboard, not a judgement on reviewbot's accuracy, and changes no agent.

**Rationale:** Everything needed is already recorded; the measure is the one place the cost and the quality guard sit side by side.

---

## 2. Target Audience

**Problem:** Who reads these counts.

**Decision (autonomous):** Nicolas at the terminal, tuning Vanadium's cost; second reader, the cost-baseline story of agent-cost, which takes the counting rule from `method.md`.

**Rationale:** A single expert user, who reads CSV and method notes; no presentation layer is needed.

---

## 3. Core Problem

**Problem:** 411 Reviews and 273 refused on the baseline say nothing about how many problems, how serious, and at which round they come out. The later rounds cost Opus tokens with no measure of their yield.

**Decision (autonomous):** Count objections raised, kept and withdrawn (corrected or argued away) per round, by judgement, grave apart.

**Rationale:** Raised per round answers "what do reviews find"; withdrawn-by-correction per later round answers "are they worth their cost".

---

## 4. Unique Value Proposition

**Options considered:**
- Ask reviewbot or tddman to log their counts: exact, but only for future Reviews, and adds output to every run.
- Read the recordings already on disk: covers the past, no agent change, at the price of a deadline.

**Decision (autonomous):** Read the recordings, as the story says.

**Rationale:** The past month is the only data with both Review forms and the baseline; an agent log would start from zero.

---

## 5. Functional Scope

**Decision (autonomous):**
- In: rounds and objections per window, the total raised in `windows.csv`, the older Review form, a detail file outside the repository, the saved counts of the baseline and of the windows of `history.md` that hold Reviews, the three documentation updates.
- Out: any change to reviewbot or tddman; a judgement on whether an objection was right; cost per round (the rounds are counted, not priced); fix rounds per story (still "not measured yet" in `method.md`); a graph.

**Rationale:** The story asks for counts; pricing each round needs a split of tddman's cost between rounds, a separate measure.

---

## 6. Core Features

### Feature: Rounds of a review

**Capability:** Rebuild, per story, the sequence of Reviews: round 1 without replies, then one round per follow-up, across tddman runs.

**Acceptance Criteria:** AC-REVIEW_ROUNDS-2, AC-REVIEW_ROUNDS-6 (from the story)
- Proposed to storyman: Given tddman relaunches reviewbot after a hand-back that is not a Review, When counted, Then the relaunch is round 1 and opens the only review.
- Proposed to storyman: Given a follow-up relaunched with the same replies after an unreadable one, When counted, Then both sit in the same round.
- Proposed to storyman: Given a review continued in another worktree, When counted, Then its rounds continue.

**Test Approach:** Unit tests on fixtures of hand-backs and prompts, one fixture per edge case of AC-6 and of the proposals; no real transcript in the repository.

---

### Feature: Objections per round

**Capability:** Count raised (`new`), kept, withdrawn per round, by judgement; split withdrawn into corrected (tddman's reply opens on `corrected:`) and argued away; grave apart, per the mark of each round.

**Acceptance Criteria:** AC-REVIEW_ROUNDS-1, AC-REVIEW_ROUNDS-2, AC-REVIEW_ROUNDS-3
- Proposed to storyman: Given an objection grave in round 1 and not in round 2, Then it is grave in round 1 only.
- Proposed to storyman: Given an objection tddman does not answer, Then it is neither kept nor withdrawn (OQ-REVIEW_ROUNDS-3).
- Proposed to storyman: Given an objection answered but missing from the follow-up Review, Then it counts as kept.

**Test Approach:** Unit tests on the parsing of both Review forms and of the reply prompt; one test that a withdrawn line takes the judgement of its objection.

---

### Feature: Saved counts and detail file

**Capability:** Write `reviews.csv` per window and round, one more column in `windows.csv`, and on request a detail file outside the repository per story and round.

**Acceptance Criteria:** AC-REVIEW_ROUNDS-4, AC-REVIEW_ROUNDS-5

**Test Approach:** One run on the baseline: Reviews plus hand-backs apart equal 411, the cost columns equal the saved ones (diff of `windows.csv` on the old columns); a grep of `data/` for story slugs and project names returns nothing; the sum of the detail file per window and round equals `reviews.csv`.

---

## 7. Critical Edge Cases

**Problem:** The story's AC-6 covers resets, periods, deleted first rounds, hand launches, empty Reviews and blocked hand-backs. The edge cases it misses are listed in the Acceptance Criteria challenge above.

**Decision (autonomous):** Propose the seven cases to storyman; the one that changes what the feature delivers (unanswered objections) is OQ-REVIEW_ROUNDS-3.

**Rationale:** Each comes from the tddman loop as written in `agents/tddman.md`: relaunch after an unreadable answer, two-reply limit, objections without evidence, re-judged gravity.

---

## 8. Non-Functional Constraints

**Decision (autonomous):**
- Confidentiality: nothing in the repository names a story or a project; the detail file follows the rule of `--rows`, outside the repository.
- Cost: the measure stays one pass over the transcripts; Review prompts are already in the subagent files it reads.
- Reproducibility: once the recordings are gone, the detail file is the only source; its sums must rebuild `reviews.csv`.

**Rationale:** The same constraints as the existing raw rows, nothing new.

---

## 9. External Dependencies

**Decision (autonomous):** Claude Code transcripts (format of `attributionAgent`, `SubagentHandback`, the subagent prompt) and their retention (`cleanupPeriodDays`, 30 days); git, already read for submitted stories.

**Rationale:** Both are already dependencies of the measure; the retention becomes the binding one (OQ-REVIEW_ROUNDS-2).

---

## 10. Major Risks

- Deadline: today is 2026-12-29; the Reviews of 2026-12-01 go around 2026-12-31, the baseline from 2027-01-02. A design and a code cycle may not fit. OQ-REVIEW_ROUNDS-2 removes the deadline.
- Agent names: the purge of 2026-12-27 left the measure blind to every agent recorded before the rename, the whole baseline included (Gap-REVIEW_ROUNDS-1). The cost columns are hit too, not only the Reviews.
- Reply forms: tddman's reply wording may differ before some date; a reply not opening on `corrected:` counts as argued away, which may overstate argued away on old Reviews. Designman checks the forms present on disk.
- Ambiguous Reviews: "all but a couple"; counted apart (OQ-REVIEW_ROUNDS-4) so they never distort the rounds.

**Decision (autonomous):** Treat the deadline and the agent names first; the rest is design.

**Rationale:** Both are blockers of AC-4; the others only blur a figure.

---

## 11. Boundaries

One package changes, its CLI API. The measure also reads the Claude Code transcripts and git, unchanged read-only sources, so no definition.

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

Client code: Nicolas at the terminal. The story cost-baseline of agent-cost takes the counting rule from `method.md`, not from the script.

```
python3 measure.py <start> <end> [--step <days>] [--out <dir>] [--rows <file.csv.gz>] [--detail <file>]   (new option)
    stdout              windows.csv, as today
    <dir>/windows.csv   one more column: objections raised
    <dir>/reviews.csv   new: one line per window and round (round unknown included), Reviews, Reviews of four judgements,
                        hand-backs apart, raised | kept | corrected | argued away by judgement, grave
    --detail file       new, outside the repository: the same counts per story and round
    exit                0 done, 2 usage (argparse)
```

Names are sketches; designman sets them. The detail file is not read back by `measure.py` (OQ-REVIEW_ROUNDS-5).

---

## Open Questions & Gaps

## Moved questions

- Gap-REVIEW_ROUNDS-1 — Since the purge of former names on 2026-12-27, the measure no longer recognises the agents recorded before the rename, so it finds none of the baseline's Reviews: recognise them without writing the former name, or give up the check against the 411? → story
- OQ-REVIEW_ROUNDS-2 — Freeze the recordings today, by raising Claude Code's retention and copying the Review transcripts outside the repository, or keep the deletion deadline of 2026-12-31? → story
- OQ-REVIEW_ROUNDS-3 — An objection tddman never answers (no evidence, or still kept after his second reply): count it as left open in the round where it stops, or only as raised? → story
- OQ-REVIEW_ROUNDS-4 — A Review whose objection lines cannot be read without ambiguity: count it apart with the hand-backs that are not Reviews, or guess its objections? → story
- OQ-REVIEW_ROUNDS-5 — Rebuild the totals from the detail file with a new option of the measure, or by summing the file as it is? → story

## Next Steps

- Nicolas or boss arbitrates OQ-REVIEW_ROUNDS-2 first: it decides whether the story races 2026-12-31.
- `vanadium:storyman update review-rounds with brainstorm`: carry the edge cases and the answers into the story, and replace the stale lines (the story going before the rename, the former app name in its Boundaries) per the epic decision of 2026-12-27.
- `vanadium:designman review-rounds`: set file and column names, the parsing of both Review forms and of tddman's replies, and the identity of a story across worktrees.

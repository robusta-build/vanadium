# Method

Back to [optimization](README.md).

## Unit of work

The unit is a submitted story: what the user gets. A number of agent runs or actions is no unit: one `epicman resolve` can do the work of fifteen storyman runs.

The indicator is the cost per submitted story over a window: the cost of the window divided by the stories submitted in it. The total spent depends on how much one works; the cost per story does not.

## Cost

- Source: the Claude Code transcripts of the machine, `~/.claude/projects/*/*.jsonl` for the main sessions and `~/.claude/projects/*/*/subagents/agent-*.jsonl` for the sub-agents. Claude Code deletes them after 30 days (`cleanupPeriodDays`).
- Scope: every billed message, main session and sub-agents, of the sessions that launched at least one Vanadium agent in the window. A Vanadium agent is an `attributionAgent` whose part after the last `:` is the bare name of a Vanadium agent (`boss`, `tddman`, `codeman`, `checker`…), whatever the plugin prefix.
- A message counts once. The transcript writes it again for each content block, with the same usage: rows are deduplicated by message id. Counting lines instead overstates the cost about three times.
- A message belongs to the window of its timestamp.
- Price: the public list price per million tokens, applied to the five counters of the usage block: input, cache write 5 min, cache write 1 h, cache read, output.
  - Opus 5.5: 4, 5, 8, 0.20, 20.
  - Sonnet 5.5: 2, 2.5, 4, 0.10, 10.
  - Haiku 5.5: 0.10, 0.125, 0.20, 0.01, 0.50 (prompts under 100k tokens).
  - Fable 5.2: 8, 10, 16, 0.20, 40.
- The cost is an API-price equivalent. On a subscription it measures quota, not money.

## Submitted stories

- Source: the git history of every repository a counted session worked in (its `cwd`), all branches.
- A story is submitted on the first commit that turns the status line of its `.story.md` from a status not yet submitted (`ACTIVE`, `READY`…) to `SUBMITTED`. Both the frontmatter key `status` and the older bold marker count, and `LANDED` reads `SUBMITTED`.
- A story counts once per repository, in the window of that commit. A frontmatter migration (the old marker already said SUBMITTED) or a story created SUBMITTED does not count. An epic line without a story file, as pmf writes them, does not count.

## Quality guard

A lower cost only counts when quality holds. Per window:

- `reviewbotRuns`: reviewbot runs with a hand-back, Reviews and hand-backs counted apart. `reviewsRefused`: those with at least one `fail` judgement. `objectionsRaised`: the objections raised by these Reviews, below.
- `fixEntriesOpened`: `## FIX-` headings added to a `.fix.md`.
- `storiesReopened`: a `reopened:` or `réouverte :` line added to a story.

Fix rounds per story are not measured.

### Objections per review round

Each reviewbot run is read from its sub-agent transcript: its prompt, the first `user` message, and its hand-back. Every transcript on disk is read, whatever the period.

- Review: a hand-back with the four judgement lines (conformity, quality, security, performance), or with conformity and quality alone, the older form. The form is read in the hand-back, not deduced from its date.
- Counted apart: a hand-back without judgement line (reviewbot blocked), and a Review not readable without ambiguity: judgement lines of neither form, an objection line outside the grammar of reviewbot's final message, or an objection id twice. No objection is guessed.
- Story: the story path of the prompt, relative to the run's `cwd`. Two worktrees of one repository give the same story.
- Round, per story, in time order: a prompt without `Reply` line opens round 1 of a review. A prompt with `Reply` lines is the round after the previous Review of the story, or the same round when it follows a hand-back counted apart with the same `Objection` and `Reply` lines. Without previous Review on disk, or after a Review of round `unknown`, its round is `unknown`.
- A Review counts in the window of its first timestamp; a review begun before the window keeps its round numbers.
- Objection states, per objection id within a review, by judgement:
  - raised: once, in the round where its line says `new`;
  - kept: a `kept` line, or an objection answered in the prompt and missing from the Review;
  - corrected or argued away: a `withdrawn` line, with the judgement of the objection; corrected when tddman's reply starts with `corrected:`, argued away otherwise;
  - left open: a `new` or `kept` objection that the prompt of the next Review does not answer, or that has no next Review; counted in that round.
- Grave: counted for raised, kept and left open, with the mark of that round's line. A withdrawn objection, or one kept without a line, is not grave.

## Columns of windows.csv

- `start`, `end`: the window, local dates, `end` excluded.
- `sessions`: sessions with at least one Vanadium agent and one message in the window.
- `costUSD`, `storiesSubmitted`, `costPerStoryUSD`.
- `vanadiumAgentsUSD`, `mainUSD`, `otherAgentsUSD`: the cost split between the Vanadium agents, the main sessions and the other sub-agents (Explore, general-purpose…).
- `opusShare`: the share of the cost billed on Opus 5.5.
- `outputTokensPerStory`, `cacheWriteTokensPerStory`, `cacheReadTokensPerStory`.
- `agentRuns`: Vanadium agent runs (distinct agent ids).
- `reviewbotRuns`, `reviewsRefused`, `objectionsRaised`, `fixEntriesOpened`, `storiesReopened`: the quality guard. `objectionsRaised` is the sum of the `raised*` columns of reviews.csv for the window; the windows.csv of `weekly/` and `by-change/` have no such column.

`agents.csv` gives, per window and agent, the runs and the cost; `main` and `other` carry no run count.

## Columns of reviews.csv

One line per window and round, rounds ascending, `unknown` last.

- `start`, `end`: the window, as in windows.csv. `round`: 1, 2, 3… or `unknown`.
- `reviews`: Reviews of this round. `reviewsFourJudgements`: those of the four-judgement form.
- `countedApart`: hand-backs counted apart.
- `<state><Judgement>`: 20 columns, state in `raised`, `kept`, `corrected`, `arguedAway`, `leftOpen`, judgement in `Conformity`, `Quality`, `Security`, `Performance`.
- `raisedGrave`, `keptGrave`, `leftOpenGrave`.

The `*Security`, `*Performance` and `*Grave` columns are empty when `reviewsFourJudgements` is 0, and count the four-judgement Reviews only otherwise.

## Limits

- A story's work spreads over several windows: a story designed one week and submitted the next is paid in the first and counted in the second. Windows shorter than a week, or with few stories, are noisy.
- Stories differ in size. An epic of heavy stories raises the cost per story with no change to Vanadium. Compare windows of several projects, or the same project across windows.
- A main session that launched a Vanadium agent counts whole, including its unrelated exchanges.
- A cost row keeps its `cwd`. A deleted worktree breaks the link to its repository: per-project figures are then incomplete, while the global figures are not.
- Rounds are chained from the transcripts on disk. Once the first Reviews of a review are deleted, its later Reviews have round `unknown`: a measure run after the deletion does not give the saved reviews.csv again.
- Security, performance and grave rest on the four-judgement Reviews only: 64 of the 399 Reviews of the baseline.
- reviews.csv counts a run in the window of its first timestamp, and may differ by one from the saved `reviewbotRuns` at a window edge. The baseline gives 412 (399 Reviews, 13 counted apart) against 411: one reviewbot run started on 2026-12-16 at 23:59:27 and handed back on 2026-12-17 at 00:00:39; `agents.csv` counts 412 reviewbot runs. Some windows of `by-change/` and `weekly/` show the same gap of one.

## Reproduce

```
python3 docs/optimization/measure.py 2026-11-16 2026-12-17 --step 7 --out docs/optimization/data/weekly
python3 docs/optimization/measure.py 2026-12-03 2026-12-17 --out docs/optimization/data/baseline-2026-12-03
```

The reviews.csv of `weekly/` and `by-change/` come from `--reviews-only`, which writes reviews.csv alone and leaves windows.csv and agents.csv untouched. `--cut <date>`, repeatable and exclusive with `--step`, cuts the uneven windows of `by-change/`:

```
python3 docs/optimization/measure.py 2026-11-16 2026-12-17 --step 7 --reviews-only --out docs/optimization/data/weekly
python3 docs/optimization/measure.py 2026-11-16 2026-12-17 --cut 2026-11-30 --cut 2026-12-08 --cut 2026-12-12 --reviews-only --out docs/optimization/data/by-change
```

Two options write files kept outside the repository, because they name the projects:

- `--rows <file.csv.gz>`: one line per billed message, the raw data. The rows from 2026-11-16 to 2026-12-16 are saved outside the repository on the measuring machine.
- `--detail <file.csv>`: the counts of reviews.csv per window, story and round. Summed per window and round, they give reviews.csv again. The measure never reads it back.

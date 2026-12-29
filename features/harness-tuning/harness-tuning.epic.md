---
epic: harness-tuning
infix: HARNESS_TUNING
version: MVP
dependsOn: vanadium-rename, vanadium-folder, simplified-ddd
module: plugin
---

# Epic : Compare two harness variants on the same task, keep what the evidence supports

## Feature Statement

As Nicolas, I want to replay the same task with two variants of Vanadium's harness (agents, skills, routine, hooks, Go executable), launched side by side, and to keep a change only when the evidence supports it, so that the harness improves without trading quality for cost.

## Context

Today a change of the harness is judged by its cost per story after the fact (`docs/optimization/`, `measure.py` over the transcripts), on windows that mix several changes: the cost per story tripled from 2026-12-12 and the measure does not separate the two changes behind it. Quality is not measured at all.

Predecessor: the archived epic `features/__done/harness-tuning/` (presets and replay, 2026-11). It delivered `harness replay run|report|compare` in `go/internal/harness`: a clone without remote at a git ref, a `fence.settings.json`, a `claude -p … --plugin-dir <plugin root>` command printed and launched by Nicolas, a report counting the boss's questions and stops from the stream-json transcript. This epic builds on it; it replays one variant, never two.

Method, inspired by google-research/harness2 (Propose–Probe–Compose, a persistent library of adopted harnesses and lessons). Their code is not reused: Python, OpenCode/Codex executors, no Claude Code. What they do:

- Refinement without ground truth: the composer sees no rubric or score; an edit is kept only when a specific moment of a trajectory shows its effect. A failure repeated across base runs is real, one in k is noise; one run per variant is weak evidence. Downside weighs as much as upside; a variant whose run produced nothing is unsafe; KEEP_BASE is a valid answer.
- Blind selection between artifacts: coverage, then correctness, then fidelity; length and polish are no merit.
- Separate final evaluation: an external judge with the benchmark rubric (partial = fraction of criteria passed, all-pass), read only after selection, rubric hidden from the improver. Everything fixed between variants (tasks, executor, judge, network); train/test split of the tasks; the base harness judged by the same judge. They saw a run fetch its own public rubric: the environment must block access to grading criteria.

Here the AC and the `R-` of a story are both the task and the grading criteria: the variant must read them. What it must not reach is the delivered commit of the story, the history after its starting commit, the other variant's working copy and the judge's files.

## Boundaries

Names are sketches, fixed by designman once the Open Questions are answered. Zoom: apps and modules.

```likec4
specification {
  element app
  element module
  element external
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
    description 'measure-definition, blind-judge, lessons-library'
  }
  go = module {
    #modified
    description 'variant-sandbox, parallel-runs, ab-report'
  }
  user = external 'Nicolas at a CLI'
  claudeCli = external 'Claude Code CLI'
  vanadium -> go 'CLI'
  user -> go 'CLI'
  go -> claudeCli 'CLI'
}
```

- CLI API of module `go` — modified: a comparison next to `harness replay`

Client code: Nicolas, the boss.

```
vanadium harness ab run --task <story path> --ref <commit> --a <plugin dir> --b <plugin dir> [--runs <n>] [--budget <usd>]
    exit 0: one clone and one plugin source per run, the sessions launched at the same time, one transcript each
    exit 1: refused (unknown ref, story absent at ref, plugin dir without manifest), nothing created
vanadium harness ab report --dir <ab dir>
    exit 0: report written: quality floor, quality, cost and wall time per variant, verdict KEEP_BASE | ADOPT;
            one comparison entry added to docs/optimization/
vanadium harness ab report --epic <epic slug>
    exit 0: fixes opened before done, per variant, over the stories of the epic
```

- CLI API of app `vanadium` — modified: a judge agent

```
vanadium:judgebot <ab dir>     reads the story, its design and two diffs labelled A/B; writes one verdict per criterion
```

Note:  le problème est que la taille de Vanadium est contraint par les plugins Claude. On le laisse dans le plugin en teps que judgebot, mais ça serait la première feature à éliminer


## Done

## To do

- [measure-definition](measure-definition/measure-definition.story.md) — What is compared and how: every AC and R- met, then fixes before done and per epic, written before code — ready
- [variant-sandbox](variant-sandbox/variant-sandbox.story.md) — One clone and one plugin source per variant; the other run's clone and judge files out of reach — ready
- [parallel-runs](parallel-runs/parallel-runs.story.md) — Both boss runs launched at the same time on the same task, each with its budget and transcript — ready
- [task-corpus](task-corpus/task-corpus.story.md) — The next epic and its stories coded until 2027-01-03 16:00 PT, each story run twice, once per variant — ready
- [blind-judge](blind-judge/blind-judge.story.md) — A fresh-context judge compares the two diffs labelled A/B against AC, R- and design edge cases — ready
- [ab-report](ab-report/ab-report.story.md) — Per variant: floor, quality, fixes over the epic, cost and time, each difference tied to a transcript moment, verdict — ready
- [lessons-library](lessons-library/lessons-library.story.md) — Adopted variants and evidence-backed lessons, kept in the repository, read by whoever writes the next variant — ready

## Structuring decisions

- 2026-12-27 — The scope is ambitious: a repeatable comparison of two harness variants, not a single k=1 trial. Decided by Nicolas.
- 2026-12-27 — Two boss runs, one per variant, are launched in parallel at the same time on the same task. Decided by Nicolas.
- 2026-12-27 — Each run has its own environment: its own working copy and its own plugin source, so that variants A and B really load different agents. Decided by Nicolas.
- 2026-12-27 — What is measured and how is defined before any code. Cost alone is not a criterion: a cheaper but worse variant loses. Decided by Nicolas.
- 2026-12-27 — harness2 inspires the method; none of its code is reused. Why: Python, OpenCode/Codex executors, no Claude Code. Decided by Nicolas.
- 2026-12-27 — The epic keeps the slug `harness-tuning`, shared with the archived epic of 2026-11; the infixes differ (`HARNESS_TUNING`, the archived one `HARNESSTUNING`). A future `dependsOn: harness-tuning` matches both, the archived one satisfied. Decided by Nicolas. Ref: Gap-HARNESS_TUNING-1
- 2026-12-27 — Quality floor: every AC and every `R-` of the story met; a variant that misses one loses. Above the floor, the signal is the number of fixes opened before the story is done, read over a whole epic and at least a week of work per variant, never per story: a fix depends mostly on how often the feature is used, not on how well it is coded. A fix whose cause the other variant's diff had anticipated counts against the variant that needed it. Cost and wall time only separate variants of equal quality. Decided by Nicolas. Ref: OQ-HARNESS_TUNING-2
- 2026-12-27 — A blind judge in a fresh context compares the two diffs labelled A/B, labels shuffled per comparison, against the AC, the `R-` and the edge cases of the design; on a story coded live there is no delivered commit to give as reference. The statistical number of fixes per variant over the epic completes its verdict. Cost and time come from the transcripts, as `docs/optimization/measure.py` reads them. Decided by Nicolas. Ref: OQ-HARNESS_TUNING-3
- 2026-12-27 — Cost is no constraint on the number of runs: the tokens of the week are not billed, and the weeks before the Vanadium release are the moment to find improvements. Every retained difference is still tied to a named moment of the transcripts. Decided by Nicolas. Ref: OQ-HARNESS_TUNING-4
- 2026-12-27 — Each run gets its own clone at the starting commit, without remote and without the later history, and its own plugin checkout loaded with `claude --plugin-dir <variant dir>` under a separate Claude Code configuration directory where the installed plugin is absent, login included, verified first in variant-sandbox. The fence denies the other run's clone and the judge's files; the story and its design stay readable. Decided by Nicolas. Ref: OQ-HARNESS_TUNING-5
- 2026-12-27 — No corpus of delivered stories: the next epic and the stories coded until 2027-01-03 16:00 PT are each coded twice, once per variant, while the tokens are free. variant-sandbox and parallel-runs come before that window closes. Decided by Nicolas. Ref: OQ-HARNESS_TUNING-6
- 2026-12-27 — Adopted variants and lessons live in `docs/optimization/`, next to the cost history: one entry per comparison (variant commit, verdict, transcript moments) and one list of lessons, read by whoever writes the next variant, never by the judge. Decided by Nicolas. Ref: OQ-HARNESS_TUNING-7
- 2026-12-27 — `harness ab run` launches both boss sessions itself, at the same time, each capped by `--max-budget-usd`; for this command only, it lifts the rule of the archived epic that the harness never runs `claude`. Decided by Nicolas. Ref: OQ-HARNESS_TUNING-8
- 2026-12-28 — The delivery that lands on the branch and collects fixes alternates per epic, not per story: every story of one epic lands A's delivery, every story of the next epic lands B's, and the judgement is made per epic. The other delivery of each story stays on a side branch for the blind judge and the anticipated-fix check. Decided by Nicolas. Ref: OQ-HARNESS_TUNING-9
- 2026-12-28 — `harness ab report --dir` writes the comparison entry of the library in `docs/optimization/`: the figures are mechanical. Nicolas writes the lessons by hand; no agent writes the library in this epic. Decided by Nicolas. Ref: OQ-LESSONS_LIBRARY-1
- 2026-12-29 — The Simplified DDD workstream comes before this epic: harness-tuning waits for the epics vanadium-folder and simplified-ddd. Decided by Nicolas.

## Open Questions & Gaps

- OQ-HARNESS_TUNING-10: Waiting for vanadium-folder and simplified-ddd, do we drop the 2027-01-03 16:00 PT deadline and double-run window, or keep it?
- Proposition: Drop the date: variant-sandbox and parallel-runs come first once simplified-ddd is done, and the double-run window opens then, for a length Nicolas sets with the token budget of that time.
- Rationale: The two waited epics will most likely not be delivered before 2027-01-03, and the free tokens that justified the date end with it.
- Rloq: true
- Answer:

## Out of scope

- The code of google-research/harness2.

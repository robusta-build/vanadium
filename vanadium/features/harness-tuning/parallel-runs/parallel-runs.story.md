---
feature: parallel-runs
infix: PARALLEL_RUNS
status: ACTIVE
resolved: '2026-12-28'
dependsOn: variant-sandbox
---

# Story : Both boss runs launched at the same time on the same task

## Story

As Nicolas, I want `harness ab run` to launch the boss of both variants at the same time on the same story, each capped by its budget and with its own transcript, so that a comparison costs the wall time of one run and both runs meet the same conditions.

## Context & goal

variant-sandbox prepares the two runs and prints their commands. This story makes the command launch them: both `claude -p` sessions start together, each capped by `--max-budget-usd`, and the command returns when both have ended. The archived epic ruled that the harness never runs `claude`; the epic lifts that rule for this command only, `replay run` keeps launching nothing.

Both runs get the same boss command on the same story, from the same starting commit, with the same model and effort: only the plugin source differs (measure-definition). The ab dir keeps what blind-judge and ab-report read afterwards; task-corpus uses it for every story coded until 2027-01-03 16:00 PT, so this story is ready before.

## Acceptance Criteria

- AC-PARALLEL_RUNS-1 : Given two prepared runs, When Nicolas runs `harness ab run`, Then both sessions start at the same time with the same boss command, model and effort, and the command returns once both have ended.
- AC-PARALLEL_RUNS-2 : Given a budget, When a run reaches it, Then that run alone stops, its end is recorded as budget reached, and the other goes on.
- AC-PARALLEL_RUNS-3 : Given a finished comparison, When Nicolas opens its ab dir, Then he finds one transcript per run labelled by variant, and for each run its plugin commit, budget, start, end and outcome, kept after a reboot.
- AC-PARALLEL_RUNS-4 : Given `--runs <n>`, When the command runs, Then it produces n pairs one after another, each pair with its own clones and both runs of a pair launched together.
- AC-PARALLEL_RUNS-5 : Given the business edge cases, When they are replayed, Then a run that crashes or ends without delivery leaves the other running, the pair marked incomplete ; Nicolas interrupting the command stops both runs and keeps their transcripts ; neither run pushes nor writes into Nicolas's working copy ; `harness replay run` still launches nothing.

## Boundaries

```likec4
specification {
  element module
  element external
  tag modified
}
model {
  go = module {
    #modified
  }
  user = external 'Nicolas at a CLI'
  claudeCli = external 'Claude Code CLI'
  user -> go 'CLI'
  go -> claudeCli 'CLI'
}
```

- CLI API of module `go` — modified: `harness ab run` launches the runs it prepares

Client code: Nicolas, the boss.

```
vanadium harness ab run --task <story path> --ref <commit> --a <plugin dir> --b <plugin dir> [--runs <n>] [--budget <usd>]
    exit 0: the sessions launched at the same time, one transcript each, the ab dir printed
    exit 1: refused (unknown ref, story absent at ref, plugin dir without manifest), nothing created
```

## Documentation updates

- change the `harness ab run` entry of `go/internal/harness/README.md` — why: it launches both sessions, budget per run, outcome per run in the ab dir
- change the rule "the harness never runs `claude`" wherever `go/internal/harness/README.md` or `harness.archi.md` states it — why: lifted for `harness ab run` only

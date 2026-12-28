---
feature: variant-sandbox
infix: VARIANT_SANDBOX
status: ACTIVE
resolved: '2026-12-28'
dependsOn: measure-definition
---

# Story : One clone and one plugin source per variant, each run out of reach of the other

## Story

As Nicolas, I want each run of a comparison prepared in its own clone at the story's starting commit, with its own plugin source and its own Claude Code configuration, so that variants A and B really load different agents and neither can read the other run, the judge or the answer.

## Context & goal

The archived epic delivered `harness replay run`: a clone without remote at a git ref, a `fence.settings.json`, a printed `claude -p … --plugin-dir` command. It prepares one run. This story prepares two, one per variant, behind `vanadium harness ab run`; parallel-runs then makes the same command launch them.

`--plugin-dir` alone is not enough: the plugin installed on the machine would load too and mix the variants. Each run gets a separate Claude Code configuration directory where the installed plugin is absent, login included. That directory carries a copy of Nicolas's global `CLAUDE.md`, rules and settings, identical for A and B, so the runs measure sessions like his daily ones. Accepted limit: a future user without those settings, the UL among them, may not see the same gap. That login is the first thing verified: without it nothing else of the epic runs, and the window of task-corpus closes 2027-01-03 16:00 PT.

The story and its design stay readable in the clone: they are the task. What a run must not reach is listed by measure-definition.

## Acceptance Criteria

- AC-VARIANT_SANDBOX-1 : Given a prepared run, When a short session starts in it, Then it is logged in with no prompt and lists the agents of its own plugin source only, never those of the installed plugin.
- AC-VARIANT_SANDBOX-2 : Given a story, a starting commit and two plugin sources, When Nicolas runs `harness ab run`, Then he gets two clones at that commit, without remote and without any later commit, each tied to its plugin source, and the two commands that would launch them.
- AC-VARIANT_SANDBOX-3 : Given a running session of variant A, When it tries to read the clone of B, the judge's files or the delivered commit of the story, Then it is denied or finds nothing, while the story and its design open normally.
- AC-VARIANT_SANDBOX-4 : Given an unknown ref, a story absent at that ref, or a plugin source without manifest, When Nicolas runs `harness ab run`, Then it is refused with the reason and nothing is created.
- AC-VARIANT_SANDBOX-5 : Given the business edge cases, When they are replayed, Then the delivered commit stays out of reach through tags, reflog and packed objects too ; a plugin source with uncommitted changes is refused, a variant being identified by its commit ; the same plugin source given for A and B is accepted, both runs then measuring the noise of the comparison.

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

- CLI API of module `go` — modified: `harness ab run` prepares the two runs; names fixed by designman

```
vanadium harness ab run --task <story path> --ref <commit> --a <plugin dir> --b <plugin dir> [--runs <n>] [--budget <usd>]
    exit 0: one clone, one plugin source and one configuration directory per run (global instructions and settings copied, installed plugins left out); prints the ab dir and one launch command per run
    exit 1: refused (unknown ref, story absent at ref, plugin dir without manifest or with uncommitted changes), nothing created
```

## Documentation updates

- change §Replay of `go/internal/harness/README.md`, or add a §Comparison next to it — why: `harness ab run`, its ab dir, its refusals and what each run cannot reach

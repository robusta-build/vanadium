---
feature: blind-judge
infix: BLIND_JUDGE
status: ACTIVE
dependsOn: parallel-runs
resolved: '2026-12-28'
---

# Story : A fresh-context judge compares two diffs labelled A and B

## Story

As Nicolas, I want a judge in a fresh context to compare the two diffs of a story, labelled A and B at random, against its AC, its `R-` and the edge cases of its design, so that the quality floor is read without knowing which variant wrote what.

## Context & goal

On a live story there is no delivered commit to use as reference: the judge reads the story, its design and the two diffs, nothing else. It gives one verdict per criterion and per side, then a preference that follows harness2's order: coverage, then correctness, then fidelity; length and polish are no merit. The number of fixes per variant over the epic completes its verdict in ab-report.

A criterion the diff alone cannot show met or missed is written undecided: it stays out of the floor for both variants, and the verdict names it and counts the undecided criteria, so that a growing share of them shows in ab-report.

The delivery that lands alternates per epic, not per story: one epic lands A, the next lands B, and the verdicts are read per epic. The other delivery of each story stays on a side branch for the judge and the anticipated-fix check. Ref: OQ-HARNESS_TUNING-9

The labels are shuffled per comparison, and the mapping stays out of the judge's reach. The judge never reads the transcripts, the costs, the plugin sources or the lessons library.

The judge is an agent of the plugin, `vanadium:judgebot`. The plugin's size is bounded by Claude Code's limits: judgebot is the first feature to leave the plugin if room runs out.

## Acceptance Criteria

- AC-BLIND_JUDGE-1 : Given an ab dir with two deliveries, When judgebot runs, Then it writes, for each AC, each `R-` and each edge case of the design, a verdict met, missed or undecided for A and for B, each met or missed citing the part of the diff that shows it, and the count of undecided criteria.
- AC-BLIND_JUDGE-2 : Given a comparison, When the judge reads it, Then the labels A and B are drawn at random for this comparison, and nothing it can read names the variant, the plugin source, the cost or the transcript.
- AC-BLIND_JUDGE-3 : Given the verdicts, When the judge states its preference, Then it orders coverage, then correctness, then fidelity, gives no weight to length or polish, and may answer equal.
- AC-BLIND_JUDGE-4 : Given a fix opened on a delivered story, When the judge is asked about it, Then it says whether the other variant's diff, kept on its side branch, had anticipated the cause, citing that diff.
- AC-BLIND_JUDGE-5 : Given the business edge cases, When they are replayed, Then an empty diff misses every criterion ; two identical diffs are judged equal ; the same pair judged again with labels swapped gives the same verdicts, otherwise the comparison is flagged as unstable.

## Boundaries

```likec4
specification {
  element app
  element module
  tag modified
}
model {
  vanadium = app 'Vanadium' {
    #modified
  }
  go = module {
    #modified
  }
  vanadium -> go 'CLI'
}
```

- CLI API of app `vanadium` — modified: a judge agent

Client code: Nicolas, the boss.

```
vanadium:judgebot <ab dir>     reads the story, its design and two diffs labelled A/B; writes one verdict per criterion and side, then a preference
```

- CLI API of module `go` — modified: the ab dir holds the two diffs under shuffled labels and keeps the mapping where judgebot cannot read it; names fixed by designman

## Documentation updates

- create the entry of judgebot in the agents list of the README and `vanadium.archi.md` — why: a new agent, what it reads, what it never reads, first to leave the plugin if room runs out

## Dependencies

- The anticipated-fix check needs the other delivery of each story kept on a side branch; the landed delivery alternates per epic. Ref: OQ-HARNESS_TUNING-9

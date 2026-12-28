---
feature: ab-report
infix: AB_REPORT
status: ACTIVE
dependsOn: parallel-runs, blind-judge
resolved: '2026-12-28'
---

# Story : Per variant, floor, quality, fixes, cost and time, then a verdict

## Story

As Nicolas, I want a report per comparison and one over an epic that apply the method of measure-definition and end on KEEP_BASE or ADOPT, so that I adopt a variant on evidence and never on cost alone.

## Context & goal

`harness ab report --dir` reads one ab dir: the judge's verdicts, the two transcripts, the budgets. `harness ab report --epic` reads the stories of an epic over at least a week: the fixes opened before done, per variant. Cost and wall time come from the transcripts, counted as `docs/optimization/method.md` §Cost counts them.

The delivering variant alternates per epic: one epic lands A's deliveries, the next B's, and the fixes are judged per epic. The report reads each epic under the variant that delivered it, and compares the variants over their epics. Ref: OQ-HARNESS_TUNING-9

Every retained difference is tied to a named moment of the transcripts (measure-definition). The report proposes, per criterion that separates the variants, the turn of each transcript where the code behind it was written; Nicolas names the moment that explains it, and ADOPT is not recorded without it. The proposal is written for a human, in a form an agent can also read and fill.

## Acceptance Criteria

- AC-AB_REPORT-1 : Given an ab dir judged by judgebot, When Nicolas runs `harness ab report --dir`, Then he reads per variant the floor, the verdicts per criterion, the cost and the wall time, then the verdict KEEP_BASE or ADOPT as the method rules it.
- AC-AB_REPORT-2 : Given the transcripts of a pair, When the cost is computed, Then it follows `docs/optimization/method.md` §Cost: each message once, the list price of its model, sub-agents included.
- AC-AB_REPORT-3 : Given epics coded in pairs, each delivered by one variant in alternation, When Nicolas runs `harness ab report --epic`, Then he reads the variant that delivered the epic and the fixes opened before done on its stories, a fix the other diff had anticipated counted against the delivering variant.
- AC-AB_REPORT-4 : Given a difference between the variants that the verdict retains, When the report is written, Then it proposes, for each side, the transcript turn where the code behind it was written, and ADOPT is recorded only once Nicolas has named the moment that explains it.
- AC-AB_REPORT-5 : Given the business edge cases, When they are replayed, Then an incomplete pair is reported with KEEP_BASE and the missing side named ; a cheaper variant under the floor loses ; an epic report under a week of work, or a comparison without at least one epic delivered by each variant, says insufficient instead of a verdict ; an epic whose delivering variant is unknown is named and not counted ; a report never overwrites an earlier one. Ref: OQ-HARNESS_TUNING-9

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
  user -> go 'CLI'
}
```

- CLI API of module `go` — modified: two reports next to `harness replay report`

Client code: Nicolas, the boss.

```
vanadium harness ab report --dir <ab dir>
    exit 0: report written: quality floor, quality, cost and wall time per variant, verdict KEEP_BASE | ADOPT
vanadium harness ab report --epic <epic slug>
    exit 0: the variant that delivered the epic, fixes opened before done over its stories
```

Ref: OQ-HARNESS_TUNING-9

## Documentation updates

- change the replay section of `go/internal/harness/README.md` — why: `harness ab report --dir` and `--epic`, their verdicts and exit codes
- change `docs/optimization/README.md` — why: the A/B report sits next to the cost windows

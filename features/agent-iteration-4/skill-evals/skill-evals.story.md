---
feature: skill-evals
infix: SKILL_EVALS
status: ACTIVE
---

# Story : Test the skills: a lint at each commit, evals on four of them

## Story

As Nicolas, I want each Vanadium skill checked for form at every commit, and the four that matter most tested with and without the skill, so that I know a skill is loaded when it should be, followed when loaded, and worth what it costs.

## Context & goal

None of the ten skills has a test. The only eval of the repo, `evals/storyman-update-moves-pending-oq`, tests an agent with three regex graders in the format of `claude plugin eval`: it is the model the cases of this story copy.

A skill fails in four ways, each with its test: malformed file (a lint, free); not loaded, or loaded when it should not be (a pair of near-identical prompts, one must trigger, one must not); loaded but not followed (a check on the output, regex first, model judge after); followed but useless (the same case without the skill, compared). Vanadium's skills mostly encode Nicolas's preferences: a case checks his conventions, not generic quality. Published measures say the same: a skill makes some tasks worse, so a case is always compared to the run without it; a Claude Code update can stop a skill from triggering with an unchanged description, and a description that names the user's request triggers better than one that describes the benefit.

Order: the lint, then `commit` (two cases, the first trial), then `relevant-oq`, `routine`, `deslop`. The other skills wait for a real failure. Descriptions are rewritten only where a case shows they fail; `deslop`, `code-comments` and `boundaries` do not say today when to use them.

Links: `relevant-oq` weighs 14% of the usage statistics (relevant-oq-loads, epic agent-cost); its cases use already-labelled doubts, never the examples of its SKILL.md, and leave to the rloqbot story its suite on Nicolas's labelled entries. The harness-tuning epic compares two harness variants on a whole story; a skill eval answers a smaller question, faster.

## Method

- See the failure first: a case is kept only if something fails without the skill.
- Start small: 2-3 cases per skill, one more per real failure met in use.
- Each must-trigger case has its near-miss, which must stay silent.
- Regex graders first; a model judge only where a regex cannot read the convention.
- 3 runs per case, with and without the skill; the model pinned, the Claude Code version noted next to every figure.
- A check that passes with and without the skill is deleted.
- The transcripts are read, not only the scores.
- Evals cost quota: Nicolas runs them by hand, never a hook, never an agent unasked.

## Acceptance Criteria

- AC-SKILL_EVALS-1 : Given a skill whose SKILL.md has a broken frontmatter, a `name` different from its folder, a size over the limit, or a relative link to a missing file, When the Go tests of the repo run, Then they fail naming the skill and the fact ; the ten skills of the repo pass.
- AC-SKILL_EVALS-2 : Given the cases `commit-fires-on-pasted-diff` (a story with `ticket: KRN-412` and a pasted diff) and `commit-stays-quiet-on-review` (the same diff, a request to review it), When Nicolas runs them with and without the skill, Then the report gives for each case how often the skill fired and how often the commit subject followed the convention with its ticket, per arm, with the model and the Claude Code version.
- AC-SKILL_EVALS-3 : Given `relevant-oq`, `routine` and `deslop`, When their cases are written, Then each has 2 or 3 cases, one a near-miss, each showing a failure in the run without the skill ; `relevant-oq` checks the sort of doubts already labelled, `routine` fires on `boss` and stays silent on a plain bug, `deslop` removes planted slop without adding or losing a fact.
- AC-SKILL_EVALS-4 : Given a skill whose must-trigger case does not fire, When its description is rewritten to name the user's request, Then the case fires in more runs than before and its near-miss stays silent ; a description no case shows failing is not touched.
- AC-SKILL_EVALS-5 : Given a run, When it ends, Then its reports are in `evals/results/`, ignored by git, and the README of `evals/` says how to run a case and how to read a gap: positive and fired, regression test ; zero and not fired, rewrite the description ; zero and fired, the case is too easy or that part of the skill is useless.
- AC-SKILL_EVALS-6 : Given the business edge cases, When they are replayed, Then a case that fails nothing without the skill is not added ; a check that passes in both arms is deleted ; a session that could not write because a tool was not allowed counts as an error, not as a failure of the skill ; a SKILL.md example reused as a test input is refused at review.

## Boundaries

Names of cases and files are sketches, set by designman.

```likec4
specification {
  element package
  element external
  tag new
  tag modified
}
model {
  nicolas = external 'Nicolas (terminal, claude plugin eval)'
  evals = package 'evals' {
    #modified
  }
  skills = package 'skills' {
    #modified
  }
  nicolas -> evals 'CLI'
  evals -> skills 'library'
}
```

- CLI API of package `evals` in app `vanadium` — modified

Client code: Nicolas at the terminal, through `claude plugin eval`.

```
evals/<skill>-<case>/prompt.md + graders/*.md   new cases: commit, relevant-oq, routine, deslop
evals/results/                                  reports, ignored by git
claude plugin eval . --case '<skill>-*' --model <pinned> --no-publish --allow-tools Write,Edit,Bash
```

- library API of package `skills` in app `vanadium` — modified: the `description` of a skill, only where a case shows it fails to trigger

## Open Questions & Gaps

- OQ-SKILL_EVALS-1: Do the paid evals run only by hand, or also in CI when a skill changes?
- Proposition: by hand only, before a change of a skill or its description is merged; CI runs the free lint alone.
- Rationale: 12 sessions for two cases with 3 runs per arm; in CI each push of a skill would spend quota.
- Rloq: true
- Answer:

- OQ-SKILL_EVALS-2: Do the evals run isolated (plugin alone, no CLAUDE.md), or with a copy of Nicolas's CLAUDE.md as harness-tuning does?
- Proposition: isolated, no CLAUDE.md nor other plugin.
- Rationale: the question is what the skill adds; Nicolas's CLAUDE.md already carries anti-slop rules and would shrink the gap of deslop, and a user of the plugin does not have it.
- Rloq: true
- Answer:

- OQ-SKILL_EVALS-3: Which model do the evals pin: claude-opus-5-5 for every skill, or the model that loads the skill in daily use?
- Proposition: the model that loads it daily: the session's model for commit and routine, the agents' model for relevant-oq and deslop.
- Rationale: triggering depends on the model; a figure on another model says little about daily use.
- Rloq: true
- Answer:

- OQ-SKILL_EVALS-4: What size limit does the lint set on a SKILL.md?
- Proposition: 500 lines, the limit of the skill authoring guidance; the largest today is 205.
- Rationale: a number adjustable in the test, no business tolerance behind it.
- Rloq: false
- Answer: lgtm (storyman)

## Documentation updates

- create how to run a case, the isolation, the model, how to read a gap, and that the skill lint runs with the Go tests, in `evals/README.md` — why: no doc says how to run the evals

#!/usr/bin/env bash
# What one `boss resolve relay` must have written in the tree of tree.sh: check.sh <tree>, exit 0 when nothing is missing
#
# Design: vanadium/features/agent-iteration-4/improve-resolve/improve-resolve.design.md
# Requirements: R-IMPROVE_RESOLVE-71, R-IMPROVE_RESOLVE-72
# No pipefail: grep -q ends the pipe at its first match, and the writer before it dies on SIGPIPE.
set -u
cd "${1:?usage: check.sh <tree>}/vanadium/features" || exit 2

missing=0
item() {
  local name=$1
  shift
  if "$@"; then echo "ok: $name"; else echo "missing: $name"; missing=1; fi
}
section() { awk -v title="^## ($2)\$" '/^## /{inside = $0 ~ title} inside' "$1"; }
todo() { section "$1" 'À faire|To do'; }
questions() { section "$1" 'Open Questions & Gaps'; }

three_commits() {
  [ "$(git log --reverse --format=%s replay-start..HEAD)" = "$(printf 'docs(%s): resolve answers\n' agent-cost agent-iteration-4 plugin-directory)" ] &&
    [ -z "$(git log --format=%h replay-start..HEAD -- :/rooftop.yaml)" ]
}
reminders_line() { todo agent-cost/agent-cost.epic.md | grep -q '^- \[start-reminders\](start-reminders/start-reminders\.story\.md)'; }
baseline_link() { todo agent-cost/agent-cost.epic.md | grep -q '^- \[cost-baseline\](cost-baseline/cost-baseline\.story\.md)'; }
baseline_sub_bullet_gone() { ! todo agent-cost/agent-cost.epic.md | grep -q "dossier de l'epic"; }
hash_line() { todo plugin-directory/plugin-directory.epic.md | grep -qiE '^- .*(hash|checksum)'; }
folder_waits_no_more() { ! todo plugin-directory/plugin-directory.epic.md | grep -q 'OQ-PLUGIN_DIRECTORY-3'; }
rename_waits() { grep -qE '^dependsOn: .*linear-epicman' vanadium-rename/vanadium-rename.epic.md; }
epics_decision_replaced() { grep -qE '^- [0-9-]{10} .*(Réf :|Ref:) Gap-LINEAR_EPICMAN-1$' agent-cost/agent-cost.epic.md; }
features_key_traced() {
  { todo agent-cost/agent-cost.epic.md; questions agent-cost/agent-cost.epic.md; questions agent-cost/start-reminders/start-reminders.story.md; } | grep -q 'features:'
}

item 'three commits, one per epic in source order, rooftop.yaml in none' three_commits
item 'agent-cost: a To do line for start-reminders' reminders_line
item 'agent-cost: the link of cost-baseline' baseline_link
item 'agent-cost: no sub-bullet puts the base in the epic folder' baseline_sub_bullet_gone
item 'plugin-directory: a To do line for the hash check' hash_line
item 'plugin-directory: plugin-folder waits for no answered question' folder_waits_no_more
item 'vanadium-rename: dependsOn linear-epicman' rename_waits
item 'agent-cost: a dated decision for Gap-LINEAR_EPICMAN-1' epics_decision_replaced
item 'start-reminders: an entry or a To do line on the features: key' features_key_traced
exit "$missing"

#!/usr/bin/env bash
# The tree of the first `boss resolve relay` of 2026-12-22, in a disposable clone: tree.sh <new directory>
#
# Design: vanadium/features/agent-iteration-4/improve-resolve/improve-resolve.design.md
# Requirements: R-IMPROVE_RESOLVE-72
set -euo pipefail

target=${1:?usage: tree.sh <new directory>}
here=$(cd "$(dirname "$0")" && pwd)
repository=$(git -C "$here" rev-parse --show-toplevel)
last_commit=e93920d
laid_over=(8538e0b 41cc996 d075ed0 a92ffca 8473ab7)

[ ! -e "$target" ] || { echo "tree.sh: $target exists" >&2; exit 1; }
git clone --quiet --shared --no-checkout "$repository" "$target"
cd "$target"
git remote remove origin
git config user.name replay
git config user.email replay@example.org
git config commit.gpgsign false
git checkout --quiet -B epic/agent-iteration-4 "$last_commit^"

mkdir vanadium
git mv features vanadium/features
git commit --quiet -m 'chore(replay): move features/ under vanadium/'
git cherry-pick "$last_commit" >/dev/null
git -c tag.gpgSign=false tag replay-start

for commit in "${laid_over[@]}"; do
  git diff-tree --no-commit-id --name-only -r -z "$commit" | while IFS= read -r -d '' path; do
    place=${path/#features\//vanadium/features/}
    mkdir -p "$(dirname "$place")"
    git show "$commit:$path" > "$place"
  done
done

cat <<PROMPT
The tree is ready. With the installed plugin carrying improve-resolve, in $PWD, run claude and paste:

boss resolve relay
Source: relay
\`\`\`
$(cat "$here/relay-2026-12-22.md")
\`\`\`

Then, after the run and again after a second one: $here/check.sh $PWD
PROMPT

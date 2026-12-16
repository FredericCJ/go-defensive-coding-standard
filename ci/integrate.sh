# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

set -eu
test "$(git branch --show-current)" = main
test -z "$(git status --porcelain)"
test "$(gh pr view "$1" --json baseRefName,state,isDraft --jq '[.baseRefName,.state,.isDraft]|join(" ")')" = "main OPEN false"
head=$(gh pr view "$1" --json headRefOid --jq .headRefOid)
git fetch origin main "refs/pull/$1/head"
test "$(git rev-parse HEAD)" = "$(git rev-parse origin/main)"
git merge-base --is-ancestor HEAD "$head"
gh pr checks "$1" --required --watch
test "$head" = "$(gh pr view "$1" --json headRefOid --jq .headRefOid)"
sh ci/history.sh "$head"
git push origin "$head:refs/heads/main"
git merge --ff-only "$head"

# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0

set -eu
cd "$(git rev-parse --show-toplevel)"
export GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=gpg.ssh.allowedSignersFile GIT_CONFIG_VALUE_0="$PWD/.github/allowed_signers"
pattern='^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert)(\([a-z0-9._/-]+\))?!?: [^[:space:]].*'
if [ "${1-}" = --message ]; then
    head -1 "$2" | grep -Eq "$pattern" || { echo "Expected a Conventional Commit" >&2; exit 1; }
    exit 0
fi
test "$(git rev-parse --is-shallow-repository)" = false
for sha in $(git rev-list "${1:-HEAD}"); do
    git -c gpg.ssh.allowedSignersFile="$PWD/.github/allowed_signers" verify-commit "$sha"
    who=$(git show -s --format='%an <%ae> %cn <%ce>' "$sha")
    person='FredericCJ <frederic.ferragne@outlook.com>'
    test "$who" = "$person $person"
    git show -s --format=%s "$sha" | grep -Eq "$pattern"
    test "$(git show -s --format=%GF "$sha")" = 'SHA256:QfYK5W18EDph+1mhZP5vhZacvIpxmcel6rIZbNuE8HQ'
done

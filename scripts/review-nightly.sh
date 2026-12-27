#!/usr/bin/env bash
# Install outside the checkout so switching to a branch without fork scripts is safe.
set -euo pipefail
umask 077
repo=${1:?pass the checkout path}
shift
cd "$repo"
night=refs/heads/integration/nightly
commit=$(git rev-parse --verify "$night^{commit}")
current=$(git symbolic-ref -q HEAD || true)
changes=$(git status --porcelain)
if [[ "$current" == "$night" && -z "$changes" ]]; then
    exec /usr/bin/python3 -B scripts/watch_magpie.py "$@"
fi

# Run the registered version even when the user is editing a feature branch.
# Never stash, switch the user's branch or force removal of modified files.
base=${XDG_CACHE_HOME:-$HOME/.cache}/magpie-worktrees
mkdir -p "$base"
scratch=$(mktemp -d "$base/review-nightly.XXXXXXXX")
git worktree add --quiet --detach "$scratch" "$commit"
trap 'git worktree remove "$scratch"' EXIT
/usr/bin/python3 -B "$scratch/scripts/watch_magpie.py" "$@"

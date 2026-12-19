#!/bin/bash
set -euo pipefail

number=${1:?task number}
slug=${2:?slug}
kind=${3:-feat}

main="$(git worktree list --porcelain | sed -n '1s/^worktree //p')"
cd "$main"
name="$(basename "$main")"
tree="$(dirname "$main")/$name-$slug"
branch="$kind/$number-$slug"
task="$main/.claude/tasks/features/$number-$slug.md"

if [ -d "$tree" ]; then
    echo "tree: $tree exists"
    exit 2
fi

git fetch -q origin main
if git show-ref --verify --quiet "refs/heads/$branch"; then
    git worktree add -q "$tree" "$branch"
elif git ls-remote --exit-code --heads origin "$branch" > /dev/null 2>&1; then
    git worktree add -q --track -b "$branch" "$tree" "origin/$branch"
else
    git worktree add -q -b "$branch" "$tree" origin/main
fi
echo "tree: $tree on $branch"

(cd "$tree/web" && pnpm install --frozen-lockfile --prefer-offline > /dev/null)
echo "web/node_modules: its own, from the pnpm store"

cp "$main/.env" "$tree/.env"
echo "env: the main checkout's, no server runs here"

if [ -f "$task" ]; then
    sed -i '' -e "s/^state: .*/state: building/" -e "s|^tree: .*|tree: $tree|" -e "s|^branch: .*|branch: $branch|" "$task"
    echo "task $number: building"
fi
echo "$tree"

#!/usr/bin/env bash
set -euo pipefail

head="${1:?usage: auth-guard.sh <head tree>}"
base="$(cd "$(dirname "$0")/.." && pwd)"
module='github.com/nimling/samna-auth-middleware'
login='auth0|authboss|casbin|clerk|cognito|firebase|goth|jose|jwt|keycloak|lucia|msal|next-auth|oauth|oidc|passport|supabase'
wiring='\b(saecho|sam|sdb|smw|uptime)\.[A-Za-z_][A-Za-z0-9_]*'
fail=0

say() { echo "auth guard: $*"; fail=1; }

pin() {
    sed -nE "s#^(require[[:space:]]+)?[[:space:]]*${module}(/v[0-9]+)?[[:space:]]+(v[^[:space:]]+).*#\3#p" "$1" | head -1 | sed 's/-/~/'
}

echo "head tree read as data only"
if [ -n "$(find "$head/go.mod" "$head/cmd" "$head/internal" "$head/web/package.json" "$head/web/src" -type l 2>/dev/null)" ]; then
    say "the head tree carries a symlink where the guard reads"
fi

echo "samna-auth-middleware pin"
was="$(pin "$base/go.mod")"
now="$(pin "$head/go.mod")"
if [ -z "$now" ]; then
    say "go.mod no longer requires $module"
elif [ "$(printf '%s\n%s\n' "$was" "$now" | sort -V | head -1)" != "$was" ]; then
    say "go.mod lowers $module from ${was/\~/-} to ${now/\~/-}"
fi
if awk -v m="$module" '/^replace[[:space:]]*\(/ { block = 1; next } block && /^\)/ { block = 0 } (block || /^replace[[:space:]]/) && index($0, m) { print; found = 1 } END { exit !found }' "$head/go.mod"; then
    say "go.mod replaces $module"
fi

echo "samna-auth-middleware wiring in cmd/main.go"
if [ ! -f "$head/cmd/main.go" ]; then
    say "cmd/main.go is gone"
else
    while IFS= read -r ident; do
        if ! grep -qE "\b${ident/./\\.}\b" "$head/cmd/main.go"; then
            say "cmd/main.go no longer uses $ident"
        fi
    done < <(grep -oE "$wiring" "$base/cmd/main.go" | sort -u)
fi

echo "samna-auth-middleware imports"
while IFS= read -r file; do
    rel="${file#"$base"/}"
    if [ ! -f "$head/$rel" ] || ! grep -q "$module" "$head/$rel"; then
        say "$rel no longer imports $module"
    fi
done < <(grep -rl "$module" "$base/cmd" "$base/internal")

echo "no other login system"
if sed -n '/^require (/,/^)/p' "$head/go.mod" | grep -v indirect | grep -v "$module" | grep -Ei "$login"; then
    say "go.mod requires a login module"
fi
if grep -rhE '^\s*(_ )?"[^"]+"' "$head/cmd" "$head/internal" --include='*.go' | grep -v "$module" | grep -Ei "$login"; then
    say "a Go file imports a login package"
fi
if jq -r '(.dependencies // {}) + (.devDependencies // {}) | keys[]' "$head/web/package.json" | grep -Ei "$login"; then
    say "web/package.json carries a login package"
fi
if grep -rhoE "from ['\"][^'\"]+['\"]" "$head/web/src" --include='*.ts' --include='*.svelte' | grep -Ei "['\"]@?($login)" ; then
    say "the web imports a login package"
fi

if [ "$fail" -ne 0 ]; then
    exit 1
fi
echo "auth guard: clean"

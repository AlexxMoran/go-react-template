#!/usr/bin/env bash
# Checks `make rename` on a throwaway clone of the committed tree: every
# placeholder is gone, the names land where they should and the backend still
# builds and passes its unit tests.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
work="$(mktemp -d)"
trap 'rm -rf "$work"' EXIT

git clone --quiet "$repo" "$work/app"
cd "$work/app"

fail() { echo "rename-check: $*" >&2; exit 1; }

echo "dirty" > dirty.txt
if make rename MODULE=github.com/acme-co/my.app NAME=my-app >/dev/null 2>&1; then
  fail "rename ran on a dirty work tree"
fi
rm dirty.txt

if make rename MODULE=github.com/acme-co/my.app NAME=My_App >/dev/null 2>&1; then
  fail "rename accepted an invalid NAME"
fi

make rename MODULE=github.com/acme-co/my.app NAME=my-app

leftovers="$(git grep -nIE 'yourorg|goapp' -- ':!scripts/rename.sh' ':!scripts/rename-check.sh' || true)"
[ -z "$leftovers" ] || fail "placeholders left:"$'\n'"$leftovers"

[ "$(head -1 backend/go.mod)" = "module github.com/acme-co/my.app" ] || fail "go.mod module is $(head -1 backend/go.mod)"
grep -q '"name": "my-app-frontend"' frontend/package.json || fail "package.json name not renamed"
grep -q '^DB_NAME=my_app$' backend/.env.example || fail "DB_NAME is not my_app"
grep -qxF "IMAGE_PREFIX=ghcr.io/acme-co/my.app" backend/.env.example || fail "IMAGE_PREFIX is not ghcr.io/<owner>/<repo> of the module, where CI publishes"

(cd backend && go build ./... && go test ./... >/dev/null) || fail "backend does not build or test after rename"
echo "rename-check: ok"

#!/usr/bin/env bash
# Renames the template: the Go module path and the project name everywhere.
#   make rename MODULE=github.com/acme/billing NAME=billing
set -euo pipefail

module="${1:-}"
name="${2:-}"
usage="usage: make rename MODULE=github.com/<owner>/<repo> NAME=<project-name>"

[ -n "$module" ] && [ -n "$name" ] || { echo "$usage" >&2; exit 2; }
[[ "$name" =~ ^[a-z][a-z0-9-]*$ ]] || { echo "NAME must be lowercase letters, digits and dashes, starting with a letter" >&2; exit 2; }
[[ "$module" =~ ^[A-Za-z0-9._~/-]+$ ]] || { echo "MODULE does not look like a Go module path" >&2; exit 2; }

cd "$(dirname "$0")/.."
[ -z "$(git status --porcelain)" ] || { echo "commit or stash your changes first: rename rewrites tracked files" >&2; exit 1; }

# Database identifiers keep to underscores. Images live where the release
# workflow pushes them, ghcr.io/<owner>/<repo> in lower case, which a GitHub
# module path names; any other path keeps the placeholder to edit by hand.
db_name="${name//-/_}"
image_prefix="ghcr.io/yourorg/$name"
if [[ "$module" =~ ^github\.com/([^/]+)/([^/]+) ]]; then
  image_prefix="$(printf 'ghcr.io/%s/%s' "${BASH_REMATCH[1]}" "${BASH_REMATCH[2]}" | tr '[:upper:]' '[:lower:]')"
fi

export RENAME_MODULE="$module" RENAME_NAME="$name" RENAME_DB_NAME="$db_name" RENAME_IMAGE_PREFIX="$image_prefix"

# perl, not sed: the same invocation works with BSD and GNU tools, and \Q...\E
# keeps dots and slashes in the module path literal.
git ls-files -z -- ':!scripts/rename.sh' ':!scripts/rename-check.sh' |
  xargs -0 grep -lI --null -E 'yourorg|goapp' |
  xargs -0 perl -pi -e '
    s{\Qgithub.com/yourorg/goapp\E}{$ENV{RENAME_MODULE}}g;
    s{\Qghcr.io/yourorg/goapp\E}{$ENV{RENAME_IMAGE_PREFIX}}g;
    s{(DB_NAME\s*(?:=|\?=|:-)\s*)goapp\b}{$1$ENV{RENAME_DB_NAME}}g;
    s{("DB_NAME",\s*)"goapp"}{$1"$ENV{RENAME_DB_NAME}"}g;
    s{\bgoapp_test\b}{$ENV{RENAME_DB_NAME}_test}g;
    s{\bgoapp\b}{$ENV{RENAME_NAME}}g;
  '

(cd backend && go mod tidy)
echo "Renamed to $module ($name). Review with git diff, then commit."

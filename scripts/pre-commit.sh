#!/bin/bash

# Formats and lints the staged Go files before a commit. The git hook runs this
# through `mise run pre-commit`.
#
# Only the staged content is touched. A staged file that also has unstaged edits
# is refused, because re-staging it would silently add those edits to the commit.
# Lint reports only issues introduced since HEAD, the same ratchet CI applies
# against the merge base.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"

source "$(dirname "$0")/modules.sh"

# module_of prints the module that owns a repository-relative path. The longest
# matching directory wins, so internal/platform/testkit belongs to testkit and not
# to pkg.
module_of() {
    local file="$1" owner="" owner_dir="" name dir
    for name in $(bash "$(dirname "$0")/modules.sh" all); do
        dir="$(module_path "$name")"
        dir="${dir#./}"
        if [[ "$file" == "$dir/"* ]] && ((${#dir} > ${#owner_dir})); then
            owner="$name"
            owner_dir="$dir"
        fi
    done
    printf '%s\n' "$owner"
}

mapfile -t staged < <(git diff --cached --name-only --diff-filter=ACMR -- '*.go' 'go.mod')
if [ "${#staged[@]}" -eq 0 ]; then
    exit 0
fi

# Intersect in bash rather than passing every staged path to git, which exceeds
# the command-line length limit on Windows for large commits.
mapfile -t unstaged < <(git diff --name-only)
declare -A unstaged_set=()
for file in "${unstaged[@]}"; do
    unstaged_set["$file"]=1
done
partial=()
for file in "${staged[@]}"; do
    if [[ -n "${unstaged_set[$file]:-}" ]]; then
        partial+=("$file")
    fi
done
if [ "${#partial[@]}" -gt 0 ]; then
    echo "pre-commit: these staged files also have unstaged changes:" >&2
    printf '  %s\n' "${partial[@]}" >&2
    echo "Stage the whole file (git add <file>), or set the rest aside with 'git stash push --keep-index', and commit again." >&2
    exit 1
fi

declare -A files_by_module=()
affected=()
for file in "${staged[@]}"; do
    module="$(module_of "$file")"
    if [ -z "$module" ]; then
        continue
    fi
    if [[ -z "${files_by_module[$module]:-}" ]]; then
        affected+=("$module")
    fi
    files_by_module[$module]+="$file"$'\n'
done

if [ "${#affected[@]}" -eq 0 ]; then
    exit 0
fi

echo "pre-commit: formatting staged files"
for module in "${affected[@]}"; do
    dir="$(module_path "$module")"
    dir="${dir#./}"
    relative=()
    while IFS= read -r file; do
        if [[ "$file" == *.go ]]; then
            relative+=("${file#"$dir"/}")
        fi
    done <<<"${files_by_module[$module]}"
    # Chunked so a large commit stays under the command-line length limit.
    for ((i = 0; i < ${#relative[@]}; i += 100)); do
        ./scripts/format.sh "$module" "${relative[@]:i:100}"
    done
done

# Only the staged files are re-staged. The partial-staging check above guarantees
# that formatting did not touch anything else.
printf '%s\0' "${staged[@]}" | git add --pathspec-from-file=- --pathspec-file-nul

# A change to a shared module can break every service that imports it, so those
# services are linted as well.
lint_targets=("${affected[@]}")
for name in "${affected[@]}"; do
    case "$name" in
    pkg | testkit | contracts)
        lint_targets+=($(bash "$(dirname "$0")/modules.sh" services))
        break
        ;;
    esac
done
mapfile -t lint_targets < <(printf '%s\n' "${lint_targets[@]}" | sort -u)

echo "pre-commit: linting ${lint_targets[*]}"
for module in "${lint_targets[@]}"; do
    LINT_EXTRA_TOOLS=0 ./scripts/lint.sh "$module" --new-from-rev=HEAD
done

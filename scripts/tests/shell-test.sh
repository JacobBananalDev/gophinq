#!/usr/bin/env bash

set -euo pipefail

source_root=$(CDPATH= cd -P -- "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
temp_dir=$(mktemp -d "${TMPDIR:-/tmp}/gophinq-shell-test.XXXXXXXX")
repo="$temp_dir/repo with spaces"

cleanup() {
  rm -f -- "$repo/scripts/shell.sh" "$repo/flake.nix" "$repo/flake.lock" "$temp_dir/bin/nix"
  rmdir -- "$repo/scripts" "$repo" "$temp_dir/bin" "$temp_dir"
}
trap cleanup EXIT

mkdir -p "$repo/scripts" "$temp_dir/bin"
cp "$source_root/scripts/shell.sh" "$repo/scripts/shell.sh"
: > "$repo/flake.nix"
: > "$repo/flake.lock"

cat > "$temp_dir/bin/nix" <<'EOF'
#!/usr/bin/env bash
printf '%s\n' "$PWD" "$@"
exit 7
EOF
chmod +x "$temp_dir/bin/nix"
export PATH="$temp_dir/bin:$PATH"
unset GOPHINQ_DEV_SHELL_ROOT

output=$(bash "$repo/scripts/shell.sh" --help)
[[ $output == *'Usage:'* ]] || { printf 'Missing help output\n' >&2; exit 1; }

if bash "$repo/scripts/shell.sh" --invalid >/dev/null 2>&1; then
  printf 'Invalid argument unexpectedly succeeded\n' >&2
  exit 1
else
  status=$?
  [[ $status == 2 ]] || { printf 'Unexpected argument error: %s\n' "$status" >&2; exit 1; }
fi

output=$(GOPHINQ_DEV_SHELL_ROOT="$repo" bash "$repo/scripts/shell.sh")
[[ $output == 'Gophinq development environment is already active.' ]] ||
  { printf 'Active environment was not detected\n' >&2; exit 1; }

if output=$(cd "$temp_dir" && GOPHINQ_DEV_SHELL_ROOT=/another/repo bash "$repo/scripts/shell.sh"); then
  printf 'Nix failure unexpectedly succeeded\n' >&2
  exit 1
else
  status=$?
  [[ $status == 7 ]] || { printf 'Unexpected Nix exit status: %s\n' "$status" >&2; exit 1; }
fi
expected=$(printf '%s\n' "$repo" '--extra-experimental-features' 'nix-command flakes' \
  'develop' '--no-update-lock-file' '.')
[[ $output == "$expected" ]] || { printf 'Unexpected Nix invocation: %s\n' "$output" >&2; exit 1; }

rm -- "$repo/flake.lock"
if output=$(bash "$repo/scripts/shell.sh" 2>&1); then
  printf 'Missing lock file unexpectedly succeeded\n' >&2
  exit 1
fi
[[ $output == *'flake.nix and flake.lock are required'* ]] ||
  { printf 'Missing lock file error: %s\n' "$output" >&2; exit 1; }

printf 'Shell launcher tests passed.\n'

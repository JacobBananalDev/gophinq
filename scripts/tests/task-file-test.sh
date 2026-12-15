#!/usr/bin/env bash
set -euo pipefail

root=$(CDPATH= cd -P -- "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
temp_dir=$(mktemp -d "${TMPDIR:-/tmp}/gophinq-task-test.XXXXXXXX")
fixture_dir="$temp_dir/path with spaces\\literal"
fixture="$fixture_dir/tasks.ysh"
export TASK_FRAMEWORK="$root/scripts/lib/task-file.ysh"
real_ysh=$(command -v ysh)

cleanup() {
  rm -f -- "$fixture" "$fixture_dir/invalid.ysh" "$fixture_dir/duplicate.ysh" \
    "$fixture_dir/bad-doc.ysh" "$fixture_dir/bad-signature.ysh" \
    "$fixture_dir/shadow.ysh" "$fixture_dir/reserved.ysh" "$fixture_dir/no-errexit.ysh" \
    "$fixture_dir/out" "$fixture_dir/err" "$temp_dir/bin/ysh"
  rmdir -- "$fixture_dir" "$temp_dir/bin" "$temp_dir"
}
trap cleanup EXIT
mkdir -p "$fixture_dir" "$temp_dir/bin"

cat > "$fixture" <<'YSH'
## summary: Show forwarded arguments.
## usage: args [arguments]
## description: First description line.
##   Second description line.
## options: First option.
##   Second option.
proc args {
  echo "count=$[len(ARGV)]"
  printf 'arg=<%s>\n' @ARGV
}

## summary: A private helper.
proc _private (unused) {
  echo private-ran
}

proc undocumented {
  echo undocumented
}

## summary: Return a failure.
proc fail {
  return 37
};

## summary: Contains misleading declarations.
proc zebra {
  proc nested {
    echo nested
  }
  cat <<'END'
## summary: Fake heredoc.
proc heredoc-fake {
}
END
  var text = """
## summary: Fake string.
proc string-fake {
}
"""
}

source "$[ENV.TASK_FRAMEWORK]"
task-file "$0" @ARGV
YSH

run() { ysh "$fixture" "$@"; }
fail() { printf '%s\n' "$*" >&2; exit 1; }

output=$(run)
[[ $output == *'Available tasks:'* ]] || fail 'general help missing'
[[ $output == *'args - Show forwarded arguments.'* ]] || fail 'args missing'
[[ $output == *'fail - Return a failure.'* ]] || fail 'fail missing'
[[ $output == *'zebra - Contains misleading declarations.'* ]] || fail 'zebra missing'
[[ $output != *'nested'* && $output != *'heredoc-fake'* &&
   $output != *'string-fake'* && $output != *'_private'* &&
   $output != *'undocumented'* ]] || fail 'private, undocumented, or fake task listed'
[[ $output != *$'\033'* ]] || fail 'help contains ANSI escapes'

expected=$(printf '%s\n' 'args - Show forwarded arguments.' \
  'fail - Return a failure.' 'zebra - Contains misleading declarations.')
expected_listing=$expected
[[ $(run list-tasks) == "$expected" ]] || fail 'incorrect task listing'
[[ $(run help) == "$output" && $(run --help) == "$output" &&
   $(run -h) == "$output" ]] || fail 'general help differs'

help=$(run help args)
[[ $help == *'Usage: args [arguments]'* &&
   $help == *'First description line.'* &&
   $help == *'Second description line.'* &&
   $help == *'First option.'* && $help == *'Second option.'* ]] || fail 'task help missing annotations'
[[ $(run args --help) == "$help" && $(run args -h) == "$help" ]] || fail 'task help differs'
[[ $(run help fail) == *'Usage: fail [arguments]'* ]] || fail 'default usage missing'
[[ $(run list-tasks --help) == "$(run help list-tasks)" ]] || fail 'list-tasks help differs'

expected=$(printf '%s\n' 'count=2' 'arg=<hello world>' 'arg=<>')
[[ $(run args -- 'hello world' '') == "$expected" ]] || fail 'arguments changed'
[[ $(run args 'hello world' '') == "$expected" ]] || fail 'arguments without separator changed'
[[ $(run args -- --help) == "$(printf '%s\n' 'count=1' 'arg=<--help>')" ]] ||
  fail 'separator did not protect help argument'
[[ $(run args -- '') == "$(printf '%s\n' 'count=1' 'arg=<>')" ]] ||
  fail 'empty argument was lost'

for task in echo _private nested heredoc-fake string-fake missing; do
  if run "$task" >"$fixture_dir/out" 2>"$fixture_dir/err"; then
    fail "unexpected dispatch: $task"
  fi
  [[ ! -s "$fixture_dir/out" ]] || fail "unexpected output for $task"
done
if run help missing >"$fixture_dir/out" 2>"$fixture_dir/err"; then
  fail 'unknown task help succeeded'
fi
[[ -s "$fixture_dir/err" ]] || fail 'unknown task error missing'
[[ $(run args --help extra) == "$(printf '%s\n' 'count=2' 'arg=<--help>' 'arg=<extra>')" ]] ||
  fail 'task arguments were mistaken for help'

awk '/^source / { print "shopt --unset errexit" } { print }' "$fixture" > "$fixture_dir/no-errexit.ysh"
if ysh "$fixture_dir/no-errexit.ysh" _private >"$fixture_dir/out" 2>"$fixture_dir/err"; then
  fail 'private task succeeded with errexit disabled'
fi
[[ ! -s "$fixture_dir/out" ]] || fail 'private task executed with errexit disabled'
if ysh "$fixture_dir/no-errexit.ysh" fail >"$fixture_dir/out" 2>"$fixture_dir/err"; then
  fail 'task failure succeeded with errexit disabled'
else
  status=$?
  [[ $status == 37 ]] || fail "unexpected task status with errexit disabled: $status"
fi

if run fail >"$fixture_dir/out" 2>"$fixture_dir/err"; then
  fail 'task failure not propagated'
else
  status=$?
  [[ $status == 37 ]] || fail "unexpected task status: $status"
fi

(
  cd /
  [[ $(run list-tasks) == "$expected_listing" ]]
) || fail 'listing failed from another directory'

cat > "$fixture_dir/duplicate.ysh" <<'YSH'
## summary: First.
proc same {
  echo first
}
## summary: Second.
proc same {
  echo second
}
source "$[ENV.TASK_FRAMEWORK]"
task-file "$0" @ARGV
YSH
cat > "$fixture_dir/bad-doc.ysh" <<'YSH'
## description: Missing summary.
proc broken {
  echo broken
}
source "$[ENV.TASK_FRAMEWORK]"
task-file "$0" @ARGV
YSH
cat > "$fixture_dir/bad-signature.ysh" <<'YSH'
## summary: Unsupported signature.
proc broken (value) {
  echo "$value"
}
source "$[ENV.TASK_FRAMEWORK]"
task-file "$0" @ARGV
YSH
cat > "$fixture_dir/reserved.ysh" <<'YSH'
## summary: Reserved.
proc builtin {
  echo BODY_RAN
}
source "$[ENV.TASK_FRAMEWORK]"
task-file "$0" @ARGV
YSH
cat > "$fixture_dir/shadow.ysh" <<'YSH'
## summary: A command named type.
proc type {
  echo type-ran
}
## summary: A command named ysh.
proc ysh {
  echo ysh-ran
}
## summary: A command named awk.
proc awk {
  echo awk-ran
}
## summary: A command named runproc.
proc runproc {
  echo runproc-ran
}
source "$[ENV.TASK_FRAMEWORK]"
task-file "$0" @ARGV
YSH
[[ $(ysh "$fixture_dir/shadow.ysh" type) == 'type-ran' ]] ||
  fail 'type procedure shadowed framework dispatch'
[[ $(ysh "$fixture_dir/shadow.ysh" runproc) == 'runproc-ran' ]] ||
  fail 'runproc procedure shadowed framework dispatch'
output=$(ysh "$fixture_dir/shadow.ysh" --help)
[[ $output != *'-ran'* ]] || fail 'help executed a task body'

printf 'proc broken {\n' > "$fixture_dir/invalid.ysh"
for path in "$fixture_dir/duplicate.ysh" "$fixture_dir/bad-doc.ysh" \
  "$fixture_dir/bad-signature.ysh" "$fixture_dir/reserved.ysh" "$fixture_dir/invalid.ysh"; do
  if ysh "$path" list-tasks >"$fixture_dir/out" 2>"$fixture_dir/err"; then
    fail "invalid fixture succeeded: $path"
  fi
  [[ ! -s "$fixture_dir/out" ]] || fail "invalid fixture executed a task: $path"
done

cat > "$temp_dir/bin/ysh" <<'SH'
#!/bin/sh
if [ "$1" = --version ]; then
  if [ "${FAKE_YSH_MODE:-}" = wrong-version ]; then
    printf 'Oils 0.36.0\tmock\n'
  else
    printf 'Oils 0.37.0\tmock\n'
  fi
else
  if [ "${FAKE_YSH_MODE:-}" = unknown-node ]; then
    printf '(command.CommandList\n  children:[\n    (NewProcedure name:example)\n  ]\n)\n'
  else
    printf '(command.CommandList\n  children:[\n'
  fi
fi
SH
chmod +x "$temp_dir/bin/ysh"
if PATH="$temp_dir/bin:$PATH" "$real_ysh" "$fixture" list-tasks >"$fixture_dir/out" 2>"$fixture_dir/err"; then
  fail 'truncated syntax tree succeeded'
fi
grep -q 'incomplete YSH syntax tree' "$fixture_dir/err" || fail 'missing syntax-tree error'
if FAKE_YSH_MODE=unknown-node PATH="$temp_dir/bin:$PATH" "$real_ysh" "$fixture" list-tasks \
  >"$fixture_dir/out" 2>"$fixture_dir/err"; then
  fail 'unknown syntax-tree node succeeded'
fi
grep -q 'unsupported top-level YSH syntax-tree node' "$fixture_dir/err" ||
  fail 'missing unsupported-node error'
if FAKE_YSH_MODE=wrong-version PATH="$temp_dir/bin:$PATH" "$real_ysh" "$fixture" list-tasks \
  >"$fixture_dir/out" 2>"$fixture_dir/err"; then
  fail 'unsupported YSH version succeeded'
fi
grep -q 'YSH 0.37.0 is required' "$fixture_dir/err" || fail 'missing version error'

printf '%s\n' 'Task framework tests passed.'

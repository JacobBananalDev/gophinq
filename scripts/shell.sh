#!/usr/bin/env bash

set -euo pipefail

REPO_ROOT=$(CDPATH= cd -P -- "$(dirname "${BASH_SOURCE[0]}")"/.. && pwd)

if (( $# > 0 )); then
  if (( $# == 1 )) && [[ $1 == "-h" || $1 == "--help" ]]; then
    printf 'Usage: %s [--help]\n' "${0##*/}"
    printf 'Enter the Gophinq Nix development environment.\n'
    exit 0
  fi

  printf 'Error: unsupported arguments. Use --help for usage.\n' >&2
  exit 2
fi

if [[ ${GOPHINQ_DEV_SHELL_ROOT:-} == "$REPO_ROOT" ]]; then
  printf 'Gophinq development environment is already active.\n'
  exit 0
fi

if ! command -v nix >/dev/null 2>&1; then
  printf 'Error: Nix is not installed or not on PATH.\n' >&2
  printf 'Installation guide: https://nix.dev/install-nix\n' >&2
  exit 1
fi

if [[ ! -f $REPO_ROOT/flake.nix || ! -f $REPO_ROOT/flake.lock ]]; then
  printf 'Error: flake.nix and flake.lock are required in %s.\n' "$REPO_ROOT" >&2
  exit 1
fi

cd "$REPO_ROOT"
exec nix --extra-experimental-features 'nix-command flakes' \
  develop --no-update-lock-file .
#!/usr/bin/env bash

set -euo pipefail

if (( $# > 0 )); then
  if (( $# == 1 )) && [[ $1 == "-h" || $1 == "--help" ]]; then
    printf 'Usage: %s [--help]\n' "${0##*/}"
    printf 'Run the official Nix 2.36.1 installer after confirmation.\n'
    exit 0
  fi

  printf 'Error: unsupported arguments. Use --help for usage.\n' >&2
  exit 2
fi

if command -v nix >/dev/null 2>&1; then
  printf 'Nix is already available: '
  nix --version
  exit 0
fi

case "$(uname -s):$(uname -m)" in
  Linux:x86_64|Linux:aarch64|Darwin:arm64) ;;
  *)
    printf 'Error: the official installer does not support this platform.\n' >&2
    printf 'See https://nix.dev/install-nix for installation guidance.\n' >&2
    exit 1
    ;;
esac

if ! command -v curl >/dev/null 2>&1; then
  printf 'Error: curl is required to download the official Nix installer.\n' >&2
  exit 1
fi

if ! command -v sha256sum >/dev/null 2>&1 && ! command -v shasum >/dev/null 2>&1; then
  printf 'Error: sha256sum or shasum is required to verify the installer.\n' >&2
  exit 1
fi

if [[ ! -t 0 ]]; then
  printf 'Error: interactive confirmation is required to install Nix.\n' >&2
  exit 1
fi

printf '%s\n' \
  'The official Nix 2.36.1 installer makes system-wide changes, including creating' \
  '/nix and possibly users, services, and shell configuration. It may request' \
  'administrator authentication. See https://nix.dev/install-nix.'
printf 'Type install to continue: '
read -r answer
if [[ $answer != install ]]; then
  printf 'Installation cancelled.\n' >&2
  exit 1
fi

installer=$(mktemp "${TMPDIR:-/tmp}/gophinq-nix-installer.XXXXXXXX")
trap 'rm -f -- "$installer"' EXIT

curl --fail --silent --show-error --location --proto '=https' --tlsv1.2 \
  https://releases.nixos.org/nix/nix-2.36.1/install --output "$installer"
if command -v sha256sum >/dev/null 2>&1; then
  checksum=$(sha256sum "$installer")
else
  checksum=$(shasum -a 256 "$installer")
fi
if [[ ${checksum%% *} != 70747cfedea7aa9306e0aed7344736d95602c7c85578a2d4b5f23e9a3f1bcd36 ]]; then
  printf 'Error: the Nix installer checksum does not match.\n' >&2
  exit 1
fi
sh "$installer" --daemon

printf 'Installer finished. Open a new terminal and run: nix --version\n'

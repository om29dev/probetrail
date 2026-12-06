#!/usr/bin/env bash
set -euo pipefail

REPO_URL="https://github.com/om29dev/probetrail.git"
PREFIX="/usr/local"
USER_INSTALL=false
UNINSTALL=false

usage() {
  cat <<EOF
ProbeTrail Installer

Usage:
  ./install.sh [options]
  curl -fsSL https://raw.githubusercontent.com/om29dev/probetrail/main/install.sh | bash

Options:
  --prefix <dir>   Install prefix (default: /usr/local)
  --user           Install to ~/.local/bin (no sudo required)
  --uninstall      Uninstall probetrail
  -h, --help       Show this help message
EOF
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    --prefix)
      PREFIX="$2"
      shift 2
      ;;
    --user)
      USER_INSTALL=true
      PREFIX="${HOME}/.local"
      shift
      ;;
    --uninstall)
      UNINSTALL=true
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      echo "Unknown option: $1" >&2
      usage
      exit 1
      ;;
  esac
done

BIN_DIR="${PREFIX}/bin"
TARGET="${BIN_DIR}/probetrail"

remove_binary() {
  local path="$1"
  if [[ -f "$path" ]]; then
    if [[ -w "$(dirname "$path")" ]]; then
      rm -f "$path"
    else
      sudo rm -f "$path"
    fi
    echo "Removed ${path}"
    return 0
  fi
  return 1
}

if [[ "$UNINSTALL" == true ]]; then
  removed=false
  if remove_binary "$TARGET"; then
    removed=true
  fi
  if [[ "$USER_INSTALL" == false ]] && [[ -f "${HOME}/.local/bin/probetrail" ]]; then
    if remove_binary "${HOME}/.local/bin/probetrail"; then
      removed=true
    fi
  fi
  if [[ "$removed" == false ]]; then
    echo "probetrail is not installed in ${TARGET} or ${HOME}/.local/bin/probetrail."
  else
    echo "ProbeTrail uninstalled successfully."
  fi
  exit 0
fi

if ! command -v go >/dev/null 2>&1; then
  echo "Error: Go is required to build ProbeTrail from source." >&2
  echo "Install Go (https://go.dev/dl/) or enter the Nix shell (nix-shell) and try again." >&2
  exit 1
fi

TMP_DIR=""
cleanup() {
  if [[ -n "$TMP_DIR" && -d "$TMP_DIR" ]]; then
    rm -rf "$TMP_DIR"
  fi
}
trap cleanup EXIT

SRC_DIR=""
if [[ -f "go.mod" ]] && grep -q "github.com/om29dev/probetrail" go.mod 2>/dev/null; then
  SRC_DIR="$(pwd)"
else
  if ! command -v git >/dev/null 2>&1; then
    echo "Error: git is required when installing outside a local clone." >&2
    exit 1
  fi
  TMP_DIR="$(mktemp -d)"
  echo "Cloning ProbeTrail..."
  git clone --depth 1 "$REPO_URL" "$TMP_DIR/probetrail" >/dev/null 2>&1
  SRC_DIR="$TMP_DIR/probetrail"
fi

echo "Building ProbeTrail..."
BUILD_OUT="$(mktemp)"
trap 'rm -f "$BUILD_OUT"; cleanup' EXIT

(cd "$SRC_DIR" && go build -trimpath -ldflags="-s -w" -o "$BUILD_OUT" ./cmd/probetrail)

echo "Installing to ${TARGET}..."
if [[ -w "$BIN_DIR" ]] || ([[ ! -d "$BIN_DIR" ]] && mkdir -p "$BIN_DIR" 2>/dev/null); then
  mkdir -p "$BIN_DIR"
  install -m 0755 "$BUILD_OUT" "$TARGET"
else
  sudo mkdir -p "$BIN_DIR"
  sudo install -m 0755 "$BUILD_OUT" "$TARGET"
fi

echo "Installed: $(${TARGET} --version 2>/dev/null || echo "$TARGET")"
if [[ "$USER_INSTALL" == true ]] && [[ ":$PATH:" != *":${BIN_DIR}:"* ]]; then
  echo "Note: Add ${BIN_DIR} to your PATH:"
  echo "  export PATH=\"${BIN_DIR}:\$PATH\""
fi

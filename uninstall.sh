#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [[ -f "${SCRIPT_DIR}/install.sh" ]]; then
  exec bash "${SCRIPT_DIR}/install.sh" --uninstall "$@"
fi

REMOVED=false
for path in "/usr/local/bin/probetrail" "${HOME}/.local/bin/probetrail"; do
  if [[ -f "$path" ]]; then
    if [[ -w "$(dirname "$path")" ]]; then
      rm -f "$path"
    else
      sudo rm -f "$path"
    fi
    echo "Removed ${path}"
    REMOVED=true
  fi
done

if [[ "$REMOVED" == false ]]; then
  echo "probetrail is not installed in /usr/local/bin or ~/.local/bin."
else
  echo "ProbeTrail uninstalled successfully."
fi

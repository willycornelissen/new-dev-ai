#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SRC_DIR="$REPO_ROOT/global/plugins/egm"
DEST_PARENT="${HOME}/.gemini/config/plugins"
DEST_DIR="$DEST_PARENT/egm"

DRY_RUN=false
if [[ "${1:-}" == "--dry-run" ]]; then
  DRY_RUN=true
elif [[ -n "${1:-}" ]]; then
  echo "Uso: $0 [--dry-run]" >&2
  exit 1
fi

if [[ ! -d "$SRC_DIR" ]]; then
  echo "Erro: plugin EGM não encontrado em $SRC_DIR" >&2
  exit 1
fi

if [[ "$DRY_RUN" == "true" ]]; then
  echo "[dry-run] Copiaria '$SRC_DIR' para '$DEST_DIR'"
  exit 0
fi

mkdir -p "$DEST_PARENT"
rm -rf "$DEST_DIR"
cp -R "$SRC_DIR" "$DEST_DIR"

echo "Plugin EGM instalado globalmente em: $DEST_DIR"

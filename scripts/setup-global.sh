#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
PLUGINS_SRC_DIR="$REPO_ROOT/global/plugins"
SKILLS_SRC_DIR="$REPO_ROOT/global/skills"
DEST_BASE="${HOME}/.gemini/config"
PLUGINS_DEST_DIR="$DEST_BASE/plugins"
SKILLS_DEST_DIR="$DEST_BASE/skills"

DRY_RUN=false
if [[ "${1:-}" == "--dry-run" ]]; then
  DRY_RUN=true
elif [[ -n "${1:-}" ]]; then
  echo "Uso: $0 [--dry-run]" >&2
  exit 1
fi

if [[ ! -d "$PLUGINS_SRC_DIR/egm" ]]; then
  echo "Erro: plugin EGM não encontrado em $PLUGINS_SRC_DIR/egm" >&2
  exit 1
fi

sync_subdirs() {
  local src_parent="$1"
  local dest_parent="$2"
  local kind="$3"
  local count=0

  if [[ ! -d "$src_parent" ]]; then
    return 0
  fi

  shopt -s nullglob
  local items=("$src_parent"/*/)
  shopt -u nullglob

  if [[ ${#items[@]} -eq 0 ]]; then
    return 0
  fi

  if [[ "$DRY_RUN" != "true" ]]; then
    mkdir -p "$dest_parent"
  fi

  for item_dir in "${items[@]}"; do
    item_dir="${item_dir%/}"
    local name
    name="$(basename "$item_dir")"
    local target_dir="$dest_parent/$name"

    if [[ "$DRY_RUN" == "true" ]]; then
      echo "[dry-run] Copiaria $kind '$name' de '$item_dir' para '$target_dir'"
    else
      rm -rf "$target_dir"
      cp -R "$item_dir" "$target_dir"
      echo "$kind '$name' instalado em: $target_dir"
    fi
    count=$((count + 1))
  done

  return 0
}

shopt -s nullglob
plugin_dirs=("$PLUGINS_SRC_DIR"/*/)
shopt -u nullglob
if [[ ${#plugin_dirs[@]} -eq 0 ]]; then
  echo "Erro: nenhum plugin encontrado em $PLUGINS_SRC_DIR" >&2
  exit 1
fi

sync_subdirs "$PLUGINS_SRC_DIR" "$PLUGINS_DEST_DIR" "Plugin"
sync_subdirs "$SKILLS_SRC_DIR" "$SKILLS_DEST_DIR" "Skill global"

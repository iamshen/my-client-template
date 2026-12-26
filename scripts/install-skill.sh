#!/usr/bin/env bash
set -euo pipefail

SKILL_NAME="native-client-starter"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SKILL_SOURCE="${REPO_ROOT}/skill/${SKILL_NAME}"

DRY_RUN=0
UNINSTALL=0
FORCE=0
TARGETS=()

while [[ $# -gt 0 ]]; do
  case "$1" in
    --dry-run) DRY_RUN=1; shift ;;
    --uninstall) UNINSTALL=1; shift ;;
    --force) FORCE=1; shift ;;
    --target) TARGETS+=("$2"); shift 2 ;;
    *) echo "Unknown argument: $1" >&2; exit 1 ;;
  esac
done

if [[ ${#TARGETS[@]} -eq 0 ]]; then
  CANDIDATES=(
    "${HOME}/.agents/skills"
    "${HOME}/.claude/skills"
    "${HOME}/.codex/skills"
    "${HOME}/.workbuddy/skills"
    "${HOME}/.dsh/skills"
    "${HOME}/.gemini/config/skills"
    "${HOME}/.cursor/skills"
    "${HOME}/.codebuddy/skills"
    "${HOME}/.qwen/skills"
  )
  for dir in "${CANDIDATES[@]}"; do
    if [[ -d "${dir}" ]] || [[ "${dir}" == "${HOME}/.agents/skills" && "${UNINSTALL}" -eq 0 ]]; then
      TARGETS+=("${dir}")
    fi
  done
fi

for root in "${TARGETS[@]}"; do
  dest="${root}/${SKILL_NAME}"

  if [[ "${UNINSTALL}" -eq 1 ]]; then
    if [[ ! -e "${dest}" && ! -L "${dest}" ]]; then
      echo "[skip]    ${dest} (not installed)"
      continue
    fi
    if [[ ! -L "${dest}" && "${FORCE}" -eq 0 ]]; then
      echo "[skip]    ${dest} (not a symlink; pass --force to remove)"
      continue
    fi
    if [[ "${DRY_RUN}" -eq 1 ]]; then
      echo "[dry-run] remove ${dest}"
    else
      rm -rf "${dest}"
      echo "[removed] ${dest}"
    fi
    continue
  fi

  if [[ ! -d "${root}" ]]; then
    if [[ "${DRY_RUN}" -eq 1 ]]; then
      echo "[dry-run] mkdir -p ${root}"
    else
      mkdir -p "${root}"
    fi
  fi

  if [[ -L "${dest}" ]]; then
    current="$(readlink "${dest}")"
    if [[ "${current}" == "${SKILL_SOURCE}" ]]; then
      echo "[ok]      ${dest} -> ${SKILL_SOURCE} (already linked)"
      continue
    fi
  fi

  if [[ -e "${dest}" || -L "${dest}" ]]; then
    if [[ "${FORCE}" -eq 0 ]]; then
      echo "[skip]    ${dest} (already exists; pass --force to replace)"
      continue
    fi
    if [[ "${DRY_RUN}" -eq 0 ]]; then
      rm -rf "${dest}"
    fi
  fi

  if [[ "${DRY_RUN}" -eq 1 ]]; then
    echo "[dry-run] ln -s ${SKILL_SOURCE} ${dest}"
  else
    ln -s "${SKILL_SOURCE}" "${dest}"
    echo "[linked]  ${dest} -> ${SKILL_SOURCE}"
  fi
done

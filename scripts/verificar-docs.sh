#!/usr/bin/env bash
# Falla si un PR cambia código de un módulo sin tocar /docs (Definition of Done).
# Uso: scripts/verificar-docs.sh <ref-base> <ref-cabeza>
set -euo pipefail

base="${1:?falta la referencia base}"
cabeza="${2:?falta la referencia de cabeza}"

cambios="$(git diff --name-only "${base}...${cabeza}")"
codigo="$(printf '%s\n' "${cambios}" | grep -E '^(cmd|internal|web|db/migrations)/' | grep -Ev '_test\.go$' || true)"
docs="$(printf '%s\n' "${cambios}" | grep -E '^docs/' || true)"

if [[ -n "${codigo}" && -z "${docs}" ]]; then
  echo "ERROR: este PR cambia código sin actualizar /docs."
  echo "Agrega o actualiza la guía en docs/guias/<modulo>/<tarea>.md y el manual en docs/manuales/<modulo>.md."
  echo
  echo "Archivos de código cambiados:"
  printf '%s\n' "${codigo}"
  exit 1
fi
echo "Documentación verificada."

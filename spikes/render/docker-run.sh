#!/bin/sh
# usage: ./docker-run.sh <out-dir> <demo-file-name-in-cstrike> <core.pk3> <capture args...>
# Half-Life is mounted read-only; only <out-dir> is writable.
set -e
OUT="$1"; DEMO="$2"; CORE="$3"; shift 3
docker build -t cs16-render-spike "$(dirname "$0")"
docker run --rm --ipc=host \
  $(if [ -n "$DOCKER_GPU" ]; then echo --device /dev/dri --group-add $(stat -c %g /dev/dri/renderD128); fi) \
  -v "$HOME/.local/share/Steam/steamapps/common/Half-Life:/hl:ro" \
  -v "$OUT:/out" \
  -e DEMO="/hl/cstrike/$DEMO" -e CORE_PACK="/out/$(basename "$CORE")" \
  cs16-render-spike "$@"

#!/bin/sh
# usage: ./run-server.sh <demo.dem> <core.pk3>  (serves on :8123, read-only)
cd "$(dirname "$0")"
DEMO="$1" CORE_PACK="$2" exec node server.mjs

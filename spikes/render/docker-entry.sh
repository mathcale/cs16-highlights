#!/bin/sh
# usage (inside the container): docker-entry.sh <capture.mjs args...>
# Needs: /hl (Half-Life install, read-only), $DEMO (path in container), $CORE_PACK, /out (writable)
node server.mjs > /out/docker-server.log 2>&1 &
sleep 1
exec node capture.mjs "$@"

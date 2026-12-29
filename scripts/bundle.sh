#!/usr/bin/env bash
# Gathers the packages in bin/, a tar.gz with both programs, and their checksums in dist/.
# Run it after `make app-package` and `make build`.
set -euo pipefail

version="${VERSION:-0.0.0}"
name="cs16-highlights-$version-linux-$(go env GOARCH)"

rm -rf dist
mkdir -p "dist/$name"
cp -r bin/cs16hl-app bin/cs16hl bin/licenses LICENSE THIRD_PARTY_NOTICES.md README.md \
  scripts/install.sh build/appicon.svg build/appicon.png build/linux/dev.mathcale.cs16hl.desktop "dist/$name/"
tar -C dist -czf "dist/$name.tar.gz" "$name"
rm -r "dist/$name"
for ext in deb rpm pkg.tar.zst; do
  mv "bin/cs16hl-app.$ext" "dist/cs16hl-app-$version.$ext"
done
(cd dist && sha256sum -- * > SHA256SUMS)

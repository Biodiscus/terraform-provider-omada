#!/bin/bash
# Usage: GPG_FINGERPRINT=<fingerprint> scripts/build-release.sh <version>
# Builds one zip per platform, signs the checksums and bundles everything into dist/ for the registry.
set -euo pipefail

SCRIPTS_DIR=$(cd "$(dirname "${0}")" && pwd -P)
PROJECT_DIR=$(dirname "$SCRIPTS_DIR")
source "$SCRIPTS_DIR/env.sh"

VERSION="${1:?usage: build-release.sh <version>}"
: "${GPG_FINGERPRINT:?GPG_FINGERPRINT must be set}"

PLATFORM_ZIP_DIR="$PROJECT_DIR/dist/platforms"
CHECKSUM_FILE="${PROVIDER_NAME}_${VERSION}_SHA256SUMS"

rm -rf "$PROJECT_DIR/dist"
mkdir -p "$PLATFORM_ZIP_DIR"

for platform in $PLATFORMS; do
  os="${platform%/*}"
  arch="${platform#*/}"
  binary="${PROVIDER_NAME}_v${VERSION}"
  if [ "$os" = "windows" ]; then binary="${binary}.exe"; fi

  (cd "$PROJECT_DIR" && CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "-s -w" -o "$PLATFORM_ZIP_DIR/$binary" .)
  (cd "$PLATFORM_ZIP_DIR" && zip --quiet "${PROVIDER_NAME}_${VERSION}_${os}_${arch}.zip" "$binary" && rm "$binary")
done

cd "$PLATFORM_ZIP_DIR"
sha256sum ./*.zip | sed 's|\./||' > "$CHECKSUM_FILE"
gpg --batch --local-user "$GPG_FINGERPRINT" --detach-sign "$CHECKSUM_FILE"
zip --quiet "$PROJECT_DIR/dist/${PROVIDER_NAME}-${VERSION}.zip" ./*
gpg --armor --export "$GPG_FINGERPRINT" > "$PROJECT_DIR/dist/gpg.public"

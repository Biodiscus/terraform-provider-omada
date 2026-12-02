#!/bin/bash
# Usage: REGISTRY_URL=<registry url> SOURCE_URL=<repository url> GPG_FINGERPRINT=<fingerprint> scripts/upload-release.sh <version>
# Bundles the GoReleaser output in dist/ and uploads it to the private registry.
set -euo pipefail

SCRIPTS_DIR=$(cd "$(dirname "${0}")" && pwd -P)
PROJECT_DIR=$(dirname "$SCRIPTS_DIR")
source "$SCRIPTS_DIR/env.sh"

VERSION="${1:?usage: upload-release.sh <version>}"
: "${SOURCE_URL:?SOURCE_URL must be set}"
: "${REGISTRY_URL:?REGISTRY_URL must be set}"
: "${GPG_FINGERPRINT:?GPG_FINGERPRINT must be set}"

DIST_DIR="${PROJECT_DIR}/dist"
CHECKSUM_FILE="${PROVIDER_NAME}_${VERSION}_SHA256SUMS"

gpg --armor --export "$GPG_FINGERPRINT" > "${DIST_DIR}/gpg.public"
(cd "$DIST_DIR" && zip --quiet "${PROVIDER_NAME}-${VERSION}.zip" "${PROVIDER_NAME}_${VERSION}_"*.zip "$CHECKSUM_FILE" "${CHECKSUM_FILE}.sig")

curl --fail-with-body --location \
  "${REGISTRY_URL}/v1/providers/${REGISTRY_NAMESPACE}/${PROVIDER_TYPE}" \
  --form "release=@${DIST_DIR}/${PROVIDER_NAME}-${VERSION}.zip" \
  --form "gpg=@${DIST_DIR}/gpg.public" \
  --form "description=${PROVIDER_DESCRIPTION}" \
  --form "source=${SOURCE_URL}" \
  --form "protocol=${PROTOCOL_VERSION}"

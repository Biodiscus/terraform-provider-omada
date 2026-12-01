#!/bin/bash
# Usage: SOURCE_URL=<repository url> scripts/upload-release.sh <version>
# Uploads the bundle made by build-release.sh to the private registry.
set -euo pipefail

SCRIPTS_DIR=$(cd "$(dirname "${0}")" && pwd -P)
PROJECT_DIR=$(dirname "$SCRIPTS_DIR")
source "$SCRIPTS_DIR/env.sh"

VERSION="${1:?usage: upload-release.sh <version>}"
: "${SOURCE_URL:?SOURCE_URL must be set}"

curl --fail-with-body --location \
  "${REGISTRY_URL}/v1/providers/${REGISTRY_NAMESPACE}/${PROVIDER_TYPE}" \
  --form "release=@${PROJECT_DIR}/dist/${PROVIDER_NAME}-${VERSION}.zip" \
  --form "gpg=@${PROJECT_DIR}/dist/gpg.public" \
  --form "description=${PROVIDER_DESCRIPTION}" \
  --form "source=${SOURCE_URL}" \
  --form "protocol=${PROTOCOL_VERSION}"

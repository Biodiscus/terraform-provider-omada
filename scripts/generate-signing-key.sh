#!/bin/bash
# Usage: scripts/generate-signing-key.sh [output-dir]   (default: signing-key/)
# Creates a passphrase-less signing key in a temporary keyring and writes it to the output directory:
#   gpg.private  -> value for the GPG_PRIVATE_KEY secret
#   fingerprint  -> value for the GPG_FINGERPRINT secret
set -euo pipefail

SCRIPTS_DIR=$(cd "$(dirname "${0}")" && pwd -P)
OUTPUT_DIR="${1:-$(dirname "$SCRIPTS_DIR")/signing-key}"
KEY_OWNER="Terraform Omada Provider <noreply@invalid>"

if [ -e "$OUTPUT_DIR" ]; then
  echo "$OUTPUT_DIR already exists, refusing to overwrite it" >&2
  exit 1
fi

export GNUPGHOME=$(mktemp -d)
trap 'rm -rf "$GNUPGHOME"' EXIT

gpg --batch --passphrase '' --quick-generate-key "$KEY_OWNER" rsa4096 sign never
fingerprint=$(gpg --list-secret-keys --with-colons | awk -F: '/^fpr/ {print $10; exit}')

mkdir -m 700 "$OUTPUT_DIR"
echo "$fingerprint" > "$OUTPUT_DIR/fingerprint"
gpg --armor --export-secret-keys "$fingerprint" > "$OUTPUT_DIR/gpg.private"
chmod 600 "$OUTPUT_DIR/gpg.private"

echo "Fingerprint: $fingerprint"
echo "Add $OUTPUT_DIR/gpg.private as secret GPG_PRIVATE_KEY and the fingerprint as GPG_FINGERPRINT."
echo "Back the private key up somewhere safe, then delete $OUTPUT_DIR."

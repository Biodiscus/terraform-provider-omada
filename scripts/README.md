# Scripts

## Signing key values

Release signing needs these values (run against the key owner's email):

```sh
export EMAIL="user@example.com"
# GPG_FINGERPRINT
gpg --list-secret-keys --with-colons "${EMAIL}" | awk -F: '/^fpr/ {print $10; exit}'

# GPG_PRIVATE_KEY
gpg --armor --export-secret-keys "${EMAIL}"

# GPG_PUBLIC_KEY
gpg --armor --export "${EMAIL}"
```

To create a fresh passphrase-less key instead, use [generate-signing-key.sh](generate-signing-key.sh).

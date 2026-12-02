# TODO

## Publish to the public Terraform / OpenTofu registries

### Repo changes
- [X] Rename the GitHub repo to `terraform-provider-omada` (registries require the `terraform-provider-<name>` pattern)
- [X] Update the `github` git remote to the new repo name
- [x] Change the module path in `go.mod` to `github.com/Biodiscus/terraform-provider-omada` and update all imports
- [x] Change `providerAddress` in `main.go` to `registry.terraform.io/biodiscus/omada` (or the OpenTofu address)
- [X] Add a `LICENSE` file
- [x] Generate docs with `tfplugindocs` into `docs/`, and check `examples/` is complete
- [x] Add `terraform-registry-manifest.json` (protocol 6, the framework default)

### Release pipeline
- [x] Add a GoReleaser config producing `terraform-provider-omada_<version>_<os>_<arch>.zip`, `_SHA256SUMS` and `_SHA256SUMS.sig`
- [x] Add a GitHub Actions workflow that runs GoReleaser on `vX.Y.Z` tags
- [x] Generate a new RSA GPG key for public releases (the Terraform registry rejects ECC keys); keep it out of git (in `signing-key/github/`)
- [X] Store the private key and passphrase as GitHub Actions secrets (`GPG_PRIVATE_KEY`, `GPG_PASSPHRASE`)
- [x] Keep the Gitea release workflow and `scripts/` as they are (private registry); the GitHub pipeline is separate

### Registration
- [ ] Terraform Registry: sign in with GitHub, Publish → Provider, add the public GPG key, select the repo
- [ ] OpenTofu Registry: open a provider submission issue and a signing key submission in `opentofu/registry`
- [ ] Push the first `v0.1.0` tag and check it appears in both registries

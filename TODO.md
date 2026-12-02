# TODO

## Publish to the public Terraform / OpenTofu registries

### Repo changes
- [ ] Rename the GitHub repo to `terraform-provider-omada` (registries require the `terraform-provider-<name>` pattern)
- [ ] Update the `github` git remote to the new repo name
- [ ] Change the module path in `go.mod` to `github.com/Biodiscus/terraform-provider-omada` and update all imports
- [ ] Change `providerAddress` in `main.go` to `registry.terraform.io/biodiscus/omada` (or the OpenTofu address)
- [ ] Add a `LICENSE` file
- [ ] Generate docs with `tfplugindocs` into `docs/`, and check `examples/` is complete
- [ ] Add `terraform-registry-manifest.json` (`{"version":1,"metadata":{"protocol_versions":["6.0"]}}`), after confirming the protocol version

### Release pipeline
- [ ] Add a GoReleaser config producing `terraform-provider-omada_<version>_<os>_<arch>.zip`, `_SHA256SUMS` and `_SHA256SUMS.sig`
- [ ] Add a GitHub Actions workflow that runs GoReleaser on `vX.Y.Z` tags
- [ ] Generate a new RSA GPG key for public releases (the Terraform registry rejects ECC keys); keep it out of git
- [ ] Store the private key and passphrase as GitHub Actions secrets
- [ ] Decide what happens to the existing Gitea release workflow and `scripts/` (private registry)

### Registration
- [ ] Terraform Registry: sign in with GitHub, Publish → Provider, add the public GPG key, select the repo
- [ ] OpenTofu Registry: open a provider submission issue and a signing key submission in `opentofu/registry`
- [ ] Push the first `v0.1.0` tag and check it appears in both registries

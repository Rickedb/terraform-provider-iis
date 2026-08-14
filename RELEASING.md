# Releasing

This provider is published to the [HCP Terraform](https://app.terraform.io)
private provider registry. Unlike the public registry, HCP does not watch a Git
repository — every release is pushed to its API, which is what
[`scripts/publish-hcp.sh`](scripts/publish-hcp.sh) does.

A release is four things:

| Artifact | Built by |
| --- | --- |
| `terraform-provider-iis_<version>_<os>_<arch>.zip`, one per platform | GoReleaser |
| `terraform-provider-iis_<version>_SHA256SUMS` | GoReleaser |
| `terraform-provider-iis_<version>_SHA256SUMS.sig`, a detached GPG signature | GoReleaser |
| `terraform-provider-iis_<version>_manifest.json`, the wire protocol versions | [terraform-registry-manifest.json](terraform-registry-manifest.json) |

Terraform verifies the signature against the public key registered with the
organization, so the signing key matters as much as the binaries.

## One-time setup

### 1. A signing key

The registry only trusts GPG keys you have registered with it. Generate an RSA
key if you do not already have one:

```sh
gpg --full-generate-key   # choose RSA and RSA, 4096 bits
gpg --list-secret-keys --keyid-format=long
```

Note the fingerprint (the long hex string under `sec`).

### 2. Register the public key with the organization

```sh
export TFE_TOKEN=...                 # HCP Terraform API token
export TFC_ORGANIZATION=your-org
export GPG_FINGERPRINT=ABCD...       # from step 1

./scripts/publish-hcp.sh register-gpg-key
```

It prints a **key id** — HCP's handle for that key. Every version you publish
has to declare it, so keep it.

The API token comes from **User Settings → Tokens** (or a team token) and needs
permission to manage the organization's private registry.

### 3. GitHub secrets and variables

The release workflow reads these from the repository
(Settings → Secrets and variables → Actions):

| Kind | Name | Value |
| --- | --- | --- |
| Secret | `GPG_PRIVATE_KEY` | `gpg --armor --export-secret-keys <fingerprint>` |
| Secret | `PASSPHRASE` | The passphrase protecting that key |
| Secret | `TFE_TOKEN` | The HCP Terraform API token from step 2 |
| Variable | `TFC_ORGANIZATION` | The organization name |
| Variable | `TFC_GPG_KEY_ID` | The key id printed in step 2 |

The publish job is skipped while `TFC_ORGANIZATION` is unset, so tagging before
this is done still produces a GitHub release — it just does not upload.

### 4. Point the provider address at the organization

[`main.go`](main.go) carries the address the provider reports when run under
`-debug`, and it has to match what consumers put in `required_providers`.
Change the default from `app.terraform.io/rickedb/iis` to your organization, or
override it at build time with
`-ldflags "-X main.providerAddress=app.terraform.io/<org>/iis"`.

## Cutting a release

1. Make sure `docs/` is current — `make docs`, then commit anything it changed.
2. Tag and push:

   ```sh
   git tag v0.1.0
   git push origin v0.1.0
   ```

[`.github/workflows/release.yml`](.github/workflows/release.yml) then builds
and signs every platform, attaches them to a GitHub release, and publishes the
same artifacts to HCP.

Versions are immutable once published. To replace one, delete it in HCP or run
the publish script with `--replace`; otherwise bump the tag.

## Releasing by hand

The same thing without CI, from a clean checkout at the tag:

```sh
export GPG_FINGERPRINT=ABCD...
export GITHUB_TOKEN=...              # only needed for the GitHub release
goreleaser release --clean

export TFE_TOKEN=...
export TFC_ORGANIZATION=your-org
export GPG_KEY_ID=...                # the key id, not the fingerprint
./scripts/publish-hcp.sh
```

To check the build without signing or publishing anything:

```sh
make release-snapshot                # writes unsigned artifacts to dist/
```

## Consuming the published provider

Authenticate the CLI once per machine, then reference the provider by its
private registry address:

```sh
terraform login app.terraform.io
```

```hcl
terraform {
  required_providers {
    iis = {
      source  = "app.terraform.io/your-org/iis"
      version = "~> 0.1"
    }
  }
}
```

Runs inside HCP Terraform workspaces in the same organization resolve it
without any extra configuration.

## Publishing to the public registry instead

The artifacts above are exactly what
[registry.terraform.io](https://registry.terraform.io) ingests, so nothing in
the build changes. Publishing there means signing in with GitHub, adding the
same public key under **User Settings → Signing Keys**, and selecting this
repository — the registry then picks up each GitHub release on its own, and the
`publish` job becomes unnecessary. The repository must be public and keep the
`terraform-provider-iis` name.

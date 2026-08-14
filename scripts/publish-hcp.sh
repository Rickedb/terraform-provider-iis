#!/usr/bin/env bash
#
# Publish a GoReleaser build to the HCP Terraform (app.terraform.io) private
# provider registry.
#
# HCP's private registry has no GitHub ingestion the way the public registry
# does — every release is pushed through its API:
#
#   1. create the provider                    (once, per organization)
#   2. create the version, with the GPG key id and the wire protocols
#   3. PUT the SHA256SUMS and its .sig to the URLs the version hands back
#   4. create one platform per zip, and PUT the zip to the URL it hands back
#
# Steps 1-2 are idempotent-ish: an existing provider is reused, and an existing
# version is only reused when --replace is passed (HCP will not accept a second
# upload of a platform that already exists).
#
# Usage:
#   scripts/publish-hcp.sh [--dist DIR] [--version X.Y.Z] [--replace]
#   scripts/publish-hcp.sh register-gpg-key [--key-file PATH]
#
# Environment:
#   TFE_TOKEN          required. HCP Terraform API token with owner//manage
#                      private registry permission on the organization.
#   TFC_ORGANIZATION   required. The organization name, which is also the
#                      provider namespace for a private provider.
#   GPG_KEY_ID         required for publishing. The key id HCP returned when
#                      the public key was registered (see register-gpg-key).
#   TFC_HOSTNAME       optional. Defaults to app.terraform.io.
#   PROVIDER_NAME      optional. Defaults to iis.
set -euo pipefail

HOSTNAME_TFC="${TFC_HOSTNAME:-app.terraform.io}"
PROVIDER_NAME="${PROVIDER_NAME:-iis}"
DIST_DIR="dist"
VERSION=""
REPLACE=false
KEY_FILE=""
COMMAND="publish"

repo_root() { cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd; }

die() {
  echo "error: $*" >&2
  exit 1
}

log() { echo "==> $*" >&2; }

require_env() {
  local name="$1"
  [[ -n "${!name:-}" ]] || die "\$$name is not set"
}

# api METHOD PATH [BODY] — call the HCP Terraform JSON:API and echo the body.
# Any non-2xx response aborts the script with the body included.
api() {
  local method="$1" path="$2" body="${3:-}"
  local url="https://${HOSTNAME_TFC}${path}"
  local response status

  if [[ -n "$body" ]]; then
    response=$(curl -sS -X "$method" "$url" \
      -H "Authorization: Bearer ${TFE_TOKEN}" \
      -H "Content-Type: application/vnd.api+json" \
      -d "$body" \
      -w $'\n%{http_code}')
  else
    response=$(curl -sS -X "$method" "$url" \
      -H "Authorization: Bearer ${TFE_TOKEN}" \
      -H "Content-Type: application/vnd.api+json" \
      -w $'\n%{http_code}')
  fi

  status="${response##*$'\n'}"
  body="${response%$'\n'*}"

  if [[ "$status" != 2* ]]; then
    echo "$body" >&2
    die "$method $path returned HTTP $status"
  fi

  echo "$body"
}

# upload FILE URL — PUT a file to one of the pre-signed upload URLs. These are
# object-storage URLs, so they must not carry the HCP Authorization header.
upload() {
  local file="$1" url="$2" status
  status=$(curl -sS -X PUT -T "$file" "$url" -o /dev/null -w '%{http_code}')
  [[ "$status" == 2* ]] || die "uploading $(basename "$file") returned HTTP $status"
  log "uploaded $(basename "$file")"
}

register_gpg_key() {
  require_env TFE_TOKEN
  require_env TFC_ORGANIZATION

  local armor
  if [[ -n "$KEY_FILE" ]]; then
    armor=$(cat "$KEY_FILE")
  else
    require_env GPG_FINGERPRINT
    armor=$(gpg --armor --export "$GPG_FINGERPRINT")
  fi
  [[ -n "$armor" ]] || die "the exported public key is empty"

  local payload response
  payload=$(jq -n --arg ns "$TFC_ORGANIZATION" --arg armor "$armor" '{
    data: {
      type: "gpg-keys",
      attributes: { namespace: $ns, "ascii-armor": $armor }
    }
  }')

  log "registering the GPG public key with $TFC_ORGANIZATION"
  response=$(api POST "/api/registry/private/v2/gpg-keys" "$payload")

  echo
  echo "GPG key registered. Set this as GPG_KEY_ID when publishing:"
  echo
  jq -r '.data.attributes["key-id"]' <<<"$response"
}

publish() {
  require_env TFE_TOKEN
  require_env TFC_ORGANIZATION
  require_env GPG_KEY_ID

  local root
  root=$(repo_root)
  # A relative --dist is relative to the repo, so the script runs the same from
  # any directory.
  [[ "$DIST_DIR" == /* ]] || DIST_DIR="${root}/${DIST_DIR}"
  [[ -d "$DIST_DIR" ]] || die "$DIST_DIR does not exist — run 'make release-snapshot' or GoReleaser first"

  # Everything is keyed off the checksums file GoReleaser produced, which is
  # also where the version comes from when it was not passed in.
  local shasums
  shasums=$(find "$DIST_DIR" -maxdepth 1 -name "terraform-provider-${PROVIDER_NAME}_*_SHA256SUMS" | head -1)
  [[ -n "$shasums" ]] || die "no SHA256SUMS file in $DIST_DIR"
  [[ -f "${shasums}.sig" ]] || die "${shasums}.sig is missing — the release was not signed"

  if [[ -z "$VERSION" ]]; then
    VERSION=$(basename "$shasums" | sed -E "s/^terraform-provider-${PROVIDER_NAME}_(.+)_SHA256SUMS$/\1/")
  fi
  [[ "$VERSION" =~ ^[0-9]+\.[0-9]+\.[0-9]+ ]] || die "'$VERSION' is not a semver version"

  local protocols
  protocols=$(jq -c '.metadata.protocol_versions' "${root}/terraform-registry-manifest.json")

  local ns="$TFC_ORGANIZATION"
  local base="/api/v2/organizations/${TFC_ORGANIZATION}/registry-providers"
  local provider_path="${base}/private/${ns}/${PROVIDER_NAME}"

  log "publishing terraform-provider-${PROVIDER_NAME} ${VERSION} to ${HOSTNAME_TFC}/${ns}/${PROVIDER_NAME}"

  # 1. The provider itself. Created once and reused by every later release.
  if curl -sSf -o /dev/null \
    -H "Authorization: Bearer ${TFE_TOKEN}" \
    "https://${HOSTNAME_TFC}${provider_path}" 2>/dev/null; then
    log "provider already exists"
  else
    log "creating provider"
    api POST "$base" "$(jq -n --arg name "$PROVIDER_NAME" --arg ns "$ns" '{
      data: {
        type: "registry-providers",
        attributes: { name: $name, namespace: $ns, "registry-name": "private" }
      }
    }')" >/dev/null
  fi

  # 2. The version. Its response carries the two upload URLs for the checksums.
  local version_response
  if curl -sSf -o /dev/null \
    -H "Authorization: Bearer ${TFE_TOKEN}" \
    "https://${HOSTNAME_TFC}${provider_path}/versions/${VERSION}" 2>/dev/null; then
    if [[ "$REPLACE" != true ]]; then
      die "version ${VERSION} already exists — bump the tag, or pass --replace to delete and re-upload it"
    fi
    log "deleting existing version ${VERSION}"
    api DELETE "${provider_path}/versions/${VERSION}" >/dev/null
  fi

  log "creating version ${VERSION}"
  version_response=$(api POST "${provider_path}/versions" \
    "$(jq -n --arg v "$VERSION" --arg key "$GPG_KEY_ID" --argjson protocols "$protocols" '{
      data: {
        type: "registry-provider-versions",
        attributes: { version: $v, "key-id": $key, protocols: $protocols }
      }
    }')")

  # 3. The checksums and their signature.
  upload "$shasums" "$(jq -r '.data.links["shasums-upload"]' <<<"$version_response")"
  upload "${shasums}.sig" "$(jq -r '.data.links["shasums-sig-upload"]' <<<"$version_response")"

  # 4. One platform per zip, each with its own upload URL. The os/arch come
  #    from the archive name GoReleaser used, and the shasum from the file the
  #    registry was just handed, so the two cannot disagree.
  local count=0
  while read -r shasum filename; do
    [[ "$filename" == *.zip ]] || continue

    local os arch platform_response
    os=$(sed -E "s/^terraform-provider-${PROVIDER_NAME}_${VERSION}_([^_]+)_([^.]+)\.zip$/\1/" <<<"$filename")
    arch=$(sed -E "s/^terraform-provider-${PROVIDER_NAME}_${VERSION}_([^_]+)_([^.]+)\.zip$/\2/" <<<"$filename")
    [[ -n "$os" && -n "$arch" && "$os" != "$filename" ]] || die "cannot read os/arch out of $filename"

    log "creating platform ${os}_${arch}"
    platform_response=$(api POST "${provider_path}/versions/${VERSION}/platforms" \
      "$(jq -n --arg os "$os" --arg arch "$arch" --arg shasum "$shasum" --arg filename "$filename" '{
        data: {
          type: "registry-provider-version-platforms",
          attributes: { os: $os, arch: $arch, shasum: $shasum, filename: $filename }
        }
      }')")

    upload "${DIST_DIR}/${filename}" \
      "$(jq -r '.data.links["provider-binary-upload"]' <<<"$platform_response")"
    count=$((count + 1))
  done <"$shasums"

  [[ "$count" -gt 0 ]] || die "no platform zips listed in $(basename "$shasums")"

  echo
  log "published ${count} platforms. Consumers reference it as:"
  cat >&2 <<EOF

  terraform {
    required_providers {
      ${PROVIDER_NAME} = {
        source  = "${HOSTNAME_TFC}/${ns}/${PROVIDER_NAME}"
        version = "${VERSION}"
      }
    }
  }
EOF
}

case "${1:-}" in
register-gpg-key)
  COMMAND=register-gpg-key
  shift
  ;;
publish)
  shift
  ;;
esac

while [[ $# -gt 0 ]]; do
  case "$1" in
  --dist)
    DIST_DIR="$2"
    shift 2
    ;;
  --version)
    VERSION="${2#v}"
    shift 2
    ;;
  --key-file)
    KEY_FILE="$2"
    shift 2
    ;;
  --replace)
    REPLACE=true
    shift
    ;;
  -h | --help)
    sed -n '2,30p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
    exit 0
    ;;
  *)
    die "unknown argument: $1"
    ;;
  esac
done

command -v jq >/dev/null || die "jq is required"
command -v curl >/dev/null || die "curl is required"

if [[ "$COMMAND" == register-gpg-key ]]; then
  register_gpg_key
else
  publish
fi

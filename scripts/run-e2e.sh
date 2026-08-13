#!/usr/bin/env bash
#
# Runs the terraform-provider-iis e2e acceptance tests against a real IIS
# host reachable over WinRM (e.g. a manually-provisioned GNOME Boxes VM, see
# scripts/e2e-vm-setup.ps1).
#
# Usage:
#   1. Copy .env.e2e.example (if present) or create .env.e2e in the repo
#      root with at least:
#         IIS_HOSTNAME=192.168.x.x
#         IIS_USERNAME=Administrator
#         IIS_PASSWORD=...
#       Optionally: IIS_PORT, IIS_USE_TLS, IIS_INSECURE
#   2. Run: ./scripts/run-e2e.sh [extra go test args]

set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
env_file="${repo_root}/.env.e2e"

if [[ -f "${env_file}" ]]; then
    set -a
    # shellcheck disable=SC1090
    source "${env_file}"
    set +a
else
    echo "Warning: ${env_file} not found; relying on IIS_*/TF_ACC already set in the environment." >&2
fi

export TF_ACC=1

cd "${repo_root}"
go test -tags e2e ./test/... -v -timeout 30m "$@"

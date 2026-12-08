#!/usr/bin/env bash
# Local fallback for the CI build (.github/workflows/agent-image.yml):
# rebuild the modded agent binaries + overlay image from this tree
# (branch agent-role-split — the CATTLE_AGENT_ROLE patch is commit 3d9f3b2).
#
# Usage:  ./build.sh [IMAGE]
#   IMAGE defaults to rancher/rancher-agent:v2.16.0-agentrole.1
set -euo pipefail
cd "$(dirname "$0")"

IMAGE="${1:-rancher/rancher-agent:v2.16.0-agentrole.1}"
VERSION="v2.16.0"   # keep identical to stock; the role is announced in logs

git merge-base --is-ancestor 3d9f3b2 HEAD || {
  echo "!! 3d9f3b2 (CATTLE_AGENT_ROLE patch) not in HEAD — wrong tree?" >&2
  exit 1
}

echo ">> building agent binaries (linux amd64+arm64, stock flags)"
for arch in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH="${arch}" go build -tags "k8s" \
    -ldflags "-X main.VERSION=${VERSION} -extldflags -static -s" \
    -o agent-"${arch}" ./cmd/agent
done

echo ">> building ${IMAGE} (native platform; use buildx for both legs)"
docker build -t "${IMAGE}" .
echo ">> done: ${IMAGE}"
echo ">> CI equivalent (multi-arch, published to ghcr.io): .github/workflows/agent-image.yml"

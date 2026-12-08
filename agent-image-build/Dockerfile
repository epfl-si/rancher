# Modded cattle-cluster-agent image: stock v2.16.0 + CATTLE_AGENT_ROLE patch.
#
# Overlay approach: the agent binaries are prebuilt (CI in
# .github/workflows/agent-image.yml, or locally via build.sh) with upstream's
# exact flags (package/Dockerfile, rancher-build stage:
#   CGO_ENABLED=0 GOOS=linux GOARCH=<arch>
#   go build -tags "k8s" -ldflags "-X main.VERSION=v2.16.0 -extldflags -static -s"
#     -o agent-<arch> ./cmd/agent)
# and dropped over the stock image at /usr/bin/agent — the same path upstream's
# package/Dockerfile copies it to. The /usr/bin/run.sh entrypoint, BCI base,
# kubectl and everything else stay stock.
#
# The upstream base is multi-arch (amd64+arm64), so this builds both legs via
# buildx; each leg gets its matching prebuilt binary through TARGETARCH.
FROM rancher/rancher-agent:v2.16.0
ARG TARGETARCH
COPY agent-${TARGETARCH} /usr/bin/agent

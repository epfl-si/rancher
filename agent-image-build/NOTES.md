# Modded agent image: CATTLE_AGENT_ROLE

## What it is

Stock `rancher/rancher-agent:v2.16.0` with one patch (`cmd/agent`: commit `3d9f3b2`,
branch `agent-role-split`): an env-driven role selector for the agent binary.

| `CATTLE_AGENT_ROLE` | Behavior |
|---|---|
| `tunnel` | Holds the remotedialer tunnel session only. Never starts the embedded Rancher (controllers, catalog churn, `cattle-controllers` lease). Log marker: `CATTLE_AGENT_ROLE=tunnel: holding tunnel session only`. |
| `controllers` | Runs controllers without holding a main tunnel session. The embedded Rancher still opens its own independent `stv-cluster-` session (dashboard `/v1` API). Log marker: `CATTLE_AGENT_ROLE=controllers: skipping remotedialer tunnel`. |
| `both` | Stock behavior. |

**Default is `controllers` for regular cluster agents** — so a server-side
re-render that drops the env degrades to the controllers half only (the tunnel
is held by the dedicated tunnel-role deployment) instead of silently
reintroducing a second tunnel session. Node agents (`CATTLE_CLUSTER` unset) and
pre-bootstrap cluster agents (`CATTLE_PREBOOTSTRAP=true`) default to `both`:
they must always hold the tunnel (exec/logs, session fallback, system-chart
bootstrap). Invalid values log a warning and fall back to the same defaults.

Every pod logs `Agent role: "<role>"` at startup — that line plus the absence
of `Connecting to wss://` (controllers role) or of any controller/lease lines
(tunnel role) is the runtime proof of which binary mode is in effect.

## Why an overlay image

Upstream builds the agent binary in `package/Dockerfile` (stage
`rancher-build`, line ~143) and copies it to `/usr/bin/agent`; the entrypoint
`/usr/bin/run.sh` execs `agent` from PATH. Replacing that single file on top of
the stock image reproduces the artifact exactly — no BCI chroot, kubectl, jq or
driver-metadata rebuild. The binaries are built with upstream's exact flags and
vetted (`go vet`) and unit-tested (`cmd/agent/role_test.go`).

## Build & push

**Primary: CI.** `.github/workflows/agent-image.yml` (branch `agent-role-split`) builds
both per-arch binaries, runs the `cmd/agent` unit tests, and pushes a multi-arch
(linux/amd64 + linux/arm64) overlay image to ghcr.io on every push to the branch:

    ghcr.io/epfl-si/rancher-agent:v2.16.0-agentrole.1   (rolling)
    ghcr.io/epfl-si/rancher-agent:sha-<commit>          (immutable)

Bump `PATCH_REV` (`agentrole.2`, …) in the workflow env when the patch changes.
One-time after the first green run: flip the ghcr package to public
(github.com/orgs/epfl-si/packages → `rancher-agent` → Package settings →
Change visibility) so the cluster can pull it anonymously.

**Local fallback:** `./build.sh` builds both binaries and a native-platform
overlay (the Dockerfile's `ARG TARGETARCH` pattern is buildx-ready).

Re-pull policy note: the rolling tag is mutable; nodes cache it with
`IfNotPresent`. Bump the suffix when the patch changes.

## Version-skew runbook (Rancher upgrades)

1. Update this fork's `agent-role-split` branch onto the **new** upstream tag
   (merge/rebase from `rancher/rancher`), re-resolving `cmd/agent/main.go` if it
   moved; the CI build picks it up automatically — bump `RANCHER_VERSION` (and
   `PATCH_REV` if desired) in the workflow env to match the new base image tag.
2. Update `spec.agentImage` on the mgmt cluster (see `AGENT-SPLIT-PLAN.md` §3)
   **and** `image:` in `cattle-cluster-agent-tunnel.yaml`.
3. `kubectl -n cattle-system rollout restart deploy cattle-cluster-agent-tunnel`
   after updating its image.

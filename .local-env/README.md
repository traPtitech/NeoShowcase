# Local development environments

See the [quickstart](../README.md#development) for startup commands and the
[development guide](../docs/development.md#local-development-directories) for
which files to edit.

## Data and teardown

| Environment | Stop or delete | What happens to the data |
| --- | --- | --- |
| Compose | `mise run down` from the repository root | Host data stays in `.local-env/volumes/compose/`. |
| k3d | `mise run down` from `.local-env/` | Local files stay in the configured host volume directory (by default `.local-env/volumes/k3d/`). Recreating the cluster creates new local-path PVCs, so files such as the old ssgen cache stay on disk without being reused. |
| Apple Container | `mise run apple-container:down` from `.local-env/` | PVC data lives on the node and is deleted with the cluster. Export data you want to keep first. |

### Choosing the host volume directories

Set `NS_DEV_COMPOSE_VOLUMES_DIR` or `NS_DEV_K3D_VOLUMES_DIR` in the
repository-root `.env` to override the corresponding directory. Relative paths
are resolved from the repository root. Keep runtime data outside the Go source
directories `cmd/`, `pkg/`, and `third_party/`, which are Docker build inputs.

### Migrating from `.local-dev/`

Earlier checkouts stored host data in `.local-dev/` at the repository root.
Stop Compose and k3d before moving that directory outside the checkout as a
backup. Copy the data directories you need, such as `mysql/`, `mongo/`,
`registry-data/`, and `local-storage/`, into the selected volume directory.
Preserve ownership and permissions. Recreate the k3d cluster if its node still
mounts the old directory. Once you have verified the migrated data, remove
the backup manually when you no longer need it.

## Kubernetes updates

k3d uses the image IDs of the builds imported into its node to update changed
workloads. The Kubernetes apply workflow runs a fresh schema migration Job
before applying the application workloads. A failed migration stops the update
and leaves the Job available for ten minutes for debugging.

## Apple Container

Follow the [Apple Container startup steps](../docs/development.md#kubernetes-backend-apple-container).
For mise versions without automatic macOS environment loading, use
`mise -E macos run` for these tasks.
The default cluster name is `ns-apple-container`. Set
`APPLE_CONTAINER_CLUSTER_NAME` to use a different name.

Run `mise run apple-container:forward` while using the
[NeoShowcase dashboard](http://ns.local.trapti.tech/) or the
[Traefik dashboard](http://traefik.local.trapti.tech/dashboard/). The task
listens on all Mac IPv4 interfaces on ports 80 and 443. Stop it with Ctrl+C
before switching to Compose or k3d, which use the same ports.
Run `mise run apple-container:forward:ssh` separately for SSH on localhost port 2201.

<details>
<summary>Apple Container maintenance</summary>

- The overlay uses node-local PVCs and an in-cluster registry for the single
  node. mise pins kubectl 1.36.1 for the Kubernetes 1.35 API server in Apple
  Container 1.7.1. Export data while the cluster is accessible if it needs to
  survive recovery by cluster recreation.
- `apple-container:cluster-up`, `apple-container:build`, and `apple-container:apply`
  can be run separately.
  `apple-container:build` publishes the `:local` tags after all images build successfully.
  `apple-container:apply` uses the recorded image digests to roll out the workloads whose
  images changed. New Pods resolve the fixed tags through the shared image store.
  `apple-container:import` is an alias for `apple-container:build`. Avoid concurrent
  `container build` commands because `apple-container:build` stops the shared host
  builder on exit.
- Only run trusted workloads. With `--shared-image-store`, privileged
  workloads and workloads with node filesystem access can read private
  images in the host image store.

</details>

## Maintaining shared settings

- Renovate updates the MariaDB and MongoDB image tags and digests in
  `base/db/images.env`. Compose, k3d, and Apple Container all read their DB image
  references from this file. They also share `base/ns-system/buildkitd.toml`
  for the application builder.
- Compose and Kubernetes use Alloy to collect metrics and share
  `base/alloy/victoria-metrics.alloy` for remote writing. The scrape targets are
  configured in `compose/metrics.alloy` and `base/alloy/metrics.alloy`.
- When enabling Loki or Gitea for k3d, enable its storage component in the
  [k3d overlay](k3d/kustomization.yaml).
- If an editor replaces `compose/traefik-middlewares.yaml` on disk, run
  `docker compose up -d --force-recreate traefik` from the repository root.

# Local development environments

See the [quickstart](../README.md#development) for startup commands and the
[development guide](../docs/development.md#local-development-directories) for
which files to edit.

## Data and teardown

| Environment | Stop or delete | What happens to the data |
| --- | --- | --- |
| Compose | `mise run down` from the repository root | Host data stays in `.local-env/volumes/compose/`. |
| k3d | `mise run down` from `.local-env/` | Local files stay in the configured host volume directory (by default `.local-env/volumes/k3d/`). Recreating the cluster creates new local-path PVCs, so files such as the old ssgen cache stay on disk without being reused. |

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

## Maintaining shared settings

- Compose and k3d read their DB image references from
  `base/db/images.env` and use `base/ns-system/buildkitd.toml` for the application builder.
- Compose and Kubernetes use Alloy to collect metrics and share
  `base/alloy/victoria-metrics.alloy` for remote writing. The scrape targets are
  configured in `compose/metrics.alloy` and `base/alloy/metrics.alloy`.
- When enabling Loki or Gitea for k3d, enable its storage component in the
  [k3d overlay](k3d/kustomization.yaml).
- If an editor replaces `compose/traefik-middlewares.yaml` on disk, run
  `docker compose up -d --force-recreate traefik` from the repository root.

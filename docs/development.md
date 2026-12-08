# Development

## Prerequisites

This project uses mise to manage development tools and tasks.

1. Install mise: If you don't have it yet, follow the [Official Getting Started Guide](https://mise.jdx.dev/getting-started.html).
2. Setup Tools: Run the following command at the project root to install all required dependencies:
    ```
    mise trust && mise install
    ```

## Workaround Notes

### Local (docker)

Add following to your `/etc/hosts` before executing `mise run up`
(workaround to issue #493)

```
127.0.0.1 registry.local
```

### Accessing wildcard local domains

All local environments use `local.trapti.tech` and its subdomains. The public DNS
records point to `127.0.0.1`.

Accessing wildcard domains when running under WSL environment may require configuring Windows `C:\Windows\System32\drivers\etc\hosts` file like following.

```plaintext
127.0.0.1       ns.local.trapti.tech
::1             ns.local.trapti.tech    localhost
```

## Environments

Use Docker Compose to develop against the Docker backend or to get dashboard
live reload. Use k3d or Apple Container to test the Kubernetes backend. Run
`mise tasks` from the repository root for Compose tasks or from `.local-env/`
for Kubernetes tasks.

### Local development directories

| What you want to do | Where to look |
| --- | --- |
| Change Docker Compose services or their local configuration | [`compose.yaml`](../compose.yaml) and [`.local-env/compose/`](../.local-env/compose/) |
| Change Kubernetes resources | [Common resources](../.local-env/base/), [CRDs](../.local-env/crd/), and the [k3d](../.local-env/k3d/) and [Apple Container](../.local-env/apple-container/) overlays |
| Change how k3d creates its cluster | [`.local-env/k3d/cluster.yaml`](../.local-env/k3d/cluster.yaml) |
| Change settings used by both Compose and Kubernetes | [Component configuration in `.local-env/base/`](../.local-env/base/), such as [DB images](../.local-env/base/db/images.env) and [BuildKit](../.local-env/base/ns-system/buildkitd.toml) |
| Find host-side DB files, registry images, build logs, or artifacts | `.local-env/volumes/compose/` or `.local-env/volumes/k3d/` by default |

Compose and k3d use separate host-side data directories by default. Apple
Container keeps its data inside the cluster. See the [volume directory instructions](../.local-env/README.md#choosing-the-host-volume-directories)
for choosing the host directories.

### docker backend (docker compose)

You will need `/compose.yaml` and `/mise.toml` at the project root.

1. `mise run up`: Spin up development environment
2. `mise run dev`: Spin up development environment, then live-reload the dashboard
3. `mise run down`: Tear down development environment

Everything should automatically start after running `mise run up`.

- Dashboard: http://ns.local.trapti.tech/
- For more, run `mise tasks` to display all available commands

#### Working on the dashboard

The dashboard container serves the source baked into its image, so `mise run up` alone
does not pick up edits under `/dashboard`. Use `mise run dev` instead: it brings up the
same environment and then syncs your edits into the container, where Vite hot-reloads
them. It keeps running in the foreground; Ctrl+C stops syncing and leaves the
environment up, so `mise run down` still works afterwards.

Editing `package.json` or `pnpm-lock.yaml` rebuilds the dashboard image rather than
syncing, so dependency changes always go through a fresh `pnpm install`.

If you use Docker Desktop for Windows and WSL2...

- (recommended) install and use Docker on WSL2 instead of Docker Desktop
- (workaround) run `chmod o+rw /var/run/docker.sock`

### k8s-backend (k3d)

Run the Kubernetes tasks from the repository's `.local-env/` directory.

1. `mise trust && mise run up` starts the k3d development environment.
2. `mise run down` deletes the k3d cluster.
   - The use of k3d (k3s in docker) allows ease cleanup.

Everything should automatically start after running `mise run up`.

For more, see the [Kubernetes development guide](../.local-env/README.md).

### Kubernetes backend (Apple Container)

On macOS with Apple Container 1.7.1, start the Apple Container system service,
then run these commands from `.local-env/`.

1. `mise trust && mise run apple-container:up` starts the development cluster.
2. `mise run apple-container:forward` forwards HTTP and HTTPS while it runs.
   Stop it with Ctrl+C before switching environments.
3. `mise run apple-container:down` deletes the cluster and its node-local data.

Details are in the [Apple Container setup guide](../.local-env/README.md#apple-container).

## Testing

Run tests with `mise run test`.

See [mise.toml](../mise.toml) for more available tasks.

## Changing Database Schema

To change the database schema, do the following:

1. Change schema in `./migrations/schema.sql`. This definition file is the source of truth for all generated tables / codes.
2. Run `mise run migrate` to apply schema changes to local db container in an idempotent manner.
3. Run `mise run gen` (or individually, `mise run gen:go && mise run gen:db-docs`) to update generated codes and docs via SQLBoiler and tbls.
4. Write your code.
   - Don't forget to modify fields in `./pkg/domain` structs, `./pkg/infrastructure/repository/repoconvert` functions, etc.

## Changing API

To change the API schema, do the following:

1. Change schema in `./api/proto/neoshowcase/protobuf/*.proto` files. These files are the source of truth for all generated codes.
2. Run `mise run gen` (or individually, `mise run gen:proto`) to generate both server (Go) and client (TypeScript) codes.
3. Write your code.
   - Don't forget to modify fields in `./pkg/infrastructure/grpc/pbconvert` etc.

## Adding Internal Component

To add a new internal component, we are using [github.com/google/wire](https://github.com/google/wire).

Example: A new repository in `./pkg/infrastructure/repository`, a new use-case service in `./pkg/usecase` etc.

1. Write a new component.
2. Add its constructor method (`New...()`) to `./cmd/providers.go`.
   - Reference the component from needed component. Example: add the component as a member in `Server` struct in `./cmd/controller/server.go`. See `./cmd/wire.go` to see how each component references multiple internal components.
3. Add config and its default to `./cmd/config.go`, if necessary.
4. Run `mise run gen` (or individually, `mise run gen:go`) to generate DI (dependency injection) codes.

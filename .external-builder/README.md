# External builder

Join external builder instance from outside the production (cluster) deployment

## Apple Container on macOS

Use a second Apple Container cluster with the [local environment](../.local-env/).
Docker and the k3d configuration files below are unnecessary. Trust the repository
and each directory with `mise trust` before first use.

1. In `.local-env/`, run `mise -E macos run apple-container:up` if the environment
   is not already running. This builds `ghcr.io/traptitech/ns-builder:local`.
2. In `.external-builder/`, run `mise -E macos run apple-container:up`. The
   builder reuses that image through the shared image store. Repeat this step
   after rebuilding the image or changing the main cluster's IP.
3. Submit a build in NeoShowcase. The internal builder stays active, so check
   the build ID in `kubectl --context ns-external-builder logs deploy/ns-builder -c builder`.
4. In `.external-builder/`, run `mise -E macos run apple-container:down` before
   stopping the main cluster. This removes the two extra Services and deletes
   the builder cluster.

The `apple-container:up` task runs `apple-container:cluster-up`,
`apple-container:expose`, and `apple-container:apply` in order. These tasks can
also be run individually when only one step needs to be repeated. Run
`mise -E macos run apple-container:check` to recheck the CoreDNS and builder
rollouts without applying the manifests again.

The main cluster defaults to `ns-apple-container` (`APPLE_CONTAINER_CLUSTER_NAME`).
Use the same cluster names for startup and shutdown. Set
`APPLE_CONTAINER_BUILDER_CLUSTER_NAME` to override `ns-external-builder`.
The builder defaults to 2 CPUs and 3 GiB of memory. Set
`APPLE_CONTAINER_BUILDER_CPUS` and `APPLE_CONTAINER_BUILDER_MEMORY` before creation
to change these limits.

Use only for trusted local workloads. The controller (10001) and registry (80)
are reachable without TLS on the main VM's IP. The task uses the local controller
token and an empty SSH known_hosts file.

## Docker and k3d

With Docker running, run `mise trust` in the repository root and again in
`.external-builder/`. Run the following tasks from `.external-builder/`.
After first-time setup, `mise run up` starts the builder and watches events.
Ctrl+C stops the watch. Use `mise run down` to delete the cluster.

### First time setup

1. Make config files and write secret contents inside them

| Path                                     | Content                                         | Example                                        |
|------------------------------------------|-------------------------------------------------|------------------------------------------------|
| `./manifest/config/controller-url.txt`   | Controller URL (as seen from local builder pod) | `http://host.k3d.internal:10001`               |
| `./manifest/config/controller-token.txt` | Controller Token                                | `abc...xyz` (The same one with the controller) |
| `./manifest/config/known_hosts`          | known_hosts file                                | Contents of `~/.ssh/known_hosts`               |

The controller token is given as [`components.controller.token`](https://github.com/traPtitech/NeoShowcase/blob/6456cc97c5e890440bd283542a73520beb17787c/cmd/config.go#L62) (or `NS_COMPONENTS_CONTROLLER_TOKEN` as environment variable) in config.
This secret token should match when a builder connects to a controller.

For example, in our production environment, the token resides [here](https://github.com/traPtitech/manifest/blob/20d2573c38a9c51727f0c9e3b558a6b08bd30da3/ns-system/secrets/ns.yaml#L15) in the secret.
The secret token is given to the controller at [here](https://github.com/traPtitech/manifest/blob/20d2573c38a9c51727f0c9e3b558a6b08bd30da3/ns-system/components/controller-stateful-set.yaml#L78-L82),
and given to the builder at [here](https://github.com/traPtitech/manifest/blob/20d2573c38a9c51727f0c9e3b558a6b08bd30da3/ns-system/components/builder-deployment.yaml#L129-L134).

2. Prepare local forward as necessary, if controller builder port is unreachable from the internet
   - example: `ssh -L 0.0.0.0:10001:10.43.193.98:10001 c1-203`

### Spin up

1. `mise run k3d:up` to spin up the k3d cluster
2. `mise run import` to build and import the builder image
3. `mise run apply` to spin up the builder

### Managing

- To scale the number of builder instances, `REPLICAS=3 mise run scale`
- To watch cluster events, `mise run events`
- To follow builder pod and container logs, `mise run logs`

### Spin down

Run `mise run down` to delete the k3d cluster.

### E2E test

Run `mise run test:external-builder` from the repository root. The same task runs
in [CI](../.github/workflows/test-builder-e2e.yaml). It starts the controller
and external builder in separate Compose projects and networks. It checks that the
builder cannot reach the unpublished MySQL port, builds the Go Dockerfile fixture
through the published controller and registry endpoints, and checks the resulting
image. It removes the test containers and volumes afterward, while retaining the
images shared with the local Compose development environment. The test builds
these images from the current checkout before starting the services.
It requires Docker and free host ports 10000, 10001, 15000, 18080, and 19418.

Run the test only on a Docker daemon without other NeoShowcase instances or
app containers you want to keep, including stopped containers. The test
controller synchronizes all NeoShowcase app containers on its Docker daemon and
can remove containers belonging to another instance and their anonymous volumes.

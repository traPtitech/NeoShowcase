# NeoShowcase

[![](https://github.com/traPtitech/NeoShowcase/actions/workflows/ci.yaml/badge.svg)](https://github.com/traPtitech/NeoShowcase/actions/workflows/ci.yaml)
[![](https://github.com/traPtitech/NeoShowcase/actions/workflows/main.yaml/badge.svg)](https://github.com/traPtitech/NeoShowcase/actions/workflows/main.yaml)
[![](https://codecov.io/gh/traPtitech/NeoShowcase/branch/master/graph/badge.svg)](https://codecov.io/gh/traPtitech/NeoShowcase)
[![](https://img.shields.io/badge/license-MIT-blue.svg)](https://github.com/traPtitech/NeoShowcase/blob/main/LICENSE)

NeoShowcase is a PaaS (Platform as a Service) application for [Digital Creators Club traP](https://github.com/traPtitech).
This application is a successor to [kaz/showcase](https://github.com/kaz/showcase).

Manage repositories and applications with the [Terraform provider](./docs/terraform-provider/README.md).

## Development

Pick a local environment and run its startup command from the indicated directory.

| Environment | Run from | Start |
| --- | --- | --- |
| Docker Compose | Repository root | `mise trust && mise run up` |
| Kubernetes with k3d | `.local-env/` | `mise trust && mise run up` |
| Kubernetes with Apple Container (macOS) | `.local-env/` | `mise trust && mise run apple-container:up`, then `mise run apple-container:forward` |

- [`.local-env/`](./.local-env/README.md) contains reusable component configuration and common Kubernetes manifests in `base/`, Compose inputs in `compose/`, and Kubernetes-specific resources in `crd/`, `k3d/`, and `apple-container/`.
- Compose and k3d use separate host data directories under `.local-env/volumes/`. Apple Container stores its data inside the cluster.

See the [development guide](./docs/development.md) for prerequisites and what to edit.

## Coding guidelines

See [docs/guidelines/](./docs/guidelines/):
- [error-handling.md](./docs/guidelines/error-handling.md) for the error-handling rules

## Architecture

See:
- [architecture.md](./docs/architecture.md) for big picture of the architecture
- [components.md](./docs/components.md) for detailed explanation of components and libraries

## Production Deployment

See [deployment.md](./docs/deployment.md).

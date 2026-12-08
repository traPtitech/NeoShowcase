# Deployment

How to run a production environment

NeoShowcase is backed by either docker or kubernetes.
Both environment works, but docker backend is limited to only one node (machine) and has a limited scalability.
Using kubernetes backend is recommended for large-scale set-up.

NeoShowcase heavily makes use of traefik reverse-proxy.
Combining with other reverse-proxies like nginx "may" work, but is not tested.
Use and expose traefik when possible.

Authentication is done by proxy authentication.
By default, it uses [traefik-forward-auth](https://github.com/traPtitech/traefik-forward-auth).

## Using docker

See [../compose.yaml](../compose.yaml) for required components.

- ns-gateway, dashboard, ns-controller, ns-builder, ns-ssgen, ns-migrate
  - NeoShowcase itself
- ns-gitea-integration (optional)
  - Allows auto-sync of Gitea repositories, if you own an instance.
- ns-auth
  - Proxy authentication with traefik
- static-server
  - Used by "ns-ssgen", serves applications' static files.
- registry, registry-frontend
  - Hosting your own docker registry is recommended.
  - Public registries "may" work, but is not tested.
- buildkitd
  - Used by "ns-builder", this is where applications are actually built.
  - Buildpack builds run in containers that "ns-builder" creates for each build through the Docker socket mounted in it.
- mysql, adminer (or any other db admin UI)
  - Used by NeoShowcase itself
- mysql, mongo, adminer (or any other db admin UI)
  - Used by applications
- grafana, loki, promtail, victoria-metrics (or prometheus), cadvisor
  - Used for displaying application metrics and logs

"ns-builder" requires `components.builder.buildpack.runtime: docker` and the Docker socket (`/var/run/docker.sock`) mounted in it.
It labels build containers with its hostname and removes the ones left by a builder with the same hostname when it starts,
so give it a fixed hostname (`hostname:` in compose).

## Using k8s

NeoShowcase is NOT built against some specific cloud vendor, it is a cloud-agnostic application; it uses traefik reverse-proxy for both Ingress Controller and for routing components / deployed applications.

Use of [k3s](https://k3s.io/) is recommended whenever possible as it is well tested against.
Using other distributions "may" very well work, but it is not tested.

See [../.local-manifest](../.local-manifest) for a complete list of require components to deploy NeoShowcase.
Required components are (almost) the same with docker-backed deployment.

Our production manifest is also available at [traPtitech/manifest](https://github.com/traPtitech/manifest).

"ns-builder" runs each buildpack build in a pod in the namespace set by `components.builder.buildpack.k8s.namespace`.
Dedicate this namespace to build pods and bind the builder's Role there (see [../charts/neoshowcase/templates/builder](../charts/neoshowcase/templates/builder)), not in the namespace of NeoShowcase:
whoever can create pods in a namespace can read every secret in it through the pod spec.
Set `components.builder.buildpack.runtime: k8s`.
`components.builder.buildpack.k8s.resources` applies to each container of build pods; a value left out sets no request or limit.
`components.builder.buildpack.k8s.nodeSelector` (a list of `key` / `value`) and `tolerations` choose the nodes build pods run on.
The Helm chart sets them from `builder.nodeSelector` and `builder.tolerations`.
A build fails as soon as the scheduler reports its pod unschedulable, and the build log shows the reason that the scheduler gives.

## Short-lived Harbor credentials for Buildpack export

To opt in, give the trusted `ns-builder` process a dedicated Harbor robot account with only Pull Repository and Push Repository on the image projects. If `image.namePrefix` and `image.tmpNamePrefix` use different projects, a system robot can be granted these two permissions on just those projects. For example, traP's configured projects are `ns-apps` and `ns-apps-tmp`. [Harbor robot permissions](https://goharbor.io/docs/2.15.0/administration/robot-accounts/) · [traP image configuration](https://github.com/traPtitech/manifest/blob/7eede76255f6033d64131dd8da1350bb249c88ab/ns-system/config/ns.yaml#L24-L31)

- With Helm, set `builder.buildpack.harborRobotSecret` to the name of an existing Secret in the **builder deployment's namespace**, with `username` and `password` keys. Keep that Secret outside the build Pod namespace.
- For a standalone builder, including one in another cluster, set `components.builder.buildpack.harborRobot.enabled` to `true` and supply the credentials via `NS_COMPONENTS_BUILDER_BUILDPACK_HARBORROBOT_USERNAME` and `NS_COMPONENTS_BUILDER_BUILDPACK_HARBORROBOT_PASSWORD`. Apply this per builder. The builder process needs HTTPS access to the configured registry's `/service/token` endpoint, and the export container needs HTTPS access to the registry and the run image. For the room server, confirm these routes and the builder configuration before enabling the option. [External builder setup](../.local-ext-builder/README.md) · [Room server rollout discussion](https://github.com/traPtitech/manifest/pull/2659)

The builder exchanges the dedicated robot credential for a Bearer token just before export and passes it only to the analyzer and exporter through `CNB_REGISTRY_AUTH`. The Kubernetes runner creates a Pod-owned Secret at that point, and the Docker runner sets the environment when it creates the export container. Harbor can grant all repository actions available to the robot in the requested project. The builder therefore requires the issued token to grant exactly `pull,push` on the destination repository and expire within one hour. Harbor's default registry-token lifetime is 30 minutes, determined by its `token_expiration` setting. [Harbor authorization](https://github.com/goharbor/harbor/blob/v2.15.5/src/core/service/token/creator.go#L133-L173) · [Harbor token issuance](https://github.com/goharbor/harbor/blob/v2.15.5/src/core/service/token/authutils.go#L105-L147) · [Harbor defaults](https://github.com/goharbor/harbor/blob/v2.15.5/src/lib/config/metadata/metadatalist.go#L122)

Export must finish within the token lifetime because the lifecycle uses the supplied token directly. The lifecycle selects credentials by hostname, so a run image in another repository on the same Harbor may need a separate pull configuration. The default Paketo builder uses a public Docker Hub run image and lifecycle 0.21.30, which supports Bearer authentication. [Paketo builder metadata](https://github.com/paketo-buildpacks/builder-jammy-full/blob/v0.3.724/builder.toml) · [Lifecycle registry keychain](https://github.com/buildpacks/lifecycle/blob/v0.21.30/auth/keychain.go#L95-L132) · [Bearer transport](https://github.com/google/go-containerregistry/blob/v0.22.1/pkg/v1/remote/transport/bearer.go#L330-L346)

Without this option, Buildpack export continues to use `image.registry` credentials as before. Keep those credentials for existing registry operations, including BuildKit builds and temporary-image cleanup. When enabled, an exchange or scope validation failure fails export.

The public traP deployment manifest pins the upstream Harbor chart 1.19.5, whose application version is OSS 2.15.5. The registry's public system information reports `db_auth`. Its running patch version and registry-token lifetime require an authenticated check. OSS OIDC supports onboarded users, while 8gears lists Federated Robot Accounts as a commercial feature. A future Kubernetes federation setup would need to trust each builder cluster's issuer and validate its audience and ServiceAccount claims for registry push. The kubelet credential provider handles Pod image pulls. [traP Harbor deployment](https://github.com/traPtitech/manifest/blob/258c7750d218418f529dea21a24c02263ef61a3e/harbor/kustomization.yaml) · [Official chart](https://helm.goharbor.io/harbor-1.19.5.tgz) · [Harbor system information](https://github.com/goharbor/harbor/blob/v2.15.5/src/server/v2.0/handler/systeminfo.go#L41-L48) · [OSS OIDC](https://goharbor.io/docs/2.15.0/administration/configure-authentication/oidc-auth/) · [8gears release notes](https://container-registry.com/docs/release-notes/harbor/v2.15.12/?v=2.15) · [Kubelet credential providers](https://kubernetes.io/docs/tasks/administer-cluster/kubelet-credential-provider/)

## Upgrading from versions with the buildpack sidecar

Earlier versions ran buildpack builds in a "buildpack" sidecar of "ns-builder" (the `buildpack-helper` command).
The sidecar and `components.builder.buildpack.helper` / `remoteDir` are no longer used. To upgrade:

- Set `components.builder.buildpack.runtime` to `docker` or `k8s`. The builder does not start without it.
- With docker, mount the Docker socket in "ns-builder", give it a fixed hostname, and remove the "buildpack" service.
- With k8s, create the namespace for build pods and the builder's ServiceAccount, Role and RoleBinding, as the Helm chart does.
- With k8s, builds no longer run on the node of "ns-builder". If "ns-builder" is placed on particular nodes (such as build nodes with a taint, or nodes of an architecture),
  set the same placement in `components.builder.buildpack.k8s.nodeSelector` and `tolerations`.

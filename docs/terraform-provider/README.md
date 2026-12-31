# NeoShowcase Terraform provider

The [provider](../../pkg/infrastructure/terraform) uses the Gateway client generated in this repository.
It adapts [traP Community's provider](https://github.com/traP-jp/terraform-provider-neoshowcase/tree/d2fc5196f4fe571159ca1cb7f125afc6aba3fd15) under the [MIT license](../../pkg/infrastructure/terraform/LICENSE).

## Local development

Run these commands from the repository root. Terraform 1.11 or later is required for write-only attributes.
The local override uses `traptitech/neoshowcase` as the development address. It does not require a published Registry release.

```sh
bin=$(mktemp -d)
mise exec -- go build -o "$bin/terraform-provider-neoshowcase" ./cmd/terraform-provider-neoshowcase
fixture=pkg/infrastructure/terraform/testdata/terraform-validation
sed "s|@PROVIDER_DIRECTORY@|$bin|" "$fixture/terraform.tfrc.tmpl" > "$bin/terraform.rc"
export TF_CLI_CONFIG_FILE="$bin/terraform.rc"
mise exec terraform@1.17.3 -- terraform -chdir="$fixture" validate
```

Keep the override active in this shell for local testing. Skip `terraform init` for configurations that only use this local provider.
See the [quick start](docs/quickstart.md) for authentication and the [examples](examples/) for configuration.
Unset `TF_CLI_CONFIG_FILE` when finished.

## Tests

```sh
mise exec -- go test ./cmd/terraform-provider-neoshowcase ./pkg/infrastructure/terraform/...
mise exec terraform@1.17.3 -- go test -count=1 -tags=integration ./pkg/infrastructure/terraform/...
```

The integration test builds the plugin and runs Terraform against a local Connect test server.
It checks data source results, in-place updates, SSH key replacement, secret rotation, clean plans and destroy without accessing a NeoShowcase deployment.

## Reference

- [Provider](docs/index.md)
- [Repository](docs/resources/repository.md) and [application](docs/resources/application.md) resources
- [SSH public key](docs/resources/user_key.md) resource
- [Current user](docs/data-sources/current_user.md) and [system info](docs/data-sources/system_info.md) data sources
- [User](docs/data-sources/user.md), [repository](docs/data-sources/repository.md) and [Git refs](docs/data-sources/repository_refs.md) data sources
- [Application](docs/data-sources/application.md) and [build](docs/data-sources/build.md) data sources

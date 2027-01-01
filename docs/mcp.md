# Remote MCP

The Gateway serves a [Streamable HTTP](https://modelcontextprotocol.io/specification/latest/basic/transports/streamable-http)
endpoint at `/mcp` when enabled. Clients need support for a manually configured Bearer token.
There is no OAuth login flow for MCP clients.

## Connect a client

1. Open **Settings → MCP Tokens → New MCP Token** in the dashboard.
2. Name the client, choose a lifetime of 1–30 days and select 1–100 applications you own.
   Tokens are read-only by default. Enable build history and application control
   independently as needed.
3. Copy the server URL and the token. The token is displayed once. Store it in a secret manager.
4. Configure the client to send `Authorization: Bearer <token>` over HTTPS.
   For example, expose the token as `NEOSHOWCASE_MCP_TOKEN` to [Codex](https://developers.openai.com/codex/mcp)
   and add this entry to its configuration, replacing the example host.

```toml
[mcp_servers.neoshowcase]
url = "https://ns.example.org/mcp"
bearer_token_env_var = "NEOSHOWCASE_MCP_TOKEN"
```

Use **Revoke** in Settings to stop new requests immediately. Signing out of the
dashboard does not revoke a token. Issue a new token to change its permissions.

| Tool | Arguments | Returned information |
| --- | --- | --- |
| `list_applications` | None | Selected applications the issuer still owns |
| `get_application` | `application_id` | ID, name, desired running state and container state |
| `list_builds` | `application_id` | Up to 20 latest builds, newest first |
| `get_build` | `application_id`, `build_id` | IDs, status and timestamps |
| `start_application` | `application_id` | Acceptance of a start or restart request |
| `stop_application` | `application_id` | Acceptance of a stop request |

The list tools return objects with an `applications` or `builds` array, including
when the array is empty. Use the application ID to distinguish apps with the same
name. Settings shows each selected ID with its name and Git ref while you own it.

Build tools require the optional build permission. Application control lets the
client start and stop selected applications without further approval from the
Gateway. Starting a running application restarts it. Each start refreshes the
repository and can trigger builds and deployments for other running applications
that track the same repository. Stopping interrupts service. An `accepted` result
means the request succeeded, but the deployment may still be in progress.
Check `get_application` before retrying a failed request because the desired state
may already have changed.

Administrator privileges do not extend the selection. Losing ownership removes
access, and regaining ownership restores it while the grant remains valid.
Logs, environment variables, deployment configuration, artifacts and all other
write operations are excluded.

## Deploy

MCP is disabled by default. Apply the [database schema](../migrations/schema.sql)
before enabling it. The Gateway stores a SHA-256 digest of each random token.
The `scopes` column holds a JSON array with `applications:read` and any
optional scopes (`builds:read` and `applications:control`).
Keep the existing trusted authentication proxy in front of the dashboard and
Connect API, including token management. The proxy must supply the authenticated
traQ account name and overwrite any user-supplied identity header. Prevent
direct access to the Gateway from untrusted networks.

Configure a dedicated directory credential that can call
`GET /api/v3/users?name=...` on the same traQ instance. Use a dedicated account
with a user-bound `read` token and minimal access to other resources.
The traQ read scope grants more than directory access. Avoid personal credentials
and write-capable bots. In local tests of traQ v3.34.1 the client credentials grant
issued a token but the user lookup did not succeed. Keep MCP disabled if a suitable
credential is unavailable.

Mount the raw directory token as a file readable only by the Gateway.
Restart the Gateway after rotating the file. The following fragment belongs
in the NeoShowcase configuration.

```yaml
components:
  gateway:
    mcp:
      enabled: true
      traQOrigin: https://q.trap.jp
      traQTokenFile: /opt/mcp/token
```

For Helm, create a Secret with a `token` key and set these values.

```yaml
gateway:
  mcp:
    enabled: true
    traQOrigin: https://q.trap.jp
    existingSecret: ns-mcp-directory
```

When the chart manages the IngressRoute it adds an exact `/mcp`
route. For separately managed ingress, route only that exact path to the
Gateway over the existing HTTP service. Preserve the Authorization header,
bypass browser login on this route, terminate TLS at the edge and avoid logging
credentials or response bodies. Leave the Connect, webhook and login routes unchanged.

Each token issuance and authenticated MCP request checks the traQ account.
Only a single matching active human account is accepted. The traQ UUID must
match the one bound at issuance. Directory failures deny access without falling
back to a cached identity. The directory credential stays on the Gateway.
Incoming MCP tokens are never forwarded to traQ.

## Local testing

### Check client compatibility

Run `mise run test:mcp:compat` to check all four permission combinations with
the [MCP Inspector CLI](https://github.com/modelcontextprotocol/inspector).
Mise installs the pinned Inspector version for this task on first use.
The test starts its own loopback servers with sample data and a dummy token,
checks the exact tool names returned by `tools/list --strict`, and calls every
allowed tool. Start and stop calls only affect test doubles. No dashboard,
database or real credentials are required.

### Try the tools with Codex

Run `mise run test:mcp` from the repository root. Copy the printed command
into another terminal to start your own Codex CLI session with the temporary
`neoshowcase_local` server. The command leaves your saved configuration alone.
Codex is never started by the test suite.

Ask Codex to “Use neoshowcase_local to list my applications and check the
latest build of Bookshop.” Expect one running application and a successful
build. The server listens on loopback until Ctrl+C or one hour has elapsed.

This uses the real MCP handler with sample data and a dummy bearer token.
It requires no Docker, traQ account or PAT. To test token issuance and
directory checks, use the full development environment below.

### Run the Gateway with traQ

Use an isolated test traQ instance with an account matching the development
proxy user. The default development proxy shares one identity across browsers.
Keep this setup private and use test data only.

```sh
export NS_MCP_TRAQ_ORIGIN=https://traq.test.example.org
export NS_MCP_TRAQ_TOKEN_FILE=/absolute/path/to/test-credential
docker compose -f compose.yaml -f .local-env/compose/compose-mcp.yaml up
```

The [browser journey](../dashboard/e2e/journeys/manage-mcp-tokens.spec.ts)
uses the real Gateway and MariaDB with a fake directory. It needs no traQ credential.

## Replacing personal access tokens

The Gateway currently ships only the PAT implementation. To migrate to an
external authorization server, replace the authenticator in
[`provideMCPAuth`](../cmd/providers.go). Validate the issuer, MCP audience,
token validity and `applications:read` scope before returning a
[`Grant`](../pkg/usecase/mcp/service.go). Map the issuer and subject to a
NeoShowcase user, resolve explicit application IDs and enable build reads
only for `builds:read`. Enable application control only for `applications:control`.
The tools still check current ownership on each call.

Leave `PersonalTokens` nil to disable issuance, listing and revocation.
The dashboard uses `SystemInfo.mcp_enabled` to show the token settings.
The `/mcp` route depends only on the authenticator.

When retiring PATs, remove the token repository from Gateway wiring and
the traQ directory credential requirement from Helm and Compose. Add a
public route for protected resource metadata and advertise it in the
Bearer challenge. Keep the dashboard and Connect API behind the login proxy.

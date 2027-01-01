# MCP server

[community-plus-mcp](https://github.com/taha2samy-3/community-plus-mcp) lets an AI assistant work with your SigNoz through the [Model Context Protocol](https://modelcontextprotocol.io). You ask in plain words, for example:

- "Which services had the most errors in the last hour?"
- "Show me what dropping health check logs in the `prod` cluster would remove."
- "Which collectors did not accept the last change, and why?"

It is a fork of the SigNoz MCP server under the Apache 2.0 license. It keeps the original tools for logs, traces, metrics, dashboards, alerts and saved views, and adds 31 tools for collectors and pipelines.

## Setup

You need Docker, and Community Plus `v0.158.0-plus.4` or newer.

1. In SigNoz, open **Settings → Service Accounts**, create an account and add a key. The role of the account limits what the assistant can do:

   | Role | Can do |
   |---|---|
   | Viewer | Read data and the state of collectors, and preview pipelines |
   | Editor | Also change dashboards, alerts, saved views and SigNoz log pipelines |
   | Admin | Also change collectors, sources, pipelines and secrets, and export or import them |

   Start with a viewer key.

2. Add the server to your MCP client. Most clients use this format:

   ```json
   {
     "mcpServers": {
       "signoz": {
         "command": "docker",
         "args": [
           "run", "-i", "--rm", "--network", "host",
           "-e", "SIGNOZ_URL", "-e", "SIGNOZ_API_KEY",
           "ghcr.io/taha2samy-3/community-plus-mcp:latest"
         ],
         "env": {
           "SIGNOZ_URL": "http://localhost:8080",
           "SIGNOZ_API_KEY": "your-api-key"
         }
       }
     }
   }
   ```

   `--network host` lets the container reach a SigNoz on the same Linux computer. Remove it if SigNoz has another address.

   The file holds the key, so keep it out of Git.

3. Restart the client and ask: "List my collector clusters."

### Without Docker

With Go 1.26 or newer, build the server and use the path of the binary as `command`, without `args`:

```bash
git clone https://github.com/taha2samy-3/community-plus-mcp.git
cd community-plus-mcp
go build -o signoz-mcp-server ./cmd/server
```

### Over HTTP

To run one server for several clients:

```bash
SIGNOZ_URL=http://localhost:8080 \
TRANSPORT_MODE=http \
MCP_SERVER_HOST=127.0.0.1 \
MCP_SERVER_PORT=8000 \
./signoz-mcp-server
```

Clients connect to `http://localhost:8000/mcp` and send their own key in the `SIGNOZ-API-KEY` header. If you set `SIGNOZ_API_KEY` on the server instead, everyone who can reach the port has the permissions of that key.

Without `MCP_SERVER_HOST` the server listens on all interfaces. `/livez` and `/readyz` are for health checks. All settings, and sign-in through the browser, are in the [README of the server](https://github.com/taha2samy-3/community-plus-mcp/blob/main/README.md#environment-variables).

## Added tools

All names start with `signoz_`.

| Area | Tools |
|---|---|
| Clusters | `list_collector_clusters`, `get_collector_cluster`, `create_collector_cluster`, `update_collector_cluster`, `delete_collector_cluster`, `rotate_collector_cluster_token`, `get_collector_changes`, `apply_collector_cluster`, `get_collector_telemetry`, `get_collector_install_command` |
| Sources | `list_collector_sources`, `get_collector_source`, `create_collector_source`, `update_collector_source`, `delete_collector_source` |
| Pipelines in the clusters | `list_collector_pipelines`, `preview_collector_pipeline`, `create_collector_pipeline`, `update_collector_pipeline`, `delete_collector_pipeline`, `reorder_collector_pipelines` |
| Secrets | `list_collector_secrets`, `create_collector_secret`, `update_collector_secret`, `delete_collector_secret` |
| Export and import | `export_collector_settings`, `import_collector_settings` |
| SigNoz log pipelines | `list_log_pipelines`, `preview_log_pipeline`, `apply_log_pipeline`, `rollback_log_pipeline` |

The [README of the server](https://github.com/taha2samy-3/community-plus-mcp/blob/main/README.md#collector-tools) lists the parameters of each tool, the steps of pipelines and the kinds of sources.

## Change a pipeline safely

Saving a source or a pipeline changes nothing in a cluster until it is applied:

1. **Preview** the steps on recent data: `signoz_preview_collector_pipeline`.
2. **Save** them: `signoz_create_collector_pipeline` or `signoz_update_collector_pipeline`.
3. **Review** what changes in the cluster: `signoz_get_collector_changes`.
4. **Apply** all saved changes of the cluster: `signoz_apply_collector_cluster`.
5. **Check** that the collectors accepted them: `configState` in `signoz_get_collector_cluster`.

Applying sends everything that is saved for the cluster, including changes that somebody else saved. Data that a step drops is not stored and cannot be restored.

SigNoz log pipelines have no separate apply step. `signoz_apply_log_pipeline` and `signoz_rollback_log_pipeline` only show the change unless they are called with `dryRun=false`. Do not edit these pipelines in two places at once: the version check cannot stop every conflict.

## Secrets

- SigNoz never returns the value of a stored secret.
- A secret that you give to the assistant, and the token of a new cluster, pass through the conversation and the provider of the AI model. To avoid that, create them under **Settings → Collectors** and let the assistant use the secret by its name.

## Limits

- Tools for features that Community Plus does not have, such as ingestion keys, return an error.
- Searching audit events finds nothing, because the server does not store them yet.
- Users, roles, two-factor codes and login providers cannot be managed through MCP.

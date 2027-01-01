# What this fork adds

Everything that Community Plus has on top of the MIT-licensed Community Edition of SigNoz `v0.158.0`. Nothing here needs a license. All of it is in `v0.158.0-plus.5`, except the [MCP server](mcp.md), which has its own repository.

- [Login](#login)
- [Collectors](#collectors)
- [Pipelines](#pipelines)
- [MCP server](#mcp-server)
- [Database](#database)
- [Interface](#interface)
- [Fixes](#fixes)
- [Performance](#performance)
- [Installation and releases](#installation-and-releases)
- [Not included](#not-included)

## Login

| Feature | What it does | Guide |
|---|---|---|
| OpenID Connect | Login through any provider, such as Keycloak, Authentik or Microsoft Entra ID, configured per email domain | [oidc.md](oidc.md) |
| SAML 2.0 | Login through providers without OpenID Connect | [saml.md](saml.md) |
| Two-factor codes | A code from an authenticator app after the password, with recovery codes | [totp.md](totp.md) |

## Collectors

**Settings → Collectors** manages the OpenTelemetry collectors of several clusters and machines. They connect to SigNoz over OpAMP, so a cluster needs no open port. Guide: [add-collectors.md](add-collectors.md).

| Feature | What it does |
|---|---|
| Install | One command for Kubernetes, Linux, Docker or Windows, or parts for a collector that you already have. The page shows when it connects and which data arrives |
| Sources | Prometheus endpoints, machine metrics, log files, Windows events, pod logs, node metrics, cluster events, web page checks, and databases such as PostgreSQL, MySQL, MongoDB and Redis. What must be read once is read by one collector |
| Overview | Where data comes from, how much each pipeline drops, and how much is stored |
| Numbers | CPU, memory, disk queue and sent data of every collector |
| Secrets | Stored encrypted and never shown again, or read from files in the cluster |
| Review and apply | Nothing changes in a cluster until an administrator applies it. The review shows what changes and which alerts read a changed field |
| Rounds | New settings go to one collector, then five, then the rest, and stop when one refuses them |
| Versions | Compare and go back to an earlier version |
| Queue on disk | Up to 512 MB for each collector while SigNoz cannot be reached |
| Cluster tokens | Each cluster has its own token, shown once. Replacing it disconnects collectors that still use the old one |
| Export and import | Clusters, sources and pipelines as a YAML file, with a preview of every change. It never holds the values of secrets. See [collector-settings.md](collector-settings.md) |

Viewers and editors see the state and can try pipelines. Only administrators change settings.

To save secrets, the server needs an encryption key. The Compose file creates one. Other installations set `SIGNOZ_COLLECTOR_SECRETS_KEY` or `SIGNOZ_COLLECTOR_SECRETS_KEY_FILE`, see [install.md](install.md#switch-from-signoz).

Design and next steps: [COLLECTORS.md](COLLECTORS.md), [COLLECTORS-UI.md](COLLECTORS-UI.md) and [COLLECTORS-ENTERPRISE.md](COLLECTORS-ENTERPRISE.md).

## Pipelines

Pipelines change data in the collectors, before it is sent and stored. They are on the **Pipelines** page beside the logs, traces and metrics Explorer. Guide: [pipelines.md](pipelines.md).

| Signal | Steps |
|---|---|
| Logs | Parse JSON, `key=value`, a regex or Grok, set severity, set the time from any layout, link to a trace, set, map, rename and remove fields, mask, drop, keep, sample |
| Traces | Set, map, rename and remove fields, mask, drop, keep, and sample whole traces with a percentage for each condition |
| Metrics | Set, map, rename and remove labels, join the series that become equal, rename metrics, drop, keep |

- **One filter** for each pipeline, in the language of the Explorer, with suggestions in every field.
- **Live preview:** your own recent data before and after, while you edit, with the step that changed each field.
- **SigNoz pipelines** for logs, which run on the server, are on the same page below those of the clusters. **Move from SigNoz** copies them to the collectors as steps.

Dropped data is not stored and cannot be restored.

## MCP server

AI assistants can query SigNoz and manage collectors and pipelines through [community-plus-mcp](https://github.com/taha2samy-3/community-plus-mcp). See [mcp.md](mcp.md).

## Database

The server can keep its settings in PostgreSQL instead of SQLite:

```bash
SIGNOZ_SQLSTORE_PROVIDER=postgres
SIGNOZ_SQLSTORE_POSTGRES_DSN='postgres://user:password@host:5432/signoz?sslmode=require'
```

It starts on an empty database, and permissions are stored there too. Metrics, logs and traces stay in ClickHouse.

## Interface

| Where | What is different |
|---|---|
| Menu | Items are real links, so middle click and "Open in new tab" work |
| Browser tabs | Named after the open service, metric, dashboard, alert or saved view |
| Logs | Fields can be pinned in the details or added as a column. Very long messages are folded, and long values can be copied in full |
| Traces | Full screen for trace details |
| Metrics | Steps below 60 seconds, for ranges up to 5 hours |
| ClickHouse editor | Full screen |
| Time zone | Can come from the link, for example `?tz=UTC` |
| Narrow windows | "Run Query" and the time picker stay inside the window |
| Fonts | Come from your server instead of Google Fonts |
| Audit Logs page | Loads more entries, can refresh by itself, and links to what was changed. It has no data yet, see [Not included](#not-included) |

## Fixes

- **Queries:** groups with swapped or unusual label values are not merged into one series.
- **PromQL:** a very small step over a long range uses the limit and shows a warning, instead of returning too many points.
- **Metrics:** the smallest allowed step follows the range that is read, also with a time shift.
- **Logs:** scrolling does not repeat or skip rows when new logs arrive, columns with similar names show the right value, and live tail stops when you leave.
- **Exceptions:** a changed filter goes back to the first page.
- **Services** with a percent sign in their name open correctly.

## Performance

Measured against SigNoz `v0.157.2` for the first release:

| | Change |
|---|---|
| Memory allocated by a typical request | 59% less |
| Time of a typical request | 15% faster |
| Opening a trace of 5,000 spans | 30% faster |
| Peak memory | 3% higher |

Every pull request that changes code is compared with a baseline. See [benchmarks.md](benchmarks.md).

## Installation and releases

- One Compose file for a complete installation, or a new image for an existing one: [install.md](install.md).
- Images for `amd64` and `arm64` at `ghcr.io/taha2samy-3/community-plus`.
- Ports listen only on `127.0.0.1` until you open them.
- Usage statistics and analytics are off in the Compose file.
- [Release notes](releases/) for every version.

## Not included

| Feature | State |
|---|---|
| Audit events | The page exists, but the server does not store events yet. Planned in the [roadmap](ROADMAP.md) |
| Custom roles and access per dashboard | [Deferred](DEFERRED.md). The built-in admin, editor and viewer roles work |
| Public dashboards | [Deferred](DEFERRED.md) |
| Anomaly alerts, ingestion keys and other licensed features | Not available |

# Community fork

This is an unofficial fork of [SigNoz](https://github.com/SigNoz/signoz). It is not affiliated with or supported by SigNoz Inc. It adds features to the MIT-licensed Community Edition, such as login through OpenID Connect and SAML, control of OpenTelemetry collectors, and PostgreSQL.

- [What this fork adds](FEATURES.md): the full list, and what is not included
- [Install and upgrade](install.md): one Compose file for a new installation, or a new image for an existing one
- [Login with OpenID Connect](oidc.md): setup for Keycloak, Authentik and Microsoft Entra ID
- [Login with SAML 2.0](saml.md): setup for Keycloak, Microsoft Entra ID, Okta and Authentik
- [Two-factor codes](totp.md): a second step for password login
- [Collectors](add-collectors.md): install, sources, and safe changes
- [Pipelines](pipelines.md): change or drop data before it is stored
- [Export and import collector settings](collector-settings.md): as YAML, for Git, backups or another SigNoz
- [MCP server](mcp.md): query SigNoz and manage collectors from an AI assistant
- [Pipelines: faults and plan](PIPELINES-FIX.md): what was wrong with the collector pipelines, and how it was fixed
- Collector design: [plan](COLLECTORS.md), [interface](COLLECTORS-UI.md) and [enterprise level](COLLECTORS-ENTERPRISE.md)
- [Roadmap](ROADMAP.md): what is planned, in which order, and why
- [Phases 2](Phases%202/README.md): Phase 2 working notes and [decision log](Phases%202/DECISIONS.md)
- [Deferred](DEFERRED.md): features postponed for now (OpenFGA custom roles, public dashboards)
- [Benchmarks and flame graphs](benchmarks.md): how performance is measured

## Branches

| Branch | Purpose |
|---|---|
| `community-plus` | The fork. All work goes here. Based on upstream `v0.158.0`. |
| `upstream` | One commit per SigNoz release, without enterprise code. Never edited by hand. |
| `bench-results` | Pictures for the performance reports. Written by CI. |

## Licensing rules

Upstream licenses everything under `ee/` and `cmd/enterprise/` under the [SigNoz Enterprise License](https://github.com/SigNoz/signoz/blob/main/ee/LICENSE). Everything else is MIT.

1. `ee/` and `cmd/enterprise/` are removed from this branch and must not come back. The `license-guard` CI job enforces this.
2. Do not copy, translate or paraphrase enterprise code, including from the git history or from upstream. If you have read the enterprise implementation of a feature, do not write that feature here.
3. Build from the MIT-licensed code in this branch, public documentation and public specifications.
4. Keep the `LICENSE` file and its copyright notice.

## CI

| Workflow | Runs on | What it does |
|---|---|---|
| `community-ci` | every push and pull request | License guard, Go build, vet and tests, generated files, frontend types, lint, format and tests, Docker image build |
| `community-release` | version tags, and pull requests that change the installation | Builds the server for amd64 and arm64 and tests it as a complete stack. For a tag, publishes the image and a GitHub release |
| `community-integration` | every pull request | Python integration tests of login and a few other suites, against a server built from `cmd/community` |
| `community-bench` | every push and pull request that changes code | Compares performance with a baseline, and reports it as a comment with flame graphs |

The upstream workflows were removed: they need the private `signoz/primus` repository, or SigNoz credentials for Docker Hub, GoReleaser Pro and Sentry.

The Python integration tests in `tests/integration` build their image from `cmd/community/Dockerfile.integration`. CI runs a part of them with SQLite; the suites are listed in the matrix of `community-integration.yaml`. The workflow leaves out tests that activate a license or create custom roles, because this fork has none of these. Before adding a suite to the matrix, check that it does not call `add_license`.

## Updating to a new upstream release

The history of SigNoz is not in this repository, because it contains enterprise-licensed code. The `upstream` branch has one commit per SigNoz release instead, without that code and without the upstream workflows.

```bash
git fetch --no-tags https://github.com/SigNoz/signoz refs/tags/vX.Y.Z:refs/tags/vX.Y.Z
git checkout upstream
git rm -rq .
git checkout vX.Y.Z -- .
git rm -rqf ee cmd/enterprise .github/workflows
git commit -m "chore: import SigNoz vX.Y.Z"
git push origin upstream
git checkout -b sync-vX.Y.Z community-plus
git merge upstream
```

Then set `UPSTREAM_BASE` and `UPSTREAM_VERSION` in the `community-*.yaml` workflows to the new commit of `upstream`, and open a pull request into `community-plus`.

Database migrations of this fork are numbered from `9001`. The number identifies a migration: with a number that upstream also uses, one of the two would never run.

Do not push upstream `v*` tags to this repository.

## Publishing a release

Versions are named after the upstream version they are based on: `v0.158.0-plus.1`, `v0.158.0-plus.2`, and so on.

1. Add `docs/community/releases/<version>.md` with the release notes, and merge it.
2. Wait until `community-ci` has passed on `community-plus`.
3. Push the tag: `git tag <version> origin/community-plus && git push origin <version>`.

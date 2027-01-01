# Install and upgrade

The image is `ghcr.io/taha2samy-3/community-plus`, for amd64 and arm64. Tags are the versions on the [releases page](https://github.com/taha2samy-3/community-plus/releases), and `latest`.

## New installation

You need Docker with Compose 2.23.1 or later, and about 4 GB of free memory.

```bash
mkdir community-plus && cd community-plus
curl -fsSLO https://github.com/taha2samy-3/community-plus/releases/latest/download/compose.yaml
docker compose up -d
```

1. Open <http://localhost:8080> and create the first account. It is the administrator.
2. Send OpenTelemetry data to port `4317` (gRPC) or `4318` (HTTP). The collector accepts data after the first account exists.

Settings go into a file named `.env` next to `compose.yaml`:

| Variable | Default | Meaning |
|---|---|---|
| `EXTERNAL_URL` | `http://localhost:8080` | The address that people open. Used in links and for single sign-on |
| `PORT` | `8080` | Port of the web interface |
| `LISTEN_ADDRESS` | `127.0.0.1` | Who can open the web interface. `0.0.0.0` is every computer that reaches this one |
| `OTLP_LISTEN_ADDRESS` | `127.0.0.1` | Who can send data to ports 4317 and 4318 |
| `VERSION` | the release of the file | Image tag |

Secrets that you type under Settings → Collectors are encrypted with a key that the first start creates. Keep a copy of it apart from the database backup, because nobody can read the secrets without it:

```bash
docker compose exec signoz cat /keys/collector-secrets
```

At first only this computer can use the three ports. To open the server to a network:

1. Create the first account before anything else, because whoever does it is the administrator.
2. Put a reverse proxy with HTTPS in front of port 8080. Directly on the same computer it needs no change. A proxy in a container joins the network `community-plus_default` and uses `http://signoz:8080`. Set `LISTEN_ADDRESS` only if it runs on another computer.
3. To receive data from other computers or containers, set `OTLP_LISTEN_ADDRESS` to an address that they reach, and limit with a firewall who can: the collector has no login.

## Switch from SigNoz

An existing installation of SigNoz `v0.158.0` or older only needs another image for its server. The data stays where it is.

1. Back up the database of the server: `/var/lib/signoz/signoz.db`, or the PostgreSQL database.
2. In your Compose file or Helm values, replace `signoz/signoz:<version>` or `signoz/signoz-community:<version>` with `ghcr.io/taha2samy-3/community-plus:<version>`.
3. To save secrets under Settings → Collectors, set `SIGNOZ_COLLECTOR_SECRETS_KEY` on the server to the output of `openssl rand -base64 32`. Keep a copy of this key.
4. Start the server again.

Features that need a SigNoz licence stop working. To go back, restore the backup: an older or original server may not start with a database that a newer one has changed.

## Upgrade

1. Read the release notes and back up the database, as above.
2. Download the new `compose.yaml`, or change the image tag. Files after `v0.158.0-plus.1` listen only on `127.0.0.1`: if other computers use the ports, set `LISTEN_ADDRESS` and `OTLP_LISTEN_ADDRESS`.
3. Run `docker compose up -d`.

## Remove

`docker compose down` keeps the data. `docker compose down -v` deletes it.

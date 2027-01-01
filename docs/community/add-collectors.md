# Collectors

Add and control OpenTelemetry collectors from **Settings → Collectors**. They connect to SigNoz, so their cluster or machine needs no open port for that.

## Add collectors

**Add collectors** asks where they run and what they collect, and gives one command. The same page then shows when the first collector connects and which data arrives.

![Add collectors](images/pipelines/add-collectors.png)

| Platform | The command | What it installs |
|---|---|---|
| Kubernetes | `kubectl apply` | One collector on every node, two gateway copies for the data of apps, and one collector for what must be read once. In the namespace `signoz-collector` |
| Linux | A script, as root. Needs systemd | The service `signoz-collector`, from the official releases, with checked checksums |
| Docker | A script with Docker Compose | One container |
| Windows | PowerShell, as administrator | The service `SigNoz collector` |
| Your own | Parts for the config of your collector | Nothing. SigNoz shows its state and never changes its settings |

- The command holds the token of the cluster, which SigNoz shows only once. Keep a copy to add more machines. **New token** replaces it.
- Collectors run unmodified OpenTelemetry Collector Contrib `0.167.0` with its supervisor.
- **Send data to** must be an address of SigNoz that the collectors reach, such as `https://signoz.example.com:4318`.

## Sources

Every collector takes metrics, logs and traces of apps over OTLP on the ports 4317 and 4318. Add the rest under **Sources**:

| Source | Read by |
|---|---|
| Machine metrics, log files, Windows events | Every machine |
| Pod logs, node and pod metrics | The collector of each node |
| Cluster events, cluster state | One collector |
| Prometheus endpoint, web page check, PostgreSQL, MySQL, MongoDB, Redis, Memcached, RabbitMQ, Elasticsearch, NGINX, Apache | One collector |

What one collector reads is never stored twice. In a group of machines, the first one that you add reads the addresses, and the others only themselves. The page chooses this for you, and you can change it under **What it reads**.

Passwords are [secrets](FEATURES.md#collectors): stored encrypted, or read from files in the cluster.

## See what happens

- **Overview** shows where data comes from, how much each pipeline drops, and how much is stored.
- **Collectors** shows every collector with its machine, version, CPU, memory and what it sent. Open one for its charts and sources.

![Collectors](images/pipelines/collectors.png)

Collectors that were gone for 7 days are removed from the list when a new one connects.

If SigNoz cannot be reached, each collector keeps up to 512 MB on its disk and sends it later. In Kubernetes, gateway copies keep it only as long as their pod exists.

## Apply changes

Sources and pipelines are saved first and do nothing yet. **Review and apply** shows what changes, what it does to your data, and which alerts read a changed field.

![Review and apply](images/pipelines/apply.png)

- One collector gets the new settings first, then five more, then the rest. The next round starts when the one before runs well.
- A collector that cannot start with them goes back to its last good settings, and the rest do not get them.
- **Go back** sends an older version again, as a new version.

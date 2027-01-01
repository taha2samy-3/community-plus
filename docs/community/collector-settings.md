# Export and import collector settings

Keep the settings of your collectors in Git, back them up, or copy them to another SigNoz. Only administrators can do this.

| Where | What **Export** saves |
|---|---|
| **Settings → Collectors → Export all** | Clusters with their labels, sources, all pipelines, and the names of the secrets that sources use |
| **Pipelines** beside the metrics, traces or logs Explorer, and **Settings → Collectors → Pipelines** | The pipelines of that signal |

The file never has the value of a secret or the token of a cluster. An address with a username or password in it is refused. Other text, such as labels, patterns and the query of a URL, is saved as you wrote it, so keep secrets out of it.

The largest file is 4 MB.

## Import

Choose the file, or paste it. SigNoz shows what is new and what changes before you confirm.

- Everything is matched by name. What is not in the file stays as it is, and nothing is deleted.
- Pipelines get the order of the file. Those that are not in the file keep their place.
- For a cluster that does not exist here, create it or use another one. A file with the pipelines of one signal has only the names of clusters, so there you must choose another one.
- Enter the values of secrets that do not exist here. Existing secrets do not change.
- Everything is saved, or nothing if a part is refused.
- If somebody changes the settings while you look at the preview, the import is refused and you see the new changes first.
- A source or pipeline without `enabled` is turned on.
- Collectors get the settings when you **Apply** their cluster.

A new cluster has no collectors yet. Use **Add collectors** on it to get the install command.

## API

| Request | Result |
|---|---|
| `GET /api/v1/collectors/settings` | `yaml` with everything. Add `?signal=logs`, `metrics` or `traces` for the pipelines of one signal |
| `POST /api/v1/collectors/settings` | Imports `yaml`. With `"dryRun": true` it only returns the changes |

`clusters` maps the name of a missing cluster to one that exists, and `secretValues` has the value of each missing secret by name:

A dry run returns a `revision`. Send it with the import, and it is refused with status 409 if the settings changed after the dry run. Without it, the import uses what is there at that moment.

```json
{
  "yaml": "version: 1\n...",
  "clusters": { "old-prod": "prod" },
  "secretValues": { "payments-token": "..." },
  "revision": "...",
  "dryRun": false
}
```

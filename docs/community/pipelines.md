# Pipelines

A pipeline changes data in your collectors, before it is sent and stored: a **filter** that chooses the data, and **steps** that run from top to bottom. Data that the filter does not choose passes through unchanged.

Open **Pipelines** beside the logs, traces or metrics Explorer, or **Settings → Collectors → Pipelines**.

![A pipeline with an open step](images/pipelines/step-suggestions.png)

- **Left:** the filter and the steps. The blue column is the data that is left, and it gets narrower where a step drops something.
- **Right:** your own recent data before and after, with the number of the step that changed each field. It changes while you edit.
- **Click a field** in the data to hide, rename, copy or remove it, to drop or keep what has its value, or to add it to the filter.
- **Drag a step** by its handle to change the order.

Nothing changes in a cluster until an administrator [applies](add-collectors.md#apply-changes) it. Dropped data is not stored and cannot be restored.

## Filter

Filters and conditions use the language of the Explorer, with suggestions from your data:

```
service.name = 'checkout' AND (severity_text IN ['ERROR', 'WARN'] OR body CONTAINS 'timeout')
```

Operators: `=`, `!=`, `<`, `<=`, `>`, `>=`, `IN`, `LIKE`, `ILIKE`, `CONTAINS`, `REGEXP`, `BETWEEN`, `EXISTS`, and `NOT`. An empty filter chooses everything.

When an attribute and a resource field have the same name, write `attribute.<name>` or `resource.<name>`.

## Steps

| Step | Logs | Traces | Metrics | What it does |
|---|---|---|---|---|
| Parse | yes | | | Reads fields out of JSON, `key=value` text, a regex or a Grok pattern. A prefix keeps them apart from other fields |
| Set severity | yes | | | Turns words such as `err` into a severity |
| Set time | yes | | | Uses the time that is written in a field, in [any layout](#time-layouts) |
| Link to trace | yes | | | Reads the trace ID, span ID and flags from fields, so that the log opens from its trace |
| Set fields | yes | yes | labels | Writes a fixed value or the value of another field. Choose what happens when the field already has one |
| Map values | yes | yes | labels | Replaces values, such as `500` by `failed`, in the same field or another |
| Rename | yes | yes | labels and metrics | Gives a field another name |
| Remove | yes | yes | labels | Deletes fields by name or regex, or all except the ones you list |
| Mask | yes | yes | | Hides emails, card numbers, passwords, phone numbers, IBANs, IP addresses or your own pattern, as `****` or as a hash |
| Drop, Keep only | yes | yes | yes | Throws away what matches, or what does not |
| Sample | yes | whole traces | | Keeps a percentage. Rules give their own percentage to what they match, and the first match decides |

**Only when** limits a step to data that matches a condition.

### Time layouts

**Detect it** reads ISO 8601 and Unix times. For other times, write the layout:

| Time | Layout |
|---|---|
| `2027-01-31 10:00:00,123` | `%Y-%m-%d %H:%M:%S,%f` |
| `31/Jan/2027:10:00:00 +0200` | `%d/%b/%Y:%H:%M:%S %z` |
| `Jan 31 10:00:00` | `%b %d %H:%M:%S` |

Choose a time zone for times that do not name one. It is UTC otherwise. A time that does not fit the layout leaves the log as it was.

![A time in the layout of Python](images/pipelines/time-layout.png)

### Traces

**Sample whole traces** keeps all spans of a trace or none. Its rules can also use `trace_duration_ms`. Several of them run one after the other, so a trace must pass all of them. In Kubernetes, all spans of a trace go to the same gateway copy first.

Requests can be counted before sampling. They are stored as the metrics `traces.span.metrics.calls` and `traces.span.metrics.duration`. The **Services** page still counts the spans that are stored.

**Drop** works on single spans, so a trace can lose a part. Sample whole traces if you want to avoid that.

### Metrics

Series can become equal when a label is removed. Choose how to join them: add up, average, highest or lowest. Without it, several series have the same labels, and charts can be wrong.

![Removing labels](images/pipelines/metric-labels.png)

## Move from SigNoz

**SigNoz pipelines** run on the server after data is sent. To run them in your collectors instead:

1. Open **Pipelines** beside the logs Explorer and choose **Move from SigNoz**.
2. Choose the clusters and the pipelines. The table says what is different or cannot move.
3. Copy them, and check each one on your own logs.
4. [Apply](add-collectors.md#apply-changes) them to your clusters.
5. Turn off the old ones.

The old pipelines are not changed. They act on the logs of every cluster, so keep them on until each cluster that needs them sends its logs through a collector.

![Moving pipelines from SigNoz](images/pipelines/move-from-signoz.png)

## From an older version

Rules of `v0.158.0-plus.3` and earlier show up as steps with the same result, and are saved as steps the next time that you save the pipeline. Old files can still be imported. Two old "Keep only" rules in different pipelines still drop what does not match both: give each pipeline a filter to fix that.

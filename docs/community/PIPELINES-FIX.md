# Pipelines and collectors: what was wrong, and the plan to fix it

The collector pipelines of `v0.158.0-plus.3` ran, but their model was wrong: every rule carried its own conditions, and the actions were too weak for real work. This is the list of faults and the order in which they were fixed.

Status: built. The guides are [pipelines.md](pipelines.md) and [add-collectors.md](add-collectors.md). Not built yet: which **dashboards** use a field (fault 21, alerts are shown), and how many values each label has.

## Faults

| # | Fault | What happens | How it should work |
|---|---|---|---|
| 1 | A pipeline has no filter | The same conditions are typed again on every rule | The pipeline chooses its data once, as SigNoz log pipelines already do |
| 2 | Service is a field of its own on every rule | Rules look tied to a service | Service is one attribute like any other, in the filter |
| 3 | "Keep only" rules cancel each other, even from different pipelines | Keep service `a` in one pipeline and `b` in another: **all logs are dropped** | A keep rule only affects data that its pipeline chose |
| 4 | No map | A field cannot be copied to another one, and `200` cannot become `success` | Map from a field to a field, with an optional table of values |
| 5 | Set only writes fixed text | `5` is stored as text, and an existing value is always overwritten | Choose the type, and whether to overwrite or only fill in what is missing |
| 6 | Rules change record attributes only, but conditions read resource attributes too | Removing `k8s.pod.uid` **does nothing, without a warning** | The field says where it is, and the preview warns when a step changed nothing |
| 7 | Reading JSON or a regex overwrites attributes of the same name | The old value is lost | A prefix, chosen fields, and a choice to overwrite or not |
| 8 | Severity and time cannot be taken from the log | `{"level":"debug"}` has no severity, so "Drop debug logs" misses it | Map to severity and timestamp |
| 9 | Conditions are too weak | One attribute, no OR, no "is not", no list, and severity only "below" | The filter of the Explorer, with AND, OR, NOT and IN |
| 10 | Hiding sensitive data cannot be limited | It always runs on all logs and all fields | Uses the filter, and can be limited to fields |
| 11 | Fields have no suggestions | Names and values are typed from memory, and a typing mistake matches nothing | Names and values from stored data, as in the Explorer |
| 12 | The preview is a separate step | Fill in the form, scroll down, press a button | The result changes while you edit |
| 13 | The form shows every field of every rule in one flat row | What a rule does and where it runs look the same | A closed step is one line, and an open step has only its own settings |

### Traces

| # | Fault | What happens | How it should work |
|---|---|---|---|
| 14 | One sampling rule for everything | Payments and health checks get the same percentage. A `service` sent through the API **is ignored without an error**, and all services are sampled | A percentage for each condition, where the first match decides |
| 15 | Sampling in two pipelines adds up | 10% in one and 100% in another keeps everything | One sampling step for each cluster, and a clear message about a second one |
| 16 | Spans cannot be chosen by error, duration or kind | "Drop fast spans without errors" is impossible | These fields in the condition |
| 17 | Dropping single spans breaks traces | "Keep only" service `a` **also drops the error span of `b` in the same trace**, without a warning | A warning, and whole traces as the normal choice |
| 18 | Requests are counted after sampling | The Services page shows too few requests | Count before sampling. The counts are kept as the `traces.span.metrics` metrics, and the Services page still shows the stored spans |

### Metrics

| # | Fault | What happens | How it should work |
|---|---|---|---|
| 19 | Removing a label does not combine the series | Several series get the same labels, and **charts can be wrong**. Today there is only a note | Combine them with sum, average, highest or lowest |
| 20 | Rules only look at the name of a metric | "Drop what has `namespace=test`" is impossible | Labels in the condition |
| 21 | No sign of what is in use | Somebody drops a metric that an alert needs | Show the dashboards and alerts that use it |
| 22 | A metric cannot be renamed | | A rename step |

Faults 3, 6, 14, 15, 17 and 19 were confirmed by running the rules. The others follow from the code.

### Collectors

| # | Fault | What happens | How it should work |
|---|---|---|---|
| 23 | The only install is Docker Compose | A Kubernetes cluster, a Linux server or an existing collector cannot be added from the page | One page for every platform, with one command |
| 24 | The only sources are OTLP and Prometheus | No pod logs, log files, node metrics, cluster events or databases | Choose sources from a list |
| 25 | Every collector of a cluster gets the same settings | Two collectors read the same Prometheus endpoint, so **its data arrives twice** | Each source runs where it belongs: every node, gateway, or one collector |
| 26 | Without a data address, collectors drop everything | Only a red label tells | The address is checked before the install command is shown |
| 27 | Nothing is kept on disk | Data is lost while SigNoz is unreachable | A queue on disk, and its size on the page |
| 28 | A collector is only an ID, a version and a state | Nobody can tell which server it is, or whether it is overloaded | Host, system, address, CPU, memory, and what it sends |
| 29 | New settings go to all collectors at once | A bad change reaches the whole cluster | Rounds: 1, then 5, then the rest |
| 30 | A source that fails is not shown, except for Prometheus | A missing permission looks like "no logs" | A state for each source, with what to do |

## New model

A pipeline is a **filter** and an ordered list of **steps**. Data that the filter does not choose passes through unchanged.

| Step | Logs | Traces | Metrics | Settings |
|---|---|---|---|---|
| **Map** | yes | yes | labels | From, to, table of values, default, keep or remove the source |
| **Set** | yes | yes | labels | Field, value, type, overwrite or only when missing |
| **Rename** | yes | yes | names and labels | Old and new name |
| **Remove** | yes | yes | labels | Fields, by name or pattern. For metrics, how to combine the series |
| **Parse** | yes | no | no | JSON or regex, source, prefix, overwrite or not |
| **Mask** | yes | yes | no | What to hide, in which fields |
| **Drop**, **Keep only** | yes | yes | yes | Condition |
| **Sample** | yes | whole traces | no | Percentage. For traces, one for each condition |

- **Fields** have a place: `body`, `severity`, `timestamp`, `attribute.<name>` or `resource.<name>`.
- **Only when** is an extra condition on a step. It is closed until somebody opens it.
- What a collector cannot run is refused when it is saved, with the reason.

## New look

The ideas come from [Bindplane](https://docs.bindplane.com/feature-guides/data-management/live-preview): data, steps and result together, and a guided way to add collectors. The fonts, icons and colors are those of SigNoz, in dark and light. The pictures show sample data.

### Overview

![Overview](images/pipelines/overview.png)

The width of each stream is its real volume, from the source through the pipeline to what is stored or dropped.

### Pipeline

![A step with suggestions](images/pipelines/step-suggestions.png)

- **The filter** is one line in the language of the Explorer, with the same suggestions. Each pipeline has one, so steps do not repeat it.
- **A step** is one line that reads like a sentence. It opens in place, and the other steps stay visible. One step takes many rows, for example ten fields in one Set.
- **The blue column** is the data that is left. It gets narrower at each step that drops something.
- **Before and after** share a row, so a change is always next to what it was. Each changed field names the step that did it.
- A click on a field in the data offers to mask, rename, copy, remove or filter it.

![Trace sampling](images/pipelines/trace-sampling.png)

![Metric labels](images/pipelines/metric-labels.png)

### Apply

![Apply](images/pipelines/apply.png)

Every save is a draft. Before it is applied, the page shows the changed steps, what is expected, and alerts that would stop working. If a collector refuses the new version, it keeps the old one and the rounds stop. Going back creates a new version with the old settings.

### Collectors

![Collectors](images/pipelines/collectors.png)

![Add collectors](images/pipelines/add-collectors.png)

![One collector](images/pipelines/one-collector.png)

| Role | Runs | Work |
|---|---|---|
| Node | Once on every node or server | Logs, log files, node metrics |
| Gateway | 2 copies or more | App data |
| Cluster | Exactly once | Cluster events, Prometheus, databases |

Every role runs the pipelines on what it reads.

To add collectors, choose the platform, choose what to collect, and run one command. The same page then shows which collectors connected and which data arrived.

Checked while building: gateway copies send all spans of a trace to the same copy, and the one cluster collector reads every address, so nothing is read twice. Every source uses a part of the unmodified collector.

## Suggestions while typing

Every field that takes a name or a value suggests it. This is part of every step, not an extra for later.

| Where | What is suggested | From |
|---|---|---|
| Name of a field | Names in the chosen place (attribute, resource, label), with their type | Stored data, through `/api/v1/fields/keys` |
| Name of a field, after Parse, Map or Set | Also the fields that the steps above create, marked with the number of the step | The preview |
| Value in a condition | Values of that field | Stored data, through `/api/v1/fields/values` |
| Left side of a value map | Values that occur and are not in the map yet | The preview, then stored data |
| Right side of a value map, and severity | The fixed list for severity. Free text for other fields | The step |
| Name of a metric | Metrics | Stored data |
| Labels to remove | Labels of the chosen metrics, and how many values each has | Stored data |
| Operator | Only those that fit the type of the field | The type of the field |

- The list opens when the field gets the focus, and gets shorter with each letter.
- It works with the keyboard: arrows, Enter and Escape.
- It only shows data of the clusters in which the pipeline runs, where that can be told.
- A name or value that is not in the data is allowed, with the note "Not in your recent data", because it can arrive later.
- If suggestions cannot be loaded, typing still works.

## Order of work

Each step is pushed to `community-plus` directly. The same commit first passes `community-ci` on a branch.

1. **Model and filter.** A filter on the pipeline and a condition on steps, translated to the collector and to stored data. Fixes 1, 2, 3, 9, 16 and 20.
2. **Steps for logs.** Map, Set with a type, Parse with a prefix, fields with a place, Mask with a condition. Fixes 4 to 8 and 10.
3. **Traces.** Sampling per condition, one sampling step, and counting before it. Fixes 14, 15, 17 and 18.
4. **Metrics.** Combine series, rename, and use in dashboards and alerts. Fixes 19, 21 and 22.
5. **Pipeline pages.** Overview, editor and suggestions in every field. Fixes 11, 12 and 13.
6. **Release** `v0.158.0-plus.4`, with the MCP tools, templates, export file, guides and a benchmark.
7. **Collector details and safe changes.** Host, CPU, memory, volumes, a state for each source, the disk queue, drafts and rounds. Fixes 26 to 30.
8. **Roles and Kubernetes.** Node, gateway and cluster collectors, pod logs, node metrics, events, and the install page. Fixes 23 and 25.
9. **More platforms and sources.** Linux, Windows, an existing collector, log files and databases. Fixes 24.
10. **Release** `v0.158.0-plus.5`, with the MCP tools, guides and a benchmark.

Steps 1 to 5 are released together, so nobody gets half of the new model.

## Existing pipelines

- A migration turns saved rules into the new model with the same result: service, text and severity become the condition of their step. A "Keep only" rule gets no filter, so it still drops what it drops today, and the page marks it for a check.
- Collectors keep their settings until somebody applies the cluster.
- Earlier versions can still be restored, and files of `version: 1` can still be imported.

## Proof

- Every step has a test that compares the preview with a real collector.
- Every fault above has a test that fails today.
- Every field in the table of suggestions has a test, also for fields that an earlier step creates.
- Two pipelines with "Keep only" for different services keep both.
- The migration is tested with every type of rule.
- The Kubernetes install runs in a real test cluster in CI: all roles connect, and pod logs, metrics, events and traces arrive.
- Two gateways read one Prometheus endpoint, and its data arrives once.
- SigNoz is stopped and started again, and no log is missing.
- A version that one collector refuses does not reach the next round.

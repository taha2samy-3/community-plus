# Pipelines: what is wrong, and the plan to fix it

The collector pipelines of `v0.158.0-plus.3` run, but their model is wrong: every rule carries its own conditions, and the actions are too weak for real work. This is the list of faults and the order in which they are fixed.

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
| 18 | Requests are counted after sampling | The Services page shows too few requests | Count before sampling |

### Metrics

| # | Fault | What happens | How it should work |
|---|---|---|---|
| 19 | Removing a label does not combine the series | Several series get the same labels, and **charts can be wrong**. Today there is only a note | Combine them with sum, average, highest or lowest |
| 20 | Rules only look at the name of a metric | "Drop what has `namespace=test`" is impossible | Labels in the condition |
| 21 | No sign of what is in use | Somebody drops a metric that an alert needs | Show the dashboards and alerts that use it |
| 22 | A metric cannot be renamed | | A rename step |

Faults 3, 6, 14, 15, 17 and 19 were confirmed by running the rules. The others follow from the code.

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

## New form

The idea comes from the processor editor of [Bindplane](https://docs.bindplane.com/feature-guides/data-management/live-preview), which shows data, steps and result side by side.

| Your data now | Steps | After these steps |
|---|---|---|
| Recent records. What gets dropped is faded, with the number of the step that drops it | The condition of the pipeline, then the steps | The result, which changes while you edit. Added and removed parts are marked |
| How many there are | How many records each step changed or dropped | How many stay |

- **Conditions** are built from four parts: where the field is, its name, an operator and a value. Add more with "and", or a group with "or". Names and values are suggested.
- **Steps** are one line that reads like a sentence. Drag them to change the order, turn one off, or open it to edit.
- **Suggestions** come from your data, for example health checks that make up a large share, or a metric that no dashboard or alert uses. Each shows how much it saves.
- **Metrics** count series instead of records. **Traces** count whole traces.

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

1. **Model and condition.** A condition on the pipeline and on steps, translated to the collector and to stored data. Fixes 1, 2, 3, 9, 16 and 20.
2. **Steps for logs.** Map, Set with a type, Parse with a prefix, fields with a place, Mask with a condition. Fixes 4 to 8 and 10.
3. **Traces.** Sampling per condition, one sampling step, and counting before it. Fixes 14, 15, 17 and 18.
4. **Metrics.** Combine series, rename, and use in dashboards and alerts. Fixes 19, 21 and 22.
5. **Form.** The three columns, and suggestions in every field, for all signals. Fixes 11, 12 and 13.
6. **MCP tools, templates, export file and guides** use the new model.
7. **Benchmark and release** `v0.158.0-plus.4`.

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

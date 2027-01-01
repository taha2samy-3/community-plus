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
| 11 | Traces | Sampling is the same for all services, and spans cannot be chosen by error, duration or kind | Sampling per filter, and these fields in the filter |
| 12 | Metrics | Rules only look at the name of a metric | Labels in the filter |
| 13 | The form shows every field of every rule in one flat row | What a rule does and where it runs look the same | See below |

Faults 3 and 6 were confirmed by running the rules. The others follow from the fields that a rule has.

## New model

A pipeline is a **filter** and an ordered list of **steps**. Data that the filter does not choose passes through unchanged.

| Step | Logs | Traces | Metrics | Settings |
|---|---|---|---|---|
| **Map** | yes | yes | labels | From, to, table of values, default, keep or remove the source |
| **Set** | yes | yes | labels | Field, value, type, overwrite or only when missing |
| **Remove** | yes | yes | labels | Fields, by name or pattern |
| **Parse** | yes | no | no | JSON or regex, source, prefix, overwrite or not |
| **Mask** | yes | yes | no | What to hide, in which fields |
| **Drop**, **Keep only** | yes | yes | yes | Condition |
| **Sample** | yes | whole traces | no | Percentage, and for traces errors and slow ones that always stay |

- **Fields** have a place: `body`, `severity`, `timestamp`, `attribute.<name>` or `resource.<name>`. Rename is a map that removes its source.
- **Only when** is an extra condition on a step. It is closed until somebody opens it.
- **Conditions** use the filter of the Explorer. What a collector cannot run is refused when it is saved, with the reason.

## New form

```text
Name  [ Checkout logs            ]   Runs in [ All clusters ]
Filter [ service.name = 'checkout' AND k8s.namespace.name = 'prod'        ]   1,240 logs in 15m

 1  Parse   JSON from body                                   + Only when   ↑ ↓ 🗑
 2  Map     attribute.level → severity                       + Only when   ↑ ↓ 🗑
            debug → DEBUG    warning → WARN    + value
 3  Set     attribute.team = payments  (text, only when missing)
 4  Drop    severity < INFO

 + Add step                                                   [ Show the result ]
```

- A closed step is one line that reads like a sentence. Opening it shows only its own settings.
- Names of fields and values are suggested from stored data.
- The preview shows, for each step, how many records it matched and changed.

## Order of work

Each step is pushed to `community-plus` directly. The same commit first passes `community-ci` on a branch.

1. **Model and filter.** Filter on the pipeline, conditions as an expression, translated to the collector and to stored data. Fixes 1, 2, 3, 9 and 12.
2. **Steps.** Map, Set with a type, Parse with a prefix, fields with a place, Mask with a filter. Fixes 4, 5, 6, 7, 8 and 10.
3. **Traces.** Sampling per filter, and error, duration and kind. Fixes 11.
4. **Form.** The form above, for the three signals, with screenshots. Fixes 13.
5. **MCP tools, templates, export file and guides** use the new model.
6. **Benchmark and release** `v0.158.0-plus.4`.

Steps 1 to 4 are released together, so nobody gets half of the new model.

## Existing pipelines

- A migration turns saved rules into the new model with the same result: service, text and severity become the condition of their step. A "Keep only" rule gets no filter, so it still drops what it drops today, and the page marks it for a check.
- Collectors keep their settings until somebody applies the cluster.
- Earlier versions can still be restored, and files of `version: 1` can still be imported.

## Proof

- Every step has a test that compares the preview with a real collector.
- Every fault above has a test that fails today.
- Two pipelines with "Keep only" for different services keep both.
- The migration is tested with every type of rule.

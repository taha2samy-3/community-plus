# Phases 2

Working folder for Phase 2 continuation (interface improvements, UI/UX polish, test coverage, and benchmark expansion). Every action taken and every engineering decision made in Phase 2 is recorded here.

- Roadmap: [ROADMAP.md](../ROADMAP.md)
- Deferred items (OpenFGA custom roles, in-memory permission cache, public dashboards): [DEFERRED.md](../DEFERRED.md)
- Decision log: [DECISIONS.md](DECISIONS.md)
- Benchmarks guide: [benchmarks.md](../benchmarks.md)

## Active work

| Stream | Branch / PR | Status | Notes |
|---|---|---|---|
| Test and benchmark expansion, reports as pull request comments | `feat/phase2-bench-and-tests` | Done | |
| Real links in the menu, self-hosted fonts, `contentEditable` hotkey guard, copy of long log values | `feat/phase2-ui-quick-wins` | Done | D-008 to D-011 |
| Before and after screenshots, Audit Logs cursor and polish, Exceptions filters | `feat/phase2-screenshots-audit-exceptions` | Done | D-012 to D-014 |
| PromQL step limit, fullscreen trace and ClickHouse editor, timezone fallback | `feat/phase2-remaining-ux-and-step` | Done | D-015 to D-017 |
| Dynamic quick filters, side legend, light-mode contrast, default timezone as a server setting | | Not started | See [ROADMAP.md](../ROADMAP.md) |
| Browser memory and lag on long ranges (6–12h+) | | Not started | Measure first with the `logs-6h` and `metrics-6h` pages |

## Ground rules

1. **No local benchmarks** — the developer machine is constrained; run `community-bench`, integration suites, and PostgreSQL tests on GitHub Actions CI.
2. **Results posted as PR comments** — keep both `<!-- community-bench -->` (performance & flame graphs) and `<!-- community-integration -->` (per-suite integration test results) as single self-updating comments on every PR.
3. **Keep deferred items out of Phase 2** — do not touch OpenFGA custom roles or public dashboards; see [DEFERRED.md](../DEFERRED.md).
4. **Stay MIT-clean** — never reintroduce `ee/` or `cmd/enterprise/`; number fork SQL migrations from `9001`.

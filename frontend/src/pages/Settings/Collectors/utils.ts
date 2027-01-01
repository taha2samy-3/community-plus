import type {
	AttributeCondition,
	CollectorCluster,
	CollectorSource,
	ConfigVersionState,
	LogProcessingRule,
	LogRuleType,
	MetricProcessingRule,
	MetricRuleType,
	PipelineState,
	PrometheusSourceSpec,
	SettingsChange,
	SourceStatusResponse,
	TargetState,
	TraceProcessingRule,
	TraceRuleType,
} from 'api/collectors';
import { isAxiosError } from 'axios';
import APIError from 'types/api/error';
import type { RenderErrorResponseDTO } from 'api/generated/services/sigNoz.schemas';
import { getBaseUrl } from 'utils/basePath';
import { toAPIError } from 'utils/errorUtils';

import type {
	RuleDraft,
	RuleFieldDefinition,
	RuleTypeDefinition,
	SourceFormValues,
	SourceSummary,
	StatusView,
} from './types';

export function formatRelativeTime(iso?: string): string {
	if (!iso) {
		return 'Never';
	}
	const ts = Date.parse(iso);
	if (Number.isNaN(ts)) {
		return 'Never';
	}
	const seconds = Math.max(0, Math.floor((Date.now() - ts) / 1000));
	if (seconds < 60) {
		return `${seconds}s ago`;
	}
	const minutes = Math.floor(seconds / 60);
	if (minutes < 60) {
		return `${minutes}m ago`;
	}
	const hours = Math.floor(minutes / 60);
	if (hours < 24) {
		return `${hours}h ago`;
	}
	return `${Math.floor(hours / 24)}d ago`;
}

export function formatDurationMs(seconds?: number): string {
	if (seconds === undefined || Number.isNaN(seconds)) {
		return '-';
	}
	if (seconds < 1) {
		return `${Math.round(seconds * 1000)} ms`;
	}
	return `${seconds.toFixed(2)} s`;
}

export function formatSampleCount(count?: number): string {
	if (count === undefined || Number.isNaN(count)) {
		return '-';
	}
	return Math.round(count).toLocaleString('en-US');
}

export function formatMetricValue(value: number): string {
	if (!Number.isFinite(value)) {
		return String(value);
	}
	if (Number.isInteger(value)) {
		return value.toLocaleString('en-US');
	}
	return value.toLocaleString('en-US', { maximumFractionDigits: 4 });
}

export function parseTargetsInput(raw: string): string[] {
	return raw
		.split(/[\n,]+/)
		.map((item) => item.trim())
		.filter(Boolean);
}

export function getErrorMessage(error: unknown, fallback: string): string {
	if (error instanceof APIError) {
		return error.getErrorMessage();
	}
	if (isAxiosError<RenderErrorResponseDTO>(error)) {
		return toAPIError(error, fallback).getErrorMessage();
	}
	return error instanceof Error ? error.message : fallback;
}

/** One `name=value` pair on each line. */
export function parseLabelsInput(raw: string): Record<string, string> {
	const labels: Record<string, string> = {};
	raw.split('\n').forEach((line) => {
		const text = line.trim();
		if (!text) {
			return;
		}
		const at = text.indexOf('=');
		if (at < 1) {
			throw new Error(`Label "${text}" must look like name=value.`);
		}
		labels[text.slice(0, at).trim()] = text.slice(at + 1).trim();
	});
	return labels;
}

export function toLabelsInput(labels?: Record<string, string>): string {
	return Object.entries(labels ?? {})
		.map(([key, value]) => `${key}=${value}`)
		.join('\n');
}

export function formatLabels(labels?: Record<string, unknown>): string {
	const entries = Object.entries(labels ?? {});
	if (entries.length === 0) {
		return '-';
	}
	return entries
		.map(
			([key, value]) =>
				`${key}=${typeof value === 'string' ? value : JSON.stringify(value)}`,
		)
		.join(', ');
}

export function summarizeSource(
	source: CollectorSource,
	status?: SourceStatusResponse,
): SourceSummary {
	const empty = { samples: '-', duration: '-', lastScrape: '-' };
	if (!source.enabled) {
		return { ...empty, label: 'Off', color: 'secondary' };
	}
	if (!status) {
		return { ...empty, label: 'Checking', color: 'secondary' };
	}
	if (status.error) {
		return { ...empty, label: 'Check failed', color: 'warning' };
	}
	if (status.targetsTotal === 0) {
		if (status.sampleMetrics.length > 0) {
			return {
				...empty,
				label: 'Receiving',
				lastScrape: formatRelativeTime(status.sampleMetrics[0].timestamp),
				color: 'success',
			};
		}
		return { ...empty, label: 'No data', color: 'secondary' };
	}

	const samples = status.targets
		.map((target) => target.samplesScraped)
		.filter((value): value is number => value !== undefined);
	const durations = status.targets
		.map((target) => target.scrapeDurationSeconds)
		.filter((value): value is number => value !== undefined);
	const scrapes = status.targets
		.map((target) => target.lastScrapeAt)
		.filter((value): value is string => Boolean(value))
		.sort((a, b) => Date.parse(a) - Date.parse(b));

	let color: SourceSummary['color'] = 'success';
	if (status.targetsUp === 0) {
		color = 'danger';
	} else if (status.targetsUp < status.targetsTotal) {
		color = 'warning';
	}
	return {
		label: `${status.targetsUp}/${status.targetsTotal} up`,
		samples:
			samples.length > 0
				? formatSampleCount(samples.reduce((sum, value) => sum + value, 0))
				: '-',
		duration: formatDurationMs(
			durations.length > 0 ? Math.max(...durations) : undefined,
		),
		lastScrape:
			scrapes.length > 0 ? formatRelativeTime(scrapes[scrapes.length - 1]) : '-',
		color,
	};
}

export function describeCluster(cluster: CollectorCluster): StatusView {
	if (cluster.collectorCount === 0) {
		return { label: 'Not installed', color: 'secondary' };
	}
	if (cluster.state === 'error') {
		return { label: 'Error', color: 'danger' };
	}
	if (cluster.state === 'disconnected') {
		return { label: 'Disconnected', color: 'danger' };
	}
	if (cluster.connectedCount < cluster.collectorCount) {
		return { label: 'Partly connected', color: 'warning' };
	}
	return { label: 'Connected', color: 'success' };
}

const VERSION_STATES: Record<ConfigVersionState, StatusView> = {
	pending: { label: 'Waiting', color: 'secondary' },
	sent: { label: 'Sent', color: 'warning' },
	applied: { label: 'Applied', color: 'success' },
	failed: { label: 'Failed', color: 'danger' },
};

export function describeVersionState(
	state: ConfigVersionState | '',
): StatusView {
	return state === ''
		? { label: 'None', color: 'secondary' }
		: VERSION_STATES[state];
}

export function describePipelineState(state: PipelineState): StatusView {
	switch (state) {
		case 'not_applied':
			return { label: 'Changes to apply', color: 'warning' };
		case 'removing':
			return { label: 'Runs until you apply', color: 'warning' };
		case 'removal_failed':
			return { label: 'Still runs, removal failed', color: 'danger' };
		default:
			return describeVersionState(state);
	}
}

const TARGET_STATES: Record<TargetState, StatusView> = {
	up: { label: 'Up', color: 'success' },
	down: { label: 'Down', color: 'danger' },
	no_data: { label: 'No data', color: 'secondary' },
};

export function describeTarget(state: TargetState): StatusView {
	return TARGET_STATES[state];
}

export function toSourceFormValues(
	source: CollectorSource | null,
	defaultClusterIds: string[],
): SourceFormValues {
	const spec = source?.spec;
	return {
		name: source?.name ?? '',
		targets: spec?.targets.join('\n') ?? '',
		metricsPath: spec?.metricsPath ?? '/metrics',
		scheme: spec?.scheme ?? 'http',
		scrapeInterval: spec?.scrapeInterval ?? '30s',
		labels: toLabelsInput(spec?.labels),
		authKind: spec?.authKind ?? 'none',
		secretName: spec?.secretName ?? '',
		username: spec?.username ?? '',
		clientId: spec?.clientId ?? '',
		tokenUrl: spec?.tokenUrl ?? '',
		caFile: spec?.caFile ?? '',
		certFile: spec?.certFile ?? '',
		keyFile: spec?.keyFile ?? '',
		clusterIds: source?.clusterIds ?? defaultClusterIds,
	};
}

/** Keeps the fields of the chosen authentication, and saved ones the form does not show. */
export function toSourceSpec(
	values: SourceFormValues,
	saved?: PrometheusSourceSpec,
): PrometheusSourceSpec {
	const spec: PrometheusSourceSpec = {
		targets: parseTargetsInput(values.targets),
		metricsPath: values.metricsPath,
		scheme: values.scheme,
		scrapeInterval: values.scrapeInterval,
		scrapeTimeout: saved?.scrapeTimeout,
		authKind: values.authKind,
		labels: parseLabelsInput(values.labels),
	};
	switch (values.authKind) {
		case 'bearer':
			return { ...spec, secretName: values.secretName };
		case 'basic':
			return {
				...spec,
				secretName: values.secretName,
				username: values.username,
			};
		case 'oauth2':
			return {
				...spec,
				secretName: values.secretName,
				clientId: values.clientId,
				tokenUrl: values.tokenUrl,
			};
		case 'mtls':
			return {
				...spec,
				caFile: values.caFile || undefined,
				certFile: values.certFile || undefined,
				keyFile: values.keyFile || undefined,
			};
		default:
			return spec;
	}
}

/** Form values of saved rules, or one empty rule to start with. */
export function toRuleDrafts<TType extends string>(
	rules: { type: TType }[] | undefined,
	firstType: TType,
): Omit<RuleDraft<TType>, 'id'>[] {
	if (!rules) {
		return [{ type: firstType, values: {} }];
	}
	return rules.map(({ type, ...fields }) => ({
		type,
		values: Object.fromEntries(
			Object.entries(fields).map(([name, value]) => [name, String(value)]),
		),
	}));
}

/** One line for each rule: its type and the fields that are set. */
export function summarizeRules<TType extends string>(
	rules: { type: TType }[],
	definitions: RuleTypeDefinition<TType>[],
): string[] {
	return rules.map((rule) => {
		const [{ values }] = toRuleDrafts([rule], rule.type);
		const definition = definitions.find(({ type }) => type === rule.type);
		const parts = (definition?.fields ?? [])
			.filter(({ name }) => values[name] && values[name] !== 'false')
			.map(({ name, label, kind, options }) => {
				if (kind === 'boolean') {
					return label;
				}
				if (kind === 'select') {
					return (
						options?.find(({ value }) => value === values[name])?.label ??
						values[name]
					);
				}
				return kind === 'number' ? `${label} ${values[name]}` : values[name];
			});
		return `${definition?.label ?? rule.type}: ${parts.join(', ')}`;
	});
}

export function isFieldShown(
	{ onlyWhen }: RuleFieldDefinition,
	values: Record<string, string>,
): boolean {
	if (!onlyWhen) {
		return true;
	}
	const value = values[onlyWhen.name];
	return onlyWhen.value === undefined
		? Boolean(value)
		: value === onlyWhen.value;
}

function toAttributeCondition(
	values: Record<string, string>,
): AttributeCondition {
	const { attribute, attributeMatch, attributeMin, attributeMax } = values;
	if (!attribute) {
		return {};
	}
	return {
		attribute,
		attributeMatch,
		attributeMin: attributeMin ? Number(attributeMin) : undefined,
		attributeMax: attributeMax ? Number(attributeMax) : undefined,
	};
}

export function toMetricRule(
	draft: RuleDraft<MetricRuleType>,
): MetricProcessingRule {
	const { match, label, target, value } = draft.values;
	return { type: draft.type, match, label, target, value };
}

export function toTraceRule(
	draft: RuleDraft<TraceRuleType>,
): TraceProcessingRule {
	const { service, nameMatch, key, target, value } = draft.values;
	const rule = { type: draft.type, service, nameMatch, key, target, value };
	if (draft.type !== 'tail_sample') {
		return { ...rule, ...toAttributeCondition(draft.values) };
	}
	return {
		...rule,
		minDurationMs: Number(draft.values.minDurationMs ?? 0),
		samplePercent: Number(draft.values.samplePercent ?? 0),
		keepErrors: draft.values.keepErrors === 'true',
	};
}

export function toLogRule(draft: RuleDraft<LogRuleType>): LogProcessingRule {
	const {
		service,
		bodyMatch,
		belowSeverity,
		data,
		pattern,
		key,
		target,
		value,
	} = draft.values;
	const rule = {
		type: draft.type,
		service,
		bodyMatch,
		belowSeverity,
		...toAttributeCondition(draft.values),
	};
	switch (draft.type) {
		case 'sample_log':
			return { ...rule, samplePercent: Number(draft.values.samplePercent ?? 0) };
		case 'hide_data':
			return {
				type: draft.type,
				data,
				pattern: data === 'custom' ? pattern : undefined,
			};
		case 'drop_log':
		case 'keep_log':
			return rule;
		default:
			return { ...rule, key, target, value, pattern };
	}
}

const LOCAL_ADDRESS =
	/^(https?:\/\/)(?:localhost|127(?:\.\d+){3}|\[::1\])(?=[:/]|$)/i;
const DOCKER_HOST = 'host.docker.internal';

export function getDefaultDataEndpoint(): string {
	const { protocol, hostname } = new URL(toContainerAddress(getBaseUrl()));
	return `${protocol}//${hostname}:4318`;
}

export function isValidPort(port: string): boolean {
	return /^\d+$/.test(port) && Number(port) >= 1 && Number(port) <= 65535;
}

export function isLocalAddress(address: string): boolean {
	return LOCAL_ADDRESS.test(address.trim());
}

/** In a container, localhost is the container itself. */
export function toContainerAddress(address: string): string {
	return address.trim().replace(LOCAL_ADDRESS, `$1${DOCKER_HOST}`);
}

const SETTINGS_KIND_LABELS: Record<SettingsChange['kind'], string> = {
	cluster: 'Cluster',
	secret: 'Secret',
	source: 'Source',
	pipeline: 'pipeline',
	order: 'pipelines',
};

/** For example "Logs pipeline". */
export function describeSettingsKind({ kind, signal }: SettingsChange): string {
	const label = SETTINGS_KIND_LABELS[kind];
	return signal
		? `${signal.charAt(0).toUpperCase()}${signal.slice(1)} ${label}`
		: label;
}

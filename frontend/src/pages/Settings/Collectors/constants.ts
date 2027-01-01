import type {
	MetricRuleType,
	PipelineSignal,
	PrometheusAuthKind,
	SourceStatusWindow,
	TraceRuleType,
} from 'api/collectors';

import type { OtlpAccess } from './installCommand';
import type { RuleFieldDefinition, RuleTypeDefinition } from './types';

export const COLLECTORS_TABS = [
	'clusters',
	'sources',
	'pipelines',
	'secrets',
] as const;

export const CLUSTERS_REFRESH_MS = 10_000;
export const SOURCE_STATUS_REFRESH_MS = 30_000;

export const SECRETS_DIR = '/etc/signoz-secrets/';

export const STATUS_WINDOWS: SourceStatusWindow[] = ['15m', '1h', '6h'];

export const OTLP_ACCESS_OPTIONS: { value: OtlpAccess; label: string }[] = [
	{ value: 'machine', label: 'Apps on this machine' },
	{ value: 'network', label: 'Apps on other machines too' },
	{ value: 'containers', label: 'Only containers, no open ports' },
];

/** Collectors run each kind of rule in one step, so the list decides only within a kind. */
export const RULE_ORDER: Record<PipelineSignal, string> = {
	metrics:
		'Collectors first drop metrics, then change labels from top to bottom. The labels that you gave to a cluster always stay.',
	traces:
		'Collectors first drop spans, then change attributes. Whole traces are sampled where the first sample rule stands, and the rules below it run on what is left.',
};

export const AUTH_OPTIONS: { value: PrometheusAuthKind; label: string }[] = [
	{ value: 'none', label: 'None' },
	{ value: 'bearer', label: 'Bearer token' },
	{ value: 'basic', label: 'Username and password' },
	{ value: 'oauth2', label: 'OAuth2 client credentials' },
	{ value: 'mtls', label: 'Client certificate (mTLS)' },
];

const METRIC_REGEX: RuleFieldDefinition = {
	name: 'match',
	label: 'Metric name (regex)',
	placeholder: '^http_',
};
const METRIC_SCOPE: RuleFieldDefinition = {
	name: 'match',
	label: 'Only metrics (regex)',
	placeholder: 'All metrics',
};
const LABEL: RuleFieldDefinition = {
	name: 'label',
	label: 'Label',
	placeholder: 'pod',
};
const ATTRIBUTE: RuleFieldDefinition = {
	name: 'key',
	label: 'Attribute',
	placeholder: 'user.email',
};
const SPAN_MATCH: RuleFieldDefinition[] = [
	{ name: 'service', label: 'Service', placeholder: 'payments' },
	{
		name: 'nameMatch',
		label: 'Span name (regex)',
		placeholder: '/health$',
	},
];

const SPAN_SCOPE: RuleFieldDefinition[] = [
	{ name: 'service', label: 'Only service', placeholder: 'All services' },
	{
		name: 'nameMatch',
		label: 'Only spans (regex)',
		placeholder: 'All spans',
	},
];

export const METRIC_RULES: RuleTypeDefinition<MetricRuleType>[] = [
	{ type: 'drop_metric', label: 'Drop metric', fields: [METRIC_REGEX] },
	{ type: 'keep_metric', label: 'Keep only metric', fields: [METRIC_REGEX] },
	{ type: 'drop_label', label: 'Drop label', fields: [LABEL, METRIC_SCOPE] },
	{
		type: 'keep_label',
		label: 'Keep only labels',
		fields: [{ ...LABEL, label: 'Labels (regex)', placeholder: '^(job|env)$' }],
	},
	{
		type: 'rename_label',
		label: 'Rename label',
		fields: [
			LABEL,
			{ name: 'target', label: 'New name', placeholder: 'instance_group' },
			METRIC_SCOPE,
		],
	},
	{
		type: 'set_label',
		label: 'Set label',
		fields: [
			LABEL,
			{ name: 'value', label: 'Value', placeholder: 'prod' },
			METRIC_SCOPE,
		],
	},
];

export const TRACE_RULES: RuleTypeDefinition<TraceRuleType>[] = [
	{ type: 'drop_span', label: 'Drop spans', fields: SPAN_MATCH },
	{ type: 'keep_span', label: 'Keep only spans', fields: SPAN_MATCH },
	{
		type: 'set_attribute',
		label: 'Set attribute',
		fields: [
			ATTRIBUTE,
			{ name: 'value', label: 'Value', placeholder: 'prod' },
			...SPAN_SCOPE,
		],
	},
	{
		type: 'remove_attribute',
		label: 'Remove attribute',
		fields: [ATTRIBUTE, ...SPAN_SCOPE],
	},
	{
		type: 'rename_attribute',
		label: 'Rename attribute',
		fields: [
			ATTRIBUTE,
			{ name: 'target', label: 'New name', placeholder: 'enduser.email' },
			...SPAN_SCOPE,
		],
	},
	{
		type: 'redact_attribute',
		label: 'Redact attribute',
		fields: [ATTRIBUTE, ...SPAN_SCOPE],
	},
	{
		type: 'tail_sample',
		label: 'Keep a sample of traces',
		fields: [
			{
				name: 'minDurationMs',
				label: 'Always keep slower than (ms)',
				placeholder: '500',
				kind: 'number',
			},
			{
				name: 'samplePercent',
				label: 'Keep of the rest (%)',
				placeholder: '10',
				kind: 'number',
			},
			{ name: 'keepErrors', label: 'Always keep errors', kind: 'boolean' },
		],
	},
];

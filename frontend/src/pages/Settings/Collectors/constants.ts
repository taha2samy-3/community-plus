import type {
	LogRuleType,
	MetricRuleType,
	PipelineSignal,
	PrometheusAuthKind,
	SourceStatusWindow,
	TraceRuleType,
} from 'api/collectors';

import type { OtlpAccess } from './installCommand';
import type {
	PipelineTemplate,
	RuleFieldDefinition,
	RuleTypeDefinition,
} from './types';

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

export const RULE_ORDER: Record<PipelineSignal, string> = {
	metrics:
		'Rules run from top to bottom. The labels that you gave to a cluster always stay.',
	traces:
		'Rules run from top to bottom. Traces are sampled once, where the first sample rule stands.',
	logs:
		'Rules run from top to bottom, and each one sees what the rules above it left.',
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
const ATTRIBUTE_MATCH: RuleFieldDefinition[] = [
	{
		name: 'attribute',
		label: 'Where attribute',
		placeholder: 'k8s.namespace.name',
	},
	{
		name: 'attributeMatch',
		label: 'Has value (regex)',
		placeholder: '^test$',
		onlyWhen: { name: 'attribute' },
	},
	{
		name: 'attributeMin',
		label: 'Is at least',
		placeholder: 'Any number',
		kind: 'number',
		onlyWhen: { name: 'attribute' },
	},
	{
		name: 'attributeMax',
		label: 'Is at most',
		placeholder: 'Any number',
		kind: 'number',
		onlyWhen: { name: 'attribute' },
	},
];
const SPAN_MATCH: RuleFieldDefinition[] = [
	{ name: 'service', label: 'Service', placeholder: 'payments' },
	{
		name: 'nameMatch',
		label: 'Span name (regex)',
		placeholder: '/health$',
	},
	...ATTRIBUTE_MATCH,
];

const SPAN_SCOPE: RuleFieldDefinition[] = [
	{ name: 'service', label: 'Only service', placeholder: 'All services' },
	{
		name: 'nameMatch',
		label: 'Only spans (regex)',
		placeholder: 'All spans',
	},
	...ATTRIBUTE_MATCH,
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

/** Stands for an empty value, which a select cannot have. */
export const ANY_OPTION = 'any';

const LOG_MATCH: RuleFieldDefinition[] = [
	{ name: 'service', label: 'Service', placeholder: 'All services' },
	{ name: 'bodyMatch', label: 'Text (regex)', placeholder: 'GET /health' },
	...ATTRIBUTE_MATCH,
];
const LOG_SEVERITY: RuleFieldDefinition = {
	name: 'belowSeverity',
	label: 'Severity',
	placeholder: 'Any severity',
	kind: 'select',
	options: [
		{ value: ANY_OPTION, label: 'Any severity' },
		{ value: 'DEBUG', label: 'Below DEBUG' },
		{ value: 'INFO', label: 'Below INFO' },
		{ value: 'WARN', label: 'Below WARN' },
		{ value: 'ERROR', label: 'Below ERROR' },
	],
};

const PARSE_FROM: RuleFieldDefinition = {
	name: 'key',
	label: 'Read from attribute',
	placeholder: 'Text of the log',
};
const LOG_SCOPE: RuleFieldDefinition[] = [...LOG_MATCH, LOG_SEVERITY];

export const LOG_RULES: RuleTypeDefinition<LogRuleType>[] = [
	{
		type: 'parse_json',
		label: 'Read fields from JSON',
		fields: [PARSE_FROM, ...LOG_SCOPE],
	},
	{
		type: 'parse_regex',
		label: 'Read fields with a regex',
		fields: [
			{
				name: 'pattern',
				label: 'Regex with named parts',
				placeholder: 'status=(?P<status>[0-9]+)',
			},
			PARSE_FROM,
			...LOG_SCOPE,
		],
	},
	{ type: 'drop_log', label: 'Drop logs', fields: [...LOG_MATCH, LOG_SEVERITY] },
	{ type: 'keep_log', label: 'Keep only logs', fields: LOG_MATCH },
	{
		type: 'sample_log',
		label: 'Keep a sample',
		fields: [
			{
				name: 'samplePercent',
				label: 'Keep (%)',
				placeholder: '10',
				kind: 'number',
			},
			...LOG_MATCH,
			LOG_SEVERITY,
		],
	},
	{
		type: 'hide_data',
		label: 'Hide sensitive data',
		fields: [
			{
				name: 'data',
				label: 'What to hide',
				placeholder: 'Choose what to hide',
				kind: 'select',
				options: [
					{ value: 'secret', label: 'Passwords, tokens and API keys' },
					{ value: 'email', label: 'Email addresses' },
					{ value: 'card', label: 'Card numbers' },
					{ value: 'ipv4', label: 'IP addresses (IPv4)' },
					{ value: 'custom', label: 'Something else (regex)' },
				],
			},
			{
				name: 'pattern',
				label: 'Regex',
				placeholder: 'user-[0-9]+',
				onlyWhen: { name: 'data', value: 'custom' },
			},
		],
	},
	{
		type: 'redact_attribute',
		label: 'Redact attribute',
		fields: [ATTRIBUTE, ...LOG_SCOPE],
	},
	{
		type: 'set_attribute',
		label: 'Set attribute',
		fields: [
			ATTRIBUTE,
			{ name: 'value', label: 'Value', placeholder: 'prod' },
			...LOG_SCOPE,
		],
	},
	{
		type: 'rename_attribute',
		label: 'Rename attribute',
		fields: [
			ATTRIBUTE,
			{ name: 'target', label: 'New name', placeholder: 'enduser.email' },
			...LOG_SCOPE,
		],
	},
	{
		type: 'remove_attribute',
		label: 'Remove attribute',
		fields: [ATTRIBUTE, ...LOG_SCOPE],
	},
];

const HEALTH_PATHS = '/(health|healthz|ready|readyz|live|livez|ping)\\b';

export const METRIC_TEMPLATES: PipelineTemplate<MetricRuleType>[] = [
	{
		name: 'Drop Go runtime metrics',
		description: 'go_* and process_* of Go programs',
		rules: [{ type: 'drop_metric', values: { match: '^(go|process)_' } }],
	},
	{
		name: 'Drop Java runtime metrics',
		description: 'jvm_* of Java programs',
		rules: [{ type: 'drop_metric', values: { match: '^jvm_' } }],
	},
	{
		name: 'Add an environment label',
		description: 'env=prod on every metric',
		rules: [{ type: 'set_label', values: { label: 'env', value: 'prod' } }],
	},
];

export const TRACE_TEMPLATES: PipelineTemplate<TraceRuleType>[] = [
	{
		name: 'Drop health checks',
		description: 'Spans of /health, /ready, /live and /ping',
		rules: [{ type: 'drop_span', values: { nameMatch: HEALTH_PATHS } }],
	},
	{
		name: 'Keep errors, slow traces and 10%',
		description:
			'Request counts on the Services page then only cover kept traces',
		rules: [
			{
				type: 'tail_sample',
				values: { keepErrors: 'true', minDurationMs: '500', samplePercent: '10' },
			},
		],
	},
	{
		name: 'Redact user details',
		description: 'user.email, user.name and client.address',
		rules: ['user.email', 'user.name', 'client.address'].map((key) => ({
			type: 'redact_attribute',
			values: { key },
		})),
	},
];

export const LOG_TEMPLATES: PipelineTemplate<LogRuleType>[] = [
	{
		name: 'Read the status, then drop successes',
		description: 'Logs with status=200 in their text',
		rules: [
			{
				type: 'parse_regex',
				values: { pattern: 'status=(?P<status>[0-9]{3})' },
			},
			{
				type: 'drop_log',
				values: { attribute: 'status', attributeMatch: '^2' },
			},
		],
	},
	{
		name: 'Read JSON logs',
		description: 'Every field of the JSON becomes an attribute',
		rules: [{ type: 'parse_json', values: {} }],
	},
	{
		name: 'Drop health checks',
		description: 'Logs of /health, /ready, /live and /ping',
		rules: [{ type: 'drop_log', values: { bodyMatch: HEALTH_PATHS } }],
	},
	{
		name: 'Drop debug logs',
		description: 'Everything below INFO',
		rules: [{ type: 'drop_log', values: { belowSeverity: 'INFO' } }],
	},
	{
		name: 'Keep errors and 10% of the rest',
		description: 'A sample of the logs below ERROR',
		rules: [
			{
				type: 'sample_log',
				values: { samplePercent: '10', belowSeverity: 'ERROR' },
			},
		],
	},
	{
		name: 'Hide secrets and card numbers',
		description: 'Passwords, tokens, API keys and cards, in text and attributes',
		rules: [
			{ type: 'hide_data', values: { data: 'secret' } },
			{ type: 'hide_data', values: { data: 'card' } },
		],
	},
	{
		name: 'Hide personal data',
		description: 'Email and IP addresses, in text and attributes',
		rules: [
			{ type: 'hide_data', values: { data: 'email' } },
			{ type: 'hide_data', values: { data: 'ipv4' } },
		],
	},
];

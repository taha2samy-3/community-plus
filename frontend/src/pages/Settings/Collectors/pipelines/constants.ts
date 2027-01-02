import type { PipelineSignal, StepType } from 'api/collectors';

import type { PipelineTemplate, StepDefinition } from './types';

export const MASK_TEXT = '****';
export const PREVIEW_DELAY_MS = 600;
export const PREVIEW_SAMPLES = 60;

export const SEVERITIES = ['ERROR', 'WARN', 'INFO', 'DEBUG', 'TRACE', 'FATAL'];
export const MIN_SEVERITIES = ['DEBUG', 'INFO', 'WARN', 'ERROR', 'FATAL'];

const SEVERITY_WORDS: Record<string, string[]> = {
	FATAL: ['fatal', 'critical', 'panic'],
	ERROR: ['error', 'err'],
	WARN: ['warn', 'warning'],
	INFO: ['info', 'notice'],
	DEBUG: ['debug'],
};

const STEP: Record<StepType, StepDefinition> = {
	parse: {
		type: 'parse',
		label: 'Parse',
		help: 'Read fields out of a text, such as JSON',
		create: () => ({ type: 'parse', format: 'json' }),
	},
	severity: {
		type: 'severity',
		label: 'Set severity',
		help: 'Turn words such as err or warning into a severity',
		create: () => ({
			type: 'severity',
			from: 'level',
			values: Object.entries(SEVERITY_WORDS).map(([to, from]) => ({ to, from })),
		}),
	},
	severity_filter: {
		type: 'severity_filter',
		label: 'Filter by severity',
		help: 'Drop logs below a minimum severity, with an optional exception',
		create: () => ({
			type: 'severity_filter',
			minSeverity: 'INFO',
		}),
	},
	time: {
		type: 'time',
		label: 'Set time',
		help: 'Use the time that is written in a field',
		create: () => ({ type: 'time', from: '', format: 'auto' }),
	},
	trace: {
		type: 'trace',
		label: 'Link to trace',
		help: 'Write trace_id and span_id, so that a log opens its trace',
		create: () => ({
			type: 'trace',
			traceIdFrom: 'attribute.trace_id',
			spanIdFrom: 'attribute.span_id',
		}),
	},
	set: {
		type: 'set',
		label: 'Set fields',
		help: 'Write a fixed value or the value of another field',
		create: () => ({ type: 'set', fields: [{ to: '', value: '' }] }),
	},
	map: {
		type: 'map',
		label: 'Map values',
		help: 'Replace values of a field, such as 500 by failed',
		create: () => ({
			type: 'map',
			from: '',
			to: '',
			values: [{ from: [], to: '' }],
		}),
	},
	rename: {
		type: 'rename',
		label: 'Rename fields',
		help: 'Give a field another name',
		create: () => ({ type: 'rename', fields: [{ from: '', to: '' }] }),
	},
	remove: {
		type: 'remove',
		label: 'Remove fields',
		help: 'Delete fields that nobody needs',
		create: () => ({ type: 'remove', fields: [{ from: '' }] }),
	},
	delete_empty: {
		type: 'delete_empty',
		label: 'Delete empty values',
		help: 'Drop empty strings, lists and maps from selected fields',
		create: () => ({ type: 'delete_empty', fields: [{ from: '' }] }),
	},
	mask: {
		type: 'mask',
		label: 'Mask',
		help: 'Hide emails, card numbers, passwords and more',
		create: () => ({ type: 'mask', data: ['email', 'card', 'secret'] }),
	},
	dedup: {
		type: 'dedup',
		label: 'Deduplicate logs',
		help: 'Collapse identical logs over a window and record the count',
		create: () => ({
			type: 'dedup',
			interval: '30s',
			logCountAttribute: 'dedup_count',
		}),
	},
	drop: {
		type: 'drop',
		label: 'Drop',
		help: 'Throw away what matches',
		create: () => ({ type: 'drop', where: '' }),
	},
	keep: {
		type: 'keep',
		label: 'Keep only',
		help: 'Throw away what does not match',
		create: () => ({ type: 'keep', where: '' }),
	},
	sample: {
		type: 'sample',
		label: 'Sample',
		help: 'Keep a part, with its own share for each condition',
		create: () => ({ type: 'sample', rules: [], percent: 10 }),
	},
	rename_metric: {
		type: 'rename_metric',
		label: 'Rename metrics',
		help: 'Give a metric another name',
		create: () => ({ type: 'rename_metric', fields: [{ from: '', to: '' }] }),
	},
	cumulative_to_delta: {
		type: 'cumulative_to_delta',
		label: 'Cumulative to delta',
		help: 'Convert cumulative counters and histograms to delta temporality',
		create: () => ({ type: 'cumulative_to_delta', maxStaleness: '1h' }),
	},
	logs_to_metrics: {
		type: 'logs_to_metrics',
		label: 'Logs to metrics',
		help: 'Count matching logs as a metric before later steps drop them',
		create: () => ({
			type: 'logs_to_metrics',
			metricName: 'log.error.count',
			where: 'severity_number >= 17',
		}),
	},
};

const TRACE_SAMPLE: StepDefinition = {
	...STEP.sample,
	label: 'Sample whole traces',
	help: 'Keep all spans of a trace or none of them',
	create: () => ({
		type: 'sample',
		rules: [
			{ where: 'has_error = true', percent: 100 },
			{ where: 'trace_duration_ms > 1000', percent: 100 },
		],
		percent: 10,
		countRequests: true,
	}),
};

const METRIC_REMOVE: StepDefinition = {
	...STEP.remove,
	label: 'Remove labels',
	help: 'Delete labels and join the series that become equal',
	create: () => ({ type: 'remove', fields: [{ from: '' }], combine: 'sum' }),
};

export const STEPS: Record<PipelineSignal, StepDefinition[]> = {
	logs: [
		STEP.parse,
		STEP.severity,
		STEP.severity_filter,
		STEP.time,
		STEP.trace,
		STEP.set,
		STEP.map,
		STEP.rename,
		STEP.remove,
		STEP.delete_empty,
		STEP.mask,
		STEP.dedup,
		STEP.logs_to_metrics,
		STEP.drop,
		STEP.keep,
		STEP.sample,
	],
	traces: [
		STEP.set,
		STEP.map,
		STEP.rename,
		STEP.remove,
		STEP.delete_empty,
		STEP.mask,
		STEP.drop,
		STEP.keep,
		TRACE_SAMPLE,
	],
	metrics: [
		{ ...STEP.set, label: 'Set labels' },
		STEP.map,
		{ ...STEP.rename, label: 'Rename labels', help: 'Give a label another name' },
		STEP.rename_metric,
		STEP.cumulative_to_delta,
		METRIC_REMOVE,
		STEP.delete_empty,
		STEP.drop,
		STEP.keep,
	],
};

export const MASK_DATA: { value: string; label: string }[] = [
	{ value: 'email', label: 'Email' },
	{ value: 'card', label: 'Card number' },
	{ value: 'secret', label: 'Password or token' },
	{ value: 'phone', label: 'Phone number' },
	{ value: 'iban', label: 'IBAN' },
	{ value: 'ipv4', label: 'IPv4 address' },
	{ value: 'ipv6', label: 'IPv6 address' },
];

export const PARSE_FORMATS = [
	{ value: 'json', label: 'JSON' },
	{ value: 'key_value', label: 'key=value' },
	{ value: 'csv', label: 'CSV' },
	{ value: 'xml', label: 'XML' },
	{ value: 'regex', label: 'Regex' },
	{ value: 'grok', label: 'Grok' },
];

export const TIME_FORMATS = [
	{ value: 'auto', label: 'Detect it: ISO 8601 or Unix' },
	{ value: 'iso8601', label: 'ISO 8601, 2027-01-31T10:00:00Z' },
	{ value: 'unix', label: 'Unix seconds' },
	{ value: 'unix_ms', label: 'Unix milliseconds' },
	{ value: 'unix_us', label: 'Unix microseconds' },
	{ value: 'unix_ns', label: 'Unix nanoseconds' },
];

export const TIME_LAYOUTS = [
	{ label: '%Y-%m-%d %H:%M:%S', detail: '2027-01-31 10:00:00' },
	{ label: '%Y-%m-%d %H:%M:%S,%f', detail: '2027-01-31 10:00:00,123, Python' },
	{ label: '%d/%b/%Y:%H:%M:%S %z', detail: '31/Jan/2027:10:00:00 +0200, nginx' },
	{ label: '%b %d %H:%M:%S', detail: 'Jan 31 10:00:00, syslog' },
	{ label: '%m/%d/%Y %I:%M:%S %p', detail: '01/31/2027 10:00:00 AM' },
];

export const COMBINE_ITEMS = [
	{ value: 'sum', label: 'Add their values up' },
	{ value: 'mean', label: 'Take the average' },
	{ value: 'max', label: 'Take the highest' },
	{ value: 'min', label: 'Take the lowest' },
	{ value: 'none', label: 'Leave them apart' },
];

export const IF_EXISTS_ITEMS = [
	{ value: 'replace', label: 'Replace it' },
	{ value: 'keep', label: 'Leave it' },
	{ value: 'only', label: 'Only then' },
];

export const TEMPLATES: Record<PipelineSignal, PipelineTemplate[]> = {
	logs: [
		{
			name: 'Read JSON logs',
			description: 'Parse the text, then set the severity from its level.',
			category: 'parsing',
			steps: [STEP.parse.create(), STEP.severity.create()],
		},
		{
			name: 'Link JSON logs to traces',
			description: 'Parse the text, then use its trace_id and span_id.',
			category: 'parsing',
			steps: [STEP.parse.create(), STEP.trace.create()],
		},
		{
			name: 'Hide personal data',
			description: 'Mask emails, card numbers, passwords and tokens.',
			category: 'security',
			steps: [STEP.mask.create()],
		},
		{
			name: 'Drop health checks and debug logs',
			description: 'The two most common kinds of noise.',
			category: 'hygiene',
			steps: [
				{
					type: 'drop',
					where: "body CONTAINS '/health' OR body CONTAINS '/ready'",
				},
				{ type: 'drop', where: "severity_text IN ['TRACE', 'DEBUG']" },
			],
		},
		{
			name: 'ClickHouse Log Hygiene',
			description:
				'Parse JSON, drop DEBUG/TRACE outside dev, mask PII, remove noisy IDs, set defaults and deduplicate (30s).',
			category: 'hygiene',
			steps: [
				STEP.parse.create(),
				{
					type: 'severity_filter',
					minSeverity: 'INFO',
					keepWhere: "debug.keep = 'true' OR deployment.environment = 'dev'",
				},
				{
					type: 'mask',
					data: ['email', 'card', 'secret', 'phone', 'ipv4'],
				},
				{
					type: 'remove',
					fields: [
						{ from: 'request_id' },
						{ from: 'session_id' },
						{ from: 'attribute.k8s.pod.uid' },
					],
				},
				{
					type: 'set',
					fields: [
						{ to: 'service.name', value: 'unknown', ifExists: 'keep' },
						{ to: 'severity_text', value: 'INFO', ifExists: 'keep' },
					],
				},
				{
					type: 'dedup',
					interval: '30s',
					logCountAttribute: 'dedup_count',
				},
			],
		},
		{
			name: 'Kubernetes Events Hygiene',
			description:
				'Drop routine Normal events, strip event and object UIDs, map Normal/Warning to severity and deduplicate warnings (60s).',
			category: 'k8s',
			steps: [
				{
					type: 'drop',
					where:
						"severity_text = 'Normal' AND k8s.event.reason IN ['ScalingReplicaSet', 'SuccessfulCreate', 'SuccessfulDelete', 'Scheduled', 'Started', 'Created', 'Pulled', 'Killing', 'SuccessfulRescale']",
				},
				{
					type: 'remove',
					fields: [
						{ from: 'attribute.k8s.event.uid' },
						{ from: 'resource.k8s.object.uid' },
					],
				},
				{
					type: 'severity',
					from: 'severity_text',
					values: [
						{ to: 'INFO', from: ['Normal'] },
						{ to: 'WARN', from: ['Warning'] },
					],
				},
				{
					type: 'dedup',
					interval: '60s',
					logCountAttribute: 'event_count',
					where: 'severity_number >= 13',
				},
			],
		},
		{
			name: 'Security & Audit Log Hygiene',
			description:
				'Keep auth and intrusion events, hash PII for forensic correlation, tag auth failures and deduplicate alert storms (60s).',
			category: 'security',
			steps: [
				STEP.parse.create(),
				{
					type: 'drop',
					where:
						"severity_number < 13 AND NOT security.keep = 'true' AND NOT event.category IN ['authentication', 'authorization', 'intrusion', 'malware']",
				},
				{
					type: 'mask',
					data: ['email', 'card', 'secret', 'phone', 'ipv4'],
					maskWith: 'hash',
				},
				{
					type: 'remove',
					fields: [
						{ from: 'request_id' },
						{ from: 'correlation_id' },
						{ from: 'attribute.k8s.pod.uid' },
					],
				},
				{
					type: 'set',
					where:
						"event.type = 'login' AND event.outcome IN ['failure', 'denied', 'failed']",
					fields: [
						{ to: 'security.signal', value: 'auth_failure' },
						{ to: 'security.priority', value: 'high' },
					],
				},
				{
					type: 'dedup',
					interval: '60s',
					logCountAttribute: 'alert_count',
					where: 'security.signal EXISTS',
				},
			],
		},
	],
	traces: [
		{
			name: 'Keep what matters',
			description: 'All errors and slow traces, and 10% of the others.',
			category: 'hygiene',
			steps: [TRACE_SAMPLE.create()],
		},
		{
			name: 'Drop health checks',
			description: 'Spans of probes from Kubernetes and load balancers.',
			category: 'hygiene',
			steps: [
				{
					type: 'drop',
					where: "http.route IN ['/health', '/healthz', '/ready', '/livez']",
				},
			],
		},
		{
			name: 'Hide personal data',
			description: 'Mask emails, card numbers, passwords and tokens.',
			category: 'security',
			steps: [STEP.mask.create()],
		},
	],
	metrics: [
		{
			name: 'Fewer series',
			description: 'Remove a label with many values, and add the series up.',
			category: 'hygiene',
			steps: [
				{ type: 'remove', fields: [{ from: 'container_id' }], combine: 'sum' },
			],
		},
		{
			name: 'Drop metrics about the exporters',
			description: 'Most dashboards never read go_, process_ and promhttp_.',
			category: 'hygiene',
			steps: [
				{
					type: 'drop',
					where: "metric_name REGEXP '^(go|process|promhttp)_'",
				},
			],
		},
	],
};

export const SIGNAL_TITLES: Record<PipelineSignal, string> = {
	logs: 'Logs',
	traces: 'Traces',
	metrics: 'Metrics',
};

export const UNITS: Record<PipelineSignal, string> = {
	logs: 'logs',
	traces: 'spans',
	metrics: 'series',
};

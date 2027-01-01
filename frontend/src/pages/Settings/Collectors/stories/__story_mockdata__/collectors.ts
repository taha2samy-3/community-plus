/**
 * AI-owned. Generated and maintained by the `signoz-page-story` skill.
 * Do not hand-edit: regenerate instead.
 */

import type {
	ClusterChanges,
	CollectorCluster,
	CollectorConfigVersion,
	CollectorInstance,
	CollectorPipeline,
	CollectorSource,
	CollectorTelemetry,
	MovablePipeline,
	PipelineSignal,
	PipelineStep,
	PreviewRequest,
	PreviewResponse,
	PreviewSample,
	SourceStatusWindow,
} from 'api/collectors';

export type SettingsState = 'up to date' | 'changes to apply' | 'failed';

const ago = (minutes: number): string =>
	new Date(Date.now() - minutes * 60_000).toISOString();

function collector(
	clusterId: string,
	index: number,
	details: CollectorInstance['details'],
	patch: Partial<CollectorInstance> = {},
): CollectorInstance {
	const uid = `${clusterId}-${details.role ?? 'x'}-${index}`;
	return {
		id: uid,
		clusterId,
		instanceUid: uid,
		version: '0.167.0',
		state: 'connected',
		lastSeenAt: ago(0),
		lastError: '',
		configHash: 'a1',
		configVersion: 7,
		configState: 'applied',
		configError: '',
		details: {
			os: 'linux',
			osDetails: 'Ubuntu 24.04',
			arch: 'arm64',
			distribution: 'otelcol-contrib',
			...details,
		},
		firstSeenAt: ago(60 * 24 * 12),
		...patch,
	};
}

export function buildCollectors(clusterId: string): CollectorInstance[] {
	if (clusterId === 'office') {
		return [
			collector('office', 1, {
				role: 'standalone',
				host: 'db-01',
				address: '10.0.4.12',
				arch: 'amd64',
			}),
			collector(
				'office',
				2,
				{
					role: 'machine',
					host: 'win-07',
					osDetails: 'Windows Server 2022',
					os: 'windows',
					arch: 'amd64',
				},
				{ state: 'disconnected', lastSeenAt: ago(12) },
			),
		];
	}
	return [
		...Array.from({ length: 6 }, (_, index) =>
			collector(clusterId, index, {
				role: 'node',
				node: `ip-10-0-3-${17 + index}`,
				host: `ip-10-0-3-${17 + index}`,
			}),
		),
		...Array.from({ length: 2 }, (_, index) =>
			collector(clusterId, index, {
				role: 'gateway',
				pod: `signoz-gateway-${index}`,
				host: `signoz-gateway-${index}`,
			}),
		),
		collector(clusterId, 0, {
			role: 'cluster',
			pod: 'signoz-cluster-0',
			host: 'signoz-cluster-0',
		}),
	];
}

const CLUSTERS: { id: string; labels: Record<string, string> }[] = [
	{
		id: 'prod-eu',
		labels: { 'deployment.environment': 'production', region: 'eu-west-1' },
	},
	{ id: 'office', labels: { 'deployment.environment': 'internal' } },
	{
		id: 'prod-us',
		labels: { 'deployment.environment': 'production', region: 'us-east-1' },
	},
];

export function buildClusters(
	count: number,
	settings: SettingsState,
): CollectorCluster[] {
	return CLUSTERS.slice(0, count).map(({ id, labels }, index) => {
		const collectors = buildCollectors(id);
		const isFirst = index === 0;
		const isFailed = isFirst && settings === 'failed';
		return {
			id,
			orgId: 'org',
			name: id,
			dataEndpoint: 'https://ingest.example.com:4318',
			labels,
			collectorCount: collectors.length,
			connectedCount: collectors.filter(({ state }) => state === 'connected')
				.length,
			state: 'connected',
			lastSeenAt: ago(0),
			configVersion: 7,
			configState: isFailed ? 'failed' : 'applied',
			rollout: {
				total: collectors.length,
				applied: isFailed ? 0 : collectors.length,
				failed: isFailed ? 1 : 0,
				waiting: 0,
				stopped: isFailed,
			},
			unappliedChanges: isFirst && settings === 'changes to apply',
			createdAt: ago(60 * 24 * 30),
			updatedAt: ago(30),
		};
	});
}

const CHECKOUT_STEPS: PipelineStep[] = [
	{ type: 'parse', format: 'json', from: 'body', prefix: 'app.' },
	{
		type: 'severity',
		from: 'app.level',
		values: [
			{ from: ['err', 'error'], to: 'ERROR' },
			{ from: ['warn'], to: 'WARN' },
			{ from: ['info'], to: 'INFO' },
		],
	},
	{
		type: 'set',
		fields: [
			{ to: 'team', value: 'payments' },
			{ to: 'customer.id', from: 'app.user' },
		],
	},
	{ type: 'mask', data: ['email', 'card'] },
	{ type: 'drop', where: "severity_text IN ['TRACE', 'DEBUG']" },
];

const SAMPLE_STEPS: PipelineStep[] = [
	{ type: 'drop', where: "name LIKE '%/health%'" },
	{
		type: 'sample',
		rules: [
			{ where: 'has_error = true', percent: 100 },
			{ where: 'trace_duration_ms > 1000', percent: 100 },
		],
		percent: 10,
	},
];

const METRIC_STEPS: PipelineStep[] = [
	{
		type: 'remove',
		fields: [{ from: 'pod_ip' }, { from: 'uid' }],
		combine: 'sum',
	},
	{
		type: 'map',
		from: 'env',
		to: 'deployment.environment',
		values: [
			{ from: ['prd', 'live'], to: 'production' },
			{ from: ['stg'], to: 'staging' },
		],
	},
];

function pipeline(
	id: string,
	signal: PipelineSignal,
	name: string,
	filter: string,
	steps: PipelineStep[],
): CollectorPipeline {
	return {
		id,
		signal,
		name,
		description: '',
		filter,
		steps,
		enabled: true,
		allClusters: true,
		clusterIds: [],
		clusters: [
			{ clusterId: 'prod-eu', clusterName: 'prod-eu', state: 'applied' },
		],
		createdBy: 'jon@example.com',
		updatedBy: 'jon@example.com',
		createdAt: ago(60 * 24 * 8),
		updatedAt: ago(60),
	};
}

const PAYMENTS_STEPS: PipelineStep[] = [
	{ type: 'parse', from: 'body', format: 'json' },
	{
		type: 'time',
		from: 'attribute.asctime',
		format: '%Y-%m-%d %H:%M:%S,%f',
		timezone: 'Africa/Cairo',
	},
	{
		type: 'trace',
		traceIdFrom: 'attribute.trace_id',
		spanIdFrom: 'attribute.span_id',
	},
];

/** What the log pipelines of SigNoz become: one as it is, and one of each remark. */
export const MOVABLE: MovablePipeline[] = [
	{
		name: 'Payments logs',
		enabled: true,
		filter: "service.name = 'payments'",
		steps: PAYMENTS_STEPS,
		problems: [],
		notes: [],
	},
	{
		name: 'Ingress access log',
		enabled: true,
		filter: "k8s.namespace.name = 'ingress'",
		steps: [
			{
				type: 'parse',
				from: 'body',
				format: 'grok',
				pattern: '%{COMMONAPACHELOG}',
			},
		],
		problems: [],
		notes: [],
	},
	{
		name: 'Cart totals',
		enabled: false,
		filter: "service.name = 'cart'",
		steps: [{ type: 'parse', from: 'body', format: 'json' }],
		problems: [
			'Processor 2, add: collectors cannot work out EXPR(attributes.price * attributes.count)',
		],
		notes: [],
	},
];

const PIPELINES: CollectorPipeline[] = [
	pipeline(
		'checkout',
		'logs',
		'Checkout logs',
		"service.name = 'checkout' AND k8s.namespace.name IN ['prod', 'canary']",
		CHECKOUT_STEPS,
	),
	pipeline('ingress', 'logs', 'Ingress logs', "k8s.namespace.name = 'ingress'", [
		{ type: 'drop', where: "body CONTAINS 'GET /health'" },
	]),
	pipeline(
		'payments',
		'logs',
		'Payments logs',
		"service.name = 'payments'",
		PAYMENTS_STEPS,
	),
	pipeline('api', 'traces', 'API traces', '', SAMPLE_STEPS),
	pipeline(
		'containers',
		'metrics',
		'Container metrics',
		"metric_name LIKE 'container_%'",
		METRIC_STEPS,
	),
];

export function buildPipelines(
	signal: PipelineSignal,
	hasPipelines: boolean,
): CollectorPipeline[] {
	return hasPipelines ? PIPELINES.filter((item) => item.signal === signal) : [];
}

function source(
	id: string,
	kind: CollectorSource['kind'],
	spec: CollectorSource['spec'],
): CollectorSource {
	return {
		id,
		orgId: 'org',
		kind,
		name: id,
		enabled: true,
		spec,
		clusterIds: ['prod-eu'],
		yaml: `receivers:\n  ${kind}/${id}: {}\n`,
		createdAt: ago(60 * 24 * 8),
		updatedAt: ago(60),
	};
}

export const SOURCES: CollectorSource[] = [
	source('payments', 'prometheus', {
		targets: ['payments.prod.svc:9090'],
		metricsPath: '/metrics',
		scheme: 'http',
		scrapeInterval: '30s',
		authKind: 'none',
	}),
	source('kubernetes-logs', 'kubernetes_logs', {
		excludeNamespaces: ['kube-system'],
	}),
	source('kubernetes-metrics', 'kubernetes_metrics', { scrapeInterval: '60s' }),
	source('orders-db', 'postgresql', {
		targets: ['orders-db.prod.svc:5432'],
		username: 'monitor',
		secretName: 'orders-db',
		scrapeInterval: '60s',
	}),
];

export function buildTelemetry(
	window: SourceStatusWindow,
	collectorUid: string | null,
): CollectorTelemetry {
	const usage = [
		...buildCollectors('prod-eu'),
		...buildCollectors('office'),
	].map(({ instanceUid }, index) => ({
		instanceUid,
		cpu: 0.04 + (index % 3) * 0.015,
		memoryBytes: (180 + index * 9) * 1024 * 1024,
		queueBytes: index * 120_000,
		queueCapacity: 512 * 1024 * 1024,
		received: 42_000 + index * 1_900,
		sent: 21_000 + index * 950,
		failed: 0,
	}));
	const points = (base: number): { at: string; value: number }[] =>
		Array.from({ length: 40 }, (_, index) => ({
			at: ago(60 - index * 1.5),
			value: base * (1 + Math.sin(index / 4) * 0.25),
		}));
	return {
		window,
		checkedAt: ago(0),
		signals: [
			{ signal: 'logs', received: 318_400, refused: 0, sent: 124_900, failed: 0 },
			{ signal: 'traces', received: 96_200, refused: 0, sent: 21_300, failed: 0 },
			{
				signal: 'metrics',
				received: 1_240_000,
				refused: 0,
				sent: 1_112_000,
				failed: 0,
			},
		],
		sources: [
			{
				sourceId: 'kubernetes-logs',
				name: 'kubernetes-logs',
				kind: 'kubernetes_logs',
				signal: 'logs',
				received: 262_100,
				refused: 0,
				errors: 0,
			},
			{
				name: 'Apps',
				kind: 'otlp',
				signal: 'logs',
				received: 56_300,
				refused: 0,
				errors: 0,
			},
			{
				name: 'Apps',
				kind: 'otlp',
				signal: 'traces',
				received: 96_200,
				refused: 0,
				errors: 0,
			},
			{
				sourceId: 'kubernetes-metrics',
				name: 'kubernetes-metrics',
				kind: 'kubernetes_metrics',
				signal: 'metrics',
				received: 810_000,
				refused: 0,
				errors: 0,
			},
			{
				name: 'Prometheus endpoints',
				kind: 'prometheus',
				signal: 'metrics',
				received: 388_000,
				refused: 0,
				errors: 0,
			},
			{
				sourceId: 'orders-db',
				name: 'orders-db',
				kind: 'postgresql',
				signal: 'metrics',
				received: 42_000,
				refused: 0,
				errors: 3,
			},
		],
		pipelines: [
			{
				id: 'checkout',
				dropped: 131_200,
				steps: [{ step: 5, dropped: 131_200 }],
			},
			{ id: 'ingress', dropped: 62_300, steps: [{ step: 1, dropped: 62_300 }] },
			{ id: 'api', dropped: 74_900, steps: [{ step: 2, dropped: 74_900 }] },
			{
				id: 'containers',
				dropped: 128_000,
				steps: [{ step: 1, dropped: 128_000 }],
			},
		],
		collectors: collectorUid
			? usage
					.filter(({ instanceUid }) => instanceUid === collectorUid)
					.map((item) => ({
						...item,
						cpuPoints: points(item.cpu),
						memoryPoints: points(item.memoryBytes),
					}))
			: usage,
	};
}

export function buildVersions(clusterId: string): CollectorConfigVersion[] {
	return [7, 6, 5].map((version, index) => ({
		id: `${clusterId}-${version}`,
		clusterId,
		version,
		hash: `h${version}`,
		state: 'applied',
		createdBy: 'jon@example.com',
		createdAt: ago(60 * 24 * (index * 2 + 1)),
		updatedAt: ago(60 * 24 * (index * 2 + 1)),
	}));
}

export function buildChanges(
	version: number | null,
	settings: SettingsState,
): ClusterChanges {
	const [checkout] = PIPELINES;
	const before = {
		filter: checkout.filter,
		steps: [
			CHECKOUT_STEPS[0],
			CHECKOUT_STEPS[2],
			{ type: 'drop' as const, where: "severity_text = 'DEBUG'" },
		],
	};
	const after = { filter: checkout.filter, steps: CHECKOUT_STEPS };
	return {
		revision: 'story',
		fromVersion: 7,
		toVersion: version ?? 0,
		changes:
			version || settings === 'changes to apply'
				? [
						{
							kind: 'pipeline',
							action: 'changed',
							name: checkout.name,
							signal: 'logs',
							before,
							after,
						},
						{ kind: 'source', action: 'added', name: 'orders-db' },
					]
				: [],
		rounds: [1, 5, 3],
		fromYaml: 'receivers: {}\n',
		toYaml: 'receivers:\n  otlp: {}\n',
	};
}

const LOG_LINES = [
	['err', 'card declined for anna@example.com', '4242'],
	['debug', 'cache miss for cart 991', '1180'],
	['info', 'order 5521 paid by ben@example.com', '77'],
	['warn', 'retry 2 to payments', '1180'],
	['debug', 'poll queue orders', '0'],
	['info', 'order 5522 paid by carla@example.com', '912'],
];
const LEVELS: Record<string, string> = {
	err: 'ERROR',
	warn: 'WARN',
	info: 'INFO',
	debug: 'DEBUG',
};

function logSample(line: string[], stepCount: number): PreviewSample {
	const [level, message, user] = line;
	const resource = {
		'service.name': 'checkout',
		'k8s.namespace.name': 'prod',
		'k8s.pod.name': 'checkout-6f9c',
	};
	const body = JSON.stringify({ level, msg: message, user });
	const hidden = message.replace(/\S+@\S+/, '****');
	const isDropped = level === 'debug' && stepCount > 4;
	return {
		before: { timestamp: ago(3), body, resource, attributes: {} },
		after: isDropped
			? undefined
			: {
					timestamp: ago(3),
					body: stepCount > 3 ? body.replace(message, hidden) : body,
					severityText: stepCount > 1 ? LEVELS[level] : '',
					resource,
					attributes: {
						'app.level': level,
						'app.msg': stepCount > 3 ? hidden : message,
						'app.user': user,
						...(stepCount > 2 ? { team: 'payments', 'customer.id': user } : {}),
					},
				},
		dropped: isDropped,
		events: [
			{ step: 1, fields: ['app.level', 'app.msg', 'app.user'] },
			...(stepCount > 1 ? [{ step: 2, fields: ['severity_text'] }] : []),
			...(stepCount > 2 ? [{ step: 3, fields: ['team', 'customer.id'] }] : []),
			...(stepCount > 3 && hidden !== message
				? [{ step: 4, fields: ['body', 'app.msg'] }]
				: []),
			...(isDropped ? [{ step: 5, dropped: true }] : []),
		].map((event) => ({ ...event, pipelineId: 'checkout' })),
	};
}

const SPANS: [string, string, string, number, boolean][] = [
	['POST /pay', 'Server', 'Error', 1840, false],
	['GET /health', 'Server', 'Ok', 0.6, true],
	['SELECT orders', 'Client', 'Ok', 4.2, false],
	['GET /cart', 'Server', 'Ok', 31, false],
	['GET /health', 'Server', 'Ok', 0.4, true],
];

function spanSample(
	[name, kind, statusCode, durationMs, isHealth]: (typeof SPANS)[number],
	stepCount: number,
): PreviewSample {
	const span = {
		timestamp: ago(3),
		name,
		kind,
		statusCode,
		durationMs,
		resource: { 'service.name': 'api' },
		attributes: { 'http.request.method': name.split(' ')[0] },
	};
	const droppedBy =
		(isHealth && 1) || (durationMs < 1000 && stepCount > 1 && 2) || 0;
	return droppedBy
		? {
				before: span,
				dropped: true,
				events: [{ pipelineId: 'api', step: droppedBy, dropped: true }],
			}
		: { before: span, after: span };
}

const PODS: [string, number][] = [
	['10.0.3.18', 120],
	['10.0.3.19', 131],
	['10.0.4.7', 114],
];

function seriesSample(
	[pod, value]: (typeof PODS)[number],
	index: number,
): PreviewSample {
	const series = {
		timestamp: ago(1),
		name: 'container_memory_usage',
		value,
		attributes: { pod_ip: pod, namespace: 'shop' },
	};
	const event = {
		pipelineId: 'containers',
		step: 1,
		fields: ['pod_ip', 'value'],
	};
	return index > 0
		? { before: series, merged: true, events: [event] }
		: {
				before: series,
				after: { ...series, value: 365, attributes: { namespace: 'shop' } },
				events: [event],
			};
}

function buildSamples(signal: PipelineSignal, active: number): PreviewSample[] {
	switch (signal) {
		case 'logs':
			return LOG_LINES.map((line) => logSample(line, active));
		case 'traces':
			return SPANS.map((span) => spanSample(span, active));
		default:
			return PODS.map(seriesSample);
	}
}

/** Answers as if the first steps of the request ran, whatever they are. */
export function buildPreview(
	signal: PipelineSignal,
	request: PreviewRequest,
): PreviewResponse {
	const active = request.steps.filter(({ disabled }) => !disabled).length;
	const arrived = 48_210;
	let left = arrived;
	const steps = request.steps.map((step, index) => {
		const dropped =
			!step.disabled && ['drop', 'keep', 'sample'].includes(step.type)
				? Math.round(left * 0.58)
				: 0;
		const count = {
			step: index + 1,
			arrived: left,
			changed: dropped || step.disabled ? 0 : left,
			dropped,
			left: left - dropped,
		};
		left -= dropped;
		return count;
	});
	return {
		unit: ({ logs: 'logs', traces: 'spans', metrics: 'series' } as const)[signal],
		total: 318_400,
		arrived,
		stored: left,
		reductionPercent: Math.round((1 - left / arrived) * 100),
		steps,
		samples: buildSamples(signal, active),
	};
}

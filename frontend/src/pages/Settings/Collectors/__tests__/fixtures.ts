import type {
	CollectorCluster,
	CollectorConfigVersion,
	CollectorInstance,
	CollectorPipeline,
	CollectorSecret,
	CollectorSource,
	CollectorTelemetry,
	MovablePipeline,
	PreviewResponse,
	SourceStatusResponse,
} from 'api/collectors';

const NOW = '2027-01-01T00:00:00Z';

export const cluster: CollectorCluster = {
	id: 'c1',
	orgId: 'org1',
	name: 'prod-eu',
	dataEndpoint: 'https://ingest.example.com:4318',
	labels: { region: 'eu' },
	collectorCount: 2,
	connectedCount: 2,
	state: 'connected',
	lastSeenAt: NOW,
	configVersion: 1,
	configState: 'applied',
	unappliedChanges: false,
	createdAt: NOW,
	updatedAt: NOW,
};

export const collector: CollectorInstance = {
	id: 'i1',
	clusterId: 'c1',
	instanceUid: 'uid-1',
	version: '0.167.0',
	state: 'connected',
	lastSeenAt: NOW,
	lastError: '',
	configHash: 'hash',
	configVersion: 1,
	configState: 'applied',
	configError: '',
	details: { role: 'standalone', host: 'db-01', osDetails: 'Ubuntu 24.04' },
	firstSeenAt: NOW,
};

export const source: CollectorSource = {
	id: 's1',
	orgId: 'org1',
	kind: 'prometheus',
	name: 'payments',
	enabled: true,
	spec: {
		targets: ['payments:9090'],
		metricsPath: '/metrics',
		scheme: 'https',
		scrapeInterval: '30s',
		scrapeTimeout: '10s',
		authKind: 'bearer',
		secretName: 'payments-token',
		labels: { team: 'pay' },
	},
	clusterIds: ['c1'],
	yaml: 'receivers: {}\n',
	createdAt: NOW,
	updatedAt: NOW,
};

export const secret: CollectorSecret = {
	id: 'sec1',
	orgId: 'org1',
	name: 'payments-token',
	kind: 'ui',
	fileName: 'payments-token',
	filePath: '/etc/signoz-secrets/payments-token',
	hasValue: true,
	usedBy: ['payments'],
	createdAt: NOW,
	updatedAt: NOW,
};

export const status: SourceStatusResponse = {
	sourceId: 's1',
	jobName: 'payments',
	window: '15m',
	checkedAt: NOW,
	receivingData: true,
	targetsUp: 1,
	targetsTotal: 1,
	targets: [
		{
			cluster: 'prod-eu',
			instance: 'payments:9090',
			state: 'up',
			up: true,
			scrapeDurationSeconds: 0.042,
			samplesScraped: 420,
			lastScrapeAt: NOW,
		},
	],
	sampleMetrics: [
		{
			name: 'http_requests_total',
			value: 152,
			labels: { method: 'GET' },
			timestamp: NOW,
		},
	],
};

export const version: CollectorConfigVersion = {
	id: 'v1',
	clusterId: 'c1',
	version: 1,
	yaml: 'receivers: {}\n',
	hash: 'abc123',
	state: 'applied',
	createdBy: 'admin@example.com',
	createdAt: NOW,
	updatedAt: NOW,
};

export const telemetry: CollectorTelemetry = {
	window: '1h',
	checkedAt: NOW,
	signals: [
		{ signal: 'logs', received: 1000, refused: 0, sent: 400, failed: 0 },
	],
	sources: [
		{
			name: 'Apps',
			kind: 'otlp',
			signal: 'logs',
			received: 1000,
			refused: 0,
			errors: 0,
		},
	],
	pipelines: [{ id: 'p1', dropped: 600, steps: [{ step: 2, dropped: 600 }] }],
	collectors: [],
};

export const pipeline: CollectorPipeline = {
	id: 'p1',
	signal: 'logs',
	name: 'checkout',
	description: '',
	enabled: true,
	filter: "service.name = 'checkout'",
	steps: [
		{ type: 'parse', format: 'json' },
		{ type: 'drop', where: "severity_text = 'DEBUG'" },
	],
	allClusters: true,
	clusterIds: [],
	clusters: [{ clusterId: 'c1', clusterName: 'prod-eu', state: 'applied' }],
	createdBy: 'admin@example.com',
	updatedBy: 'admin@example.com',
	createdAt: NOW,
	updatedAt: NOW,
};

export const preview: PreviewResponse = {
	unit: 'logs',
	total: 20000,
	arrived: 20000,
	stored: 5000,
	reductionPercent: 75,
	steps: [
		{ step: 1, arrived: 20000, changed: 20000, dropped: 0, left: 20000 },
		{ step: 2, arrived: 20000, changed: 0, dropped: 15000, left: 5000 },
	],
	samples: [
		{
			before: { timestamp: NOW, body: '{"user":"42"}' },
			after: {
				timestamp: NOW,
				body: '{"user":"42"}',
				attributes: { user: '42' },
			},
			events: [{ pipelineId: 'p1', step: 1, fields: ['attribute.user'] }],
		},
		{
			before: { timestamp: NOW, body: 'debug', severityText: 'DEBUG' },
			dropped: true,
			events: [{ pipelineId: 'p1', step: 2, dropped: true }],
		},
	],
};

/** What the log pipelines page has, as far as moving them needs it. */
export const oldPipelines = { pipelines: [{ name: 'checkout' }] };

export const movable: MovablePipeline[] = [
	{
		name: 'checkout',
		enabled: true,
		filter: "service.name = 'checkout'",
		steps: [{ type: 'parse', format: 'json' }],
		problems: [],
		notes: [],
	},
	{
		name: 'sums',
		enabled: false,
		steps: [{ type: 'parse', format: 'json' }],
		problems: ['Processor 2, add: collectors cannot work out EXPR(a + b)'],
		notes: [],
	},
	{
		name: 'odd filter',
		enabled: true,
		steps: [],
		problems: ['The filter: collectors cannot check "has"'],
		notes: [],
	},
];

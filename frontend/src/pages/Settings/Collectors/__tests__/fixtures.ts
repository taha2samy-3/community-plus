import type {
	CollectorCluster,
	CollectorConfigVersion,
	CollectorSecret,
	CollectorSource,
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

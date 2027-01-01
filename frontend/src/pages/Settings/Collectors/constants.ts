import type {
	PipelineSignal,
	PrometheusAuthKind,
	SourceStatusWindow,
} from 'api/collectors';

export const COLLECTORS_TABS = [
	'overview',
	'clusters',
	'sources',
	'pipelines',
	'secrets',
] as const;

/** Pages that open over the tabs. */
export const COLLECTORS_VIEWS = ['review', 'add', 'collector'] as const;

export const CLUSTERS_REFRESH_MS = 10_000;
export const SOURCE_STATUS_REFRESH_MS = 30_000;

export const SECRETS_DIR = '/etc/signoz-secrets/';

export const STATUS_WINDOWS: SourceStatusWindow[] = ['15m', '1h', '6h'];

export const PIPELINE_ORDER: Record<PipelineSignal, string> = {
	metrics:
		'Pipelines run from top to bottom. The labels that you gave to a cluster always stay.',
	traces:
		'Pipelines run from top to bottom, and each one sees what those above it left.',
	logs:
		'Pipelines run from top to bottom, and each one sees what those above it left.',
};

export const AUTH_OPTIONS: { value: PrometheusAuthKind; label: string }[] = [
	{ value: 'none', label: 'None' },
	{ value: 'bearer', label: 'Bearer token' },
	{ value: 'basic', label: 'Username and password' },
	{ value: 'oauth2', label: 'OAuth2 client credentials' },
	{ value: 'mtls', label: 'Client certificate (mTLS)' },
];

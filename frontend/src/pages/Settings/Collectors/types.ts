import type {
	CollectorCluster,
	CollectorSource,
	ImportSettingsResult,
	KubernetesSDRole,
	MetricRelabelRule,
	PrometheusAuthKind,
	SourceClusterOverride,
	SourceKind,
	SourceSpec,
	SQLMetricQuery,
	SQLQueryDriver,
} from 'api/collectors';

import type { COLLECTORS_TABS } from './constants';

export type CollectorsTab = (typeof COLLECTORS_TABS)[number];

export type BadgeTone = 'success' | 'danger' | 'warning' | 'secondary';

export interface StatusView {
	label: string;
	color: BadgeTone;
}

export interface SourceSummary extends StatusView {
	samples: string;
	duration: string;
	lastScrape: string;
}

export interface SourceFormValues {
	kind: SourceKind;
	name: string;
	targets: string;
	metricsPath: string;
	scheme: NonNullable<SourceSpec['scheme']>;
	scrapeInterval: string;
	scrapeTimeout: string;
	labels: string;
	targetLabels: string;
	authKind: PrometheusAuthKind;
	secretName: string;
	username: string;
	clientId: string;
	tokenUrl: string;
	caFile: string;
	certFile: string;
	keyFile: string;
	tls: boolean;
	insecureSkipVerify: boolean;
	databases: string;
	excludeDatabases: string;
	discoveryMode: 'static' | 'kubernetes_pods';
	k8sRole: KubernetesSDRole;
	k8sAnnotationScrape: boolean;
	podNamespaces: string;
	podSelector: string;
	podPort: string;
	sampleLimit: string;
	metricRelabelConfigs: MetricRelabelRule[];
	paths: string;
	excludePaths: string;
	lineStart: string;
	fromStart: boolean;
	namespaces: string;
	excludeNamespaces: string;
	channels: string;
	units: string;
	priority: string;
	listenAddress: string;
	transport: 'udp' | 'tcp';
	syslogProtocol: 'rfc5424' | 'rfc3164';
	sqlDriver: SQLQueryDriver;
	sqlDatabase: string;
	sqlQueries: SQLMetricQuery[];
	scrapers: string[];
	protocolVersion: string;
	dockerEndpoint: string;
	excludedImages: string;
	clusterIds: string[];
	clusterOverrides: Record<string, SourceClusterOverride>;
}

export type SourceFormChange = (patch: Partial<SourceFormValues>) => void;

export interface UseSourceFormArgs {
	source: CollectorSource | null;
	duplicateFrom?: CollectorSource | null;
	takenNames?: string[];
	clusters: CollectorCluster[];
	onSaved: () => void;
}

export interface UseSourceFormReturn {
	values: SourceFormValues;
	change: SourceFormChange;
	error: string | null;
	previewYaml: string;
	isSaving: boolean;
	isPreviewing: boolean;
	preview: () => Promise<void>;
	save: () => Promise<void>;
}

export interface PipelineFormValues {
	name: string;
	description: string;
	filter: string;
	allClusters: boolean;
	clusterIds: string[];
	labelSelector: Record<string, string>;
}

export interface UseSettingsImportReturn {
	/** What the file would change. */
	result: ImportSettingsResult | undefined;
	/** From the name of a cluster that is not here to the name of one that is. */
	clusters: Record<string, string>;
	secretValues: Record<string, string>;
	isPreviewing: boolean;
	/** The result is the one of an earlier choice. */
	isOutdated: boolean;
	isSaving: boolean;
	missing: string | null;
	error: string | null;
	/** What is typed or was loaded, so that it can be corrected. */
	text: string;
	setText: (text: string) => void;
	/** An empty text goes back to choosing a file. */
	load: (yaml: string) => void;
	/** An empty name creates the cluster. */
	chooseCluster: (name: string, instead: string) => void;
	setSecretValue: (name: string, value: string) => void;
	save: () => void;
}

/** How far the collectors were asked what they counted. */
export type CheckState = 'running' | 'done' | 'failed';

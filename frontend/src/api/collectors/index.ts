import axios from 'api';
import type { PipelineData } from 'types/api/pipeline/def';

export type CollectorState = 'connected' | 'disconnected' | 'error';
export type TargetState = 'up' | 'down' | 'no_data';
export type SourceStatusWindow = '15m' | '1h' | '6h';
export type PrometheusAuthKind =
	| 'none'
	| 'bearer'
	| 'basic'
	| 'oauth2'
	| 'mtls';
export type SecretKind = 'ui' | 'k8s';

export interface CollectorInstance {
	id: string;
	clusterId: string;
	instanceUid: string;
	version: string;
	state: CollectorState;
	lastSeenAt: string;
	lastError: string;
	configHash: string;
	/** 0 when it runs none of the versions of the cluster. */
	configVersion: number;
	configState: ConfigVersionState | '';
	configError: string;
	effectiveYaml?: string;
	details: CollectorDetails;
	labels?: Record<string, string>;
	ephemeral?: boolean;
	drifted?: boolean;
	incompatible?: boolean;
	missingComponents?: string[];
	firstSeenAt: string;
}

/** What a collector told about itself. Empty until it does. */
export interface CollectorDetails {
	role?: string;
	host?: string;
	os?: string;
	osDetails?: string;
	arch?: string;
	address?: string;
	distribution?: string;
	node?: string;
	pod?: string;
	/** It sends its state and never takes settings. */
	readOnly?: boolean;
}

export type HealthState = 'healthy' | 'warning' | 'error' | 'unknown';

export interface HealthOptions {
	warnDisconnectedPercent?: number;
	warnRolloutPending?: boolean;
}

export interface HealthReason {
	component: string;
	state: HealthState;
	message: string;
}

export interface ClusterHealth {
	state: HealthState;
	destinationState: HealthState;
	dropRatePercent?: number;
	queuePeakPercent?: number;
	reasons: HealthReason[];
}

export interface RolloutStage {
	name: string;
	labels: Record<string, string>;
}

export interface RolloutOptions {
	maxErrors?: number;
	stages?: RolloutStage[];
}

export interface StageStatus {
	name: string;
	total: number;
	applied: number;
	failed: number;
	waiting: number;
	active: boolean;
	completed: boolean;
}

export interface ClusterOptionsPayload {
	healthOptions: HealthOptions;
	rolloutOptions: RolloutOptions;
}

export type DestinationProtocol = 'otlp_http' | 'otlp_grpc';
export type DestinationCompression = 'gzip' | 'zstd' | 'none';
export type ExtraDestinationKind = 'otlp_http' | 'otlp_grpc' | 'file' | 'kafka';

export interface DestinationConfig {
	protocol?: DestinationProtocol;
	compression?: DestinationCompression;
	paused?: boolean;
	caFile?: string;
	certFile?: string;
	keyFile?: string;
	tlsInsecure?: boolean;
	tlsInsecureSkipVerify?: boolean;
	headers?: Record<string, string>;
	secretName?: string;
	secretHeader?: string;
	secretPrefix?: string;
	queueEnabled?: boolean;
	persistentQueue?: boolean;
	queueSizeMb?: number;
	numConsumers?: number;
	memoryLimitMib?: number;
	memorySpikeMib?: number;
	batchSize?: number;
	batchMaxSize?: number;
	batchTimeout?: string;
}

export interface ExtraDestination {
	id: string;
	name: string;
	kind: ExtraDestinationKind;
	signals: PipelineSignal[];
	paused?: boolean;
	endpoint?: string;
	compression?: DestinationCompression;
	caFile?: string;
	certFile?: string;
	keyFile?: string;
	tlsInsecure?: boolean;
	tlsInsecureSkipVerify?: boolean;
	headers?: Record<string, string>;
	secretName?: string;
	secretHeader?: string;
	secretPrefix?: string;
	filePath?: string;
	brokers?: string[];
	topic?: string;
}

export interface RoutingRule {
	id: string;
	name: string;
	signal: PipelineSignal;
	condition: string;
	destinationIds: string[];
	dropFromPrimary?: boolean;
}

export interface ClusterDeliveryPayload {
	destinationConfig: DestinationConfig;
	extraDestinations: ExtraDestination[];
	routingRules: RoutingRule[];
}

export interface RestorePreflightResponse {
	ok: boolean;
	version: number;
	missingSecrets: string[];
}

/** How far the newest version is. Collectors get it in rounds. */
export interface ClusterRollout {
	total: number;
	applied: number;
	failed: number;
	waiting: number;
	stopped: boolean;
	paused?: boolean;
	aborted?: boolean;
	maxErrors?: number;
	currentStage?: number;
	stages?: StageStatus[];
}

export interface CollectorCluster {
	id: string;
	orgId: string;
	name: string;
	dataEndpoint: string;
	labels: Record<string, string>;
	collectorCount: number;
	connectedCount: number;
	state: CollectorState;
	lastSeenAt?: string;
	collectors?: CollectorInstance[];
	configVersion: number;
	configState: ConfigVersionState | '';
	rollout?: ClusterRollout;
	unappliedChanges: boolean;
	health?: ClusterHealth;
	healthOptions?: HealthOptions;
	rolloutOptions?: RolloutOptions;
	destinationConfig?: DestinationConfig;
	extraDestinations?: ExtraDestination[];
	routingRules?: RoutingRule[];
	prevTokenExpiresAt?: string;
	createdAt: string;
	updatedAt: string;
}

export interface CollectorClusterWithToken extends CollectorCluster {
	token: string;
}

export type SourceKind =
	| 'prometheus'
	| 'http_check'
	| 'host_metrics'
	| 'log_files'
	| 'windows_events'
	| 'kubernetes_logs'
	| 'kubernetes_metrics'
	| 'kubernetes_events'
	| 'kubernetes_cluster_metrics'
	| 'postgresql'
	| 'mysql'
	| 'mongodb'
	| 'redis'
	| 'memcached'
	| 'rabbitmq'
	| 'elasticsearch'
	| 'nginx'
	| 'apache'
	| 'journald'
	| 'syslog'
	| 'sql_query'
	| 'kafka_metrics'
	| 'docker_stats'
	| 'haproxy';

export type KubernetesSDRole = 'pod' | 'service' | 'endpoints';

export interface KubernetesPodDiscovery {
	role?: KubernetesSDRole;
	namespaces?: string[];
	labelSelector?: string;
	port?: string;
	annotationScrape?: boolean;
}

export type MetricRelabelAction =
	| 'keep'
	| 'drop'
	| 'replace'
	| 'labeldrop'
	| 'labelkeep';

export interface MetricRelabelRule {
	sourceLabels?: string[];
	regex?: string;
	action: MetricRelabelAction;
	targetLabel?: string;
	replacement?: string;
}

export type SQLQueryDriver = 'postgres' | 'mysql' | 'sqlserver';

export interface SQLMetricQuery {
	sql: string;
	metricName: string;
	valueColumn: string;
	valueType?: 'int' | 'double';
	attributeColumns?: string[];
}

export interface SupportBundleVersion {
	version: number;
	hash: string;
	state: string;
	createdBy: string;
	createdAt: string;
	yaml?: string;
	roleYaml?: Record<string, string>;
}

export interface SupportBundleSecret {
	name: string;
	kind: SecretKind;
	fileName: string;
	filePath: string;
	hasValue: boolean;
	usedBy?: string[];
	deployedBy?: string[];
}

export interface SupportBundle {
	schemaVersion: number;
	generatedAt: string;
	cluster: CollectorCluster;
	collectors: CollectorInstance[];
	sources: CollectorSource[];
	pipelines: CollectorPipeline[];
	versions: SupportBundleVersion[];
	secrets: SupportBundleSecret[];
}

/** Each kind of source uses some of these. */
export interface SourceSpec {
	targets?: string[];
	metricsPath?: string;
	scheme?: 'http' | 'https';
	scrapeInterval?: string;
	scrapeTimeout?: string;
	authKind?: PrometheusAuthKind;
	secretName?: string;
	username?: string;
	clientId?: string;
	tokenUrl?: string;
	caFile?: string;
	certFile?: string;
	keyFile?: string;
	labels?: Record<string, string>;
	targetLabels?: Record<string, Record<string, string>>;
	tls?: boolean;
	insecureSkipVerify?: boolean;
	databases?: string[];
	excludeDatabases?: string[];
	kubernetesPods?: KubernetesPodDiscovery;
	sampleLimit?: number;
	metricRelabelConfigs?: MetricRelabelRule[];
	paths?: string[];
	excludePaths?: string[];
	lineStart?: string;
	fromStart?: boolean;
	namespaces?: string[];
	excludeNamespaces?: string[];
	channels?: string[];
	units?: string[];
	priority?: string;
	listenAddress?: string;
	transport?: 'udp' | 'tcp';
	syslogProtocol?: 'rfc5424' | 'rfc3164';
	sqlDriver?: SQLQueryDriver;
	sqlDatabase?: string;
	sqlQueries?: SQLMetricQuery[];
	scrapers?: string[];
	protocolVersion?: string;
	dockerEndpoint?: string;
	excludedImages?: string[];
}

export interface SourceClusterOverride {
	paused?: boolean;
	scrapeInterval?: string;
	scrapeTimeout?: string;
	targets?: string[];
	labels?: Record<string, string>;
}

export interface CollectorSource {
	id: string;
	orgId: string;
	kind: SourceKind;
	name: string;
	enabled: boolean;
	spec: SourceSpec;
	clusterIds: string[];
	clusterOverrides?: Record<string, SourceClusterOverride>;
	yaml: string;
	createdAt: string;
	updatedAt: string;
}

export interface PreviewSourceResponse {
	valid: boolean;
	yaml: string;
	errors?: string[];
}

export type ConfigVersionState = 'pending' | 'sent' | 'applied' | 'failed';

export interface CollectorConfigVersion {
	id: string;
	clusterId: string;
	version: number;
	yaml?: string;
	hash: string;
	state: ConfigVersionState;
	createdBy: string;
	createdAt: string;
	updatedAt: string;
}

export interface VersionChange {
	kind:
		| 'pipeline'
		| 'source'
		| 'address'
		| 'labels'
		| 'destination'
		| 'routing'
		| 'other';
	action: 'added' | 'removed' | 'changed' | 'moved';
	name?: string;
	signal?: PipelineSignal;
	before?: PipelineSpec;
	after?: PipelineSpec;
}

export interface ClusterChanges {
	/** 0 when nothing was applied yet. */
	fromVersion: number;
	/** 0 for the saved settings. */
	toVersion: number;
	changes: VersionChange[];
	/** Names these settings, so that only they can be applied. */
	revision: string;
	/** How many collectors get the settings in each round. */
	rounds: number[];
	fromYaml?: string;
	toYaml?: string;
}

/** Counts of records in the time range, from the collectors themselves. */
export interface SignalTelemetry {
	signal: PipelineSignal;
	received: number;
	refused: number;
	sent: number;
	failed: number;
}

export interface SourceTelemetry {
	/** Empty for apps, and for Prometheus sources, which share one receiver. */
	sourceId?: string;
	name: string;
	kind: SourceKind | 'otlp';
	signal: PipelineSignal;
	received: number;
	refused: number;
	errors: number;
}

export interface UsagePoint {
	at: string;
	value: number;
}

export interface CollectorUsage {
	instanceUid: string;
	clusterId?: string;
	/** In cores. */
	cpu: number;
	memoryBytes: number;
	queueBytes: number;
	queueCapacity: number;
	received: number;
	sent: number;
	failed: number;
	cpuPoints?: UsagePoint[];
	memoryPoints?: UsagePoint[];
}

export interface CollectorTelemetry {
	window: SourceStatusWindow;
	checkedAt: string;
	signals: SignalTelemetry[];
	sources: SourceTelemetry[];
	pipelines: {
		id: string;
		dropped: number;
		steps: { step: number; dropped: number }[];
	}[];
	collectors: CollectorUsage[];
	error?: string;
}

export interface TargetScrapeStatus {
	cluster?: string;
	instance: string;
	state: TargetState;
	up?: boolean;
	scrapeDurationSeconds?: number;
	samplesScraped?: number;
	lastScrapeAt?: string;
}

export interface SampleMetricPoint {
	cluster?: string;
	name: string;
	value: number;
	labels?: Record<string, string>;
	timestamp: string;
}

export interface SourceStatusResponse {
	sourceId: string;
	jobName: string;
	window: SourceStatusWindow;
	checkedAt: string;
	receivingData: boolean;
	targetsUp: number;
	targetsTotal: number;
	targets: TargetScrapeStatus[];
	sampleMetrics: SampleMetricPoint[];
	error?: string;
}

export interface CollectorSecret {
	id: string;
	orgId: string;
	name: string;
	kind: SecretKind;
	fileName: string;
	filePath: string;
	hasValue: boolean;
	usedBy: string[];
	deployedBy?: string[];
	createdAt: string;
	updatedAt: string;
}

export interface CreateClusterInput {
	name: string;
	dataEndpoint: string;
	labels: Record<string, string>;
}

export interface CreateSourceInput {
	kind: SourceKind;
	name: string;
	enabled?: boolean;
	spec: SourceSpec;
	clusterIds: string[];
	clusterOverrides?: Record<string, SourceClusterOverride>;
}

export type UpdateSourceInput = Omit<CreateSourceInput, 'kind'>;

export interface CreateSecretInput {
	name: string;
	kind: SecretKind;
	fileName?: string;
	value?: string;
}

const unwrap = <T>(res: { data: { data: T } }): T => res.data.data;

export const listClusters = async (): Promise<CollectorCluster[]> =>
	unwrap(await axios.get('/collectors/clusters'));

export const createCluster = async (
	input: CreateClusterInput,
): Promise<CollectorClusterWithToken> =>
	unwrap(await axios.post('/collectors/clusters', input));

export const getCluster = async (id: string): Promise<CollectorCluster> =>
	unwrap(await axios.get(`/collectors/clusters/${id}`));

export const updateCluster = async (
	id: string,
	input: CreateClusterInput,
): Promise<CollectorCluster> =>
	unwrap(await axios.put(`/collectors/clusters/${id}`, input));

export const updateClusterOptions = async (
	id: string,
	payload: ClusterOptionsPayload,
): Promise<CollectorCluster> =>
	unwrap(await axios.put(`/collectors/clusters/${id}/options`, payload));

export const updateClusterDelivery = async (
	id: string,
	payload: ClusterDeliveryPayload,
): Promise<CollectorCluster> =>
	unwrap(await axios.put(`/collectors/clusters/${id}/delivery`, payload));

export const rotateClusterToken = async (
	id: string,
	graceHours?: number,
): Promise<CollectorClusterWithToken> =>
	unwrap(
		await axios.post(
			`/collectors/clusters/${id}/token`,
			graceHours && graceHours > 0 ? { graceHours } : {},
		),
	);

export const restartCollector = async (
	clusterId: string,
	uid: string,
): Promise<void> => {
	await axios.post(
		`/collectors/clusters/${clusterId}/collectors/${encodeURIComponent(uid)}/restart`,
	);
};

export const checkRestorePreflight = async (
	clusterId: string,
	version: number,
): Promise<RestorePreflightResponse> =>
	unwrap(
		await axios.get(
			`/collectors/clusters/${clusterId}/versions/${version}/preflight`,
		),
	);

export const pauseRollout = async (id: string): Promise<CollectorCluster> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/rollout/pause`));

export const resumeRollout = async (id: string): Promise<CollectorCluster> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/rollout/resume`));

export const continueRolloutStage = async (
	id: string,
): Promise<CollectorCluster> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/rollout/continue`));

export const abortRollout = async (id: string): Promise<CollectorCluster> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/rollout/abort`));

export const deleteCluster = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/clusters/${id}`);
};

export const getClusterSupportBundle = async (
	id: string,
): Promise<SupportBundle> =>
	unwrap(await axios.get(`/collectors/clusters/${id}/support-bundle`));

export const deleteCollectorInstance = async (
	clusterId: string,
	uid: string,
): Promise<void> => {
	await axios.delete(
		`/collectors/clusters/${clusterId}/collectors/${encodeURIComponent(uid)}`,
	);
};

export const listSources = async (): Promise<CollectorSource[]> =>
	unwrap(await axios.get('/collectors/sources'));

export const createSource = async (
	input: CreateSourceInput,
): Promise<CollectorSource> =>
	unwrap(await axios.post('/collectors/sources', input));

export const updateSource = async (
	id: string,
	input: UpdateSourceInput,
): Promise<CollectorSource> =>
	unwrap(await axios.put(`/collectors/sources/${id}`, input));

export const deleteSource = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/sources/${id}`);
};

export const previewSource = async (input: {
	kind: SourceKind;
	name: string;
	spec: SourceSpec;
}): Promise<PreviewSourceResponse> =>
	unwrap(await axios.post('/collectors/sources/preview', input));

export type StepType =
	| 'parse'
	| 'severity'
	| 'severity_filter'
	| 'time'
	| 'trace'
	| 'set'
	| 'map'
	| 'rename'
	| 'remove'
	| 'delete_empty'
	| 'mask'
	| 'dedup'
	| 'drop'
	| 'keep'
	| 'sample'
	| 'rename_metric'
	| 'cumulative_to_delta'
	| 'logs_to_metrics';

/** A row of set (`to` gets `value` or `from`), rename or remove. */
export interface StepField {
	from?: string;
	to?: string;
	value?: string;
	valueType?: 'string' | 'number' | 'bool';
	ifExists?: 'replace' | 'keep' | 'only';
}

export interface StepValue {
	from: string[];
	to: string;
}

export interface SampleRule {
	where: string;
	percent: number;
}

/** The server documents the fields, as `PipelineStep`. */
export interface PipelineStep {
	type: StepType;
	note?: string;
	disabled?: boolean;
	/** In the language of the Explorer, as is the filter of the pipeline. */
	where?: string;
	format?: string;
	from?: string;
	pattern?: string;
	prefix?: string;
	keepExisting?: boolean;
	csvHeaders?: string[];
	csvDelimiter?: string;
	minSeverity?: string;
	keepWhere?: string;
	timezone?: string;
	traceIdFrom?: string;
	spanIdFrom?: string;
	traceFlagsFrom?: string;
	fields?: StepField[];
	to?: string;
	values?: StepValue[];
	else?: string;
	removeFrom?: boolean;
	onlyListed?: boolean;
	includeResource?: boolean;
	combine?: 'sum' | 'mean' | 'max' | 'min';
	data?: string[];
	patterns?: string[];
	skipFields?: string[];
	maskWith?: 'text' | 'hash';
	interval?: string;
	logCountAttribute?: string;
	excludeFields?: string[];
	includeMetrics?: string[];
	excludeMetrics?: string[];
	maxStaleness?: string;
	metricName?: string;
	description?: string;
	groupBy?: string[];
	rules?: SampleRule[];
	percent?: number;
	maxSpansPerSecond?: number;
	countRequests?: boolean;
}

export interface PipelineSpec {
	filter?: string;
	steps: PipelineStep[];
}

/** A log, a span or a series. */
export interface PreviewRecord {
	timestamp: string;
	body?: string;
	severityText?: string;
	severityNumber?: number;
	traceId?: string;
	spanId?: string;
	traceFlags?: number;
	name?: string;
	kind?: string;
	statusCode?: string;
	durationMs?: number;
	value?: number;
	attributes?: Record<string, unknown>;
	resource?: Record<string, string>;
}

/** A log pipeline of SigNoz itself, as steps for collectors. */
export interface MovablePipeline extends PipelineSpec {
	name: string;
	description?: string;
	enabled: boolean;
	/** What has no equal, and is left out of the steps. */
	problems: string[];
	notes: string[];
}

export interface PreviewRequest extends PipelineSpec {
	/** Adds the other saved pipelines. Without an ID it is a new one, which runs last. */
	pipeline?: { id?: string; name?: string };
	window?: SourceStatusWindow;
	limit?: number;
	search?: string;
	clusterIds?: string[];
	snapshotId?: string;
}

/** What a step of the edited pipeline does. `step` counts from 1. */
export interface PreviewStepCount {
	step: number;
	arrived: number;
	changed: number;
	dropped: number;
	merged?: number;
	left: number;
}

/** Something that a step did to a sample. */
export interface PreviewEvent {
	pipelineId?: string;
	pipeline?: string;
	step: number;
	fields?: string[];
	text?: string;
	dropped?: boolean;
}

export interface PreviewSample {
	before: PreviewRecord;
	after?: PreviewRecord;
	dropped?: boolean;
	/** It is part of another sample now. */
	merged?: boolean;
	events?: PreviewEvent[];
	/** From before the time range, because steps that already run drop new ones. */
	older?: boolean;
}

export interface PreviewResponse {
	sampleSource?: 'live' | 'provided' | 'snapshot';
	unit: 'logs' | 'spans' | 'series';
	total: number;
	arrived: number;
	stored: number;
	reductionPercent: number;
	/** How many samples stand for `total`, when not everything was read. */
	estimatedFrom?: number;
	steps: PreviewStepCount[];
	samples: PreviewSample[];
	generatedYaml?: string;
	notes?: string[];
	error?: string;
}

export type PipelineSignal = 'metrics' | 'traces' | 'logs';

/**
 * `not_applied` means that the cluster does not have the current rules yet, and `removing`
 * that it still has rules which were turned off or moved. `removal_failed` means that the
 * collectors refused the settings without them.
 */
export type PipelineState =
	| ConfigVersionState
	| 'not_applied'
	| 'removing'
	| 'removal_failed';

export interface PipelineClusterStatus {
	clusterId: string;
	clusterName: string;
	state: PipelineState;
	error?: string;
}

export interface UpdatePipelineInput extends PipelineSpec {
	name: string;
	description?: string;
	enabled: boolean;
	allClusters: boolean;
	clusterIds?: string[];
	labelSelector?: Record<string, string>;
}

export interface CreatePipelineInput extends UpdatePipelineInput {
	signal: PipelineSignal;
}

export interface CollectorPipeline extends CreatePipelineInput {
	id: string;
	clusters: PipelineClusterStatus[];
	createdBy: string;
	updatedBy: string;
	createdAt: string;
	updatedAt: string;
}

export const listPipelines = async (
	signal: PipelineSignal,
): Promise<CollectorPipeline[]> =>
	unwrap(await axios.get('/collectors/pipelines', { params: { signal } }));

export const createPipeline = async (
	input: CreatePipelineInput,
): Promise<CollectorPipeline> =>
	unwrap(await axios.post('/collectors/pipelines', input));

export const updatePipeline = async (
	id: string,
	input: UpdatePipelineInput,
): Promise<CollectorPipeline> =>
	unwrap(await axios.put(`/collectors/pipelines/${id}`, input));

export const switchPipeline = async (
	id: string,
	enabled: boolean,
): Promise<CollectorPipeline> =>
	unwrap(await axios.patch(`/collectors/pipelines/${id}`, { enabled }));

export const convertLogPipelines = async (
	pipelines: PipelineData[],
): Promise<MovablePipeline[]> =>
	unwrap(await axios.post('/collectors/pipelines/convert', { pipelines }));

export const deletePipeline = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/pipelines/${id}`);
};

/** Takes every pipeline of the signal, first to run first. */
export const reorderPipelines = async (
	signal: PipelineSignal,
	ids: string[],
): Promise<void> => {
	await axios.put('/collectors/pipelines/order', { signal, ids });
};

/** With the revision of a review, it fails when the saved settings changed after it. */
export const applyClusterConfig = async (
	id: string,
	revision?: string,
): Promise<CollectorConfigVersion> =>
	unwrap(
		await axios.post(`/collectors/clusters/${id}/apply`, undefined, {
			params: revision ? { revision } : {},
		}),
	);

export const listClusterVersions = async (
	id: string,
): Promise<CollectorConfigVersion[]> =>
	unwrap(await axios.get(`/collectors/clusters/${id}/versions`));

export const restoreClusterVersion = async (
	id: string,
	version: number,
): Promise<CollectorConfigVersion> =>
	unwrap(await axios.post(`/collectors/clusters/${id}/versions`, { version }));

/** Compares the newest version with another one, or with what is saved and not applied. */
export const getClusterChanges = async (
	id: string,
	version?: number,
): Promise<ClusterChanges> =>
	unwrap(
		await axios.get(`/collectors/clusters/${id}/changes`, {
			params: version ? { version } : {},
		}),
	);

export const previewPipeline = async (
	signal: PipelineSignal,
	input: PreviewRequest,
	abort?: AbortSignal,
): Promise<PreviewResponse> =>
	unwrap(
		await axios.post(`/collectors/preview/${signal}`, input, { signal: abort }),
	);

export const getTelemetry = async (
	window: SourceStatusWindow,
	scope: { cluster?: string; collector?: string } = {},
): Promise<CollectorTelemetry> =>
	unwrap(
		await axios.get('/collectors/telemetry', { params: { window, ...scope } }),
	);

export const getSourceStatus = async (
	id: string,
	window: SourceStatusWindow = '15m',
	cluster?: string,
): Promise<SourceStatusResponse> =>
	unwrap(
		await axios.get(`/collectors/sources/${id}/status`, {
			params: cluster ? { window, cluster } : { window },
		}),
	);

export const listSecrets = async (): Promise<CollectorSecret[]> =>
	unwrap(await axios.get('/collectors/secrets'));

export const createSecret = async (
	input: CreateSecretInput,
): Promise<CollectorSecret> =>
	unwrap(await axios.post('/collectors/secrets', input));

export const replaceSecret = async (
	id: string,
	value: string,
): Promise<CollectorSecret> =>
	unwrap(await axios.put(`/collectors/secrets/${id}`, { value }));

export const deleteSecret = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/secrets/${id}`);
};

export type SettingsKind =
	| 'cluster'
	| 'secret'
	| 'source'
	| 'pipeline'
	| 'order';

export interface SettingsChange {
	kind: SettingsKind;
	signal?: PipelineSignal;
	name?: string;
	action: 'add' | 'change' | 'same';
	/** What is different, when the action is `change`. */
	fields?: string[];
}

export interface MissingCluster {
	name: string;
	/** False when the file has only the name of the cluster, and not its settings. */
	canCreate: boolean;
}

export interface ImportSettingsInput {
	yaml: string;
	/** From the name of a cluster that is not here to the name of one that is. */
	clusters?: Record<string, string>;
	secretValues?: Record<string, string>;
	/** Of the dry run. The import is refused when the settings changed after it. */
	revision?: string;
	dryRun: boolean;
}

export interface ImportSettingsResult {
	saved: boolean;
	changes: SettingsChange[];
	missingClusters: MissingCluster[];
	missingSecrets: string[];
	revision: string;
}

/** Everything, or only the pipelines of a signal. */
export const exportSettings = async (
	signal?: PipelineSignal,
): Promise<{ yaml: string }> =>
	unwrap(
		await axios.get('/collectors/settings', {
			params: signal ? { signal } : {},
		}),
	);

export const importSettings = async (
	input: ImportSettingsInput,
): Promise<ImportSettingsResult> =>
	unwrap(await axios.post('/collectors/settings', input));

export interface CollectorSnapshot {
	id: string;
	signal: PipelineSignal;
	name: string;
	sampleCount: number;
	createdBy: string;
	createdAt: string;
}

export interface CollectorSnapshotWithSamples extends CollectorSnapshot {
	samples: PreviewRecord[];
}

export interface CreateSnapshotInput {
	signal: PipelineSignal;
	name: string;
	samples: PreviewRecord[];
}

export const listSnapshots = async (
	signal: PipelineSignal,
): Promise<CollectorSnapshot[]> =>
	unwrap(await axios.get('/collectors/snapshots', { params: { signal } }));

export const getSnapshot = async (
	id: string,
): Promise<CollectorSnapshotWithSamples> =>
	unwrap(await axios.get(`/collectors/snapshots/${id}`));

export const createSnapshot = async (
	input: CreateSnapshotInput,
): Promise<CollectorSnapshot> =>
	unwrap(await axios.post('/collectors/snapshots', input));

export const deleteSnapshot = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/snapshots/${id}`);
};

export interface CollectorBundle {
	id: string;
	signal: PipelineSignal;
	name: string;
	description?: string;
	steps: PipelineStep[];
	createdBy: string;
	createdAt: string;
	updatedAt: string;
}

export interface CreateBundleInput {
	signal: PipelineSignal;
	name: string;
	description?: string;
	steps: PipelineStep[];
}

export const listBundles = async (
	signal?: PipelineSignal,
): Promise<CollectorBundle[]> =>
	unwrap(
		await axios.get('/collectors/bundles', {
			params: signal ? { signal } : {},
		}),
	);

export const createBundle = async (
	input: CreateBundleInput,
): Promise<CollectorBundle> =>
	unwrap(await axios.post('/collectors/bundles', input));

export const deleteBundle = async (id: string): Promise<void> => {
	await axios.delete(`/collectors/bundles/${id}`);
};
